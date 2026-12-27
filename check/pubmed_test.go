// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package check

import (
	"context"
	"testing"

	"github.com/sebastienrousseau/draft/refs"
	"github.com/sebastienrousseau/draft/refs/resolve"
)

type oneWork []resolve.Work

func (oneWork) Name() string { return "openalex" }
func (o oneWork) Find(context.Context, refs.Reference) ([]resolve.Work, []byte, error) {
	return o, nil, nil
}

// A link to PubMed is an identifier, though the entry gives no year.
func TestAnEntryWithAPubMedLink(t *testing.T) {
	const id = "pmid:12"
	list := refs.Parse("[1] [Quantum strategies for macromolecular simulation](https://pubmed.ncbi.nlm.nih.gov/12/)", "x")
	for _, c := range []struct {
		name  string
		works oneWork
		want  string
	}{
		{"another work", oneWork{{Title: "Salt marsh recovery after storms", PubMed: id}}, RefMismatch},
		{"the work", oneWork{{Title: "Quantum strategies for macromolecular simulation", PubMed: id}}, ""},
		{"no record", nil, RefUnverifiable},
	} {
		rep := Check(context.Background(), "x", "A cited work [1].", Options{Bib: list, Lookups: []resolve.Lookup{c.works}})
		got := ""
		if len(rep.Findings) == 1 {
			got = rep.Findings[0].Code
		}
		if got != c.want || len(rep.Findings) > 1 {
			t.Errorf("%s: %q, want %q (%+v)", c.name, got, c.want, rep.Findings)
		}
	}
}

func TestAVolumeAheadOfItsJournal(t *testing.T) {
	c := checkedRef{ref: refs.Parse("[1] Kane, B. (1999). Coastal tides. Ocean Letters, 24(1), 2-5.", "x")[0], res: resolve.Resolution{Status: resolve.NotFound},
		missing: &resolve.Holding{Journal: "Ocean Letters", Year: 1999, Volume: 10, VolumeYear: 2018}}
	f, _ := referenceFinding(c)
	if f.Code != RefNotInJournal || f.Severity != Warn || f.Reason != "the journal the entry names was still in a lower volume years later" || f.Evidence != "crossref: volume 10 of Ocean Letters is from 2018" {
		t.Errorf("%+v", f)
	}
}
