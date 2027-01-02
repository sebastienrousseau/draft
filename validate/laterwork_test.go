// SPDX-FileCopyrightText: 2027 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package validate

import (
	"strings"
	"testing"
)

// With --discover, a work that cites the seed comes later; the article must
// never claim the seed built on, extended or beat it (plan item P2.23).
func TestAWorkThatCitesTheSourceIsNotItsBasis(t *testing.T) {
	names := map[string][]string{
		"seed.pdf":        {"Alpha", "Smith"},
		"discovered r001": {"Beta", "Jones"},
		"undated.pdf":     {"Gamma", "Ng"},
		"sameyear.pdf":    {"Delta", "Chen"},
	}
	years := map[string]int{
		"seed.pdf":        2024,
		"discovered r001": 2026,
		"sameyear.pdf":    2024,
	}
	bad := []string{
		"# Title\n\nAlpha builds on Beta to reduce latency.",
		"# Title\n\nSmith (2024) extends Jones by adding caching.",
		"# Title\n\nAlpha beats Beta on the test set.",
		"# Title\n\nAlpha is based on Beta.",
		"# Title\n\nAlpha was derived from Beta by researchers.",
		"# Title\n\nBeta was extended by Alpha in a trial.",
	}
	for _, article := range bad {
		errs := laterWorkBasis(article, names, years)
		if len(errs) != 1 || !strings.Contains(errs[0], "seed.pdf (2024)") || !strings.Contains(errs[0], "discovered r001 (2026)") {
			t.Errorf("%q: errs = %v, want inverted-year error", article, errs)
		}
	}
	ok := []string{
		"# Title\n\nBeta builds on Alpha to reduce latency.",
		"# Title\n\nAlpha and Beta both study caching.",
		"# Title\n\nAlpha was extended by Beta in a trial.",
		"# Title\n\nAlpha was later outperformed on every task by Beta.",
		"# Title\n\nAlpha was improved upon by Beta.",
		"# Title\n\nAlpha extends Delta in the same year.",
		"# Title\n\nGamma builds on Beta without a recorded year.",
		"# Title\n\nAlpha builds on Gamma without a recorded year.",
	}
	for _, article := range ok {
		if errs := laterWorkBasis(article, names, years); len(errs) != 0 {
			t.Errorf("%q: unexpected errs = %v", article, errs)
		}
	}
	if errs := laterWorkBasis("# T\n\nAlpha builds on Beta.", map[string][]string{"seed.pdf": {"Alpha"}}, years); len(errs) != 0 {
		t.Errorf("single named source: %v", errs)
	}
	if errs := laterWorkBasis("# T\n\nAlpha builds on Beta.", names, map[string]int{"seed.pdf": 2024}); len(errs) != 0 {
		t.Errorf("single dated source: %v", errs)
	}
}
