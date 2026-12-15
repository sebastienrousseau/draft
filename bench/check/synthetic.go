// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package check

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	nativecheck "github.com/sebastienrousseau/draft/check"
	"github.com/sebastienrousseau/draft/refs"
	"github.com/sebastienrousseau/draft/refs/resolve"
)

const authoredWorks = 500
const authoredPrefix = "10.1234/draftbench-real-"

// Synthetic constructs the plan's 500 known and 500 invented works, adds 100
// metadata errors and three support categories. All text is authored here.
// This measures checker contracts against a private fixture registry, never
// existence in the real DOI system or accuracy on outside publications.
func Synthetic() []Case {
	var out []Case
	for i := 0; i < authoredWorks; i++ {
		for _, fake := range []bool{false, true} {
			doi := authoredPrefix + strconv.Itoa(i)
			label := "known"
			if fake {
				doi = "10.1234/draftbench-absent-" + strconv.Itoa(i)
				label = "invented"
			}
			id := fmt.Sprintf("%s-%03d", label, i)
			reference := fmt.Sprintf("Smith. Authored benchmark result number %d. 2025. doi:%s", i, doi)
			c := Case{ID: id + "/fabrication", Task: Fabrication, Source: "synthetic@2", Stratum: label, Reference: reference, Fabricated: fake}
			out = append(out, c)
			c.ID = id + "/reference_error"
			c.Task = ReferenceError
			out = append(out, expected(c, fake))
		}
	}
	for i := 0; i < 100; i++ {
		c := Case{ID: fmt.Sprintf("mismatch-%03d", i), Task: ReferenceError, Source: "synthetic@2", Stratum: "metadata-mismatch", Reference: fmt.Sprintf("Jones. An unrelated fictional document about lunar gardens. 2015. doi:%s%d", authoredPrefix, i)}
		out = append(out, expected(c, true))
	}
	context := "The router used 7 tokens. This observation concerns one router only."
	for label, claim := range map[string]string{"attributable": "The router used 7 tokens.", "contradictory": "The router used 9 tokens.", "extrapolatory": "Every router uses 7 tokens."} {
		out = append(out, Case{ID: label, Task: ContextSupport, Source: "synthetic@2", Support: label, Manuscript: claim, Evidence: context})
	}
	return out
}

// SyntheticOptions uses independently constructed registry metadata. Neither
// lookup nor DOI existence receives a Case, its labels or source strata.
func SyntheticOptions() nativecheck.Options {
	return nativecheck.Options{Lookups: []resolve.Lookup{authoredRegistry{}}, Supporter: VerbatimProposer{}, DOIExists: func(_ context.Context, doi string) (bool, error) { _, ok := authoredWork(doi); return ok, nil }}
}

type authoredRegistry struct{}

// Name identifies the private fixture registry.
func (authoredRegistry) Name() string { return "authored-registry/v2" }

// Find supplies authored metadata independently of the benchmark gold.
func (authoredRegistry) Find(_ context.Context, r refs.Reference) ([]resolve.Work, []byte, error) {
	work, ok := authoredWork(r.DOI)
	if !ok {
		return nil, nil, nil
	}
	return []resolve.Work{work}, []byte("authored registry metadata, not real-world evidence"), nil
}
func authoredWork(doi string) (resolve.Work, bool) {
	if !strings.HasPrefix(doi, authoredPrefix) {
		return resolve.Work{}, false
	}
	index, err := strconv.Atoi(strings.TrimPrefix(doi, authoredPrefix))
	if err != nil || index < 0 || index >= authoredWorks {
		return resolve.Work{}, false
	}
	return resolve.Work{DOI: doi, Title: fmt.Sprintf("Authored benchmark result number %d", index), Authors: []string{"Smith"}, Year: 2025}, true
}
