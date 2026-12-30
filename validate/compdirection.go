// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package validate

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/sebastienrousseau/draft/claims"
	"github.com/sebastienrousseau/draft/provenance"
)

// This rule refuses an article, so it reads only one shape: a value with a
// unit, a comparison word, "than", and a value with the same unit. Anything
// that makes either number something other than the measured value (a setting,
// a delta, the size of a model) leaves the sentence alone.
var (
	// comparedPat captures the first value, its unit, the words up to the
	// comparison, the comparison, the words after "than", the second value,
	// its unit and the word after it.
	comparedPat = regexp.MustCompile(`(?i)\b(\d+(?:\.\d+)?)\s?(%|ms\b|s\b)([^.;\d]{1,60}?)` +
		`(?:\d+(?:\.\d+)?\s?(?:%|times|x)\s+)?\b(higher|greater|larger|lower|smaller|better|worse|faster|slower)\s+than\b` +
		`([^.;\d]{0,60}?)(\d+(?:\.\d+)?)\s?(%|ms\b|s\b)\s*([a-z]*)`)

	compDenyPat = regexp.MustCompile(`(?i)\b(?:not|never|no|hardly|barely|neither|if|unless|would|should|could)\b`)

	// lowGood and highGood say which way "better" points for a percentage.
	lowGood  = regexp.MustCompile(`(?i)\b(?:failures?|errors?|faults?|drops?|loss(?:es)?|miss(?:es)?|reject\w*)\b`)
	highGood = regexp.MustCompile(`(?i)\b(?:accuracy|precision|recall|success\w*|scor\w+|f1|coverage|pass(?:es|ed)?|wins?|retention|throughput|availability|reliab\w+)\b`)

	// A measure named after a comma is another measure than the value's:
	// "with a 2.1% error, accuracy was higher than".
	newMeasure = regexp.MustCompile(`(?i),.*\b(?:accuracy|precision|recall|scores?|f1|rates?|errors?|loss|latency|throughput|shares?|coverage|costs?|runtime|time|delay|performance|memory|energy|quality)\b`)

	// valueNoun is a word that may follow a measured value. Any other, as in
	// "10% load" or "the 5% model", makes the number a setting or a name.
	valueNoun = regexp.MustCompile(`(?i)^(?:|accuracy|precision|recall|scores?|rates?|failures?|errors?|faults?|loss|latency|latencies|throughput|shares?|coverage|runtime|delay|success|median|mean|average|` +
		`is|was|are|were|remains?|remained|scored|ran|performed|reached|stayed|which|and|for|in|on|at|of|across|over|to|from|still|overall|respectively)$`)

	settingBefore = regexp.MustCompile(`(?i)\b(?:with|using|under|given|after|by|for|on|within)\s+(?:an?\s+|the\s+|only\s+)*$`)
	placeBefore   = regexp.MustCompile(`(?i)\b(?:at|in)\s+(?:an?\s+|the\s+)*$`)
	settingAfter  = regexp.MustCompile(`(?i)^[\s,]*(?:(?:at|with|under|for|in|on|when|using|after)\s*(?:an?\s+|the\s+)*)$`)
	notReference  = regexp.MustCompile(`(?i)\b(?:by|up|down|from|gains?|improvements?|increases?|reductions?|margin|within|over|while|whereas|although|though|but|and|because)\b`)
)

// twoValues is one sentence of that shape.
type twoValues struct {
	a, b       string // the two values as written
	unit, word string
	sentence   string
}

// comparisonDirections refuses a sentence that compares two figures of one
// claim the wrong way round (finding F93: a 28.7% failure rate called worse
// than 35.4%).
func comparisonDirections(article string, records []claims.Record) []string {
	if len(records) == 0 || !strings.Contains(strings.ToLower(article), " than ") {
		return nil
	}
	var errs []string
	for _, s := range provenance.Sentences(tagPat.ReplaceAllString(article, "")) {
		c, ok := readComparison(s)
		if ok && c.reversed() && claimHoldsBoth(c, records) {
			errs = append(errs, fmt.Sprintf("inverts a comparison (%s%s %s than %s%s): %q", c.a, c.unit, c.word, c.b, c.unit, snippet(s, 90)))
		}
	}
	return errs
}

func readComparison(s string) (twoValues, bool) {
	m := comparedPat.FindStringSubmatch(s)
	if m == nil || compDenyPat.MatchString(s) || !strings.EqualFold(m[2], m[7]) {
		return twoValues{}, false
	}
	before, _, _ := strings.Cut(s, m[0])
	if !isValue(before, m[3]) || !isReference(m[5], m[8]) {
		return twoValues{}, false
	}
	return twoValues{a: m[1], b: m[6], unit: strings.ToLower(m[2]), word: strings.ToLower(m[4]), sentence: s}, true
}

// isValue reports whether the first number is what was measured. With nothing
// between it and the comparison it is a delta: "28.7% higher than".
func isValue(before, between string) bool {
	words := strings.Fields(between)
	if len(words) == 0 || settingBefore.MatchString(before) || newMeasure.MatchString(between) {
		return false
	}
	next := firstWord(between)
	return valueNoun.MatchString(next) && (next != "of" || !placeBefore.MatchString(before))
}

// isReference reports whether the second number is what the first is compared
// with, and not a setting ("than at 50%", "than the 10% model") or a delta.
func isReference(after, tail string) bool {
	return !settingAfter.MatchString(after) && !notReference.MatchString(after) && valueNoun.MatchString(tail)
}

// firstWord is the word text starts with, or "" when a mark comes first.
func firstWord(text string) string {
	word := strings.ToLower(strings.Fields(text)[0])
	if strings.HasPrefix(text, ",") || strings.Trim(word, "abcdefghijklmnopqrstuvwxyz0123456789,") != "" {
		return ""
	}
	return strings.TrimSuffix(word, ",")
}

// reversed reports whether the comparison is false of its own two numbers.
func (c twoValues) reversed() bool {
	a, _ := strconv.ParseFloat(c.a, 64)
	b, _ := strconv.ParseFloat(c.b, 64)
	up, known := c.wantsMore()
	if up {
		return known && a < b
	}
	return known && a > b
}

// wantsMore reports whether the comparison word says the first value is the
// larger, and whether that can be told.
func (c twoValues) wantsMore() (up, known bool) {
	switch c.word {
	case "higher", "greater", "larger":
		return true, true
	case "lower", "smaller":
		return false, true
	case "faster", "slower":
		return c.word == "slower", c.unit != "%"
	}
	low, high := lowGood.MatchString(c.sentence), highGood.MatchString(c.sentence)
	if c.unit != "%" {
		low, high = true, false // less time is better
	}
	return (c.word == "better") == high, low != high
}

// claimHoldsBoth reports whether one claim states both figures and none
// states the comparison as the sentence does.
func claimHoldsBoth(c twoValues, records []claims.Record) bool {
	held := false
	same := regexp.MustCompile(`(?i)\b` + regexp.QuoteMeta(c.a) + `\b.*\b` + c.word + `\b.*\b` + regexp.QuoteMeta(c.b) + `\b`)
	for _, r := range records {
		text := r.Claim + "\n" + r.SourceQuote
		nums := claims.Numbers(text)
		held = held || (nums[c.a] && nums[c.b])
		if same.MatchString(text) {
			return false // the source says so; how is not for this rule to judge
		}
	}
	return held
}
