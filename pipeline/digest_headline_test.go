// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"strings"
	"testing"

	"github.com/sebastienrousseau/draft/claims"
)

// F144: three sections with a "95% confidence interval" put it above the main
// result.
func TestHowSureAFindingIsIsNotItsHeadline(t *testing.T) {
	var recs []claims.Record
	for _, sec := range []string{"p.pdf section 1", "p.pdf section 2", "p.pdf section 3"} {
		recs = append(recs, claims.Record{Section: sec, SourceQuote: "Bars are 95% confidence intervals, 0.90 to 0.95, on 97 servers (p < 0.001) since 2024."})
	}
	got := headlineFiguresBySource(recs)[sourceOf(recs[0].Section)]
	if got["95"] || got["2024"] || got["0.001"] || !got["97"] || !got["0.95"] {
		t.Errorf("headlines = %v, want 97 and the bounds, and not how sure they are", got)
	}
	for quote, want := range map[string]string{
		"a confidence level of 95% over 12 runs": "12",
		"95% CI over 12 runs":                    "12",
		"accuracy reached 95% over 1,200 runs":   "95 1200",
	} {
		if got := strings.Join(headlineFigures(quote), " "); got != want {
			t.Errorf("headlineFigures(%q) = %q, want %q", quote, got, want)
		}
	}
}

// F144: any opening with a number of something was taken for a narrow setting.
func TestATrialsLengthIsNotANarrowScope(t *testing.T) {
	for opening, want := range map[string]bool{
		"In the four-week trial, 312 people took part": false,
		"In the two-stage design, loss was 3%":         false,
		"In the two-node cluster, loss was 3%":         true,
		"On the 4-server testbed, loss was 3%":         true,
		"In the worst-case run, loss was 3%":           true,
	} {
		if got := narrowScope.MatchString(opening); got != want {
			t.Errorf("narrowScope(%q) = %v, want %v", opening, got, want)
		}
	}
}
