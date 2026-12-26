// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0
package check

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type failingReader struct{}

func (failingReader) Read([]byte) (int, error) { return 0, errors.New("read failed") }
func TestInputCacheRejectsUnavailableInvalidOrUnboundedResources(t *testing.T) {
	cache := NewInputCache("", nil)
	digest := strings.Repeat("a", 64)
	if _, err := cache.Read(context.Background(), "http://example.org", digest); err == nil {
		t.Fatal("HTTP accepted")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := cache.Read(ctx, "https://example.org", digest); err == nil {
		t.Fatal("cancelled read")
	}
	if _, err := cache.download(context.Background(), ":bad"); err == nil {
		t.Fatal("bad request")
	}
	server := httptest.NewTLSServer(http.NotFoundHandler())
	defer server.Close()
	cache = NewInputCache("", server.Client())
	if _, err := cache.Read(context.Background(), server.URL, digest); err == nil {
		t.Fatal("404 accepted")
	}
	server.Close()
	if _, err := cache.Read(context.Background(), server.URL, digest); err == nil {
		t.Fatal("closed server accepted")
	}
	if _, err := boundedRead(failingReader{}, 4); err == nil {
		t.Fatal("read failure lost")
	}
	data := "some input"
	digest = fmt.Sprintf("%x", sha256.Sum256([]byte(data)))
	server2 := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { fmt.Fprint(w, data) }))
	defer server2.Close()
	cache = NewInputCache("", server2.Client())
	cache.maxCachedBytes = 1
	if _, err := cache.Read(context.Background(), server2.URL, digest); err == nil {
		t.Fatal("total cache unbounded")
	}
	dir := t.TempDir()
	file := filepath.Join(dir, "file")
	if err := os.WriteFile(file, []byte("x"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := NewInputCache(file, nil).Read(context.Background(), "https://example.org", digest); err == nil {
		t.Fatal("file used as directory")
	}
	if err := persistInput(file, digest, []byte(data)); err == nil {
		t.Fatal("mkdir failure lost")
	}
	target := filepath.Join(dir, digest+".bin")
	if err := os.Mkdir(target, 0700); err != nil {
		t.Fatal(err)
	}
	if err := persistInput(dir, digest, []byte(data)); err == nil {
		t.Fatal("write failure lost")
	}
}
func TestABusyInputHostIsAskedAgain(t *testing.T) {
	const data = "some input"
	digest := fmt.Sprintf("%x", sha256.Sum256([]byte(data)))
	for name, tc := range map[string]struct {
		refusals, status, calls int
		ok                      bool
	}{
		"busy twice":        {2, http.StatusServiceUnavailable, 3, true},
		"rate limited":      {1, http.StatusTooManyRequests, 2, true},
		"server error":      {1, http.StatusInternalServerError, 2, true},
		"busy throughout":   {9, http.StatusServiceUnavailable, 3, false},
		"gone is an answer": {9, http.StatusNotFound, 1, false},
	} {
		calls := 0
		server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			if calls++; calls <= tc.refusals {
				w.WriteHeader(tc.status)
				return
			}
			fmt.Fprint(w, data)
		}))
		cache := NewInputCache("", server.Client())
		cache.waits = []time.Duration{0, 0}
		got, err := cache.Read(context.Background(), server.URL, digest)
		server.Close()
		if (err == nil) != tc.ok || (tc.ok && got != data) || calls != tc.calls {
			t.Errorf("%s: %q, %v after %d calls, want %d", name, got, err, calls, tc.calls)
		}
		if !tc.ok && (err == nil || !strings.Contains(err.Error(), fmt.Sprint(tc.status))) {
			t.Errorf("%s: %v does not name the status", name, err)
		}
	}
}

// busyThenCancelled answers 503 and ends the run it answers.
type busyThenCancelled struct{ cancel context.CancelFunc }

func (b busyThenCancelled) RoundTrip(*http.Request) (*http.Response, error) {
	b.cancel()
	return &http.Response{StatusCode: http.StatusServiceUnavailable, Body: http.NoBody}, nil
}

func TestACancelledRunDoesNotWaitForABusyHost(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cache := NewInputCache("", &http.Client{Transport: busyThenCancelled{cancel}})
	cache.waits = []time.Duration{time.Hour}
	if _, err := cache.Read(ctx, "https://example.org", strings.Repeat("a", 64)); !errors.Is(err, context.Canceled) {
		t.Errorf("err = %v", err)
	}
}

func TestSelectorsHandleJSONLRecordsAndMalformedDocuments(t *testing.T) {
	doc := &inputDocument{raw: []byte("{\"text\":\"first\u2028line\"}\n\n{\"text\":\"second\"}\n")}
	for _, selector := range []string{"jsonl=/0/text", "jsonl=/1/text", ""} {
		got, err := selectInput(doc, selector)
		if err != nil || got == "" {
			t.Fatalf("%q %v", got, err)
		}
	}
	for _, v := range []struct{ data, selector string }{
		{"{", "json=/x"}, {"{", "jsonl=/0"}, {"[]", "json="}, {`{"x":1}`, "json=/x/y"}, {`"x"`, "json=bad"}, {`"x"`, "invalid"},
		{`{"authors":["Smith"],"title":"Title","year":2025,"doi":"10.1234/test","arxiv_id":"2601.00001"}`, "record="},
	} {
		got, err := selectInput(&inputDocument{raw: []byte(v.data)}, v.selector)
		if strings.HasPrefix(v.selector, "record") {
			if err != nil || !strings.Contains(got, "doi:") || !strings.Contains(got, "arXiv:") {
				t.Fatalf("%s %v", got, err)
			}
		} else if err == nil {
			t.Fatalf("accepted %s", v.selector)
		}
	}
	if _, err := decodeLines([]byte(strings.Repeat("x", 1<<20))); err == nil {
		t.Fatal("unbounded JSONL row")
	}
	for _, v := range []any{nil, map[string]any{}, map[string]any{"authors": []any{3}}} {
		if _, err := renderRecord(v); err == nil {
			t.Fatal("bad record")
		}
	}
	if got, err := jsonPointer("root", ""); err != nil || got != "root" {
		t.Fatal(got, err)
	}
}

func TestCachePersistenceFailureAfterFetchIsReported(t *testing.T) {
	path := filepath.Join(t.TempDir(), "cache")
	data := "input"
	digest := fmt.Sprintf("%x", sha256.Sum256([]byte(data)))
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if err := os.WriteFile(path, []byte("replaced directory"), 0600); err != nil {
			t.Error(err)
		}
		fmt.Fprint(w, data)
	}))
	defer server.Close()
	if _, err := NewInputCache(path, server.Client()).Read(context.Background(), server.URL, digest); err == nil {
		t.Fatal("persistence failure lost")
	}
}
