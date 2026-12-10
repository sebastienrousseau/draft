// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/sebastienrousseau/draft/internal/fetch"
)

// A full text's address comes from a third party's record (an OpenAlex
// pdf_url, a Semantic Scholar entry), so it must not be able to send draft
// over plain HTTP.
func TestFullTextRefusesHTTP(t *testing.T) {
	cfg := checkingConfig(t)
	cfg.References.Resolve = true
	r, _, _ := supportRunner(t, cfg, "", false)
	var asked atomic.Int32
	r.refClient = &http.Client{Transport: roundTrip(func(*http.Request) (*http.Response, error) {
		asked.Add(1)
		return nil, errors.New("should not be asked")
	})}
	_, err := r.fullText(context.Background(), "http://example.org/a.pdf", "openalex")
	if !errors.Is(err, fetch.ErrNotHTTPS) || asked.Load() != 0 {
		t.Fatalf("err = %v after %d requests, want ErrNotHTTPS before any", err, asked.Load())
	}
}

// Nor at the user's own machine, their network, or a cloud metadata
// service: the download goes through the same guard as a source fetched
// from the command line.
func TestFullTextRefusesPrivateAddress(t *testing.T) {
	var served atomic.Int32
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		served.Add(1)
		_, _ = w.Write([]byte("%PDF-1.4 fake"))
	}))
	t.Cleanup(srv.Close)
	stubFullText(t, citedFullText)
	cfg := checkingConfig(t)
	cfg.References.Resolve = true
	port := srv.URL[strings.LastIndex(srv.URL, ":"):]
	for _, loc := range []string{
		srv.URL + "/a.pdf",
		"https://10.0.0.1" + port + "/a.pdf",
		"https://169.254.169.254" + port + "/a.pdf",
		"https://[::1]" + port + "/a.pdf",
	} {
		r, _, _ := supportRunner(t, cfg, "", false)
		_, err := r.fullText(context.Background(), loc, "openalex")
		if !errors.Is(err, fetch.ErrPrivateAddress) {
			t.Errorf("%s: err = %v, want ErrPrivateAddress", loc, err)
		}
	}
	if served.Load() != 0 {
		t.Errorf("the loopback server answered %d requests", served.Load())
	}
}
