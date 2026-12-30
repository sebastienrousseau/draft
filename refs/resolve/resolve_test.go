// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package resolve

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/sebastienrousseau/draft/refs"
)

func ref(raw string) refs.Reference {
	return refs.Parse("[1] "+raw+"\n[2] B. 2001.\n[3] C. 2002.", "p")[0]
}

var judging = Work{Title: "Judging LLM-as-a-judge with MT-Bench and Chatbot Arena", Authors: []string{"Zheng", "Chiang"}, Year: 2023, ArXiv: "2306.05685", DOI: "10.52202/075280-2020"}

func TestMatchByDescription(t *testing.T) {
	entry := ref("Lianmin Zheng, Wei-Lin Chiang, and Ion Stoica. Judging LLM-as-a-judge with MT-Bench and Chatbot Arena. In NeurIPS, 2023.")
	if !Match(entry, judging) {
		t.Fatal("the entry's own work does not match")
	}
	for name, w := range map[string]Work{
		"another title":        {Title: "Chatbot Arena: An open platform", Authors: []string{"Zheng"}, Year: 2023},
		"another first author": {Title: judging.Title, Authors: []string{"Chiang"}, Year: 2023},
		"two years off":        {Title: judging.Title, Authors: []string{"Zheng"}, Year: 2021},
		"no authors":           {Title: judging.Title, Year: 2023},
	} {
		if Match(entry, w) {
			t.Errorf("%s: matched", name)
		}
	}
}

func TestMatchByIdentifierNeedsTheAuthorOrTitleToo(t *testing.T) {
	entry := ref("L. Zheng. Judging LLM-as-a-judge. arXiv:2306.05685v2, 2023.")
	if !Match(entry, judging) {
		t.Error("an arXiv id of another version did not match")
	}
	// The commonest invented citation: a real identifier on the wrong paper.
	wrong := Work{Title: "Attention is all you need", Authors: []string{"Vaswani"}, Year: 2017, ArXiv: "2306.05685"}
	if Match(entry, wrong) {
		t.Error("a real arXiv id naming another paper matched")
	}
	doi := ref("A. Vaswani. Attention is all you need. In NeurIPS, 2017. doi:10.5555/3295222.3295349")
	if !Match(doi, Work{Title: "Attention is All you Need", Authors: []string{"Vaswani"}, DOI: "10.5555/3295222.3295349"}) {
		t.Error("a DOI with its own author did not match")
	}
}

func TestMatchSpellsOutLigatures(t *testing.T) {
	entry := ref("K. Bhargavan. DY⋆: A modular symbolic veriﬁcation framework for executable cryptographic protocol code. In EuroS&P, 2021.")
	w := Work{Title: "DY*: A Modular Symbolic Verification Framework for Executable Cryptographic Protocol Code", Authors: []string{"Bhargavan"}, Year: 2021}
	if !Match(entry, w) {
		t.Errorf("share = %.2f", titleShare(w.Title, entry.Raw))
	}
}

// stub is a lookup with fixed answers.
type stub struct {
	name  string
	works []Work
	err   error
	calls int
}

func (s *stub) Name() string { return s.name }
func (s *stub) Find(context.Context, refs.Reference) ([]Work, []byte, error) {
	s.calls++
	return s.works, []byte("body of " + s.name), s.err
}

func TestEachAnswerGivesItsStatus(t *testing.T) {
	entry := ref("Lianmin Zheng. Judging LLM-as-a-judge with MT-Bench and Chatbot Arena. 2023.")
	now := func() time.Time { return time.Date(2026, 11, 29, 9, 0, 0, 0, time.UTC) }
	cases := []struct {
		name    string
		lookups []Lookup
		want    string
	}{
		{"no lookups", nil, Unchecked},
		{"found", []Lookup{&stub{name: "a", works: []Work{judging}}}, Resolved},
		{"twice in one answer is one work", []Lookup{&stub{name: "a", works: []Work{judging, judging}}}, Resolved},
		{"two works match", []Lookup{&stub{name: "a", works: []Work{judging, {Title: judging.Title, Authors: []string{"Zheng"}, Year: 2024}}}}, Ambiguous},
		{"none match", []Lookup{&stub{name: "a", works: []Work{{Title: "Other", Authors: []string{"X"}, Year: 2023}}}}, NotFound},
		{"one source down", []Lookup{&stub{name: "a", err: errors.New("down")}, &stub{name: "b"}}, Unavailable},
		{"the second source finds it", []Lookup{&stub{name: "a"}, &stub{name: "b", works: []Work{judging}}}, Resolved},
	}
	for _, tc := range cases {
		got := (&Resolver{Lookups: tc.lookups, Now: now}).Resolve(context.Background(), entry)
		if got.Status != tc.want {
			t.Errorf("%s: status %q, want %q", tc.name, got.Status, tc.want)
		}
		if got.Status == Resolved && (got.Work == nil || got.Digest == "" || got.Retrieved != "2026-11-29T09:00:00Z") {
			t.Errorf("%s: resolution %+v", tc.name, got)
		}
	}
	down := (&Resolver{Lookups: []Lookup{&stub{name: "a", err: errors.New("down")}, &stub{name: "b"}, &stub{name: "c", err: errors.New("429")}}}).Resolve(context.Background(), entry)
	if got := strings.Join(down.Failures, "; "); got != "a: down; c: 429" {
		t.Errorf("failures %q, want each lookup that could not be asked", got)
	}
	var nilResolver *Resolver
	if got := nilResolver.Resolve(context.Background(), entry); got.Status != Unchecked {
		t.Errorf("nil resolver: %q", got.Status)
	}
}

func TestResolveStopsAtTheFirstSourceThatDecides(t *testing.T) {
	entry := ref("Lianmin Zheng. Judging LLM-as-a-judge with MT-Bench and Chatbot Arena. 2023.")
	second := &stub{name: "b", works: []Work{judging}}
	got := (&Resolver{Lookups: []Lookup{&stub{name: "a", works: []Work{judging}}, second}}).Resolve(context.Background(), entry)
	if got.Resolver != "a" || second.calls != 0 {
		t.Errorf("resolver %q, second asked %d times", got.Resolver, second.calls)
	}
}

// memCache is a Cache in memory.
type memCache map[string]string

func (m memCache) Get(k string) (string, bool) { v, ok := m[k]; return v, ok }
func (m memCache) Put(k, v string) error       { m[k] = v; return nil }

func fetcher(cache Cache) *Fetcher {
	return &Fetcher{UserAgent: "draft/test", Cache: cache, sleep: func(context.Context, time.Duration) error { return nil }}
}

func TestFetcherRetriesARateLimitAndCaches(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("User-Agent") != "draft/test" {
			t.Errorf("User-Agent = %q", r.Header.Get("User-Agent"))
		}
		if hits.Add(1) == 1 {
			w.Header().Set("Retry-After", "2")
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		_, _ = w.Write([]byte("ok"))
	}))
	defer srv.Close()
	var waits []time.Duration
	f := fetcher(memCache{})
	f.sleep = func(_ context.Context, d time.Duration) error { waits = append(waits, d); return nil }
	for range 2 {
		body, err := f.Get(context.Background(), srv.URL+"/x")
		if err != nil || string(body) != "ok" {
			t.Fatalf("Get = %q, %v", body, err)
		}
	}
	if hits.Load() != 2 {
		t.Errorf("%d requests, want 2 (one retry, then the cache)", hits.Load())
	}
	if len(waits) != 1 || waits[0] != 2*time.Second {
		t.Errorf("waits = %v, want the 2s Retry-After", waits)
	}
}

func TestFetcherGivesUpAfterItsAttempts(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		hits.Add(1)
		w.WriteHeader(http.StatusBadGateway)
	}))
	defer srv.Close()
	if _, err := fetcher(nil).Get(context.Background(), srv.URL); err == nil || !strings.Contains(err.Error(), "502") {
		t.Errorf("err = %v", err)
	}
	if hits.Load() != maxAttempts {
		t.Errorf("%d requests, want %d", hits.Load(), maxAttempts)
	}
}

func TestFetcherDoesNotRetryAClientError(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		hits.Add(1)
		w.WriteHeader(http.StatusBadRequest)
	}))
	defer srv.Close()
	if _, err := fetcher(nil).Get(context.Background(), srv.URL); err == nil || hits.Load() != 1 {
		t.Errorf("err %v after %d requests", err, hits.Load())
	}
}

func TestFetcherCachesANotFound(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		hits.Add(1)
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()
	f := fetcher(memCache{})
	for range 2 {
		if _, err := f.Get(context.Background(), srv.URL); !errors.Is(err, ErrNotFound) {
			t.Fatalf("err = %v", err)
		}
	}
	if hits.Load() != 1 {
		t.Errorf("%d requests, want 1", hits.Load())
	}
}

func TestFetcherPacesRequests(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("ok")) }))
	defer srv.Close()
	var waited time.Duration
	f := fetcher(nil)
	f.Interval = time.Hour
	f.sleep = func(_ context.Context, d time.Duration) error { waited += d; return nil }
	for _, p := range []string{"/a", "/b"} {
		if _, err := f.Get(context.Background(), srv.URL+p); err != nil {
			t.Fatal(err)
		}
	}
	if waited < 59*time.Minute {
		t.Errorf("waited %v between two requests an hour apart", waited)
	}
}

func TestRetryAfterIsCapped(t *testing.T) {
	for h, want := range map[string]time.Duration{"3": 3 * time.Second, "3600": 30 * time.Second, "soon": 0, "-1": 0} {
		if got := retryAfter(h); got != want {
			t.Errorf("retryAfter(%q) = %v, want %v", h, got, want)
		}
	}
	if b := backoff(1, 0); b < 2*time.Second || b >= 3*time.Second {
		t.Errorf("backoff(1) = %v", b)
	}
}

func TestFetcherStopsWithItsContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	f := &Fetcher{Interval: time.Hour}
	f.last = time.Now()
	if _, err := f.Get(ctx, "http://127.0.0.1:1/"); !errors.Is(err, context.Canceled) {
		t.Errorf("err = %v", err)
	}
}

func TestFetcherRejectsAnUnusableAddress(t *testing.T) {
	if _, err := fetcher(nil).Get(context.Background(), "http://[::1"); err == nil {
		t.Error("no error for a malformed address")
	}
}

func TestAFetcherHasDefaultLimits(t *testing.T) {
	f := &Fetcher{}
	if f.timeout() != 20*time.Second || f.attempts() != maxAttempts || f.client() != http.DefaultClient {
		t.Errorf("defaults: %v %d", f.timeout(), f.attempts())
	}
	f = &Fetcher{Timeout: time.Second, Attempts: 1}
	if f.timeout() != time.Second || f.attempts() != 1 {
		t.Errorf("set: %v %d", f.timeout(), f.attempts())
	}
}

func TestMatchByVolumeAndPageWhenTheTitleChanged(t *testing.T) {
	// Cited by its preprint title; the journal published it under another.
	entry := ref("S. Ryu and T. Takayanagi, “Holographic derivation of entanglement entropy from AdS/CFT,” Phys. Rev. Lett. 96 (2006) 181602, arXiv:hep-th/0603001.")
	prl := Work{Title: "Holographic Derivation of Entanglement Entropy from the anti–de Sitter Space/Conformal Field Theory Correspondence", Authors: []string{"Ryu", "Takayanagi"}, Year: 2006, Volume: "96", Page: "181602"}
	if !Match(entry, prl) {
		t.Error("the published article did not match its citation")
	}
	for name, w := range map[string]Work{
		"another page":   {Title: prl.Title, Authors: prl.Authors, Year: 2006, Volume: "96", Page: "181603"},
		"another volume": {Title: prl.Title, Authors: prl.Authors, Year: 2006, Volume: "97", Page: "181602"},
		"no page":        {Title: prl.Title, Authors: prl.Authors, Year: 2006, Volume: "96"},
		"another author": {Title: prl.Title, Authors: []string{"Maldacena"}, Year: 2006, Volume: "96", Page: "181602"},
	} {
		if Match(entry, w) {
			t.Errorf("%s: matched", name)
		}
	}
	hoare := ref("C.A.R. Hoare. 1969. Axioms. Commun. ACM 12, 10, 576–580.")
	if !Match(hoare, Work{Title: "An axiomatic basis for computer programming", Authors: []string{"Hoare"}, Year: 1969, Volume: "12", Page: "576-580"}) {
		t.Error("a page range did not match its first page")
	}
}

func TestTitleShareSurvivesWordsJoinedOrSplit(t *testing.T) {
	cases := []struct {
		title, entry string
		want         float64
	}{
		{"Quantum-readiness for the financial system: a road map", "R. Auer. 2025. Quantumreadiness for the financial system: a roadmap. BIS.", 1},
		{"BadNL: Backdoor Attacks against NLP Models with Semantic-preserving Improvements", "X. Chen. Badnl: Backdoor attacks against nlp models with semanticpreserving improvements. In ACSAC, 2021.", 1},
		// Too short to look for squashed: "Moderation" must be a word.
		{"Moderation", "Inc OpenAI. Moderations API, 2025.", 0},
		{"", "anything", 0},
	}
	for _, tc := range cases {
		if got := titleShare(tc.title, tc.entry); got != tc.want {
			t.Errorf("titleShare(%q) = %.2f, want %.2f", tc.title, got, tc.want)
		}
	}
}

func TestAPreprintAndItsPublishedVersionAreOneWork(t *testing.T) {
	entry := ref("J. Beel, M.-Y. Kan, and M. Baumgart. Evaluating sakana's ai scientist: Bold claims, mixed results, and a promising future? In ACM SIGIR Forum, volume 59, pages 1–20, 2025.")
	preprint := Work{Title: "Evaluating Sakana's AI Scientist: Bold Claims, Mixed Results, and a Promising Future?", Authors: []string{"Beel", "Kan"}, Year: 2025, DOI: "10.48550/arxiv.2502.14297"}
	journal := Work{Title: "Evaluating Sakana’s AI Scientist: Bold Claims, Mixed Results, and a Promising Future?", Authors: []string{"Beel"}, Year: 2025, DOI: "10.1145/3769733.3769747"}
	for _, order := range [][]Work{{preprint, journal}, {journal, preprint}} {
		got, ok := decide(entry, order)
		if !ok || got.Status != Resolved || got.Work.DOI != "10.1145/3769733.3769747" {
			t.Errorf("%v: %+v", ok, got)
		}
	}
	if got, _ := decide(entry, []Work{journal, {Title: journal.Title, Authors: []string{"Beel"}, Year: 2025, DOI: "10.1/second"}}); got.Status != Ambiguous {
		t.Errorf("two published records of one title: %s", got.Status)
	}
	cases := []struct{ a, b, want Work }{
		{Work{DOI: "10.1/a"}, Work{DOI: "10.48550/b"}, Work{DOI: "10.1/a"}},
		{Work{ArXiv: "2401.1"}, Work{DOI: "10.1/b"}, Work{DOI: "10.1/b"}},
		{Work{DOI: "10.48550/a"}, Work{ArXiv: "2401.1"}, Work{DOI: "10.48550/a"}},
		{Work{DOI: "10.48550/a"}, Work{}, Work{DOI: "10.48550/a"}},
	}
	for _, c := range cases {
		if got := published(c.a, c.b); got.DOI != c.want.DOI || got.ArXiv != c.want.ArXiv {
			t.Errorf("published(%+v, %+v) = %+v", c.a, c.b, got)
		}
	}
	if !isPreprint(Work{DOI: "10.48550/ARXIV.1"}) || !isPreprint(Work{ArXiv: "1"}) || isPreprint(Work{DOI: "10.1/x", ArXiv: "1"}) || isPreprint(Work{}) {
		t.Error("isPreprint")
	}
	arxiv := Work{Title: "A Title", Authors: []string{"Lu"}, ArXiv: "2401.1"}
	if sameWork([]Work{{Title: "A title", Authors: []string{"LU"}, DOI: "10.1/x"}}, arxiv) != 0 || sameWork([]Work{{Title: "", ArXiv: "2"}}, Work{ArXiv: "3"}) != -1 || firstOf(nil) != "" {
		t.Error("helpers")
	}
	if got, _ := decide(entry, []Work{preprint, {Title: preprint.Title, Authors: []string{"Other"}, Year: 2025, DOI: "10.1/x"}}); got.Status == Resolved && got.Work.DOI == "10.1/x" {
		t.Error("a published record by another first author replaced the preprint")
	}
}

// A day's allowance does not come back within a run, so asking again only
// delays the report that says it is used up.
func TestASpentAllowanceIsSaidAndNotRetried(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		hits.Add(1)
		w.Header().Set("Retry-After", "3600")
		w.WriteHeader(http.StatusTooManyRequests)
		_, _ = w.Write([]byte(`{"error":"Too many requests","reason":"daily_budget"}`))
	}))
	defer srv.Close()
	f := &Fetcher{sleep: func(context.Context, time.Duration) error { return nil }}
	_, err := f.Get(context.Background(), srv.URL)
	if err == nil || !strings.Contains(err.Error(), "the day's allowance is used up") || hits.Load() != 1 {
		t.Errorf("asked %d times: %v", hits.Load(), err)
	}
}

// A key is sent to the source it belongs to and nowhere else: not to a site
// the source redirects to, nor into an error or a saved answer.
func TestAnAuthorizationHeaderStaysWithItsSource(t *testing.T) {
	const secret = "Bearer secret-key"
	var asked, leaked atomic.Int32
	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "" {
			leaked.Add(1)
		}
		w.WriteHeader(http.StatusForbidden)
	}))
	defer other.Close()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") == secret {
			asked.Add(1)
		}
		http.Redirect(w, r, strings.Replace(other.URL, "127.0.0.1", "localhost", 1), http.StatusFound)
	}))
	defer srv.Close()
	if OpenAlexHeader("") != nil {
		t.Error("no key still sends a header")
	}
	f := &Fetcher{Header: OpenAlexHeader("secret-key")}
	_, err := f.Get(context.Background(), srv.URL)
	if err == nil || strings.Contains(err.Error(), "secret-key") {
		t.Errorf("err = %v", err)
	}
	if asked.Load() != 1 || leaked.Load() != 0 {
		t.Errorf("the source had the key %d times, another site %d times", asked.Load(), leaked.Load())
	}
}
