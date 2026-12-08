// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package resolve

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/sebastienrousseau/draft/refs"
)

// A source with no BaseURL asks its public API. The transport refuses the
// request, so nothing leaves the machine.
func TestSourcesDefaultToTheirPublicAPI(t *testing.T) {
	ref := refs.Reference{DOI: "10.1/x", ArXiv: "2306.05685"}
	for _, tc := range []struct {
		source func(*Fetcher) Lookup
		api    string
	}{
		{func(f *Fetcher) Lookup { return &ArXiv{Fetcher: f} }, ArXivAPI},
		{func(f *Fetcher) Lookup { return &Crossref{Fetcher: f} }, CrossrefAPI},
		{func(f *Fetcher) Lookup { return &OpenAlex{Fetcher: f} }, OpenAlexAPI},
		{func(f *Fetcher) Lookup { return &SemanticScholar{Fetcher: f} }, SemanticScholarAPI},
	} {
		asked := &recording{}
		source := tc.source(&Fetcher{Attempts: 1, Client: &http.Client{Transport: asked}})
		if _, _, err := source.Find(context.Background(), ref); err == nil || !strings.HasPrefix(asked.url, tc.api) {
			t.Errorf("%s asked %q (err %v), want the public %s", source.Name(), asked.url, err, tc.api)
		}
	}
}

// A retry whose wait is cut short ends the request with the wait's error,
// rather than asking again.
func TestFetcherStopsRetryingWhenTheWaitFails(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		hits.Add(1)
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer srv.Close()
	stop := errors.New("stopped waiting")
	f := &Fetcher{UserAgent: "draft/test", sleep: func(context.Context, time.Duration) error { return stop }}
	if _, err := f.Get(context.Background(), srv.URL); !errors.Is(err, stop) {
		t.Errorf("err = %v, want the wait's error", err)
	}
	if n := hits.Load(); n != 1 {
		t.Errorf("%d requests, want 1", n)
	}
}

// A library that cannot be copied is an error, and a partial copy is not
// left in the temporary directory.
func TestCopyDBFailures(t *testing.T) {
	tmp := t.TempDir()
	for _, v := range []string{"TMPDIR", "TMP", "TEMP"} {
		t.Setenv(v, tmp)
	}
	// A directory opens but cannot be read as a file.
	if _, err := copyDB(t.TempDir()); err == nil {
		t.Error("a directory was copied as a library")
	}
	if left, _ := filepath.Glob(filepath.Join(tmp, "draft-zotero-*")); len(left) != 0 {
		t.Errorf("partial copies were left: %v", left)
	}
	lib := filepath.Join(t.TempDir(), "zotero.sqlite")
	if err := os.WriteFile(lib, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, v := range []string{"TMPDIR", "TMP", "TEMP"} {
		t.Setenv(v, filepath.Join(tmp, "gone"))
	}
	if _, err := copyDB(lib); err == nil {
		t.Error("a library was copied with no temporary directory")
	}
}
