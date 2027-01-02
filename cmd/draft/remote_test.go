// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/sebastienrousseau/draft/config"
	"github.com/sebastienrousseau/draft/internal/fetch"
)

// serveRemote points the fetch client at a TLS test server for the test's
// length, letting it dial loopback, and records what was fetched and
// logged.
func serveRemote(t *testing.T, h http.HandlerFunc) (srv *httptest.Server, logged *[]string) {
	t.Helper()
	srv = httptest.NewTLSServer(h)
	t.Cleanup(srv.Close)
	oldClient, oldLog := newFetchClient, fetchLog
	t.Cleanup(func() { newFetchClient, fetchLog = oldClient, oldLog })
	newFetchClient = func(config.Config) *fetch.Client {
		c := fetch.NewClient("draft-test", func(netip.Addr) bool { return true }, nil)
		c.HTTP.Transport.(*http.Transport).TLSClientConfig = srv.Client().Transport.(*http.Transport).TLSClientConfig
		c.ArXiv = srv.URL + "/pdf/"
		return c
	}
	var lines []string
	fetchLog = func(s string) { lines = append(lines, s) }
	return srv, &lines
}

func TestBuildJobsFetchesAnArXivID(t *testing.T) {
	srv, logged := serveRemote(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/pdf/2604.05018" {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write([]byte("%PDF-1.4 a paper"))
	})
	cfg, local := sourceFile(t, "a.pdf")
	jobs, err := buildJobs(cfg, []string{"a.pdf", "2604.05018"}, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(jobs) != 2 {
		t.Fatalf("jobs = %+v", jobs)
	}
	got := jobs[1].Sources[0]
	if filepath.Dir(got) != cfg.SourcesDir || !strings.HasPrefix(filepath.Base(got), "arxiv-2604.05018-") {
		t.Fatalf("fetched to %s", got)
	}
	if b, _ := os.ReadFile(got); string(b) != "%PDF-1.4 a paper" {
		t.Fatalf("saved %q", b)
	}
	if jobs[1].Origins[got] != srv.URL+"/pdf/2604.05018" || jobs[0].Origins[local] != "" {
		t.Fatalf("origins = %v", jobs[1].Origins)
	}
	if len(*logged) != 1 || !strings.Contains((*logged)[0], got) {
		t.Fatalf("logged %v", *logged)
	}
}

func TestBuildJobsCarriesOriginsWhenMergedOrReviewed(t *testing.T) {
	serveRemote(t, func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("%PDF-1.4")) })
	cfg, _ := sourceFile(t, "a.pdf")
	cfg.Merge = true
	jobs, err := buildJobs(cfg, []string{"a.pdf", "arxiv:2604.05018"}, "")
	if err != nil || len(jobs) != 1 || len(jobs[0].Origins) != 1 {
		t.Fatalf("merged: %+v, %v", jobs, err)
	}
	draftPath := filepath.Join(t.TempDir(), "draft.md")
	if err := os.WriteFile(draftPath, []byte("# A draft"), 0o644); err != nil {
		t.Fatal(err)
	}
	jobs, err = buildJobs(cfg, []string{"2604.05018"}, draftPath)
	if err != nil || len(jobs) != 1 || len(jobs[0].Origins) != 1 {
		t.Fatalf("review: %+v, %v", jobs, err)
	}
}

func TestALocalFileWinsOverAnArXivReading(t *testing.T) {
	_, logged := serveRemote(t, func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("fetched %s although the file exists", r.URL)
	})
	cfg, full := sourceFile(t, "2604.05018")
	jobs, err := buildJobs(cfg, []string{"2604.05018"}, "")
	if err != nil || jobs[0].Sources[0] != full || len(*logged) != 0 {
		t.Fatalf("jobs %+v, err %v, logged %v", jobs, err, *logged)
	}
}

func TestBuildJobsReportsAFailedFetch(t *testing.T) {
	serveRemote(t, http.NotFound)
	cfg, _ := sourceFile(t, "a.pdf")
	_, err := buildJobs(cfg, []string{"2604.05018"}, "")
	if err == nil || !strings.Contains(err.Error(), "fetching 2604.05018") || !strings.Contains(err.Error(), "404") {
		t.Fatalf("err = %v", err)
	}
}

func TestBuildJobsRefusesAPlainHTTPSource(t *testing.T) {
	cfg, _ := sourceFile(t, "a.pdf")
	_, err := buildJobs(cfg, []string{"http://example.org/a.pdf"}, "")
	if !errors.Is(err, fetch.ErrNotHTTPS) {
		t.Fatalf("err = %v", err)
	}
}

func TestFetchSourceNamesATimeout(t *testing.T) {
	block := make(chan struct{})
	serveRemote(t, func(http.ResponseWriter, *http.Request) { <-block })
	t.Cleanup(func() { close(block) })
	old := fetchTimeout
	fetchTimeout = 50 * time.Millisecond
	t.Cleanup(func() { fetchTimeout = old })
	cfg, _ := sourceFile(t, "a.pdf")
	_, err := fetchSource(cfg, fetch.Remote{Kind: fetch.KindArXiv, ID: "2604.05018"})
	if !errors.Is(err, context.DeadlineExceeded) || !strings.Contains(err.Error(), "gave up after") {
		t.Fatalf("err = %v", err)
	}
}

func TestDefaultFetchClientNamesTheToolOnly(t *testing.T) {
	c := newFetchClient(config.Config{Version: "1.2.3"})
	if c.UserAgent != "draft/1.2.3" || c.HTTP != nil {
		t.Fatalf("client = %+v", c)
	}
}
