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
	"github.com/sebastienrousseau/draft/internal/picks"
	"github.com/sebastienrousseau/draft/validate"
)

// leansOn is a quotation that reads as nothing on its own: it opens on a word
// for something said before it, points back at it, or names a part of the
// source the reader does not have. It is wide, because a paper gives many
// times the quotations a digest has room for.
var leansOn = regexp.MustCompile(`(?i)^(?:finding \d|similar (?:\p{L}+ )?(?:effects?|findings|patterns?|results|trends?)\b|(?:now )?(?:assume|consider|denote|let|recall|suppose)\b|(?:first|second|third|fourth|fifth|sixth|last)(?:ly)?,|(?:as a result|that|it|its|others|another|they|their|such|here|but|and|yet|so|however|also|then|both|he|she|furthermore|moreover|finally|for example|for instance|additionally|similarly|consequently|crucially|in addition|in contrast|among them)\b)|\b(?:in (?:that|each|such) \w+|(?:after|before|since|until|by|at) that (?:time|point|date|day)|this|therefore|thus|hence|instead|the former|the latter|a similar|the corresponding|the following|as follows|these|those|(?:do(?:es)?|did) so|it alone|(?:both|each|all|either) cases?|proves? the (?:claim|lemma|theorem|result))\b|\b(?:section|sec\.|figure|figs?\.?|table|appendix|equation|algorithm|line|assumption|example|notation|claim|theorem|lemma|proposition|corollary|definition|remark|statement) ?\(?(?:S?\d|[A-Z]\b)|\(\d+\) (?:is|are|holds?)\b|\b(?:by|from|in|see|using) \(\d+\)|\bproblem statement\b|^(?:bars|lines|numbers|values) (?:are|indicate|represent|show)\b|^learning rate \p{Ll}+ by\b|\b(?:tables?|figures?|lists?|examples?|shown|listed|given|described|reported|discussed) (?:below|above)\b`)

// lostRaise is a raised figure the PDF's text put on the line: "up to 2 to the
// 64th messages" is read as "up to 264 messages", and a note's number sticks
// to its word ("noted in4"). The power is told by its size alone, so an honest
// 264 is passed over too; a source has many more sentences to quote. Before a
// word for work done, any power is: "a runtime of 290 operations" was printed
// for 2 to the 90th (2607.18538, 2026-12-30), and "O(n2 ) memory complexity" for
// the square (2505.20535, 2026-12-31). "MBH ≳ 106 M⊙" is a million suns
// (2611.28220, 2027-01-01), and "1 H-NMR" has an isotope's number.
var lostRaise = regexp.MustCompile(`\b2(?:6\d|80|96|112|128|160|192|256|384|512)\b|\b2\d{2,3} (?:operations?|ops?|evaluations|encryptions|decryptions|computations|time)\b|\b\p{Ll}{2,}\d+\b|\b\p{L}{3,}\d{1,3},\d{1,3}\b|^\p{Lu}\p{Ll}+\d+,|\bO\([^()]*\p{Ll}\d|[×·≲≳∼≈~<>≤≥] ?10(?:[1-9]\d?|[−-]\d)\b|\b10(?:[3-9]|[12]\d) ?(?:cells?|CFU|PFU|copies|[kMGT]?eV|K|yr|years)\b|\b10(?:[3-9]|[12]\d) ?\p{L}⊙|\b\d{1,3} [CFHNP][- ]NMR\b`)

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

// noVerb reports a line of a table read as a sentence: "Reduced serum alkaline
// phosphatase Reduced glomerular filtration rate." (PMC13122933, 2027-01-01).
func noVerb(q string) bool { return aChange.MatchString(q) && !itsVerb.MatchString(q) }

var (
	aChange = regexp.MustCompile(`^(?:Decreased|Elevated|Increased|Lower|Higher|Reduced) `)
	itsVerb = regexp.MustCompile(`\b(?:is|are|was|were|has|have|had|may|might|can|could|will|would|did|does|do|\p{Ll}{2,}(?:ates?|uces?|ures?|[^s]s) (?:an?|the)|led|leads?|caused?|predict(?:s|ed)?|correlate[sd]?|improve[sd]?|contribute[sd]?|reflect(?:s|ed)?|suggest(?:s|ed)?)\b`)
)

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

// labelled ends on the label of an abstract's part, "Results:".
var labelled = picks.WithLabel(`(?i)(?:^|[\n.]\s*)LABEL:?\s*$`)

// sentenceOver is the end of a sentence, with the number of a note after it.
var sentenceOver = regexp.MustCompile(`[.!?:,;]["”’')\]]*(?:\[?\d+(?:[,–-]\d+)*\]?)?\s*$|\n[ \t]*\n\s*$|^\s*$`)

// opensSentence reports that a sentence can begin after before. "CD19 represent
// a promising treatment" is verbatim, capital letter and all, and the end of
// "cells directed against the antigen CD19" (PMC13869760, 2026-12-30).
func opensSentence(before string) bool {
	return sentenceOver.MatchString(before) || labelled.MatchString(before) || opensParagraph(before)
}

// listed is an entry of a reference list, or a record's number (both quoted
// by qwen3.5:2b from PMC13852273, 2027-01-01).
var listed = regexp.MustCompile(`^\p{Lu}[\p{L}’'-]+,? (?:\p{Lu}\.[ -]?){1,4}(?:,|&|and\b|et al)|^\d{5,} `)

// cutStart opens on what is left of a sentence cut after "Sect." or "App.",
// "3, we state", or on a page's year and running title, "2026 Pygmy blue whale
// feeding drives" (2605.11841 and PMC13714375, 2027-01-01). Or on the end of a
// name, "4.8 returned", or a heading's last word, "Fit Subsequently, we"
// (2611.10044 and 2611.10210, the same day).
var cutStart = regexp.MustCompile(`^\d+\.\d+ \p{Ll}+ed\b|^\p{Lu}\p{Ll}+ (?:\p{Lu}\p{Ll}+ly|Then|Next|First|Here), |^(?:\d{1,2}|\p{Lu}), |^\d+\.\d+(?:,|\([ivx]+\)| (?:and|or|to|for|in)\b)|^\p{Lu}\.\d|^(?:19|20)\d\d \p{Lu}`)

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

// quoteOf is a claim's quotation on one line, in letters that every font has.
func quoteOf(rec claims.Record) string {
	return picks.PartLetters(strings.Join(strings.Fields(rec.SourceQuote), " "))
}

// misleadsAlone reports a quotation that says something else, or nothing, to
// a reader who has only it.
func misleadsAlone(q string) bool {
	for _, pat := range []*regexp.Regexp{leansOn, leansLater, cutStart, listed, ownLabel, countsUnnamed} {
		if pat.MatchString(q) {
			return true
		}
	}
	if suchThing.MatchString(strings.ReplaceAll(q, "such as", "")) {
		return true
	}
	if noVerb(q) || losesRespect(q) || (unnamedShare.MatchString(q) && !sharesOf.MatchString(q)) {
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
	for _, pat := range []*regexp.Regexp{panelLetter, lostSign, spacedCapitals, headingInside, formula, notation, loneLetter, lostRaise, wrongLetter} {
		if pat.MatchString(q) {
			return true
		}
	}
	return strings.ContainsAny(q, markup) || strings.ContainsFunc(q, func(c rune) bool { return utf8.RuneLen(c) == utf8.UTFMax || c == '■' || unicode.IsControl(c) })
}

// wrongLetter is a figure that a font names in place of letters: "excita8on"
// (2612.00303, 2027-01-01). A 2 or 4 is a word of its own in "word2vec".
var wrongLetter = regexp.MustCompile(`\p{Ll}{2}[0135-9]\p{Ll}{2}`)

// formula is one in the line, which the PDF's text flattens: "−(ν/2 + α0 )
// log(RSSI /2 + β0 ) favors smaller residual sums" (2606.27385, 2027-01-01).
var formula = regexp.MustCompile(`[−+]\(|\b(?:log|exp|max|min|lim|sup|inf) ?\(`)

// notation is a sign or a name of mathematics: "xi ∈ 0, 1", "h(m)" and "σm",
// which stands for a raised or lowered letter (2611.13067, 2027-01-01). A
// micrometre is none, nor is the n or p of a test.
var notation = regexp.MustCompile(`[∈∉∀∃¯∗⊂⊆∪∩→ℓ∂∇⊤]|\b\p{Ll}\(\p{Ll}\)|\b[a-moqsu-y] [≥≤=] \d|(?:^|[^\p{L}])[α-λν-ω]\p{Latin}`)

// loneLetter is a quantity of the paper's own by its letter alone: "the memory
// c no longer decays" (2611.13146, 2027-01-01). "10 h" and "r = 0.5" are not.
var loneLetter = regexp.MustCompile(`\p{L},? [b-z](?:,? \p{L}|\.$)`)

// headingInside is a heading the PDF's text put in front of the sentence after
// it, without a stop: "lacks consistent spatial structure To elucidate the
// presence of" (PMC13852273, 2027-01-01).
var headingInside = regexp.MustCompile(`\p{Ll} (?:(?:To|We|In|As|For|When|This|These|Our) \p{Ll}+|The \p{Ll}+) (?:\p{Ll}+|\p{Lu}+) `)

// quotable reports a claim whose quotation can be printed on its own.
func quotable(rec claims.Record) bool {
	q := quoteOf(rec)
	n := len(strings.Fields(q))
	if rec.Kind != "" || n < minQuoteWords || n > maxQuoteWords || garbled(q) || validate.RefersToLayout(q) {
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
