// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package check

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"time"

	nativecheck "github.com/sebastienrousseau/draft/check"
	"github.com/sebastienrousseau/draft/internal/atomicfile"
	"github.com/sebastienrousseau/draft/refs/resolve"
)

// Recordings keeps registry answers as plain files, one per request key
// as resolve.Fetcher derives it. Unlike the response cache they never
// expire, so a committed set replays the run that recorded it.
type Recordings struct{ Dir string }

// Get returns the answer recorded under key.
func (r Recordings) Get(key string) (string, bool) {
	data, err := os.ReadFile(r.path(key))
	return string(data), err == nil
}

// Put records text under key.
func (r Recordings) Put(key, text string) error {
	path := r.path(key)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return atomicfile.Write(path, []byte(text), 0o644)
}

// path shards by the key's first two characters. The key is the
// Fetcher's own SHA-256 hex, never text from a case.
func (r Recordings) path(key string) string {
	return filepath.Join(r.Dir, key[:2], key)
}

// notRecorded answers every request with an error naming it, so a lookup
// the recordings lack fails the run instead of reaching the registry.
type notRecorded struct{}

// RoundTrip refuses req.
func (notRecorded) RoundTrip(req *http.Request) (*http.Response, error) {
	return nil, fmt.Errorf("%s was not recorded: run make draftbench-record", req.URL.Redacted())
}

// recordInterval and recordAttempts pace a recording run: one request a
// second, a tenth of OpenAlex's keyless per-second limit, and four tries,
// each honouring the Retry-After a 429 carries.
const (
	recordInterval = time.Second
	recordAttempts = 4
)

// UseOpenAlexRecordings answers o's OpenAlex lookups from rec. OpenAlex
// refused GitHub's shared runners with 429s (2026-12-23), failing the
// benchmark on no change of draft's, so CI replays what a live run
// recorded. With record set, OpenAlex itself is asked and each answer kept,
// at a pace that leaves room under its keyless limits and with retries
// patient enough to outlast a 429, since a recording is not repeated
// cheaply: without a key, one address shares a budget of about a hundred
// searches a day (2026-12-23). OpenAlex publishes its data under CC0, so
// the answers can be committed.
//
// The search by authors, which a check goes on without when it fails, fails the
// run here: a benchmark that skipped it would measure less than draft does.
func UseOpenAlexRecordings(o nativecheck.Options, rec Recordings, record bool) nativecheck.Options {
	for i, l := range o.Lookups {
		switch l := l.(type) {
		case *resolve.OpenAlex:
			o.Lookups[i] = recorded(*l, rec, record)
		case *resolve.Extra:
			if authors, ok := l.Lookup.(*resolve.OpenAlexAuthors); ok {
				o.Lookups[i] = &resolve.OpenAlexAuthors{OpenAlex: *recorded(authors.OpenAlex, rec, record)}
			}
		}
	}
	return o
}

// recorded is live answering from rec, or asking and recording.
func recorded(live resolve.OpenAlex, rec Recordings, record bool) *resolve.OpenAlex {
	f := &resolve.Fetcher{Client: live.Fetcher.Client, UserAgent: live.Fetcher.UserAgent, Header: live.Fetcher.Header, Interval: recordInterval, Cache: rec, Attempts: recordAttempts, Timeout: live.Fetcher.Timeout}
	if !record {
		f.Client, f.Interval, f.Attempts = &http.Client{Transport: notRecorded{}}, 0, 1
	}
	live.Fetcher = f
	return &live
}
