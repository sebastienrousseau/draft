// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/sebastienrousseau/draft/check"
	"github.com/sebastienrousseau/draft/config"
	"github.com/sebastienrousseau/draft/internal/fetch"
	"github.com/sebastienrousseau/draft/refs"
	"github.com/sebastienrousseau/draft/refs/resolve"
)

// draft check downloads full texts at addresses records give, so its
// download goes through the fetch guard, as the pipeline's does.
func TestCheckDownloadRefusesAPrivateAddress(t *testing.T) {
	served := 0
	srv := httptest.NewTLSServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { served++ }))
	t.Cleanup(srv.Close)
	opts, err := checkSetup(context.Background(), config.Config{CacheDir: t.TempDir()}, checkOptions{noSupport: true})
	if err != nil {
		t.Fatal(err)
	}
	_, err = opts.Texts.(check.SourceTexts).Download(context.Background(), srv.URL+"/a.pdf")
	if !errors.Is(err, fetch.ErrPrivateAddress) || served != 0 {
		t.Fatalf("err = %v after %d requests, want ErrPrivateAddress before any", err, served)
	}
}

// Each service states how often it may be asked, so the time between two
// questions is part of what draft check promises them.
func TestCheckAsksEachServiceAtItsOwnRate(t *testing.T) {
	opts, err := checkSetup(context.Background(), config.Config{CacheDir: t.TempDir()}, checkOptions{noSupport: true})
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]time.Duration{}
	for _, l := range opts.Lookups {
		switch l := l.(type) {
		case *resolve.ArXiv:
			got["arxiv"] = l.Fetcher.Interval
		case *resolve.Crossref:
			got["crossref"] = l.Fetcher.Interval
		case *resolve.OpenAlex:
			got["openalex"] = l.Fetcher.Interval
		}
	}
	for name, want := range map[string]time.Duration{"arxiv": 3 * time.Second, "crossref": time.Second, "openalex": 200 * time.Millisecond} {
		if got[name] != want {
			t.Errorf("%s is asked every %v, want %v", name, got[name], want)
		}
	}
}

// The manuscript chooses the pages its entries link, so they go through the
// fetch guard too: one on this machine is neither asked nor called missing.
// --no-links opens none.
func TestCheckOpensLinksThroughTheGuard(t *testing.T) {
	served := 0
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { served++; w.WriteHeader(http.StatusNotFound) }))
	t.Cleanup(srv.Close)
	opts, err := checkSetup(context.Background(), config.Config{CacheDir: t.TempDir()}, checkOptions{noSupport: true})
	if err != nil {
		t.Fatal(err)
	}
	if opts.LinkGone(context.Background(), refs.Reference{URL: srv.URL + "/missing"}) || served != 0 {
		t.Errorf("a private address was asked %d times, or called missing", served)
	}
	opts, err = checkSetup(context.Background(), config.Config{CacheDir: t.TempDir()}, checkOptions{noSupport: true, noLinks: true})
	if err != nil || opts.LinkGone != nil || len(opts.Lookups) != 6 {
		t.Errorf("--no-links: %d lookups, %v", len(opts.Lookups), err)
	}
}
