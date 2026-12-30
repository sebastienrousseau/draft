// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"maps"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/sebastienrousseau/draft/check"
)

// checkManuscript cites three works; [1] carries a DOI no agency issued.
const checkManuscript = `Routing improves accuracy [1]. Caching helps [2]. Books agree [3].

References
[1] A. Smith. Routing for small models. J. Fiction 1, 2024. doi:10.9999/invented
[2] B. Jones. Caching at scale. Venue, 2021.
[3] C. Brown. The Book of Routing. Publisher, 1999.
`

// answering is a transport that answers each service from a table, by
// host, and refuses the rest.
type answering map[string]func(*http.Request) (int, string)

func (a answering) RoundTrip(r *http.Request) (*http.Response, error) {
	f, ok := a[r.URL.Host]
	if !ok {
		return nil, errors.New("connection refused")
	}
	code, body := f(r)
	return &http.Response{StatusCode: code, Status: http.StatusText(code), Body: io.NopCloser(strings.NewReader(body)), Request: r, Header: http.Header{}}, nil
}

func checkEnv(t *testing.T, transport http.RoundTripper) string {
	t.Helper()
	t.Setenv("DRAFT_NO_CONFIG", "1")
	t.Setenv("DRAFT_CACHE_DIR", t.TempDir())
	t.Setenv("SEMANTIC_SCHOLAR_API_KEY", "")
	t.Setenv("OPENALEX_API_KEY", "")
	old, oldAttempts, oldGap, oldDownload := checkHTTP, checkAttempts, checkGap, checkDownloadHTTP
	checkHTTP, checkAttempts = &http.Client{Transport: transport}, 1
	checkDownloadHTTP = checkHTTP // no test reaches a page or a paper on the web
	checkGap = func(time.Duration) time.Duration { return time.Millisecond }
	t.Cleanup(func() { checkHTTP, checkAttempts, checkGap, checkDownloadHTTP = old, oldAttempts, oldGap, oldDownload })
	path := filepath.Join(t.TempDir(), "paper.md")
	if err := os.WriteFile(path, []byte(checkManuscript), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

// The registries block clients that ask too fast, so a real run keeps the gaps
// they ask for, whatever the other tests shorten them to.
func TestCheckKeepsTheGapEachRegistryAsksFor(t *testing.T) {
	if got := checkGap(3 * time.Second); got != 3*time.Second {
		t.Errorf("checkGap(3s) = %v", got)
	}
	path := checkEnv(t, services)
	t.Setenv("SEMANTIC_SCHOLAR_API_KEY", "k")
	asked := map[time.Duration]int{}
	checkGap = func(d time.Duration) time.Duration { asked[d]++; return time.Millisecond }
	var out, errOut bytes.Buffer
	run([]string{"check", "--no-support", path}, &out, &errOut)
	// One of those a second apart reads the venues' own lists of papers.
	want := map[time.Duration]int{3 * time.Second: 1, 1100 * time.Millisecond: 1, time.Second: 5, 200 * time.Millisecond: 1, 400 * time.Millisecond: 1}
	if !maps.Equal(asked, want) {
		t.Errorf("gaps asked for = %v, want %v", asked, want)
	}
}

func TestCheckExitsThreeWhenResolversAreDown(t *testing.T) {
	path := checkEnv(t, answering{})
	var out, errOut bytes.Buffer
	if code := run([]string{"check", "--no-support", path}, &out, &errOut); code != check.ExitUnavailable {
		t.Fatalf("exit %d, want 3\n%s%s", code, out.String(), errOut.String())
	}
	if !strings.Contains(out.String(), "incomplete: some references could not be looked up") {
		t.Errorf("output:\n%s", out.String())
	}
	out.Reset()
	if code := run([]string{"check", "--no-support", "--offline", path}, &out, &errOut); code != check.ExitClean {
		t.Errorf("offline exit %d\n%s", code, out.String())
	}
}

// services answers as Crossref, OpenAlex and doi.org do for entries they
// have no record of, and says the invented DOI was never issued.
var services = answering{
	"api.crossref.org": func(r *http.Request) (int, string) {
		if strings.HasPrefix(r.URL.Path, "/works/") {
			return http.StatusNotFound, ""
		}
		return http.StatusOK, `{"message":{"items":[]}}`
	},
	"api.openalex.org": func(r *http.Request) (int, string) {
		if strings.HasPrefix(r.URL.Path, "/works/doi:") {
			return http.StatusNotFound, ""
		}
		return http.StatusOK, `{"results":[]}`
	},
	"doi.org": func(*http.Request) (int, string) { return http.StatusNotFound, `{"responseCode":100}` },
}

func TestCheckFailOnFabricated(t *testing.T) {
	path := checkEnv(t, services)
	var out, errOut bytes.Buffer
	if code := run([]string{"check", "--no-support", "--json", path}, &out, &errOut); code != check.ExitFindings {
		t.Fatalf("exit %d\n%s%s", code, out.String(), errOut.String())
	}
	var rep check.Report
	if err := json.Unmarshal(out.Bytes(), &rep); err != nil {
		t.Fatal(err)
	}
	got := map[string]int{}
	for _, f := range rep.Findings {
		got[f.Code]++
	}
	if got[check.RefFabricated] != 1 || got[check.RefUnverifiable] != 2 || rep.Schema != check.Schema || rep.Generator != "draft "+version {
		t.Errorf("report %+v", rep)
	}
	// Warnings alone do not fail at the default level; at "any" they do.
	md := filepath.Join(filepath.Dir(path), "clean.md")
	if err := os.WriteFile(md, []byte(strings.Replace(checkManuscript, " doi:10.9999/invented", "", 1)), 0o600); err != nil {
		t.Fatal(err)
	}
	if code := run([]string{"check", "--no-support", md}, &out, &errOut); code != check.ExitClean {
		t.Errorf("warnings only, exit %d", code)
	}
	if code := run([]string{"check", "--no-support", "--fail-on", "any", md}, &out, &errOut); code != check.ExitFindings {
		t.Errorf("--fail-on any, exit %d", code)
	}
}

func TestCheckWritesOneSARIFLogForSeveralManuscripts(t *testing.T) {
	path := checkEnv(t, services)
	var out, errOut bytes.Buffer
	if code := run([]string{"check", "--no-support", "--sarif", path, path}, &out, &errOut); code != check.ExitFindings {
		t.Fatalf("exit %d\n%s", code, errOut.String())
	}
	var log struct {
		Version string `json:"version"`
		Runs    []any  `json:"runs"`
	}
	if err := json.Unmarshal(out.Bytes(), &log); err != nil || log.Version != "2.1.0" || len(log.Runs) != 2 {
		t.Errorf("log %+v %v", log, err)
	}
}

func TestCheckUsageErrors(t *testing.T) {
	path := checkEnv(t, answering{})
	for _, args := range [][]string{
		{"check"},
		{"check", "--fail-on", "errors", path},
		{"check", "--json", "--sarif", path},
		{"check", "--no-such-flag", path},
		{"check", "--no-support", filepath.Join(t.TempDir(), "missing.md")},
		{"check", "--no-support", "--bib", filepath.Join(t.TempDir(), "missing.bib"), path},
		{"check", "--no-support", "--data", filepath.Join(t.TempDir(), "missing.csv"), path},
		{"check", "--no-support", "--zotero", t.TempDir(), path},
	} {
		var out, errOut bytes.Buffer
		if code := run(args, &out, &errOut); code != check.ExitUsage {
			t.Errorf("%q: exit %d", args, code)
		}
	}
}

func TestCheckReadsABibAndData(t *testing.T) {
	path := checkEnv(t, answering{})
	dir := filepath.Dir(path)
	bib := filepath.Join(dir, "refs.bib")
	data := filepath.Join(dir, "results.csv")
	if err := os.WriteFile(bib, []byte("@book{brown99, author={Brown, C.}, title={The Book of Routing}, year={1999}}"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(data, []byte("accuracy,12\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	run([]string{"check", "--no-support", "--offline", "--json", "--bib", bib, "--data", data, path}, &out, &errOut)
	var rep check.Report
	if err := json.Unmarshal(out.Bytes(), &rep); err != nil {
		t.Fatal(err)
	}
	// The .bib's own entry joins the list and resolves to its record, as
	// does the manuscript's [3].
	if rep.Summary.Resolved != 2 || rep.Summary.References != 4 {
		t.Errorf("summary %+v", rep.Summary)
	}
}

func TestCheckSubcommandIsTheFirstArgumentOnly(t *testing.T) {
	if !isCheck([]string{"check", "x"}) || isCheck([]string{"./check"}) || isCheck(nil) || isCheck([]string{"paper.pdf", "check"}) {
		t.Error("isCheck")
	}
}

func TestTheWorstReportSetsTheExitCode(t *testing.T) {
	clean := check.Report{}
	incomplete := check.Report{Unavailable: true}
	found := check.Report{Findings: []check.Finding{{Code: check.RefFabricated, Severity: check.Error}}}
	cases := []struct {
		reports []check.Report
		want    int
	}{
		{[]check.Report{clean}, check.ExitClean},
		{[]check.Report{clean, incomplete}, check.ExitUnavailable},
		{[]check.Report{incomplete, found, clean}, check.ExitFindings},
		{[]check.Report{found, incomplete}, check.ExitFindings},
	}
	for _, c := range cases {
		if got := worstExit(c.reports, check.FailFabricated); got != c.want {
			t.Errorf("%d reports: %d, want %d", len(c.reports), got, c.want)
		}
	}
}

func TestAMisspeltSkeletonStopsTheRun(t *testing.T) {
	t.Setenv("DRAFT_NO_CONFIG", "1")
	var out, errOut bytes.Buffer
	if code := run([]string{"--skeleton", "relatd-work", "paper.pdf"}, &out, &errOut); code != 2 || !strings.Contains(errOut.String(), "--skeleton") {
		t.Errorf("exit %d: %s", code, errOut.String())
	}
}

func TestCheckCLIHTMLAndRecord(t *testing.T) {
	dir := t.TempDir()
	ms := filepath.Join(dir, "paper.md")
	_ = os.WriteFile(ms, []byte("Body citing [1].\n\nReferences\n[1] Smith (2024). Routing.\n"), 0o600)
	recPath := filepath.Join(dir, "rec.json")

	var out, errOut bytes.Buffer
	if code := run([]string{"check", "--offline", "--no-support", "--html", "--record", recPath, ms}, &out, &errOut); code != 0 {
		t.Fatalf("check --html --record failed (%d): %s", code, errOut.String())
	}
	if !strings.Contains(out.String(), "<!DOCTYPE html>") {
		t.Errorf("expected HTML output, got %s", out.String())
	}
	if _, err := os.Stat(recPath); err != nil {
		t.Errorf("expected record file at %s: %v", recPath, err)
	}

	// Conflicting formats or multi-file --record return exit 2; unwritable --record returns exit 2.
	if code := run([]string{"check", "--json", "--html", ms}, &out, &errOut); code != check.ExitUsage {
		t.Errorf("--json --html code = %d, want %d", code, check.ExitUsage)
	}
	if code := run([]string{"check", "--record", recPath, ms, ms}, &out, &errOut); code != check.ExitUsage {
		t.Errorf("multi-file --record code = %d, want %d", code, check.ExitUsage)
	}
	if code := run([]string{"check", "--offline", "--no-support", "--record", dir, ms}, &out, &errOut); code != check.ExitUsage {
		t.Errorf("directory --record code = %d, want %d", code, check.ExitUsage)
	}
	if err := writeCheckRecordFile(check.Report{}, filepath.Join(dir, "missing.md"), check.FailFabricated, recPath); err == nil {
		t.Error("expected writeCheckRecordFile error on missing source")
	}
}

// F132: the check read the raw file, where a page's content is compressed, and
// called every one of these pages clean.
func TestCheckFindsHiddenTextInACompressedPDF(t *testing.T) {
	if _, err := exec.LookPath("pdftoppm"); err != nil {
		t.Skip("poppler not installed")
	}
	t.Setenv("DRAFT_NO_CONFIG", "1")
	var out, errOut bytes.Buffer
	paper := filepath.Join("..", "..", "internal", "pdf", "testdata", "hidden-text.pdf")
	if code := run([]string{"check", "--offline", "--no-support", "--json", "--fail-on", "unsupported", paper}, &out, &errOut); code != check.ExitFindings {
		t.Errorf("exit = %d: %s", code, errOut.String())
	}
	if got := strings.Count(out.String(), `"code": "INJECTION"`); got != 5 {
		t.Errorf("%d INJECTION findings, want one for each hiding page:\n%s", got, out.String())
	}
	if hiddenIn("paper.md") != nil {
		t.Error("looked for hidden text in Markdown")
	}
}
