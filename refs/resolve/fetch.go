// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package resolve

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/sebastienrousseau/draft/internal/fetch"
)

// Cache keeps response bodies between runs, so a reference resolved once is
// not asked about again. A cached body is matched afresh every time, as a
// cached extraction is verified afresh, so a stale one can only fail to
// resolve, never resolve wrongly.
type Cache interface {
	Get(key string) (string, bool)
	Put(key, text string) error
}

// ErrNotFound is a source's answer that it has no record at the address.
var ErrNotFound = errors.New("no such record")

// Fetcher gets bibliographic records over HTTP for one source, within the
// source's published rate limit.
type Fetcher struct {
	Client *http.Client
	// UserAgent names the client. It names the tool, never the person
	// running it, unless they configure a contact address themselves.
	UserAgent string
	// Interval is the least time between two requests.
	Interval time.Duration
	Cache    Cache
	// Attempts bounds the tries of one request; 0 means maxAttempts.
	Attempts int
	// Timeout bounds one try; 0 means requestSeconds.
	Timeout time.Duration
	// Header is sent with every request, as an API key is. It is never
	// part of the cache key or of an error, so a key cannot reach a log.
	Header map[string]string
	// MaxBody bounds a response; 0 means maxBody. A full text needs more
	// than a record.
	MaxBody int64
	// sleep waits, as a variable so tests do not.
	sleep func(context.Context, time.Duration) error

	mu   sync.Mutex
	last time.Time
}

const (
	maxAttempts = 3
	// requestSeconds bounds one try.
	requestSeconds = 20
	// maxBody bounds a response: a bibliographic record is kilobytes.
	maxBody = 4 << 20
	// maxRefusal bounds what is read of the body of a refusal.
	maxRefusal = 4 << 10
	// maxWaitSeconds bounds a Retry-After, so a source cannot stall a run.
	maxWaitSeconds = 30
)

// Get returns the body at url: from the cache, or from the source with
// retries on a rate limit or a server error, honouring Retry-After. A 404
// is ErrNotFound and is cached as such, so a missing record is not asked
// about again either.
func (f *Fetcher) Get(ctx context.Context, url string) ([]byte, error) {
	key := cacheKey(url)
	if body, ok := f.cached(key); ok {
		if body == notFoundMark {
			return nil, ErrNotFound
		}
		return []byte(body), nil
	}
	var lastErr error
	for try := range f.attempts() {
		body, retry, err := f.try(ctx, url)
		if err == nil || errors.Is(err, ErrNotFound) {
			f.store(key, body, err)
			return body, err
		}
		lastErr = err
		if !retry.allowed || try+1 == f.attempts() {
			break
		}
		if err := f.wait(ctx, backoff(try, retry.after)); err != nil {
			return nil, err
		}
	}
	return nil, lastErr
}

// notFoundMark is how the cache records a 404.
const notFoundMark = "\x00not-found"

func cacheKey(url string) string {
	sum := sha256.Sum256([]byte("resolve\x00" + url))
	return hex.EncodeToString(sum[:])
}

func (f *Fetcher) cached(key string) (string, bool) {
	if f.Cache == nil {
		return "", false
	}
	return f.Cache.Get(key)
}

func (f *Fetcher) store(key string, body []byte, err error) {
	if f.Cache == nil {
		return
	}
	if err != nil {
		_ = f.Cache.Put(key, notFoundMark)
		return
	}
	_ = f.Cache.Put(key, string(body))
}

// retryPolicy separates permission to retry from the requested delay.
type retryPolicy struct {
	after   time.Duration
	allowed bool
}

// try makes one request and says whether and when retrying can help.
func (f *Fetcher) try(ctx context.Context, url string) (body []byte, retry retryPolicy, err error) {
	if err := f.pace(ctx); err != nil {
		return nil, retryPolicy{}, err
	}
	ctx, cancel := context.WithTimeout(ctx, f.timeout())
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, retryPolicy{}, err
	}
	req.Header.Set("User-Agent", f.UserAgent)
	for k, v := range f.Header {
		req.Header.Set(k, v)
	}
	resp, err := f.client().Do(req)
	if errors.Is(err, fetch.ErrPrivateAddress) || errors.Is(err, fetch.ErrNotHTTPS) {
		// The guard refused the address: asking again gets the same answer.
		return nil, retryPolicy{}, err
	}
	if err != nil {
		return nil, retryPolicy{allowed: true}, err
	}
	defer resp.Body.Close()
	return readResponse(resp, f.maxBody())
}

func readResponse(resp *http.Response, limit int64) ([]byte, retryPolicy, error) {
	if resp.StatusCode == http.StatusOK {
		body, err := io.ReadAll(io.LimitReader(resp.Body, limit))
		return body, retryPolicy{}, err
	}
	if resp.StatusCode == http.StatusNotFound {
		return nil, retryPolicy{}, ErrNotFound
	}
	err := fmt.Errorf("%s answered %s", resp.Request.URL.Host, resp.Status)
	if resp.StatusCode == http.StatusTooManyRequests && spent(resp.Body) {
		return nil, retryPolicy{}, fmt.Errorf("%w: the day's allowance is used up", err)
	}
	if resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500 {
		return nil, retryPolicy{after: retryAfter(resp.Header.Get("Retry-After")), allowed: true}, err
	}
	return nil, retryPolicy{}, err
}

// spent reports a refusal that lasts until the next day, as OpenAlex words it.
// Trying again within the run cannot help.
func spent(refusal io.Reader) bool {
	body, _ := io.ReadAll(io.LimitReader(refusal, maxRefusal))
	return bytes.Contains(body, []byte(`"daily_budget"`))
}

// retryAfter reads a Retry-After header in seconds, capped at
// maxWaitSeconds.
func retryAfter(h string) time.Duration {
	secs, err := strconv.ParseUint(h, 10, 32)
	if err != nil {
		return 0
	}
	return time.Duration(min(secs, maxWaitSeconds)) * time.Second
}

// backoff is the wait before the next try: what the source asked for, or a
// jittered doubling from one second.
func backoff(try int, asked time.Duration) time.Duration {
	if asked != 0 {
		return asked
	}
	base := time.Second << try
	return base + time.Duration(rand.Int64N(int64(base>>1)))
}

// pace waits until Interval has passed since the last request.
func (f *Fetcher) pace(ctx context.Context) error {
	f.mu.Lock()
	now := time.Now()
	wait := max(f.last.Add(f.Interval).Sub(now), 0)
	f.last = now.Add(wait)
	f.mu.Unlock()
	if wait == 0 {
		return nil
	}
	return f.wait(ctx, wait)
}

func (f *Fetcher) wait(ctx context.Context, d time.Duration) error {
	if f.sleep != nil {
		return f.sleep(ctx, d)
	}
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}

func (f *Fetcher) client() *http.Client {
	if f.Client != nil {
		return f.Client
	}
	return http.DefaultClient
}

func (f *Fetcher) attempts() int {
	if f.Attempts > 0 {
		return f.Attempts
	}
	return maxAttempts
}

func (f *Fetcher) maxBody() int64 {
	if f.MaxBody > 0 {
		return f.MaxBody
	}
	return maxBody
}

func (f *Fetcher) timeout() time.Duration {
	if f.Timeout > 0 {
		return f.Timeout
	}
	return requestSeconds * time.Second
}
