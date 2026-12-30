// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package check

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/sebastienrousseau/draft/internal/atomicfile"
	"github.com/sebastienrousseau/draft/internal/fetch"
)

type inputDocument struct {
	raw     []byte
	json    any
	lines   []any
	decoded bool
}

// InputCache verifies each pinned resource before exposing selected input text.
// Raw external text stays in the local cache, outside committed case manifests.
type InputCache struct {
	dir              string
	client           *http.Client
	mu               sync.Mutex
	documents        map[string]*inputDocument
	bytes            int64
	maxResourceBytes int64
	maxCachedBytes   int64
	// waits is how long to leave a busy host before each further try.
	waits []time.Duration
}

// NewInputCache uses the product's network guard unless a caller supplies its
// own client. An empty directory keeps the bounded cache in memory only.
func NewInputCache(dir string, client *http.Client) *InputCache {
	if client == nil {
		client = fetch.Guarded()
	}
	return &InputCache{dir: dir, client: client, documents: map[string]*inputDocument{}, maxResourceBytes: 32 << 20, maxCachedBytes: 64 << 20, waits: []time.Duration{5 * time.Second, 20 * time.Second}}
}

// Read resolves json, jsonl or record selectors after verifying the resource.
// A missing selector returns UTF-8 text. JSON pointers follow RFC 6901.
func (c *InputCache) Read(ctx context.Context, location, digest string) (string, error) {
	if !traceable(location, digest) {
		return "", fmt.Errorf("input requires an HTTPS URL and SHA-256 digest")
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	u, _ := url.Parse(location)
	selector := u.Fragment
	u.Fragment = ""
	u.RawFragment = ""
	c.mu.Lock()
	defer c.mu.Unlock()
	doc, err := c.document(ctx, u.String(), digest)
	if err != nil {
		return "", err
	}
	return selectInput(doc, selector)
}

func (c *InputCache) document(ctx context.Context, location, digest string) (*inputDocument, error) {
	digest = strings.ToLower(digest)
	if d, ok := c.documents[digest]; ok {
		return d, nil
	}
	data, err := c.cached(digest)
	if err != nil {
		return nil, err
	}
	if data == nil {
		data, err = c.download(ctx, location)
		if err != nil {
			return nil, err
		}
	}
	sum := sha256.Sum256(data)
	if hex.EncodeToString(sum[:]) != digest {
		return nil, fmt.Errorf("input digest mismatch for %s", location)
	}
	if c.bytes+int64(len(data)) > c.maxCachedBytes {
		return nil, fmt.Errorf("input cache byte limit exceeded")
	}
	if err := persistInput(c.dir, digest, data); err != nil {
		return nil, err
	}
	doc := &inputDocument{raw: data}
	c.documents[digest] = doc
	c.bytes += int64(len(data))
	return doc, nil
}

func (c *InputCache) cached(digest string) ([]byte, error) {
	if c.dir == "" {
		return nil, nil
	}
	f, err := os.Open(filepath.Join(c.dir, digest+".bin"))
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	return boundedRead(f, c.maxResourceBytes)
}

// errBusy is a refusal that says nothing about the resource: the host is
// overloaded, limiting its callers, or broken for now.
var errBusy = errors.New("the host is busy")

// download fetches location, asking a busy host again after each of c.waits.
// One 503 from a data host failed a whole campaign (2026-12-25). Any other
// answer is final, and the caller still checks the digest of what arrives.
func (c *InputCache) download(ctx context.Context, location string) ([]byte, error) {
	data, err := c.request(ctx, location)
	for _, wait := range c.waits {
		if !errors.Is(err, errBusy) {
			break
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(wait):
		}
		data, err = c.request(ctx, location)
	}
	return data, err
}

func (c *InputCache) request(ctx context.Context, location string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, location, nil)
	if err != nil {
		return nil, err
	}
	request.Header.Set("User-Agent", "draftbench/1")
	response, err := c.client.Do(request)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	if response.StatusCode == http.StatusTooManyRequests || response.StatusCode >= http.StatusInternalServerError {
		return nil, fmt.Errorf("input request answered HTTP %d: %w", response.StatusCode, errBusy)
	}
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("input request answered HTTP %d", response.StatusCode)
	}
	return boundedRead(response.Body, c.maxResourceBytes)
}

func boundedRead(r io.Reader, limit int64) ([]byte, error) {
	data, err := io.ReadAll(io.LimitReader(r, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > limit {
		return nil, fmt.Errorf("input exceeds byte limit %d", limit)
	}
	return data, nil
}

func selectInput(doc *inputDocument, selector string) (string, error) {
	if selector == "" {
		return string(doc.raw), nil
	}
	kind, path, ok := strings.Cut(selector, "=")
	if !ok {
		return "", fmt.Errorf("invalid input selector %q", selector)
	}
	root, err := inputRoot(doc, kind)
	if err != nil {
		return "", err
	}
	value, err := jsonPointer(root, path)
	if err != nil {
		return "", err
	}
	if kind == "record" {
		return renderRecord(value)
	}
	text, ok := value.(string)
	if !ok {
		return "", fmt.Errorf("selected input is not a string")
	}
	return text, nil
}

func decodeLines(data []byte) ([]any, error) {
	scanner := bufio.NewScanner(bytes.NewReader(data))
	scanner.Buffer(make([]byte, 4096), 1<<20)
	var rows []any
	for scanner.Scan() {
		if strings.TrimSpace(scanner.Text()) == "" {
			continue
		}
		var row any
		if err := json.Unmarshal(scanner.Bytes(), &row); err != nil {
			return nil, err
		}
		rows = append(rows, row)
	}
	return rows, scanner.Err()
}

func jsonPointer(value any, path string) (any, error) {
	if path == "" {
		return value, nil
	}
	if !strings.HasPrefix(path, "/") {
		return nil, fmt.Errorf("JSON pointer must start with /")
	}
	for _, part := range strings.Split(path[1:], "/") {
		if strings.Contains(strings.ReplaceAll(strings.ReplaceAll(part, "~1", ""), "~0", ""), "~") {
			return nil, fmt.Errorf("invalid JSON pointer escape")
		}
		key := strings.ReplaceAll(strings.ReplaceAll(part, "~1", "/"), "~0", "~")
		next, err := pointerStep(value, key)
		if err != nil {
			return nil, err
		}
		value = next
	}
	return value, nil
}

func pointerStep(value any, key string) (any, error) {
	switch node := value.(type) {
	case map[string]any:
		next, ok := node[key]
		if !ok {
			return nil, fmt.Errorf("JSON field %q missing", key)
		}
		return next, nil
	case []any:
		index, err := strconv.Atoi(key)
		if err != nil || index < 0 || index >= len(node) || strconv.Itoa(index) != key {
			return nil, fmt.Errorf("JSON index %q out of bounds", key)
		}
		return node[index], nil
	default:
		return nil, fmt.Errorf("JSON pointer traversed a scalar")
	}
}

func renderRecord(value any) (string, error) {
	row, ok := value.(map[string]any)
	if !ok {
		return "", fmt.Errorf("citation record must be an object")
	}
	var parts []string
	if authors, ok := row["authors"].([]any); ok {
		var names []string
		for _, a := range authors {
			name, ok := a.(string)
			if !ok {
				return "", fmt.Errorf("citation author must be a string")
			}
			names = append(names, name)
		}
		parts = append(parts, strings.Join(names, ", "))
	}
	for _, field := range []string{"title", "venue", "year", "volume", "pages", "location", "publisher", "doi", "arxiv_id", "url"} {
		if v, ok := row[field]; ok && fmt.Sprint(v) != "" {
			parts = append(parts, recordField(field, v))
		}
	}
	if len(parts) == 0 {
		return "", fmt.Errorf("citation record contains no fields")
	}
	return strings.Join(parts, ". "), nil
}

func recordField(name string, value any) string {
	switch name {
	case "doi":
		return "doi:" + fmt.Sprint(value)
	case "arxiv_id":
		return "arXiv:" + fmt.Sprint(value)
	default:
		return fmt.Sprint(value)
	}
}

func inputRoot(doc *inputDocument, kind string) (any, error) {
	switch kind {
	case "json", "record":
		if !doc.decoded {
			if err := json.Unmarshal(doc.raw, &doc.json); err != nil {
				return nil, err
			}
			doc.decoded = true
		}
		return doc.json, nil
	case "jsonl":
		if doc.lines == nil {
			lines, err := decodeLines(doc.raw)
			if err != nil {
				return nil, err
			}
			doc.lines = lines
		}
		return doc.lines, nil
	default:
		return nil, fmt.Errorf("unknown input selector %q", kind)
	}
}

func persistInput(dir, digest string, data []byte) error {
	if dir == "" {
		return nil
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	return atomicfile.Write(filepath.Join(dir, digest+".bin"), data, 0600)
}
