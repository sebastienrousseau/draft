// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package check

import (
	"context"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	nativecheck "github.com/sebastienrousseau/draft/check"
	"github.com/sebastienrousseau/draft/refs"
	"github.com/sebastienrousseau/draft/refs/resolve"
)

func openAlexAt(srv *httptest.Server) nativecheck.Options {
	f := &resolve.Fetcher{Client: srv.Client(), UserAgent: "draftbench/1", Attempts: 1}
	return nativecheck.Options{Lookups: []resolve.Lookup{&resolve.Crossref{Fetcher: f}, &resolve.OpenAlex{Fetcher: f, BaseURL: srv.URL}}}
}

// A recording run asks OpenAlex and keeps its answer; a replay gives the
// same answer with OpenAlex gone, and other registries are left live.
func TestOpenAlexAnswersAreRecordedThenReplayed(t *testing.T) {
	asked := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		asked++
		_, _ = io.WriteString(w, `{"id":"https://openalex.org/W1","title":"Grounded drafting","publication_year":2026}`)
	}))
	rec := Recordings{Dir: t.TempDir()}
	ref := refs.Reference{DOI: "10.1234/grounded"}
	recording := UseOpenAlexRecordings(openAlexAt(srv), rec, true)
	if _, ok := recording.Lookups[0].(*resolve.Crossref); !ok {
		t.Fatal("Crossref was replaced; only OpenAlex is recorded")
	}
	works, _, err := recording.Lookups[1].Find(context.Background(), ref)
	if err != nil || len(works) != 1 || asked != 1 {
		t.Fatalf("recording: works %v, err %v, asked %d", works, err, asked)
	}
	srv.Close()
	replay := UseOpenAlexRecordings(openAlexAt(srv), rec, false)
	again, _, err := replay.Lookups[1].Find(context.Background(), ref)
	if err != nil || len(again) != 1 || again[0].Title != works[0].Title {
		t.Fatalf("replay: works %v, err %v", again, err)
	}
}

// A recording run outlasts a 429 the live fetcher would give up on, and
// paces itself well under OpenAlex's keyless limit.
func TestARecordingRunOutlastsARateLimit(t *testing.T) {
	asked := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		asked++
		if asked == 1 {
			w.Header().Set("Retry-After", "1")
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		_, _ = io.WriteString(w, `{"id":"https://openalex.org/W1","title":"Grounded drafting"}`)
	}))
	defer srv.Close()
	recording := UseOpenAlexRecordings(openAlexAt(srv), Recordings{Dir: t.TempDir()}, true)
	lookup := recording.Lookups[1].(*resolve.OpenAlex)
	if lookup.Fetcher.Interval != time.Second {
		t.Fatalf("interval %v, want one request a second", lookup.Fetcher.Interval)
	}
	works, _, err := lookup.Find(context.Background(), refs.Reference{DOI: "10.1234/limited"})
	if err != nil || len(works) != 1 || asked != 2 {
		t.Fatalf("works %v, err %v, asked %d", works, err, asked)
	}
}

// A lookup the recordings lack fails, naming the request and the target
// that records it, and never reaches OpenAlex.
func TestAReplayRefusesWhatWasNotRecorded(t *testing.T) {
	asked := 0
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { asked++ }))
	defer srv.Close()
	replay := UseOpenAlexRecordings(openAlexAt(srv), Recordings{Dir: t.TempDir()}, false)
	_, _, err := replay.Lookups[1].Find(context.Background(), refs.Reference{DOI: "10.1234/absent"})
	if err == nil || !strings.Contains(err.Error(), "10.1234") || !strings.Contains(err.Error(), "make draftbench-record") || asked != 0 {
		t.Fatalf("err %v, asked %d", err, asked)
	}
}

func TestRecordingsRoundTrip(t *testing.T) {
	rec := Recordings{Dir: t.TempDir()}
	key := strings.Repeat("ab", 32)
	if _, ok := rec.Get(key); ok {
		t.Fatal("an empty recording answered")
	}
	if err := rec.Put(key, "answer"); err != nil {
		t.Fatal(err)
	}
	if got, ok := rec.Get(key); !ok || got != "answer" {
		t.Fatalf("got %q, %v", got, ok)
	}
	blocked := Recordings{Dir: t.TempDir() + "/file"}
	if err := writeFile(blocked.Dir); err != nil {
		t.Fatal(err)
	}
	if err := blocked.Put(key, "x"); err == nil {
		t.Fatal("a recording under a file was accepted")
	}
}

func writeFile(path string) error { return os.WriteFile(path, nil, 0o600) }

// The search by authors asks OpenAlex too, so it is recorded with the rest, and
// one the recordings lack fails the run: skipped, it would go unmeasured.
func TestTheSearchByAuthorsIsRecorded(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, `{"results":[{"display_name":"Grounded drafting"}]}`)
	}))
	defer srv.Close()
	f := &resolve.Fetcher{Client: srv.Client(), Attempts: 1}
	both := func() nativecheck.Options {
		return nativecheck.Options{Lookups: []resolve.Lookup{
			&resolve.Extra{Lookup: &resolve.ArXivSearch{ArXiv: resolve.ArXiv{Fetcher: f}}},
			&resolve.Extra{Lookup: &resolve.OpenAlexAuthors{OpenAlex: resolve.OpenAlex{Fetcher: f, BaseURL: srv.URL}}}}}
	}
	entry := refs.Parse("[1] Ana Alvarez, Bo Kane. Grounded drafting in practice. ICLR, 2022.", "x")[0]
	rec := Recordings{Dir: t.TempDir()}
	for _, c := range []struct {
		name   string
		rec    Recordings
		record bool
		want   int
	}{{"recording", rec, true, 1}, {"replay", rec, false, 1}, {"not recorded", Recordings{Dir: t.TempDir()}, false, 0}} {
		o := UseOpenAlexRecordings(both(), c.rec, c.record)
		if _, kept := o.Lookups[0].(*resolve.Extra).Lookup.(*resolve.ArXivSearch); !kept {
			t.Fatalf("%s: the arXiv search was replaced", c.name)
		}
		works, _, err := o.Lookups[1].Find(context.Background(), entry)
		if (err != nil) != (c.want == 0) || len(works) != c.want {
			t.Errorf("%s: %v, %v", c.name, works, err)
		}
	}
}

// A recording run is sent with the key that raises the allowance, and what it
// keeps does not hold it.
func TestARecordingRunUsesTheKey(t *testing.T) {
	const key = "bench-key-for-this-test"
	t.Setenv("OPENALEX_API_KEY", key)
	sent := ""
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sent = r.Header.Get("Authorization")
		_, _ = io.WriteString(w, `{"id":"https://openalex.org/W1","title":"Grounded drafting"}`)
	}))
	defer srv.Close()
	dir := t.TempDir()
	o := LiveOptions(t.TempDir(), srv.Client())
	live := o.Lookups[3].(*resolve.OpenAlex)
	live.BaseURL = srv.URL
	works, _, err := UseOpenAlexRecordings(o, Recordings{Dir: dir}, true).Lookups[3].Find(context.Background(), refs.Reference{DOI: "10.1234/grounded"})
	if err != nil || len(works) != 1 || sent != "Bearer "+key {
		t.Fatalf("works %v, err %v, sent %q", works, err, sent)
	}
	kept := 0
	err = filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		kept++
		body, err := os.ReadFile(path)
		if strings.Contains(path+string(body), key) {
			t.Errorf("%s holds the key", path)
		}
		return err
	})
	if err != nil || kept != 1 {
		t.Errorf("%d answers kept, %v", kept, err)
	}
}
