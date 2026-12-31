// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package fetch

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAnArgumentIsReadAsARemoteReference(t *testing.T) {
	cases := []struct {
		arg      string
		kind, id string
		isRemote bool
	}{
		{"2604.05018", KindArXiv, "2604.05018", true},
		{"2604.05018v2", KindArXiv, "2604.05018v2", true},
		{"arxiv:2604.05018", KindArXiv, "2604.05018", true},
		{"arXiv:hep-th/9901001", KindArXiv, "hep-th/9901001", true},
		{"math.GT/0309136", KindArXiv, "math.GT/0309136", true},
		{"doi:10.1038/s41586-020-2649-2", KindDOI, "10.1038/s41586-020-2649-2", true},
		{"10.1038/s41586-020-2649-2", KindDOI, "10.1038/s41586-020-2649-2", true},
		{"10.48550/arXiv.2604.05018", KindArXiv, "2604.05018", true},
		{"10.1038", "", "", false},
		{"https://doi.org/10.1038/s41586-020-2649-2", KindDOI, "10.1038/s41586-020-2649-2", true},
		{"doi:10.48550/arXiv.2604.05018", KindArXiv, "2604.05018", true},
		{"doi:10.48550/arXiv.nonsense", KindDOI, "10.48550/arXiv.nonsense", true},
		{"https://example.org/report.pdf", KindURL, "https://example.org/report.pdf", true},
		{"HTTP://example.org/a.pdf", KindURL, "HTTP://example.org/a.pdf", true},
		{"doi:not-a-doi", "", "", false},
		{"arxiv:nope", "", "", false},
		{"paper.pdf", "", "", false},
		{"2604.050", "", "", false},
		{"", "", "", false},
	}
	for _, c := range cases {
		r, ok := Parse(c.arg)
		if ok != c.isRemote || r.Kind != c.kind || r.ID != c.id {
			t.Errorf("Parse(%q) = %+v, %v; want {%s %s}, %v", c.arg, r, ok, c.kind, c.id, c.isRemote)
		}
	}
}

func TestOnlyAPublicAddressIsFetched(t *testing.T) {
	cases := map[string]bool{
		"93.184.216.34":        true,
		"2606:4700::1111":      true,
		"10.0.0.1":             false,
		"172.16.4.4":           false,
		"192.168.1.1":          false,
		"127.0.0.1":            false,
		"169.254.169.254":      false,
		"100.64.0.1":           false,
		"0.0.0.0":              false,
		"::1":                  false,
		"fd00::1":              false,
		"fe80::1":              false,
		"224.0.0.1":            false,
		"::ffff:127.0.0.1":     false,
		"::ffff:93.184.216.34": true,
	}
	for s, want := range cases {
		if got := Public(netip.MustParseAddr(s)); got != want {
			t.Errorf("Public(%s) = %v, want %v", s, got, want)
		}
	}
}

// resolvesTo is a lookup that answers every name with addrs.
func resolvesTo(addrs ...string) Lookup {
	return func(context.Context, string) ([]netip.Addr, error) {
		out := make([]netip.Addr, len(addrs))
		for i, a := range addrs {
			out[i] = netip.MustParseAddr(a)
		}
		return out, nil
	}
}

func TestFetcherRefusesPrivateAddresses(t *testing.T) {
	for _, addr := range []string{"10.0.0.1", "127.0.0.1", "169.254.169.254", "::1", "::ffff:127.0.0.1", "100.64.1.1", "fd00::1"} {
		c := NewClient("draft-test", Public, resolvesTo(addr))
		_, err := c.Fetch(context.Background(), Remote{Kind: KindURL, ID: "https://papers.example/x.pdf"}, t.TempDir())
		if !errors.Is(err, ErrPrivateAddress) {
			t.Errorf("host resolving to %s: err = %v, want ErrPrivateAddress", addr, err)
		}
	}
}

func TestFetcherDialsOnlyAnAllowedAddress(t *testing.T) {
	// A name with a private and a public address must not be dialled at
	// the private one; the public one is tried, and here it is refused by
	// the test's allow function, so nothing is dialled at all.
	var asked []netip.Addr
	allow := func(a netip.Addr) bool { asked = append(asked, a); return false }
	c := NewClient("draft-test", allow, resolvesTo("127.0.0.1", "93.184.216.34"))
	_, err := c.Fetch(context.Background(), Remote{Kind: KindURL, ID: "https://papers.example/x.pdf"}, t.TempDir())
	if !errors.Is(err, ErrPrivateAddress) || len(asked) != 2 {
		t.Fatalf("err = %v, asked %v", err, asked)
	}
}

func TestDefaultClientRefusesLoopback(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("%PDF-1.4"))
	}))
	defer srv.Close()
	c := &Client{UserAgent: "draft-test"}
	_, err := c.Fetch(context.Background(), Remote{Kind: KindURL, ID: srv.URL + "/a.pdf"}, t.TempDir())
	if !errors.Is(err, ErrPrivateAddress) {
		t.Fatalf("err = %v, want ErrPrivateAddress", err)
	}
}

func TestFetcherRefusesHTTP(t *testing.T) {
	c := &Client{UserAgent: "draft-test"}
	_, err := c.Fetch(context.Background(), Remote{Kind: KindURL, ID: "http://example.org/a.pdf"}, t.TempDir())
	if !errors.Is(err, ErrNotHTTPS) {
		t.Fatalf("err = %v, want ErrNotHTTPS", err)
	}
}

func TestLookupErrorIsReturned(t *testing.T) {
	boom := errors.New("no such host")
	c := NewClient("draft-test", Public, func(context.Context, string) ([]netip.Addr, error) { return nil, boom })
	_, err := c.Fetch(context.Background(), Remote{Kind: KindURL, ID: "https://papers.example/x.pdf"}, t.TempDir())
	if !errors.Is(err, boom) {
		t.Fatalf("err = %v", err)
	}
}

func TestDialRejectsAnAddressWithoutPort(t *testing.T) {
	g := &guard{allow: Public, lookup: systemLookup}
	if _, err := g.dial(context.Background(), "tcp", "no-port"); err == nil {
		t.Fatal("want an error")
	}
}

// testServer serves h over TLS, and a client that trusts it and may dial
// loopback, as the real one may not.
func testServer(t *testing.T, h http.HandlerFunc) (*httptest.Server, *Client) {
	t.Helper()
	srv := httptest.NewTLSServer(h)
	t.Cleanup(srv.Close)
	c := NewClient("draft-test", func(netip.Addr) bool { return true }, nil)
	c.HTTP.Transport.(*http.Transport).TLSClientConfig = srv.Client().Transport.(*http.Transport).TLSClientConfig
	return srv, c
}

const fakePDF = "%PDF-1.4 a small paper"

func TestFetchSavesUnderTheDigest(t *testing.T) {
	var ua string
	srv, c := testServer(t, func(w http.ResponseWriter, r *http.Request) {
		ua = r.Header.Get("User-Agent")
		_, _ = w.Write([]byte(fakePDF))
	})
	dir := filepath.Join(t.TempDir(), "sources")
	got, err := c.Fetch(context.Background(), Remote{Kind: KindURL, ID: srv.URL + "/reports/Annual%20Report.pdf"}, dir)
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256([]byte(fakePDF))
	digest := hex.EncodeToString(sum[:])
	want := filepath.Join(dir, "annual-report-"+digest[:8]+".pdf")
	if got.Path != want || got.SHA256 != digest || got.URL != srv.URL+"/reports/Annual%20Report.pdf" {
		t.Fatalf("got %+v, want path %s", got, want)
	}
	if b, _ := os.ReadFile(want); string(b) != fakePDF {
		t.Fatalf("saved %q", b)
	}
	if ua != "draft-test" {
		t.Fatalf("User-Agent = %q", ua)
	}
}

func TestFetchArXiv(t *testing.T) {
	var path string
	srv, c := testServer(t, func(w http.ResponseWriter, r *http.Request) {
		path = r.URL.Path
		_, _ = w.Write([]byte(fakePDF))
	})
	c.ArXiv = srv.URL + "/pdf/"
	got, err := c.Fetch(context.Background(), Remote{Kind: KindArXiv, ID: "2604.05018"}, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if path != "/pdf/2604.05018" || !strings.HasPrefix(filepath.Base(got.Path), "arxiv-2604.05018-") {
		t.Fatalf("path %s, saved %s", path, got.Path)
	}
}

func TestFetchDOIThroughOpenAlex(t *testing.T) {
	var srv *httptest.Server
	srv, c := testServer(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/works/doi:10.1/abc":
			_, _ = w.Write([]byte(`{"best_oa_location":{"pdf_url":"` + srv.URL + `/oa.pdf"}}`))
		case "/oa.pdf":
			_, _ = w.Write([]byte(fakePDF))
		default:
			http.NotFound(w, r)
		}
	})
	c.OpenAlex = srv.URL
	got, err := c.Fetch(context.Background(), Remote{Kind: KindDOI, ID: "10.1/abc"}, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if got.URL != srv.URL+"/oa.pdf" || !strings.HasPrefix(filepath.Base(got.Path), "doi-10.1-abc-") {
		t.Fatalf("got %+v", got)
	}
}

// PLOS, eLife and JMIR papers are all open, but the record's best copy names
// no PDF, and draft said that there was none (10.1371/journal.pone.0000308,
// 2026-12-31). Another copy, or the one in PubMed Central, is read instead.
func TestFetchDOITriesEachOpenCopy(t *testing.T) {
	for name, c := range map[string]struct{ record, want string }{
		"another copy":        {`{"best_oa_location":{"pdf_url":null},"locations":[{"is_oa":false,"pdf_url":"$/closed.pdf"},{"is_oa":true,"pdf_url":"$/second.pdf"}]}`, "/second.pdf"},
		"a copy that fails":   {`{"best_oa_location":{"pdf_url":"$/page.html"},"locations":[{"is_oa":true,"pdf_url":"$/gone.pdf"},{"is_oa":true,"pdf_url":"$/second.pdf"}]}`, "/second.pdf"},
		"PubMed Central":      {`{"best_oa_location":null,"locations":[{"is_oa":true,"landing_page_url":"https://pmc.ncbi.nlm.nih.gov/articles/PMC12/"}]}`, "/PMC12.1/PMC12.1.pdf"},
		"its page of the PDF": {`{"locations":[{"is_oa":true,"pdf_url":"https://pmc.ncbi.nlm.nih.gov/articles/PMC12/pdf/"}]}`, "/PMC12.1/PMC12.1.pdf"},
	} {
		var srv *httptest.Server
		srv, client := testServer(t, func(w http.ResponseWriter, r *http.Request) {
			switch r.URL.Path {
			case "/works/doi:10.1/abc":
				_, _ = w.Write([]byte(strings.ReplaceAll(c.record, "$", srv.URL)))
			case "/page.html":
				_, _ = w.Write([]byte("<html>"))
			case "/closed.pdf", c.want:
				_, _ = w.Write([]byte(fakePDF))
			default:
				http.NotFound(w, r)
			}
		})
		client.OpenAlex, client.PMC = srv.URL, srv.URL
		got, err := client.Fetch(context.Background(), Remote{Kind: KindDOI, ID: "10.1/abc"}, t.TempDir())
		if err != nil || got.URL != srv.URL+c.want {
			t.Errorf("%s: %v from %q", name, err, got.URL)
		}
	}
}

func TestFetchDOIWithoutAnOpenCopyStops(t *testing.T) {
	for name, body := range map[string]string{"no location": `{}`, "no pdf": `{"best_oa_location":{"pdf_url":""}}`} {
		srv, c := testServer(t, func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte(body)) })
		c.OpenAlex = srv.URL
		_, err := c.Fetch(context.Background(), Remote{Kind: KindDOI, ID: "10.1/abc"}, t.TempDir())
		if !errors.Is(err, ErrNoOpenCopy) {
			t.Errorf("%s: err = %v, want ErrNoOpenCopy", name, err)
		}
	}
}

func TestFetchDOILookupFailures(t *testing.T) {
	for name, h := range map[string]http.HandlerFunc{
		"not found": http.NotFound,
		"bad json":  func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte(`{`)) },
	} {
		srv, c := testServer(t, h)
		c.OpenAlex = srv.URL
		_, err := c.Fetch(context.Background(), Remote{Kind: KindDOI, ID: "10.1/abc"}, t.TempDir())
		if err == nil || !strings.Contains(err.Error(), "looking up doi:10.1/abc") {
			t.Errorf("%s: err = %v", name, err)
		}
	}
}

func TestFetchRefusesWhatIsNotAPDF(t *testing.T) {
	srv, c := testServer(t, func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("<html>login</html>")) })
	dir := t.TempDir()
	_, err := c.Fetch(context.Background(), Remote{Kind: KindURL, ID: srv.URL + "/a.pdf"}, dir)
	if !errors.Is(err, ErrNotPDF) {
		t.Fatalf("err = %v", err)
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 0 {
		t.Fatalf("saved %d file(s) from a refused fetch", len(entries))
	}
}

func TestFetchRefusesABodyOverTheCap(t *testing.T) {
	srv, c := testServer(t, func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte(fakePDF)) })
	c.MaxBytes = int64(len(fakePDF)) - 1
	_, err := c.Fetch(context.Background(), Remote{Kind: KindURL, ID: srv.URL + "/a.pdf"}, t.TempDir())
	if err == nil || !strings.Contains(err.Error(), "larger than") {
		t.Fatalf("err = %v", err)
	}
	c.MaxBytes = int64(len(fakePDF))
	if _, err := c.Fetch(context.Background(), Remote{Kind: KindURL, ID: srv.URL + "/a.pdf"}, t.TempDir()); err != nil {
		t.Fatalf("a body exactly at the cap: %v", err)
	}
}

func TestFetchReportsAFailedStatus(t *testing.T) {
	srv, c := testServer(t, func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusForbidden) })
	_, err := c.Fetch(context.Background(), Remote{Kind: KindURL, ID: srv.URL + "/a.pdf"}, t.TempDir())
	if err == nil || !strings.Contains(err.Error(), "403") {
		t.Fatalf("err = %v", err)
	}
}

func TestRedirectLoopsAndPlainHTTPAreRefused(t *testing.T) {
	var srv *httptest.Server
	srv, c := testServer(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/loop":
			http.Redirect(w, r, "/loop", http.StatusFound)
		case "/plain":
			http.Redirect(w, r, "http://"+r.Host+"/a.pdf", http.StatusFound)
		case "/once":
			http.Redirect(w, r, "/a.pdf", http.StatusFound)
		default:
			_, _ = w.Write([]byte(fakePDF))
		}
	})
	ctx := context.Background()
	if _, err := c.Fetch(ctx, Remote{Kind: KindURL, ID: srv.URL + "/loop"}, t.TempDir()); err == nil || !strings.Contains(err.Error(), "redirects") {
		t.Errorf("redirect loop: err = %v", err)
	}
	if _, err := c.Fetch(ctx, Remote{Kind: KindURL, ID: srv.URL + "/plain"}, t.TempDir()); !errors.Is(err, ErrNotHTTPS) {
		t.Errorf("redirect to http: err = %v", err)
	}
	got, err := c.Fetch(ctx, Remote{Kind: KindURL, ID: srv.URL + "/once"}, t.TempDir())
	if err != nil || got.URL != srv.URL+"/a.pdf" {
		t.Errorf("one redirect: %+v, %v", got, err)
	}
}

// nature.com sent its reader round by "?error=cookies_not_supported&code=...",
// and the manifest published that code (2026-12-30).
func TestTheRecordedAddressHoldsNothingPrivate(t *testing.T) {
	for _, c := range [][3]string{
		{"https://h/a.pdf", "https://h/a.pdf", "https://h/a.pdf"},
		{"https://h/a.pdf", "https://cdn/b.pdf", "https://cdn/b.pdf"},
		{"https://h/a.pdf", "https://cdn/b.pdf?X-Signature=secret", "https://h/a.pdf"},
		{"https://h/get?id=5", "https://h/get?id=5", "https://h/get?id=5"},
		{"https://h/get?id=5", "https://h/get?id=5&code=x", "https://h/get?id=5"},
		{"https://ada:pw@h/a.pdf", "https://ada:pw@h/a.pdf", "https://h/a.pdf"},
		{"https://ada:pw@h/a.pdf", "https://h/a.pdf?code=x", "https://h/a.pdf"},
		{"https://h/a.pdf", "https://h/%zz", ""},
	} {
		if got := publicAddress(c[0], c[1]); got != c[2] {
			t.Errorf("asked %s, answered from %s: recorded %q, want %q", c[0], c[1], got, c[2])
		}
	}
}

func TestFetchFailsWhenTheDirectoryCannotBeMade(t *testing.T) {
	srv, c := testServer(t, func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte(fakePDF)) })
	file := filepath.Join(t.TempDir(), "a-file")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Fetch(context.Background(), Remote{Kind: KindURL, ID: srv.URL + "/a.pdf"}, filepath.Join(file, "sub")); err == nil {
		t.Fatal("want an error")
	}
}

func TestGetRejectsAnUnparsableAddress(t *testing.T) {
	c := &Client{}
	if _, _, err := c.get(context.Background(), "https://bad host/", 1); err == nil {
		t.Fatal("want an error")
	}
}

func TestAReferenceHasAFileName(t *testing.T) {
	long := strings.Repeat("a", 80)
	cases := map[Remote]string{
		{Kind: KindArXiv, ID: "hep-th/9901001"}:            "arxiv-hep-th-9901001",
		{Kind: KindDOI, ID: "10.1038/S41586"}:              "doi-10.1038-s41586",
		{Kind: KindURL, ID: "https://example.org/"}:        "example.org",
		{Kind: KindURL, ID: "https://example.org"}:         "example.org",
		{Kind: KindURL, ID: "https://example.org/" + long}: strings.Repeat("a", maxSlug),
		{Kind: KindURL, ID: "https://example.org/__.pdf"}:  "source",
		{Kind: KindURL, ID: "://"}:                         "source",
	}
	for r, want := range cases {
		if got := slug(r); got != want {
			t.Errorf("slug(%+v) = %q, want %q", r, got, want)
		}
	}
}

func TestRedactedDropsCredentials(t *testing.T) {
	if got := redacted("https://user:secret@example.org/a"); strings.Contains(got, "secret") {
		t.Fatalf("redacted = %q", got)
	}
	if got := redacted("://"); got != "://" {
		t.Fatalf("redacted = %q", got)
	}
}
