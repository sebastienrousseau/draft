// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package validate

import (
	"fmt"
	"regexp"
	"slices"
)

var (
	// mannerAdverbs are scaling or exclusivity adverbs whose relocation to
	// another clause changes what a sentence claims (finding F98).
	mannerAdverbs = regexp.MustCompile(`\b(exponentially|asymptotically|linearly|quadratically|cubically|logarithmically|strictly|solely|exclusively|monotonically)\b`)
	// withoutObjPat finds "without <X>" in a quotation, and lackCompoundPat
	// finds "lack/no <X> <Y>" in a restatement (finding F110: "expose tools
	// without authentication" became "lack authentication tools").
	withoutObjPat   = regexp.MustCompile(`\bwithout (?:an? |any |proper |mandatory )?([a-z]{4,})\b`)
	lackCompoundPat = regexp.MustCompile(`\b(?:lacks?|lacked|lacking|no|without) (?:an? |any )?([a-z]{4,}) ([a-z]{4,})\b`)
)

func adverbOrObjectFault(t, q string) string {
	if fault := adverbAttachmentFault(t, q); fault != "" {
		return fault
	}
	return invertedWithoutObject(t, q)
}

func adverbAttachmentFault(t, q string) string {
	advs := mannerAdverbs.FindAllString(t, -1)
	if len(advs) == 0 {
		return ""
	}
	if w := missingFrom(advs, q); w != "" {
		return fmt.Sprintf("adds %q", w)
	}
	tWords := paraWordPat.FindAllString(t, -1)
	qWords := paraWordPat.FindAllString(q, -1)
	for _, adv := range advs {
		tNeighbours := contentNeighbours(tWords, adv)
		qNeighbours := contentNeighbours(qWords, adv)
		if len(tNeighbours) > 0 && len(qNeighbours) > 0 && !sharesStem(tNeighbours, qNeighbours) {
			return fmt.Sprintf("moves %q onto another clause", adv)
		}
	}
	return ""
}

func contentNeighbours(words []string, target string) []string {
	var out []string
	for i, w := range words {
		if w != target {
			continue
		}
		out = appendNeighbour(out, words, i, -1)
		out = appendNeighbour(out, words, i, 1)
	}
	return out
}

func appendNeighbour(out, words []string, from, step int) []string {
	for j := from + step; j >= 0 && j < len(words); j += step {
		if !linkWords[words[j]] {
			return append(out, words[j])
		}
	}
	return out
}

func sharesStem(a, b []string) bool {
	for _, x := range a {
		if slices.ContainsFunc(b, func(y string) bool { return sameStem(x, y) }) {
			return true
		}
	}
	return false
}

func invertedWithoutObject(t, q string) string {
	wm := withoutObjPat.FindAllStringSubmatchIndex(q, -1)
	if len(wm) == 0 {
		return ""
	}
	lm := lackCompoundPat.FindAllStringSubmatch(t, -1)
	for _, idx := range wm {
		missingNoun := q[idx[2]:idx[3]]
		beforeWords := paraWordPat.FindAllString(q[:idx[0]], -1)
		for _, m := range lm {
			if sameStem(m[1], missingNoun) && !linkWords[m[2]] && sharesStem([]string{m[2]}, beforeWords) {
				return "changes what is lacking"
			}
		}
	}
	return ""
}
