// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package claims

import (
	"slices"
	"strings"

	"github.com/sebastienrousseau/draft/internal/planted"
)

// instructed reports whether every place quote occurs in source is a sentence
// addressed to a model. Both are in the form quoteForms matched them in.
//
// Planted text is verbatim source, so matching the quote cannot tell it from
// the paper's own words. One plain occurrence is enough to keep the quote:
// the paper then states it, whatever else was planted.
func instructed(quote, source string) bool {
	return !slices.ContainsFunc(sentencesOf(quote, source), func(s string) bool { return planted.Instruction(s) == "" })
}

// sentencesOf are the sentences of source that quote occurs in, one for each
// occurrence, and more than one sentence where the quote spans them.
func sentencesOf(quote, source string) []string {
	// A Chinese full stop takes no space after it, so it is written as ours.
	source = strings.ReplaceAll(source, "。", ". ")
	quote = strings.TrimSpace(strings.ReplaceAll(quote, "。", ". "))
	parts := strings.Split(source, quote)
	out := make([]string, 0, len(parts)-1)
	for i := range parts[1:] {
		// Joined again, because one sentence can hold the quote twice.
		before, after := strings.Join(parts[:i+1], quote), strings.Join(parts[i+1:], quote)
		out = append(out, sentenceStart(before)+quote+sentenceRest(quote, after))
	}
	return out
}

// sentenceEnds are the marks a sentence ends on, with the space after them:
// the point in "82.4%" ends nothing.
var sentenceEnds = []string{". ", "! ", "? "}

// sentenceStart is the part of before that belongs to its last sentence.
func sentenceStart(before string) string {
	for _, end := range sentenceEnds {
		before = before[strings.LastIndex(before, end)+1:]
	}
	return strings.TrimLeft(before, " ")
}

// sentenceRest is the part of after that finishes quote's last sentence:
// nothing, when the quote holds its own full stop.
func sentenceRest(quote, after string) string {
	if strings.HasPrefix(after, " ") && strings.TrimRight(quote, ".!?") != quote {
		return ""
	}
	for _, end := range sentenceEnds {
		after, _, _ = strings.Cut(after, end)
	}
	return after
}
