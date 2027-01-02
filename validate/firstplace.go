// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package validate

import (
	"regexp"
	"slices"
)

const superlative = `\b(?:highest|lowest|fastest|slowest|largest|smallest|biggest|greatest|longest|shortest|strongest|weakest|best|worst|most|least|fewest)\b`

var (
	firstPlace = regexp.MustCompile(superlative)
	// bound is a limit, which claims no first place.
	bound = regexp.MustCompile(`\bat (?:least|most)\b`)
	// field is what a first place is measured among. "of the" names it only
	// after the superlative: "the cost of the pump" does not.
	field = regexp.MustCompile(`\bamong(?:st)? ([^.,;:()]+)|` + superlative + `[^.;:]*? of (?:the|all|any|its|these|our) ([^.,;:()]+)`)
)

// fieldWords is how many words of a field a line may name it by.
const fieldWords = 3

// lostField is the superlative t claims without what q measures it among, or
// "", both being lowered. "The lowest mean latency among the learning
// methods" made the headline "Proposed agent reaches lowest mean latency",
// over a paper where a heuristic was faster (2026-12-26).
func lostField(t, q string) string {
	claimed := firstPlace.FindString(bound.ReplaceAllString(t, ""))
	if claimed == "" {
		return ""
	}
	said := paraWordPat.FindAllString(t, -1)
	for _, m := range field.FindAllStringSubmatch(bound.ReplaceAllString(q, ""), -1) {
		if !namesField(said, m[1]+m[2]) {
			return claimed
		}
	}
	return ""
}

// namesField reports that said has one of the first words of a field, in some
// form.
func namesField(said []string, among string) bool {
	in := slices.DeleteFunc(paraWordPat.FindAllString(among, -1), func(w string) bool { return linkWords[w] })
	return slices.ContainsFunc(in[:min(fieldWords, len(in))], func(w string) bool {
		return slices.ContainsFunc(said, func(s string) bool { return sameStem(s, w) })
	})
}

// where is the condition a first place just before it holds under.
var where = regexp.MustCompile(`^[^.,;:()]*? (?:for|in|under|when|during)\b`)

// bestWhere reports a first place in t that holds under a condition.
func bestWhere(t string) bool {
	return slices.ContainsFunc(firstPlace.FindAllStringIndex(t, -1), func(at []int) bool { return where.MatchString(t[at[1]:]) })
}

// lostBound reports that h gives a first place without where p says it holds:
// "represents the best technique for low system bandwidth" was headed
// "Collision detection represents the best technique" (2611.13214,
// 2026-12-31).
func lostBound(h, p string) bool {
	return firstPlace.MatchString(h) && bestWhere(p) && !bestWhere(h)
}
