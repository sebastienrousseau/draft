// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package resolve

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/sebastienrousseau/draft/refs"
)

func TestPubMedID(t *testing.T) {
	for link, want := range map[string]string{
		"https://pubmed.ncbi.nlm.nih.gov/10811908/":                 "pmid:10811908",
		"https://pmc.ncbi.nlm.nih.gov/articles/PMC4981194/":         "pmcid:PMC4981194",
		"https://www.ncbi.nlm.nih.gov/pmc/articles/PMC4981194":      "pmcid:PMC4981194",
		"https://biophysjournal.example/articles/PMC9876543/":       "",
		"https://pubmed.ncbi.nlm.nih.gov/?term=marsh":               "",
		"https://example.org/?u=https://pubmed.ncbi.nlm.nih.gov/12": "",
	} {
		if got := PubMedID(ref("[Tides and marshes of two coasts](" + link + ")")); got != want {
			t.Errorf("%s: %q, want %q", link, got, want)
		}
	}
}

func TestOpenAlexFindsAWorkByItsPubMedNumber(t *testing.T) {
	const work = `{"display_name":"Comparing the tidal landscapes of coastal marshes","id":"https://openalex.org/W1"}`
	var asked []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked = append(asked, r.URL.Path)
		switch r.URL.Path {
		case "/works/pmid:12":
			_, _ = io.WriteString(w, work)
		case "/works/pmid:13":
			_, _ = io.WriteString(w, "not json")
		case "/works":
			_, _ = io.WriteString(w, `{"results":[]}`)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(srv.Close)
	o := &OpenAlex{Fetcher: fetcher(nil), BaseURL: srv.URL}
	entry := func(title, id string) string {
		return "[" + title + "](https://pubmed.ncbi.nlm.nih.gov/" + id + "/)"
	}

	for title, want := range map[string]struct {
		match bool
		diff  string
	}{
		"Comparing the tidal landscapes of coastal marshes":  {match: true},
		"Comparing the energy landscapes of coastal marshes": {match: true, diff: `the record's title is "Comparing the tidal landscapes of coastal marshes"`},
		"Quantum strategies for macromolecular simulation":   {},
		"Comparing the tidal landscapes ... - PMC":           {match: true},
		"The tidal landscapes - PMC":                         {match: true},
	} {
		e := ref(entry(title, "12"))
		works, _, err := o.Find(context.Background(), e)
		if err != nil || len(works) != 1 || !SameID(e, works[0]) {
			t.Fatalf("%s: %+v, %v", title, works, err)
		}
		if got := Match(e, works[0]); got != want.match {
			t.Errorf("%s: match %v", title, got)
		}
		if got := strings.Join(Differences(e, works[0]), "; "); want.match && got != want.diff {
			t.Errorf("%s: differences %q", title, got)
		}
	}
	if _, _, err := o.Find(context.Background(), ref(entry("Tides and marshes of two coasts", "13"))); err == nil {
		t.Error("an answer that is not JSON is no error")
	}

	// A number OpenAlex does not have is no proof, so the title is searched.
	asked = nil
	if works, _, err := o.Find(context.Background(), ref(entry("Tides and marshes of two coasts", "14"))); len(works) != 0 || err != nil {
		t.Errorf("%+v, %v", works, err)
	}
	if got := strings.Join(asked, " "); got != "/works/pmid:14 /works" {
		t.Errorf("asked %q", got)
	}
}

// A page's title is often cut short; with the entry's own identifier it is
// still the work.
func TestATitleCutShortAtItsIdentifier(t *testing.T) {
	w := Work{Title: "A note on tidal flow in shallow marshes: compact basins and long waves", Authors: []string{"Voss"}, Year: 2025, ArXiv: "2507.22661"}
	for title, want := range map[string]bool{"A note on tidal flow in shallow marshes": true, "A note on quantum flow in deep space": false} {
		if got := Match(ref("["+title+"](https://arxiv.org/abs/2507.22661)"), w); got != want {
			t.Errorf("%s: %v", title, got)
		}
	}
}

// The share of a title that is enough differs between a title cut short, any
// identifier, and one only partly kept, a PubMed number.
func TestHowMuchOfATitleIsEnoughAtALink(t *testing.T) {
	const twenty = "alder birch cedar daisy elder fescue gorse hazel iris juniper kelp larch maple nettle olive poplar quince rowan sorrel thyme"
	first := func(n int) string { return strings.Join(strings.Fields(twenty)[:n], " ") }
	for _, c := range []struct {
		name, title, record, pubmed string
		want                        bool
	}{
		{"17 of its 20 words in the record's", twenty, first(17) + " walrus", "", true},
		{"16 of them", twenty, first(16) + " walrus", "", false},
		{"12 of the record's 20, by PubMed number", first(12) + " walrus otter heron", twenty, "pmid:7", true},
		{"11 of them", first(11) + " walrus otter heron", twenty, "pmid:7", false},
		{"12 of them, by another identifier", first(12) + " walrus otter heron", twenty, "", false},
	} {
		if got := atItsLink(refs.Reference{Title: c.title, Raw: c.title}, Work{Title: c.record, PubMed: c.pubmed}); got != c.want {
			t.Errorf("%s: %v", c.name, got)
		}
	}
}
