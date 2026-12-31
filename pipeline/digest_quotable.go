// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/sebastienrousseau/draft/claims"
	"github.com/sebastienrousseau/draft/internal/pdf"
)

// leansOn is a quotation that reads as nothing on its own: it opens on a word
// for something said before it, points back at it, or names a part of the
// source the reader does not have. It is wide, because a paper gives many
// times the quotations a digest has room for.
var leansOn = regexp.MustCompile(`(?i)^(?:finding \d|(?:suppose|let|assume)\b|(?:first|second|third|fourth|fifth|sixth|last)(?:ly)?,|(?:as a result|that|it|its|others|another|they|their|such|here|but|and|yet|so|however|also|then|both|he|she|furthermore|moreover|finally|additionally|similarly|consequently|crucially|in addition|in contrast|among them)\b)|\b(?:in (?:that|each|such) \w+|this|therefore|thus|hence|instead|the former|the latter|a similar|the corresponding|the following|as follows|these|those|(?:do(?:es)?|did) so|it alone|(?:both|each|all|either) cases?|proves? the (?:claim|lemma|theorem|result))\b|\b(?:section|figure|fig\.|table|appendix|equation|algorithm|line|assumption|theorem|lemma|proposition|corollary|definition|remark|statement) ?\(?(?:\d|[A-Z]\b)|\(\d+\) (?:is|are|holds?)\b|\b(?:by|from|in|see|using) \(\d+\)|\bproblem statement\b|\b(?:tables?|figures?|lists?|examples?|shown|listed|given|described|reported|discussed) (?:below|above)\b`)

// lostRaise is a raised figure the PDF's text put on the line: "up to 2 to the
// 64th messages" is read as "up to 264 messages", and a note's number sticks
// to its word ("noted in4"). The power is told by its size alone, so an honest
// 264 is passed over too; a source has many more sentences to quote. Before a
// word for work done, any power is: "a runtime of 290 operations" was printed
// for 2 to the 90th (2607.18538, 2026-12-30), and "O(n2 ) memory complexity" for
// the square (2505.20535, 2026-12-31).
var lostRaise = regexp.MustCompile(`\b2(?:6\d|80|96|112|128|160|192|256|384|512)\b|\b2\d{2,3} (?:operations?|ops?|evaluations|encryptions|decryptions|computations|time)\b|\b\p{Ll}{2,}\d+\b|^\p{Lu}\p{Ll}+\d+,|\bO\([^()]*\p{Ll}\d`)

// leansLater opens on a word or two and then on something said before:
// "Functionally, it serves as an interpersonal gauge" is of self-esteem, and
// stood under a line on online support (PMC13912649, 2026-12-30).
var leansLater = regexp.MustCompile(`(?i)^(?:more \p{L}+ly, [\p{L}\p{N}]+|\p{L}+(?: \p{L}+)?, (?:it|its|they|their|he|she)|we (?:now|then|next|also|further|additionally|again))\b`)

// suchThing is one of a kind named before: "experimental studies to validate
// such treatment" (2611.04748, 2026-12-31).
var suchThing = regexp.MustCompile(`(?i)\bsuch\b`)

// ownLabel is a short code a paper gives a thing of its own: "115 of 119
// servers exhibited at least one C1 flaw" tells a reader nothing who has not
// read what C1 is (2605.22333, 2026-12-30).
var ownLabel = regexp.MustCompile(`\b[A-Z]\d{1,2}\b`)

// halfCompared is a share more or less without what it is measured against:
// "uses about 13% less device energy (0.116 J versus 0.133 J)" does not say
// than what (s41598-026-81521-x, 2026-12-30).
var (
	halfCompared = regexp.MustCompile(`(?i)\d\s?% (?:less|more|fewer|lower|higher|faster|slower|better|worse|smaller|larger)\b`)
	compared     = regexp.MustCompile(`(?i)\b(?:than|compared|relative to|against|over|of all)\b`)
)

// countsUnnamed opens on a count of things named in the sentence before: "some
// were broken early" does not say some of what (2607.18538, 2026-12-30).
var countsUnnamed = regexp.MustCompile(`(?i)^(?:some|many|most|few|several|all|none|each|two|three|four|five)(?: of which)? (?:was|were|are|is|have|has|had|can|could|do|did|also|only)\b`)

// unnamedShare is two shares said to be equal without saying what they are
// shares of: "are equal (13.7% and 13.8%)" (s41598-026-81521-x, 2026-12-30).
var unnamedShare = regexp.MustCompile(`(?i)\b(?:equal|level|identical|comparable|similar) \([^)]*\d ?%[^)]*\)`)

// sharesOf is a word for what a share is of.
var sharesOf = regexp.MustCompile(`(?i)\b(?:rates?|shares?|accuracy|recall|precision|proportions?|percentages?|errors?|scores?)\b`)

// losesRespect reports that q gives values "respectively" and not for what:
// one list in it, where there have to be two.
func losesRespect(q string) bool {
	return strings.Contains(q, "respectively") && strings.Count(q, " and ") < 2
}

// textBefore is what body holds in front of quote, as it is set out there, or
// false when quote is not found word for word.
func textBefore(quote, body string) (string, bool) {
	words := strings.Fields(quote)
	for i, w := range words {
		words[i] = regexp.QuoteMeta(w)
	}
	loc := regexp.MustCompile(strings.Join(words, `\s+`)).FindStringIndex(body)
	if loc == nil {
		return "", false
	}
	return body[:loc[0]], true
}

// sentenceOver is the end of a sentence, with the number of a note after it.
var sentenceOver = regexp.MustCompile(`[.!?:,;]["”’')\]]*(?:\[?\d+(?:[,–-]\d+)*\]?)?\s*$|\n[ \t]*\n\s*$|^\s*$`)

// opensSentence reports that a sentence can begin after before. "CD19 represent
// a promising treatment" is verbatim, capital letter and all, and the end of
// "cells directed against the antigen CD19" (PMC13869760, 2026-12-30).
func opensSentence(before string) bool {
	return sentenceOver.MatchString(before) || opensParagraph(before)
}

var (
	// aProposal opens on work a sentence before it introduced.
	aProposal = regexp.MustCompile(`^The (?:proposal|proposed|approach|method|scheme|idea|technique|solution|mechanism|study|work|authors?)\b`)
	// citesOthers is a sentence with a citation in it.
	citesOthers = regexp.MustCompile(`\[\d+\]|\bet al\b|\(\p{Lu}[^()]*,? (?:19|20)\d\d\w?\)`)
	ownWork     = regexp.MustCompile(`(?i)\b(?:we|our|(?:this|the (?:present|current)) (?:paper|work|study|article))\b`)
	sentenceGap = regexp.MustCompile(`[.!?]["”’')\]]*\s+\p{Lu}`)
)

// saidOfOthers reports a quotation about the work the sentence before it cites:
// "The proposal is investigated assuming no propagation delay" was printed as
// the paper's own limit, and is that of two papers it reviews (2611.13214,
// 2026-12-30).
func saidOfOthers(quote, before string) bool {
	if !aProposal.MatchString(quote) {
		return false
	}
	last := lastSentence(before)
	return citesOthers.MatchString(last) && !ownWork.MatchString(last)
}

// markup holds the characters Markdown or HTML would read as something else,
// and the marks that would end the quotation early.
const markup = "\"“”<>[]*_`|\\"

// quoteOf is a claim's quotation on one line.
func quoteOf(rec claims.Record) string { return strings.Join(strings.Fields(rec.SourceQuote), " ") }

// misleadsAlone reports a quotation that says something else, or nothing, to
// a reader who has only it.
func misleadsAlone(q string) bool {
	for _, pat := range []*regexp.Regexp{leansOn, leansLater, ownLabel, countsUnnamed} {
		if pat.MatchString(q) {
			return true
		}
	}
	if suchThing.MatchString(strings.ReplaceAll(q, "such as", "")) {
		return true
	}
	if losesRespect(q) || (unnamedShare.MatchString(q) && !sharesOf.MatchString(q)) {
		return true
	}
	return unsetChange(q) || (halfCompared.MatchString(q) && !compared.MatchString(q))
}

// spacedCapitals is a heading in small capitals, whose first letters stand
// apart: "M ODEL -BASED A NALYSIS We first use the model" (2611.04748,
// 2026-12-31).
var spacedCapitals = regexp.MustCompile(`(?:\b\p{Lu} \p{Lu}{3,}\b.*){2}| -\p{Lu} \p{Lu}{2,}|[√∑∫∏]`)

// lostSign is a sign the PDF's text put down as letters: "dimension e2" for an
// affine group's, and "an en is not represented" (2611.10936, 2026-12-31).
var lostSign = regexp.MustCompile(`\b\p{Ll}\d(?:[ ,;:)]|\.?$)|\ban? \p{Ll}{1,2} (?:is|was|has)\b`)

// panelLetter is the letter a caption gives a part of its figure: "ANOVA was
// performed. c Mean precision across thresholds" (PMC13534601, 2026-12-31).
var panelLetter = regexp.MustCompile(`[.;)] [a-z],? \p{Lu}\p{Ll}|\([a-h]\) and \([a-h]\)`)

// garbled reports a sentence that cannot be printed as the page has it: with
// characters Markdown would act on, a raised figure put on the line, or a
// letter from the mathematical planes, which is a formula the reader flattened.
// The square ends a proof, and a control character is what the PDF left of a
// sign it could not name.
func garbled(q string) bool {
	return strings.ContainsAny(q, markup) || panelLetter.MatchString(q) || lostSign.MatchString(q) || spacedCapitals.MatchString(q) || lostRaise.MatchString(q) ||
		strings.ContainsFunc(q, func(c rune) bool { return utf8.RuneLen(c) == utf8.UTFMax || c == '■' || unicode.IsControl(c) })
}

// quotable reports a claim whose quotation can be printed on its own.
func quotable(rec claims.Record) bool {
	q := quoteOf(rec)
	n := len(strings.Fields(q))
	if rec.Kind != "" || n < minQuoteWords || n > maxQuoteWords || garbled(q) {
		return false
	}
	first := []rune(q)[0]
	return (unicode.IsUpper(first) || unicode.IsDigit(first)) && !misleadsAlone(q)
}

var (
	hyphenWord = regexp.MustCompile(`[\p{L}\p{N}]+(?:-[\p{L}\p{N}]+)+`)
	plainWord  = regexp.MustCompile(`[\p{L}\p{N}]+`)
)

// joinedHyphens is the source's hyphenated words, lowered and without their
// hyphens.
func joinedHyphens(sections []pdf.Section) map[string]bool {
	out := map[string]bool{}
	for _, s := range sections {
		for _, w := range hyphenWord.FindAllString(s.Body, -1) {
			out[strings.ToLower(strings.ReplaceAll(w, "-", ""))] = true
		}
	}
	return out
}

// lostHyphen reports a quote with a word the source hyphenates elsewhere. A
// PDF that breaks "SLH-DSA" at the end of a line reads as "SLHDSA", which is
// in the text draft was given and not on the page.
func lostHyphen(quote string, hyphened map[string]bool) bool {
	return slices.ContainsFunc(plainWord.FindAllString(quote, -1), func(w string) bool { return hyphened[strings.ToLower(w)] })
}
