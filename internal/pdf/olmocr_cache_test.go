// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pdf

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/sebastienrousseau/draft/internal/extractcache"
)

// A page olmOCR has read is not sent again: at about a minute a page on a
// laptop, a redraft of the same paper would otherwise repeat the whole wait.
// The second read works with the server gone, which proves no call was made.
func TestOlmOCRASecondReadComesFromTheCache(t *testing.T) {
	needPoppler(t)
	f := newFakeOCR(t, func(n int, _ ocrRequest) (string, string) {
		return answer(fmt.Sprintf("Read by the model: page %d.", n+1)), "stop"
	})
	srv := f.server()
	srv.Cache = extractcache.Open(t.TempDir())
	first, err := ExtractReader(context.Background(), "testdata/three-pages.pdf", ReaderOlmOCR, srv)
	if err != nil {
		t.Fatal(err)
	}
	f.srv.Close()
	second, err := ExtractReader(context.Background(), "testdata/three-pages.pdf", ReaderOlmOCR, srv)
	if err != nil {
		t.Fatalf("second read: %v", err)
	}
	if n := len(f.requests()); n != 4 {
		t.Errorf("%d requests over two reads of four pages, want 4", n)
	}
	if second != first {
		t.Errorf("second read differs:\n%q\n%q", second, first)
	}
}

// A page that fell back to pdftotext is asked again next time: the model
// may read it then, and pdftotext's text is never stored as olmOCR's.
func TestOlmOCRDoesNotCacheAPageItFellBackOn(t *testing.T) {
	needPoppler(t)
	f := newFakeOCR(t, func(int, ocrRequest) (string, string) { return answer("cut"), "length" })
	srv := f.server()
	srv.Cache = extractcache.Open(t.TempDir())
	for range 2 {
		if _, err := ExtractReader(context.Background(), "testdata/three-pages.pdf", ReaderOlmOCR, srv); err != nil {
			t.Fatal(err)
		}
	}
	if n := len(f.requests()); n != 16 {
		t.Errorf("%d requests, want 2 attempts x 4 pages x 2 reads", n)
	}
}

// Another model reads a page differently, so its reading is not served from
// what the first one stored.
func TestOlmOCRCacheIsKeyedByModel(t *testing.T) {
	needPoppler(t)
	f := newFakeOCR(t, func(int, ocrRequest) (string, string) { return answer("text"), "stop" })
	srv := f.server()
	srv.Cache = extractcache.Open(t.TempDir())
	for _, model := range []string{"olmocr-a", "olmocr-b"} {
		srv.Model = model
		if _, err := ExtractReader(context.Background(), "testdata/three-pages.pdf", ReaderOlmOCR, srv); err != nil {
			t.Fatal(err)
		}
	}
	if n := len(f.requests()); n != 8 {
		t.Errorf("%d requests for two models over four pages, want 8", n)
	}
}

// A page served from the cache is no sign the server answers: if the first
// page the model is asked for outlasts the limit, the run still stops
// rather than waiting the limit out on every page after it.
func TestOlmOCRACachedPageDoesNotProveTheServerWorks(t *testing.T) {
	needPoppler(t)
	defer func(d time.Duration) { olmocrPageTimeout = d }(olmocrPageTimeout)
	olmocrPageTimeout = 300 * time.Millisecond
	f := newFakeOCR(t, func(n int, req ocrRequest) (string, string) {
		switch {
		case n == 0: // the first read stores page 1 only
			return answer("page one"), "stop"
		case n < 7: // pages 2 to 4 are cut off twice each
			return answer("cut"), "length"
		}
		<-req.done // the second read: the server hangs
		return "", "stop"
	})
	srv := f.server()
	srv.Cache = extractcache.Open(t.TempDir())
	if _, err := ExtractReader(context.Background(), "testdata/three-pages.pdf", ReaderOlmOCR, srv); err != nil {
		t.Fatal(err)
	}
	_, err := ExtractReader(context.Background(), "testdata/three-pages.pdf", ReaderOlmOCR, srv)
	if !errors.Is(err, ErrOCRServer) || !errors.Is(err, ErrPageTimeout) {
		t.Errorf("err = %v, want the run stopped at the first page the model was asked for", err)
	}
}
