// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package validate

import (
	"math"
	"strings"
	"testing"

	"github.com/sebastienrousseau/draft/claims"
)

// The claims behind the 2026-12-24 article, which said nearly two-thirds of
// alerts were checked by hand. The paper checked every one.
var alertClaims = []claims.Record{
	{Claim: "Each candidate alert is manually verified before being counted in the results.", SourceQuote: "Each candidate alert is then manually verified before being counted in the results below."},
	{Claim: "81 of 119 servers (68.1%) implement delegated authorization.", SourceQuote: "81 of 119 servers (68.1%) implement delegated authorization"},
}

func figureWarnings(t *testing.T, article string, records []claims.Record, opts Options) []string {
	t.Helper()
	errs, warnings := FaithfulnessWithOptions(article, records, opts)
	for _, e := range errs {
		if strings.Contains(e, "about the same thing") {
			t.Errorf("a figure warning blocked the save: %q", e)
		}
	}
	var out []string
	for _, w := range warnings {
		if strings.HasPrefix(w, "no claim about the same thing states ") {
			out = append(out, strings.TrimPrefix(w, "no claim about the same thing states "))
		}
	}
	return out
}

func TestAFigureOnAnotherSubjectWarnsWithItsSentence(t *testing.T) {
	const sentence = " of flagged instances required manual verification before confirmation."
	for figure, want := range map[string]string{
		"Nearly two-thirds": `"two-thirds"`,
		"Some 68.1%":        `68.1`,
		"Some 81":           `81`,
		"About one in five": `"one in five"`,
	} {
		got := figureWarnings(t, figure+sentence, alertClaims, Options{StrictNumbers: true})
		if len(got) != 1 || got[0] != want+`: "`+figure+sentence+`"` {
			t.Errorf("%s: warnings = %q", figure, got)
		}
	}
}

func TestAFigureOnItsOwnSubjectIsQuiet(t *testing.T) {
	for _, article := range []string{
		"Nearly two-thirds of servers implement delegated authorization.",
		"Delegated authorization is used by 68.1% of servers.",
		// A number in no claim is the other check's to report.
		"Some 44% of flagged instances required manual verification.",
		"In 2024 the authors verified each candidate alert.",
		"Under RFC 119 and 81, FIPS 119, S81 and ML-KEM-119, the 81st case [119] stands (81).",
		"The preprint is 2611.19536v1.",
		"The second half of the work took a quarter of a century.",
		"A third party checked them.",
		"Servers: 68.1%.",
		"It was 68.1%.",
	} {
		if got := figureWarnings(t, article, alertClaims, Options{}); len(got) != 0 {
			t.Errorf("%q warned: %q", article, got)
		}
	}
}

func TestOneSharedWordIsNotTheSameSubject(t *testing.T) {
	if got := figureWarnings(t, "Flaws hit 68.1% of servers overnight.", alertClaims, Options{}); len(got) != 1 {
		t.Errorf("warnings = %q", got)
	}
}

func TestTwoSharedWordsAreTheSameSubject(t *testing.T) {
	if got := figureWarnings(t, "Delegated authorization arrived with 68.1% of products.", alertClaims, Options{}); len(got) != 0 {
		t.Errorf("warnings = %q", got)
	}
}

func TestAYearIsNotMisplaced(t *testing.T) {
	recs := []claims.Record{{Claim: "The survey opened in 2024 with 350 banks.", SourceQuote: "The survey opened in 2024 with 350 banks"}}
	got := figureWarnings(t, "Some 350 flagged instances were real in 2024.", recs, Options{})
	if len(got) != 1 || !strings.HasPrefix(got[0], "350: ") {
		t.Errorf("warnings = %q", got)
	}
}

func TestADerivedFigureIsNotMisplaced(t *testing.T) {
	const article = "Some 81 flagged instances stand."
	if got := figureWarnings(t, article, alertClaims, Options{Derived: []string{"81"}}); len(got) != 0 {
		t.Errorf("a computed figure warned: %q", got)
	}
}

func TestTheLeadIsReadThoughItIsHTML(t *testing.T) {
	article := `<p class="post-lead-tldr"><strong>TL;DR.</strong> Two-thirds of flagged instances were real.</p>`
	if got := figureWarnings(t, article, alertClaims, Options{}); len(got) != 1 {
		t.Errorf("warnings = %q", got)
	}
}

func TestAFigureTheReaderHasMetIsJudgedWhereItWasStated(t *testing.T) {
	const stated = "Delegated authorization is used by 68.1% of servers, two-thirds of all servers with authorization. "
	for article, want := range map[string]int{
		stated + "Remember 68.1% and two-thirds of everything.":                         0,
		stated + "This matters. Remember the 68.1% figure.":                             0,
		stated + "This matters. Remember 68.1% and the 81 of them.":                     1,
		stated + "This matters. Some 68.1% of flagged instances were real.":             1,
		"Two-thirds of 81 flagged instances stand.":                                     1,
		stated + "This matters. Two-thirds of flagged instances were real.":             1,
		"Remember the 68.1% figure.":                                                    1,
		"Some 81 flagged instances stand. It matters. Some 81 flagged instances stand.": 1,
	} {
		if got := figureWarnings(t, article, alertClaims, Options{}); len(got) != want {
			t.Errorf("%q: %d warnings, want %d: %q", article, len(got), want, got)
		}
	}
}

func TestFiguresInOneSentenceAreListedInOrder(t *testing.T) {
	got := figureWarnings(t, "Some 81 or 119 flagged instances, two-thirds, stand.", alertClaims, Options{})
	if len(got) != 1 || !strings.HasPrefix(got[0], `"two-thirds", 119, 81: `) {
		t.Errorf("warnings = %q", got)
	}
}

func TestWordFractionsAreReadAsValues(t *testing.T) {
	for text, want := range map[string]float64{
		"two-thirds": 2. / 3, "Three quarters": .75, "one-third": 1. / 3, "a quarter of": .25,
		"one tenth of": .1, "half of": .5, "Half the": .5, "one in five": .2, "nine out of ten": .9,
		"three in every four": .75, "two halves": 0, "five in four": 0, "a third": 0,
		"the other half of": 0, "latter half of": 0, "a quarter of an hour": 0, "half the year": 0,
	} {
		got, rest := wordFractions("x " + text + " x")
		if text == "two-thirds" && rest != "x   x" {
			t.Errorf("the text without its fraction is %q", rest)
		}
		if want == 0 {
			if len(got) != 0 {
				t.Errorf("%q read as %v", text, got)
			}
			continue
		}
		if len(got) != 1 || got[0].text != text || math.Abs(got[0].value-want) > 1e-9 {
			t.Errorf("%q read as %v, want %v", text, got, want)
		}
	}
}

func TestEveryPartWordIsReadAsAFraction(t *testing.T) {
	for _, part := range []string{"thirds", "quarters", "fourths", "fifths", "sixths", "sevenths", "eighths", "ninths", "tenths"} {
		if got, _ := wordFractions("TWO " + strings.ToUpper(part)); len(got) != 1 {
			t.Errorf("two %s read as %v", part, got)
		}
	}
}

func TestSharesAreReadFromEveryFormAClaimUses(t *testing.T) {
	for text, want := range map[string]float64{
		"68.1% of servers": .681, "81 of 119 servers": 81. / 119, "2/3 of them": 2. / 3,
		"1,500 out of 3,000": .5, "9 of the 10 banks": .9, "40 of all 50": .8, "an F1 of 0.82": .82,
	} {
		if got := sharesIn(text); len(got) != 1 || math.Abs(got[0]-want) > 1e-9 {
			t.Errorf("sharesIn(%q) = %v, want %v", text, got, want)
		}
	}
}

func TestAClaimsOwnFractionHoldsTheFigure(t *testing.T) {
	recs := []claims.Record{{Claim: "A third of banks replaced their gateway.", SourceQuote: "a third of banks replaced their gateway"}}
	if got := figureWarnings(t, "One-third of banks replaced the gateway.", recs, Options{}); len(got) != 0 {
		t.Errorf("warnings = %q", got)
	}
	if got := figureWarnings(t, "One-third of customers left.", recs, Options{}); len(got) != 1 {
		t.Errorf("the shared fraction made two subjects one: %q", got)
	}
}

func TestNoLedgerHasNothingToMisplace(t *testing.T) {
	if got := figureWarnings(t, "Two-thirds of 81 flagged instances stand.", nil, Options{}); len(got) != 0 {
		t.Errorf("warnings = %q", got)
	}
}

func TestShareToleranceIsInclusiveAndBothWays(t *testing.T) {
	for share, want := range map[float64]bool{shareTolerance: true, -shareTolerance: true, 0.03: false, -0.03: false} {
		if hasShare([]float64{share}, 0) != want {
			t.Errorf("a share %v away: want %v", share, want)
		}
	}
}
