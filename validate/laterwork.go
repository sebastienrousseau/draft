// SPDX-FileCopyrightText: 2027 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package validate

import (
	"fmt"
	"regexp"
)

// basisVerb marks a directional claim that the subject built on, followed,
// extended or beat the object. With --discover, a work that cites the seed
// comes later, so the seed can never be its successor (plan item P2.23).
var basisVerb = regexp.MustCompile(`(?i)\b(?:builds?\s+on|built\s+on|building\s+on|extends?|extended|follows?|followed|beats?|outperforms?|outperformed|improves?\s+up?on|improved\s+up?on|adapts?|adapted|derives?\s+from|derived\s+from|based\s+on)\b`)

// beforePassive and afterPassive tell "was extended by", where the object is
// the work that built on the subject, from "was derived from".
var (
	beforePassive = regexp.MustCompile(`(?i)\b(?:is|are|was|were|been|being)\s+(?:\w+\s+)?$`)
	afterPassive  = regexp.MustCompile(`(?i)^[^.;]*?\bby\b`)
	fromVerb      = regexp.MustCompile(`(?i)(?:from|based\s+on|built\s+on)$`)
)

// isPassive reports whether the verb of sentence at loc is in the passive.
func isPassive(sentence string, loc []int) bool {
	return beforePassive.MatchString(sentence[:loc[0]]) && afterPassive.MatchString(sentence[loc[1]:]) && !fromVerb.MatchString(sentence[loc[0]:loc[1]])
}

// laterWorkBasis refuses any sentence stating that an earlier source built on,
// followed, extended or beat a later source.
func laterWorkBasis(article string, names map[string][]string, years map[string]int) []string {
	if len(names) < 2 || len(years) < 2 {
		return nil
	}
	pats := namePatterns(names)
	var errs []string
	for _, sentence := range writerSentences(article) {
		loc := basisVerb.FindStringIndex(sentence)
		if loc == nil {
			continue
		}
		left := namedSources(sentence[:loc[0]], pats)
		right := namedSources(sentence[loc[1]:], pats)
		if isPassive(sentence, loc) {
			left, right = right, left
		}
		errs = append(errs, invertedYears(left, right, years, sentence)...)
	}
	return errs
}

func invertedYears(left, right []string, years map[string]int, sentence string) []string {
	var errs []string
	for _, earlier := range left {
		yEarlier := years[earlier]
		if yEarlier <= 0 {
			continue
		}
		for _, later := range right {
			yLater := years[later]
			if yLater > yEarlier {
				errs = append(errs, fmt.Sprintf("claims earlier work %s (%d) builds on or beats later work %s (%d): %q", earlier, yEarlier, later, yLater, snippet(sentence, 90)))
			}
		}
	}
	return errs
}
