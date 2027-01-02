// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package check

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/sebastienrousseau/draft/refs"
	"github.com/sebastienrousseau/draft/refs/resolve"
)

// What a venue's own list says is worded as the venue's, with its page.
func TestAVenuesOwnListIsQuoted(t *testing.T) {
	for want, h := range map[string]resolve.Holding{
		"NeurIPS does not list a paper with the entry's title for 2021 | https://n.example: 2334 papers": {Journal: "NeurIPS", Year: 2021, Works: 2334, Page: "https://n.example", Conference: true},
		"ICML was at volume 119 in 2020, not at the entry's | https://p.example":                         {Journal: "ICML", Year: 2020, Volume: 119, VolumeYear: 2020, Page: "https://p.example", Conference: true},
	} {
		if f := notInJournal(&h); f.Reason+" | "+f.Evidence != want || f.Code != RefNotInJournal || f.Severity != Warn {
			t.Errorf("%+v, want %s", f, want)
		}
	}
}

// Crossref is asked only when the venue has no list of its own, and neither is
// asked about an entry with an identifier.
func TestTheVenueIsAskedBeforeCrossref(t *testing.T) {
	work := tidesWork("arXiv", "")
	for _, c := range []struct {
		name     string
		id       bool
		works    []resolve.Work
		known    bool
		missing  bool
		err      error
		crossref int
		findings int
	}{
		{name: "found, not on the list", works: []resolve.Work{work}, known: true, missing: true, findings: 1},
		{name: "found, on the list", works: []resolve.Work{work}, known: true},
		{name: "found, no list", works: []resolve.Work{work}, crossref: 1},
		{name: "found, the list unreadable", works: []resolve.Work{work}, err: errors.New("offline"), crossref: 1},
		{name: "unknown, not on the list", known: true, missing: true, findings: 1},
		{name: "unknown, on the list", known: true},
		{name: "unknown, no list", crossref: 1},
		{name: "with an identifier", id: true},
	} {
		ref := tidesEntry("ICML. 2022")
		if !c.id {
			ref.ArXiv = ""
		}
		ref.Label = "1"
		asked, contents := 0, 0
		rep := Check(context.Background(), "m", "A cited work [1].", Options{Bib: []refs.Reference{ref}, Lookups: []resolve.Lookup{holds(c.works)},
			MissingFrom: func(context.Context, refs.Reference) (*resolve.Holding, error) { asked++; return nil, nil },
			Contents: func(context.Context, refs.Reference) (*resolve.Holding, bool, error) {
				contents++
				if c.missing {
					return &resolve.Holding{Journal: "ICML", Year: 2022, Works: 1200, Page: "https://p.example"}, c.known, c.err
				}
				return nil, c.known, c.err
			}})
		n := 0
		for _, f := range rep.Findings {
			if f.Code == RefNotInJournal {
				n++
			}
		}
		if asked != c.crossref || n != c.findings || (contents == 0) != c.id {
			t.Errorf("%s: Crossref asked %d times, the venue %d, %d findings", c.name, asked, contents, n)
		}
	}
}

func TestAnEntryThatArXivLacks(t *testing.T) {
	arxiv := named{name: "arxiv"}
	for _, c := range []struct {
		name    string
		after   string
		lookups []resolve.Lookup
		want    bool
	}{
		{"arXiv lacks it", "arXiv. 2022", []resolve.Lookup{arxiv}, true},
		{"it names a journal", "Journal of Tides. 2022", []resolve.Lookup{arxiv}, false},
		{"arXiv was not asked", "arXiv. 2022", []resolve.Lookup{named{name: "crossref"}}, false},
		{"arXiv did not answer", "arXiv. 2022", []resolve.Lookup{named{name: "arxiv", err: errors.New("offline")}}, false},
	} {
		ref := tidesEntry(c.after)
		ref.ArXiv, ref.Label = "", "1"
		rep := Check(context.Background(), "m", "A cited work [1].", Options{Bib: []refs.Reference{ref}, Lookups: c.lookups})
		got := false
		for _, f := range rep.Findings {
			got = got || f.Code == RefNotInJournal && strings.HasPrefix(f.Reason, "arXiv, where")
		}
		if got != c.want {
			t.Errorf("%s: %+v", c.name, rep.Findings)
		}
	}
}
