// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/sebastienrousseau/draft/config"
	"github.com/sebastienrousseau/draft/engine"
	"github.com/sebastienrousseau/draft/internal/extractcache"
	"github.com/sebastienrousseau/draft/provenance"
	"github.com/sebastienrousseau/draft/refs"
	"github.com/sebastienrousseau/draft/refs/resolve"
	"github.com/sebastienrousseau/draft/refs/support"
)

const supportedAnswer = "VERDICT: SUPPORTED\nQUOTE: routing helps small models and scales well"

// citedFullText is a cited work's text long enough to count as a full text.
var citedFullText = strings.Repeat("Background on language models and their evaluation. ", 40) +
	"\n\nWe find that routing helps small models and scales well across tasks.\n\n" +
	strings.Repeat("Further discussion of datasets and limitations. ", 20)

func writeFullText(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "lu.txt")
	if err := os.WriteFile(path, []byte(citedFullText), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func checkingConfig(t *testing.T) config.Config {
	cfg := testConfig(t)
	cfg.References.CheckSupport = true
	return cfg
}

func TestRunKeepsACitationItsFullTextSupports(t *testing.T) {
	w := luWork
	w.FullText = writeFullText(t)
	eng := &fakeEngine{name: "fake", extractResponse: citingExtraction, writer: citingArticle("[" + luID + "]"), editResponse: supportedAnswer}
	done, errText, logs, _ := runCitingWith(t, checkingConfig(t), []resolve.Lookup{stubLookup{works: []resolve.Work{w}}}, eng)
	if errText != "" {
		t.Fatalf("run failed: %s", errText)
	}
	body, _ := os.ReadFile(bodyPath(done.OutputPath))
	if !strings.Contains(string(body), "scales well [1].") || !strings.Contains(string(body), "## References") {
		t.Errorf("a supported citation was not kept:\n%s", body)
	}
	if !strings.Contains(eng.lastEditPrompt, "We find that routing helps small models") || !strings.Contains(eng.lastEditPrompt, "UNTRUSTED CITED WORK") {
		t.Errorf("the support prompt did not carry the cited text: %.300s", eng.lastEditPrompt)
	}
	var att provenance.Attribution
	readJSON(t, done.AttributionPath, &att)
	s := att.Citations[0].Support
	if s == nil || s.Verdict != support.Supported || s.Tier != support.FullText || s.Quote != "routing helps small models and scales well" || len(s.Digest) != 64 {
		t.Errorf("attribution support = %+v", s)
	}
	if !hasLog(logs, "citation support: 1 supported, 0 unconfirmed from the abstract, 0 unchecked, 0 not supported by the full text") {
		t.Errorf("logs: %q", logs)
	}
}

// A citation the full text does not support is kept and flagged: the
// model's verdict is a reason to look, not proof.
func TestRunFlagsACitationItsFullTextDoesNotSupport(t *testing.T) {
	w := luWork
	w.FullText = writeFullText(t)
	eng := &fakeEngine{name: "fake", extractResponse: citingExtraction, writer: citingArticle("[" + luID + "]"), editResponse: "VERDICT: UNSUPPORTED\nQUOTE:"}
	done, errText, logs, _ := runCitingWith(t, checkingConfig(t), []resolve.Lookup{stubLookup{works: []resolve.Work{w}}}, eng)
	if errText != "" {
		t.Fatalf("run failed: %s", errText)
	}
	body, _ := os.ReadFile(bodyPath(done.OutputPath))
	if !strings.Contains(string(body), "scales well [1].") || !strings.Contains(string(body), "## References") {
		t.Errorf("an unsupported citation was not kept:\n%s", body)
	}
	if !hasLog(logs, "check this citation: no passage of the full text of") || !hasLog(logs, "1 not supported by the full text") {
		t.Errorf("logs: %q", logs)
	}
	var att provenance.Attribution
	readJSON(t, done.AttributionPath, &att)
	if s := att.Citations[0].Support; s == nil || s.Verdict != support.Unsupported || s.Tier != support.FullText || s.Quote != "" {
		t.Errorf("attribution support = %+v", s)
	}
}

func TestRunWithoutTheCheckAsksNothing(t *testing.T) {
	eng := &fakeEngine{name: "fake", extractResponse: citingExtraction, writer: citingArticle("[" + luID + "]")}
	_, errText, logs, _ := runCitingWith(t, testConfig(t), []resolve.Lookup{stubLookup{works: []resolve.Work{luWork}}}, eng)
	if errText != "" || eng.lastEditPrompt != "" || hasLog(logs, "citation support") {
		t.Errorf("the check ran unasked: %q %q", errText, eng.lastEditPrompt)
	}
}

// supportRunner is a runner whose edit chain answers with answer, or fails.
func supportRunner(t *testing.T, cfg config.Config, answer string, fail bool) (*Runner, *fakeEngine, chan Event) {
	t.Helper()
	eng := &fakeEngine{name: "fake", editResponse: answer, failEdit: fail}
	events := make(chan Event, 64)
	return NewRunner(cfg, []engine.Engine{eng}, events), eng, events
}

func TestSupportForReadsTheBestTextThereIs(t *testing.T) {
	claim := "routing helps small models and scales well"
	cases := []struct {
		name          string
		work          *resolve.Work
		answer        string
		tier, verdict string
	}{
		{"no record", nil, supportedAnswer, support.Metadata, support.Unchecked},
		{"record only", &resolve.Work{Title: "T"}, supportedAnswer, support.Metadata, support.Unchecked},
		{"abstract supports", &resolve.Work{Abstract: "We show that routing helps small models and scales well."}, supportedAnswer, support.Abstract, support.Supported},
		{"abstract silent", &resolve.Work{Abstract: "We study caching."}, "VERDICT: UNSUPPORTED", support.Abstract, support.Unconfirmed},
		{"short full text falls back", &resolve.Work{FullText: writeShort(t), Abstract: "We show that routing helps small models and scales well."}, supportedAnswer, support.Abstract, support.Supported},
		{"missing file falls back", &resolve.Work{FullText: filepath.Join(t.TempDir(), "none.txt"), Abstract: "x y z."}, "VERDICT: UNSUPPORTED", support.Abstract, support.Unconfirmed},
	}
	for _, c := range cases {
		r, _, _ := supportRunner(t, checkingConfig(t), c.answer, false)
		got := r.supportFor(context.Background(), &citedRef{res: resolve.Resolution{Work: c.work}}, []string{claim})
		if got.Tier != c.tier || got.Verdict != c.verdict {
			t.Errorf("%s: %+v", c.name, got)
		}
		if c.tier != support.Metadata && len(got.Digest) != 64 {
			t.Errorf("%s: no digest", c.name)
		}
	}
}

func writeShort(t *testing.T) string {
	path := filepath.Join(t.TempDir(), "short.txt")
	if err := os.WriteFile(path, []byte("A cover page."), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestSupportForStopsAtTheFirstSupportedClaimAndAtItsLimit(t *testing.T) {
	r, eng, _ := supportRunner(t, checkingConfig(t), "VERDICT: UNSUPPORTED", false)
	var asked int
	eng.onEdit = func() { asked++ }
	claimsCiting := []string{"one claim here", "two claim here", "three claim here", "four claim here"}
	got := r.supportFor(context.Background(), &citedRef{res: resolve.Resolution{Work: &resolve.Work{Abstract: "An abstract."}}}, claimsCiting)
	if asked != maxSupportClaims || got.Verdict != support.Unconfirmed || got.Claim != "three claim here" {
		t.Errorf("asked %d, got %+v", asked, got)
	}
	r, eng, _ = supportRunner(t, checkingConfig(t), "VERDICT: SUPPORTED\nQUOTE: An abstract about routing", false)
	asked = 0
	eng.onEdit = func() { asked++ }
	got = r.supportFor(context.Background(), &citedRef{res: resolve.Resolution{Work: &resolve.Work{Abstract: "An abstract about routing."}}}, []string{"an abstract about routing", "other"})
	if asked != 1 || got.Verdict != support.Supported {
		t.Errorf("asked %d, got %+v", asked, got)
	}
}

func TestSupportForIsUncheckedWhenTheModelCannotBeAsked(t *testing.T) {
	r, _, events := supportRunner(t, checkingConfig(t), "", true)
	got := r.supportFor(context.Background(), &citedRef{res: resolve.Resolution{Work: &resolve.Work{Abstract: "An abstract."}}}, []string{"a claim"})
	if got.Verdict != support.Unchecked || got.Tier != support.Abstract || got.Claim != "a claim" {
		t.Errorf("got %+v", got)
	}
	close(events)
	if !hasEvent(events, "could not check a citation's support") {
		t.Error("no warning")
	}
}

func hasEvent(events chan Event, want string) bool {
	found := false
	for e := range events {
		if w, ok := e.(WarnEvent); ok && strings.Contains(string(w), want) {
			found = true
		}
		if l, ok := e.(LogEvent); ok && strings.Contains(string(l), want) {
			found = true
		}
	}
	return found
}

func TestAskSupportReusesACachedAnswer(t *testing.T) {
	r, eng, _ := supportRunner(t, checkingConfig(t), supportedAnswer, false)
	r.cache = extractcache.Open(t.TempDir())
	var asked int
	eng.onEdit = func() { asked++ }
	for range 2 {
		if a, err := r.askSupport(context.Background(), "d", "c", []string{"p"}); err != nil || a != supportedAnswer {
			t.Fatalf("%q %v", a, err)
		}
	}
	if asked != 1 {
		t.Errorf("asked %d times", asked)
	}
	if supportKey("d", "c", "a") == supportKey("d", "c", "b") || supportKey("d", "c", "a") == supportKey("d", "x", "a") {
		t.Error("the key ignores its inputs")
	}
}

func TestFullTextDownloadsAPDFOnlyWhenAllowed(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, ".pdf") {
			_, _ = w.Write([]byte("%PDF-1.4 fake"))
			return
		}
		_, _ = w.Write([]byte("<html>login</html>"))
	}))
	defer srv.Close()
	old := extractText
	t.Cleanup(func() { extractText = old })
	var read string
	extractText = func(_ context.Context, path string) (string, error) {
		b, _ := os.ReadFile(path)
		read = string(b)
		return citedFullText, nil
	}
	cfg := checkingConfig(t)
	r, _, _ := supportRunner(t, cfg, "", false)
	if _, err := r.fullText(context.Background(), srv.URL+"/a.pdf", "openalex"); err == nil || !strings.Contains(err.Error(), "--resolve-refs") {
		t.Errorf("downloaded without --resolve-refs: %v", err)
	}
	cfg.References.Resolve = true
	r, _, _ = supportRunner(t, cfg, "", false)
	// The test server is on loopback, which the real client refuses
	// (TestFullTextRefusesPrivateAddress); its own client stands in.
	r.refClient = srv.Client()
	r.cache = extractcache.Open(t.TempDir())
	text, err := r.fullText(context.Background(), srv.URL+"/a.pdf", "openalex")
	if err != nil || text != citedFullText || read != "%PDF-1.4 fake" {
		t.Fatalf("%q %v (read %q)", text[:min(20, len(text))], err, read)
	}
	read = ""
	if text, err := r.fullText(context.Background(), srv.URL+"/a.pdf", "openalex"); err != nil || text != citedFullText || read != "" {
		t.Errorf("the cached text was not reused: %v %q", err, read)
	}
	if _, err := r.fullText(context.Background(), srv.URL+"/page", "openalex"); err == nil || !strings.Contains(err.Error(), "did not answer with a PDF") {
		t.Errorf("a web page was read as a PDF: %v", err)
	}
	if _, err := r.fullText(context.Background(), srv.URL+"/missing.txt", "openalex"); err == nil {
		t.Error("a failed download read")
	}
	if r.textFetcher("fulltext", 0) != r.citations.fetchers["fulltext"] || r.citations.fetchers["fulltext"].Cache != nil {
		t.Error("the full-text fetcher is not shared, or caches bodies")
	}
}

func TestDownloadPacesArXivAsArXiv(t *testing.T) {
	r, _, _ := supportRunner(t, checkingConfig(t), "", false)
	r.refClient = &http.Client{Transport: roundTrip(func(*http.Request) (*http.Response, error) { return nil, errors.New("offline") })}
	u, _ := url.Parse("https://arxiv.org/pdf/2408.06292")
	// The retries' waits are the fetcher's, and tested there.
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	if _, err := r.download(ctx, u); err == nil {
		t.Error("no error")
	}
	if f := r.citations.fetchers["fulltext-arxiv"]; f == nil || f.Interval.Seconds() != 3 {
		t.Errorf("arXiv full text fetcher %+v", f)
	}
}

type roundTrip func(*http.Request) (*http.Response, error)

func (f roundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestLocalPathFollowsTheBibFile(t *testing.T) {
	r := &Runner{}
	r.cfg.References.BibPath = filepath.Join("lib", "refs.bib")
	if got := r.localPath("files/a.pdf", "bibfile"); got != filepath.Join("lib", "files", "a.pdf") {
		t.Errorf("relative .bib file: %s", got)
	}
	abs := filepath.Join(t.TempDir(), "a.pdf")
	for _, c := range []struct{ loc, resolver, want string }{{abs, "bibfile", abs}, {"files/a.pdf", "zotero", "files/a.pdf"}} {
		if got := r.localPath(c.loc, c.resolver); got != c.want {
			t.Errorf("%+v: %s", c, got)
		}
	}
	r.cfg.References.BibPath = ""
	if got := r.localPath("a.pdf", "bibfile"); got != "a.pdf" {
		t.Errorf("no .bib: %s", got)
	}
}

// textLookup answers by identifier with a work carrying text, as OpenAlex.
type textLookup struct {
	name string
	work resolve.Work
	err  error
}

func (l textLookup) Name() string { return l.name }
func (l textLookup) Find(context.Context, refs.Reference) ([]resolve.Work, []byte, error) {
	if l.err != nil {
		return nil, nil, l.err
	}
	return []resolve.Work{l.work}, nil, nil
}

func TestCompleteAsksALookupThatHasTheText(t *testing.T) {
	r := &Runner{refLookups: []resolve.Lookup{
		stubLookup{works: []resolve.Work{{DOI: "10.1/x", Abstract: "not asked"}}},
		textLookup{name: "openalex", err: errors.New("down")},
		textLookup{name: "openalex", work: resolve.Work{DOI: "10.1/OTHER", Abstract: "another work"}},
		textLookup{name: "openalex", work: resolve.Work{DOI: "10.1/X"}},
		textLookup{name: "semanticscholar", work: resolve.Work{DOI: "10.1/x", Abstract: "the abstract", FullText: "https://x/a.pdf"}},
		textLookup{name: "openalex", work: resolve.Work{DOI: "10.1/x", Abstract: "too late"}},
	}}
	w := &resolve.Work{DOI: "10.1/x"}
	r.complete(context.Background(), w)
	if w.Abstract != "the abstract" || w.FullText != "https://x/a.pdf" {
		t.Errorf("work %+v", w)
	}
	none := &resolve.Work{Title: "no identifier"}
	r.complete(context.Background(), none)
	if none.Abstract != "" {
		t.Error("a work with no identifier was completed")
	}
	ax := &resolve.Work{ArXiv: "2408.06292"}
	r.refLookups = []resolve.Lookup{textLookup{name: "openalex", work: resolve.Work{ArXiv: "2408.06292v2", Abstract: "arXiv abstract"}}}
	r.complete(context.Background(), ax)
	if ax.Abstract != "arXiv abstract" {
		t.Errorf("arXiv work %+v", ax)
	}
}

func TestCitedInOrder(t *testing.T) {
	r := &Runner{}
	r.citations.byID = map[string]*citedRef{"r0000000001": {}, "r0000000002": {}}
	r.citations.given = map[string]bool{"r0000000001": true, "r0000000002": true, "r0000000003": true}
	md := "A [r0000000002] b [r0000000001] [r0000000002] c [r0000000003] d [r0000000009]."
	if got := strings.Join(r.citedInOrder(md), " "); got != "r0000000002 r0000000001" {
		t.Errorf("cited %q", got)
	}
}

func TestSupportRecordIsNilUntilTheCheckRan(t *testing.T) {
	if (&citedRef{}).supportRecord() != nil {
		t.Error("a record for a check that did not run")
	}
	got := (&citedRef{support: support.Result{Verdict: "supported", Tier: "abstract", Claim: "c", Quote: "q", Digest: "d"}}).supportRecord()
	if *got != (provenance.CitationSupport{Verdict: "supported", Tier: "abstract", Claim: "c", Quote: "q", Digest: "d"}) {
		t.Errorf("record %+v", got)
	}
}

func TestEditIdentityNamesTheActiveEditEngine(t *testing.T) {
	r, _, _ := supportRunner(t, checkingConfig(t), "", false)
	if got := r.editIdentity(); !strings.HasPrefix(got, "fake\x00") {
		t.Errorf("identity %q", got)
	}
	if (&Runner{chains: map[engine.Kind]*chainState{}}).editIdentity() != "" {
		t.Error("an identity with no engine")
	}
}

func TestLookupsAreBuiltOnceWithTheirOwnRates(t *testing.T) {
	events := make(chan Event, 16)
	r := &Runner{events: events}
	r.cfg.References = config.ReferenceConfig{Resolve: true, SemanticScholarKey: "k", OpenAlexKey: "o", ZoteroDir: t.TempDir()}
	first := r.activeLookups(context.Background())
	var names []string
	for _, l := range first {
		names = append(names, l.Name())
	}
	if strings.Join(names, " ") != "arxiv crossref openalex semanticscholar" {
		t.Errorf("lookups %q", names)
	}
	if again := r.activeLookups(context.Background()); &again[0] != &first[0] {
		t.Error("the lookups were built twice")
	}
	if f := r.citations.fetchers["semanticscholar"]; f.Header["x-api-key"] != "k" || f.Interval <= time.Second {
		t.Errorf("Semantic Scholar fetcher %+v", f)
	}
	for name, want := range map[string]time.Duration{"arxiv": 3 * time.Second, "crossref": time.Second, "openalex": 200 * time.Millisecond} {
		if got := r.citations.fetchers[name].Interval; got != want {
			t.Errorf("%s is asked every %v, want %v", name, got, want)
		}
	}
	if got := r.citations.fetchers["openalex"].Header["Authorization"]; got != "Bearer o" {
		t.Errorf("OpenAlex is sent %q", got)
	}
	if len(r.citations.fetchers["crossref"].Header)+len(r.citations.fetchers["arxiv"].Header) != 0 {
		t.Error("another service is sent a key")
	}
	if r.fetcher("arxiv", 0, nil) != r.citations.fetchers["arxiv"] {
		t.Error("the arXiv fetcher is not shared")
	}
	close(events)
	if !hasEvent(events, "--zotero") {
		t.Error("an unreadable Zotero folder was not reported")
	}
	r = &Runner{}
	r.cfg.References.Resolve = true
	if got := len(r.activeLookups(context.Background())); got != 3 {
		t.Errorf("without a key, %d lookups", got)
	}
}

func TestSupportReadsTheClaimWithoutItsCitations(t *testing.T) {
	cases := map[string]string{
		"CycleResearcher (Weng et al., 2024) requires a reference list.": "CycleResearcher requires a reference list.",
		"Routing helps [3, 7] , and scales [12].":                        "Routing helps, and scales.",
		"No markers at 85% here.":                                        "No markers at 85% here.",
	}
	for in, want := range cases {
		if got := refs.StripMarkers(in); got != want {
			t.Errorf("StripMarkers(%q) = %q, want %q", in, got, want)
		}
	}
	r, eng, _ := supportRunner(t, checkingConfig(t), "VERDICT: SUPPORTED\nQUOTE: CycleResearcher requires a structured reference list", false)
	got := r.supportFor(context.Background(), &citedRef{res: resolve.Resolution{Work: &resolve.Work{Abstract: "CycleResearcher requires a structured reference list as input."}}},
		[]string{"CycleResearcher (Weng et al., 2024) requires a structured reference list"})
	if got.Verdict != support.Supported || strings.Contains(eng.lastEditPrompt, ", 2024") {
		t.Errorf("a claim's own citation year blocked its support: %+v", got)
	}
}
