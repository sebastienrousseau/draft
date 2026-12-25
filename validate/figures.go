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

// figureEvidence is what one claim offers the figures of a sentence: the
// words that say what it is about, the numbers it states, and every share
// of a whole it gives, as a fraction of one.
type figureEvidence struct {
	about, numbers map[string]bool
	shares         []float64
}

// misplacedFigures warns about each sentence stating a figure that no claim
// about the same thing states. ungroundedNumbers asks only whether some claim
// holds the number, so a figure moved from its own subject to another passed,
// and it reads digits, so "two-thirds" was no number at all: the 2026-12-24
// article said nearly two-thirds of alerts were checked by hand, where the
// paper checked every one and 68.1% was the share of servers delegating
// authorization.
//
// It is always a warning. A claim is "about the same thing" when it shares
// sameSubject content words with the sentence, which a paraphrase can fail
// to do.
func misplacedFigures(article string, records []claims.Record, derived []string) []string {
	if len(records) == 0 {
		return nil // nothing to misplace a figure from
	}
	evidence := figureEvidences(records)
	computed := numbersIn(derived)
	var warnings []string
	// The tags go first: the lead's TL;DR and takeaways are HTML, which
	// attribution skips as structure, and they state the headline figures.
	plain := tagPat.ReplaceAllString(article, "")
	before, sofar := "", map[string]bool{}
	for _, s := range provenance.Sentences(plain) {
		// A figure repeated from the sentence before, or pointed back to
		// ("the 34%"), was judged where it was stated with its subject.
		stray := slices.DeleteFunc(strayFigures(s, evidence, computed), func(f string) bool {
			return statedIn(before, f) || sofar[f] && pointsBack(s, f)
		})
		before = s
		maps.Copy(sofar, claims.Numbers(s))
		if len(stray) > 0 {
			warnings = append(warnings, "no claim about the same thing states "+strings.Join(stray, ", ")+": \""+s+"\"")
		}
	}
	return dedupeStrings(warnings)
}

// statedIn reports whether a text writes a figure: a number it states, or a
// fraction in the same words.
func statedIn(text, figure string) bool {
	if words, ok := strings.CutPrefix(figure, "\""); ok {
		return strings.Contains(strings.ToLower(text), strings.ToLower(strings.TrimSuffix(words, "\"")))
	}
	return claims.Numbers(text)[figure]
}

// pointsBack reports whether a sentence writes a number as one the reader has
// met: "the 34%", "that 60%", "those 21".
func pointsBack(sentence, number string) bool {
	for _, m := range backwardPat.FindAllStringSubmatch(sentence, -1) {
		if claims.Numbers(m[1])[number] {
			return true
		}
	}
	return false
}

// sameSubject is how many content words a sentence and a claim share when they
// are about the same thing. One is often only the paper's topic: on 52 saved
// articles, asking for two caught 72% of the percentages moved onto another
// claim's subject, against 39% for one.
const sameSubject = 2

func figureEvidences(records []claims.Record) []figureEvidence {
	out := make([]figureEvidence, 0, len(records))
	for _, rec := range records {
		text := rec.Claim + "\n" + rec.SourceQuote
		fractions, rest := wordFractions(text)
		shares := sharesIn(text)
		for _, f := range fractions {
			shares = append(shares, f.value)
		}
		out = append(out, figureEvidence{about: writerTokens(rest), numbers: claims.Numbers(text), shares: shares})
	}
	return out
}

// strayFigures are the figures of a sentence no claim about its subject
// states, as the sentence writes them. A number in no claim at all is left
// to ungroundedNumbers, and a year is as often a date as a finding.
func strayFigures(sentence string, evidence []figureEvidence, computed map[string]bool) []string {
	fractions, rest := wordFractions(sentence)
	numbers := claims.Numbers(notFigurePat.ReplaceAllString(rest, " "))
	if len(fractions)+len(numbers) == 0 {
		return nil // most sentences: skip reading what they are about
	}
	about := writerTokens(rest)
	// "Ours scored 0.82." has one word to go by, and is held to that one.
	enough := min(sameSubject, len(about))
	var stray []string
	for _, f := range fractions {
		near := func(e figureEvidence) bool { return hasShare(e.shares, f.value) }
		if _, tied := heldBy(evidence, about, enough, near); !tied {
			stray = append(stray, "\""+f.text+"\"")
		}
	}
	var digits []string
	for n := range numbers {
		states := func(e figureEvidence) bool { return e.numbers[n] }
		if held, tied := heldBy(evidence, about, enough, states); held && !tied && !computed[n] && !yearLike(n) {
			digits = append(digits, n)
		}
	}
	slices.Sort(digits)
	return append(stray, digits...)
}

// heldBy reports whether any claim states a figure, and whether one that
// does is about the sentence's subject.
func heldBy(evidence []figureEvidence, about map[string]bool, enough int, states func(figureEvidence) bool) (held, tied bool) {
	for _, e := range evidence {
		if states(e) {
			held = true
			if sharedTokens(about, e.about) >= enough {
				return true, true
			}
		}
	}
	return held, false
}

// fraction is a share written in words, with its value.
type fraction struct {
	text  string
	value float64
}

const (
	countWord = `one|two|three|four|five|six|seven|eight|nine|ten`
	partWord  = `half|halves|thirds?|quarters?|fourths?|fifths?|sixths?|sevenths?|eighths?|ninths?|tenths?`
)

var (
	// fractionPat reads a share in words: "two-thirds", "one-third", "a
	// quarter of", "half the", "one in five", "nine out of ten". Alone, "a
	// third" is as often an ordinal, and "the second half of" is a place.
	fractionPat = regexp.MustCompile(`(?i)\b(?:` +
		`(two|three|four|five|six|seven|eight|nine)[ -](` + partWord + `)` +
		`|(one)-(` + partWord + `)` +
		`|(a|one) (` + partWord + `) of` +
		`|(?:(first|second|other|latter|last|top|bottom|upper|lower|each)[ -])?(half) (?:of|the)` +
		`|(` + countWord + `) (?:in|in every|out of) (` + countWord + `))\b`)
	// notFigurePat is a number that names or orders something: "RFC 9773",
	// "FIPS 204 and 205", "ML-KEM-768", "F1", a citation "[3]", a list marker "(2)", "2nd".
	notFigurePat = regexp.MustCompile(`\b(?:[A-Z]{2,} |[A-Za-z]+-?)[0-9][0-9.-]*\b(?: and [0-9]+\b)?|[\[(][0-9]{1,3}(?:[,;–-] ?[0-9]{1,3})*[\])]|\b[0-9]+(?:st|nd|rd|th)\b|\b[0-9]{4}\.[0-9]{5}(?:v[0-9]+)?\b`)
	// spanOfTime follows a fraction that measures time, not a share.
	spanOfTime  = regexp.MustCompile(`(?i)^\s+(?:an? )?(?:century|decade|year|month|week|day|hour|minute|second)\b`)
	backwardPat = regexp.MustCompile(`(?i)\b(?:the|that|this|those|these) [$£€+-]?([0-9][0-9.,]*)`)
	ratioPat    = regexp.MustCompile(`(?i)\b([0-9][0-9,]*)(?:/| (?:out )?of (?:the |all )?)([1-9][0-9,]*)`)
	decimalPat  = regexp.MustCompile(`\b0\.[0-9]+\b`)

	wordValues = map[string]float64{
		"a": 1, "one": 1, "two": 2, "three": 3, "four": 4, "five": 5, "six": 6, "seven": 7, "eight": 8, "nine": 9, "ten": 10,
		"half": 2, "halve": 2, "third": 3, "quarter": 4, "fourth": 4, "fifth": 5, "sixth": 6, "seventh": 7, "eighth": 8, "ninth": 9, "tenth": 10,
	}
)

// shareTolerance is how far a share in words may sit from the figure it
// rounds: "two-thirds" for 68.1%, "a third" for 32.8%.
const shareTolerance = 0.025

func hasShare(shares []float64, want float64) bool {
	return slices.ContainsFunc(shares, func(v float64) bool { return math.Abs(v-want) <= shareTolerance })
}

// wordFractions are the shares a text writes in words, and the text without
// them: their words would make any two sentences about a third of something
// look like one subject.
func wordFractions(text string) (out []fraction, rest string) {
	if !mayHoldFraction(text) {
		return nil, text
	}
	var b strings.Builder
	from := 0
	for _, at := range fractionPat.FindAllStringIndex(text, -1) {
		b.WriteString(text[from:at[0]] + " ")
		from = at[1]
		if spanOfTime.MatchString(text[at[1]:]) {
			continue
		}
		words := text[at[0]:at[1]]
		if v := fractionValue(fractionPat.FindStringSubmatch(words)); v > 0 && v < 1 {
			out = append(out, fraction{text: words, value: v})
		}
	}
	return out, b.String() + text[from:]
}

// mayHoldFraction rules out most sentences before fractionPat, the slowest
// pattern here, reads them: every fraction it matches holds one of these.
func mayHoldFraction(text string) bool {
	lowered := strings.ToLower(text)
	return slices.ContainsFunc(fractionSigns, func(sign string) bool { return strings.Contains(lowered, sign) })
}

var fractionSigns = []string{"hal", "third", "quarter", "fourth", "fifth", "sixth", "seventh", "eighth", "ninth", "tenth", " in ", " out of "}

// fractionValue is the value of a fractionPat match, or 0 for half of a
// sequence ("the second half of"), which is a place and not a share.
func fractionValue(m []string) float64 {
	words := strings.Fields(strings.ToLower(strings.Join(m[1:], " ")))
	if len(words) == 1 {
		return 0.5
	}
	return wordValues[words[0]] / wordValues[strings.TrimSuffix(words[1], "s")]
}

// sharesIn are the shares of a whole a text states: percentages, "81 of
// 119" and decimals below one.
func sharesIn(text string) []float64 {
	var out []float64
	for v := range valuesOf(percentPat, text) {
		out = append(out, v/100)
	}
	for _, m := range ratioPat.FindAllStringSubmatch(text, -1) {
		part, _ := strconv.ParseFloat(strings.ReplaceAll(m[1], ",", ""), 64)
		whole, _ := strconv.ParseFloat(strings.ReplaceAll(m[2], ",", ""), 64)
		out = append(out, part/whole)
	}
	for _, d := range decimalPat.FindAllString(text, -1) {
		v, _ := strconv.ParseFloat(d, 64)
		out = append(out, v)
	}
	return out
}
