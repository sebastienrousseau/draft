// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package validate

import (
	"maps"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/sebastienrousseau/draft/claims"
	"github.com/sebastienrousseau/draft/provenance"
)

// Baselines checks that a comparison in the article is stated against what
// the source compared it with, and in the source's units.
//
//   - A sentence that makes a comparison and states a number from a
//     comparative claim must name that claim's baseline: the phrase after
//     "than", "over", "versus", "relative to", "compared with" or
//     "against" in the claim. One shared word is enough, so "the baseline"
//     for "the dense baseline" passes; "GPT-4" for it does not.
//   - A difference of two percentages is in points. The article writing
//     "3.7%" where the source has 45.2% against 41.5%, or says "3.7
//     points", turns an absolute gain into a relative one. A percentage any
//     claim states as a percentage is left alone.
//
// The 2026-12-07 article did both. Findings are warnings, and errors under
// Options.StrictNumbers, since both are a number stated wrongly.
func Baselines(article string, records []claims.Record) []string {
	return baselines(newAttribution(article, records))
}

func baselines(att *attribution) []string {
	return append(missingBaselines(att), percentagePoints(att.article, att.records)...)
}

func missingBaselines(att *attribution) []string {
	// Only a claim that makes a comparison has a baseline to drop. Each is
	// read once here, not again for every sentence.
	byID := map[string]comparison{}
	for _, rec := range att.records {
		if c, ok := comparisonOf(rec.Claim); ok {
			byID[provenance.ClaimID(rec)] = c
		}
	}
	if len(byID) == 0 {
		return nil
	}
	var warnings []string
	prev := ""
	for _, s := range att.get().Sentences {
		before := prev
		prev = s.Text
		if !comparativeCue.MatchString(s.Text) {
			continue
		}
		// The baseline may be named in the sentence before: "The paper
		// compares Router-S with the dense baseline. It uses 5x fewer FLOPs."
		context := baselineTokens(before + " " + s.Text)
		if base, ok := droppedBaseline(s, context, byID); ok {
			warnings = append(warnings, "comparison stated without the source's baseline \""+base+"\": \""+snippet(s.Text, 90)+"\"")
		}
	}
	return warnings
}

// droppedBaseline returns the baseline of the first claim whose comparative
// number the sentence states while it, and the sentence before, name none
// of that baseline.
func droppedBaseline(s provenance.Sentence, context map[string]bool, byID map[string]comparison) (string, bool) {
	stated := claims.Numbers(s.Text)
	for _, id := range s.Claims {
		c, ok := byID[id]
		if ok && sharesNumber(c.nums, stated) && disjoint(baselineTokens(c.base), context) {
			return c.base, true
		}
	}
	return "", false
}

// comparison is what a claim compares against, in the claim's words, and
// the numbers of the clause that makes the comparison.
type comparison struct {
	base string
	nums map[string]bool
}

// comparisonOf reads a claim's first comparison. Only the clause just before
// the marker carries the compared numbers: in "achieves a 97.1% acceptance
// rate, reducing rejections by 67.0% compared to HHO-GA", 97.1% is a rate
// and 67.0% the comparison.
func comparisonOf(claim string) (comparison, bool) {
	for _, at := range markerSpans(claim) {
		if base := baselinePhrase(claim[at[1]:]); base != "" {
			return comparison{base: base, nums: claims.Numbers(clauseBefore(claim, at[0]))}, true
		}
	}
	return comparison{}, false
}

// markerSpans are the comparison markers in a claim, each as the start of
// the marker and the start of the phrase after it, in order.
func markerSpans(claim string) [][2]int {
	var spans [][2]int
	for _, m := range comparisonMarker.FindAllStringIndex(claim, -1) {
		spans = append(spans, [2]int{m[0], m[1]})
	}
	for _, m := range overMarker.FindAllStringSubmatchIndex(claim, -1) {
		spans = append(spans, [2]int{m[2], m[3]})
	}
	slices.SortFunc(spans, func(a, b [2]int) int { return a[0] - b[0] })
	return spans
}

// baselinePhrase is the phrase a marker opens, up to where the comparison
// ends, or "" when it names nothing: only stop words, a quantity ("more
// than 40") or a span of time ("over time").
func baselinePhrase(rest string) string {
	if end := baselineEnd.FindStringIndex(rest); end != nil {
		rest = rest[:end[0]]
	}
	phrase := strings.TrimSpace(rest)
	first := firstContent(baselineWord.FindAllString(strings.ToLower(phrase), -1))
	if first == "" || !startsWithLetter(phrase) || notABaseline[first] {
		return ""
	}
	return phrase
}

// clauseBefore is the text from the last clause break before end up to end.
func clauseBefore(claim string, end int) string {
	return claim[strings.LastIndexAny(claim[:end], ",;:(")+1 : end]
}

var (
	// comparativeCue is a sentence that compares: a comparison word, a
	// comparative adjective, or a change verb. A sentence with none states a
	// number without setting it against anything.
	comparativeCue = regexp.MustCompile(`(?i)\b(?:than|versus|vs|over|relative|compared|against|fewer|more|less|higher|lower|better|worse|faster|slower|smaller|larger|gains?|gained|improve[ds]?|improvement|reduc\w*|increase[ds]?|decrease[ds]?|outperform\w*|beats?)\b`)
	// comparisonMarker opens a claim's baseline.
	comparisonMarker = regexp.MustCompile(`(?i)\b(?:than|versus|vs\.?|relative to|compared (?:with|to)|against)\s+`)
	// overMarker is "over" as a comparison, which needs a gain word up to
	// three words before it: "a 3.7-point gain over", "lower variance over".
	// Alone, "over" is as often a range ("runs over the field") or a span of
	// time. Group 1 is the "over" itself.
	overMarker = regexp.MustCompile(`(?i)\b(?:improve\w*|gains?|advantages?|speed-?ups?|increase\w*|reduc\w*|leads?|edges?|lifts?|uplifts?|margins?|points?|rose|rises?|fell|falls?|better|faster|slower|higher|lower|fewer|more|less|outperform\w*)\b(?:\s+[^\s,;.]+){0,3}?\s+(over\s+)`)
	// baselineEnd closes it: punctuation, a sentence stop, or a word that
	// starts what the comparison was measured on rather than against.
	baselineEnd = regexp.MustCompile(`(?i)[,;:()]|\.(?:\s|$)|\s(?:on|in|at|across|for|while|when|which|using|with|by|and|but|under|during)\s`)
	// notABaseline are phrases after a marker that are a span of time, not
	// something compared with.
	notABaseline = map[string]bool{"time": true, "years": true, "months": true, "weeks": true, "days": true, "period": true, "course": true, "decade": true, "last": true, "past": true, "next": true}
	baselineWord = regexp.MustCompile(`[\p{L}\p{N}][\p{L}\p{N}-]*`)
	baselineStop = map[string]bool{"the": true, "a": true, "an": true, "of": true, "its": true, "their": true, "our": true, "this": true, "that": true, "these": true, "those": true}
)

func startsWithLetter(s string) bool {
	m := baselineWord.FindString(s)
	return m != "" && (m[0] < '0' || m[0] > '9')
}

func firstContent(words []string) string {
	for _, w := range words {
		if !baselineStop[w] {
			return w
		}
	}
	return ""
}

// baselineTokens are the words that identify a baseline, lower-cased and
// singular, so "the dense baselines" and "the dense baseline" agree.
func baselineTokens(s string) map[string]bool {
	out := map[string]bool{}
	for _, w := range baselineWord.FindAllString(strings.ToLower(s), -1) {
		if !baselineStop[w] {
			out[strings.TrimSuffix(w, "s")] = true
		}
	}
	return out
}

var (
	percentPat = regexp.MustCompile(`(?i)([0-9]+(?:\.[0-9]+)?)\s?(?:%|percent\b|per cent\b)`)
	pointsPat  = regexp.MustCompile(`(?i)([0-9]+(?:\.[0-9]+)?)(?:\s|-)*(?:percentage(?:\s|-)+)?(?:points?|pp|pts?)\b`)
)

func percentagePoints(article string, records []claims.Record) []string {
	grounded, points := percentKinds(records)
	if len(points) == 0 {
		return nil // no claim gives a difference in points to misstate
	}
	var warnings []string
	seen := map[float64]bool{}
	for _, m := range percentPat.FindAllStringSubmatch(article, -1) {
		v, _ := strconv.ParseFloat(m[1], 64)
		if grounded[v] || !points[v] || seen[v] {
			continue
		}
		seen[v] = true
		warnings = append(warnings, "a difference of two percentages is in points: write "+m[1]+" points (percentage points), not \""+m[0]+"\"")
	}
	return warnings
}

// percentKinds splits the claims' figures into percentages they state and
// differences in points: stated as points, or the gap between two
// percentages one text gives.
func percentKinds(records []claims.Record) (grounded, points map[float64]bool) {
	grounded, points = map[float64]bool{}, map[float64]bool{}
	for _, rec := range records {
		text := rec.Claim + "\n" + rec.SourceQuote
		maps.Copy(grounded, valuesOf(percentPat, text))
		maps.Copy(points, valuesOf(pointsPat, text))
		maps.Copy(points, percentDifferences(rec.Claim))
		maps.Copy(points, percentDifferences(rec.SourceQuote))
	}
	return grounded, points
}

func valuesOf(pat *regexp.Regexp, text string) map[float64]bool {
	out := map[float64]bool{}
	for _, m := range pat.FindAllStringSubmatch(text, -1) {
		v, _ := strconv.ParseFloat(m[1], 64)
		out[v] = true
	}
	return out
}

// percentDifferences returns the gaps between the percentages a text
// states, each rounded to the finer of its two operands' decimal places:
// 45.2% and 41.5% give 3.7, and 10% and 7.25% give 2.75.
func percentDifferences(text string) map[float64]bool {
	ms := percentPat.FindAllStringSubmatch(text, -1)
	out := map[float64]bool{}
	for i := range ms {
		for j := i + 1; j < len(ms); j++ {
			if d := difference(ms[i][1], ms[j][1]); d != 0 {
				out[d] = true
			}
		}
	}
	return out
}

func difference(a, b string) float64 {
	x, _ := strconv.ParseFloat(a, 64)
	y, _ := strconv.ParseFloat(b, 64)
	scale := math.Pow(10, float64(max(decimals(a), decimals(b))))
	return math.Round(math.Abs(x-y)*scale) / scale
}

func decimals(n string) int {
	if _, frac, ok := strings.Cut(n, "."); ok {
		return len(frac)
	}
	return 0
}
