// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package claims

import (
	"regexp"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/sebastienrousseau/draft/rules"
)

// Verify reports whether a record is trustworthy and, when not, why.
func Verify(rec Record, source string) (bool, string) {
	quote := strings.TrimSpace(rec.SourceQuote)
	if why := quoteProblem(rec.Claim, quote, source); why != "" {
		return false, why
	}
	if why := labelProblem(rec); why != "" {
		return false, why
	}
	if why := numbersProblem(rec.Claim, quote); why != "" {
		return false, why
	}
	return true, ""
}

// quoteProblem says why quote cannot ground claim against source, or "".
func quoteProblem(claim, quote, source string) string {
	if claim == "" || quote == "" {
		return "missing claim or quote"
	}
	if len([]rune(quote)) < rules.MinQuoteChars {
		return "quote too short"
	}
	// A quote must be well-formed text before it can be compared.
	//
	// Comparison normalises with strings.ToLower, which maps every invalid
	// UTF-8 byte to U+FFFD — so two DIFFERENT invalid byte sequences normalise
	// to the same string, and a fabricated quote could match a source it does
	// not occur in. Found by FuzzParse. Requiring the quote to be valid UTF-8
	// and free of U+FFFD closes that: normalisation can only ever introduce
	// U+FFFD, never other characters, so a quote containing none of it cannot
	// be matched against mangled bytes.
	if !utf8.ValidString(quote) {
		return "quote is not valid UTF-8"
	}
	if strings.ContainsRune(quote, utf8.RuneError) {
		return "quote contains a replacement character"
	}
	normQuote, normSource, found := quoteForms(quote, source)
	if !found {
		return "quote not found in source"
	}
	if instructed(normQuote, normSource) {
		return "quote is from text addressed to a model"
	}
	if danglingTail.MatchString(quote) {
		return "quote is a truncated fragment"
	}
	return reversed(claim, normQuote, normSource)
}

// labelProblem says why the record's TYPE or STRENGTH is not one draft
// knows, or "". Both may be left empty.
func labelProblem(rec Record) string {
	recType := strings.ToLower(strings.TrimSpace(rec.Type))
	if recType != "" && !rules.ClaimTypes[recType] {
		return "invalid TYPE '" + recType + "'"
	}
	strength := strings.ToLower(strings.TrimSpace(rec.Strength))
	if strength != "" && !rules.ClaimStrengths[strength] {
		return "invalid STRENGTH '" + strength + "'"
	}
	return ""
}

// numbersProblem names the claim's numbers the quote does not contain, or "".
func numbersProblem(claim, quote string) string {
	quoteNums := Numbers(quote)
	var missing []string
	for n := range Numbers(claim) {
		if !quoteNums[n] {
			missing = append(missing, n)
		}
	}
	if len(missing) == 0 {
		return ""
	}
	sort.Strings(missing)
	return "claim numbers absent from quote: " + strings.Join(missing, ", ")
}

// Numbers returns the distinct numeric tokens in s, with thousands separators
// stripped so "1,000" and "1000" compare equal.
//
// Only a well-formed thousands group loses its commas. Stripping every comma
// let a European decimal "1,5" ground the claim "15" and a citation list
// "[1,2,3]" ground "123". Digits from other scripts are folded to ASCII, so
// a claim written in them is checked rather than skipped.
func Numbers(s string) map[string]bool {
	out := map[string]bool{}
	for _, n := range numberPat.FindAllString(s, -1) {
		out[canonNumber(n)] = true
	}
	return out
}

func canonNumber(n string) string {
	n = asciiDigits(n)
	if thousandsPat.MatchString(n) {
		return strings.ReplaceAll(n, ",", "")
	}
	return n
}

// asciiDigits maps every decimal digit, in any script, to its ASCII form and
// leaves other characters alone.
func asciiDigits(s string) string {
	return strings.Map(func(r rune) rune {
		if d := digitValue(r); d >= 0 {
			return '0' + rune(d)
		}
		return r
	}, s)
}

// digitRanges lists every run of decimal digits. Go has no function giving a
// digit's value, but Unicode lays each script's digits out as a contiguous
// run of ten starting at zero, so a digit's value is its offset into its run,
// modulo ten for runs the table merges. TestDigitRangesAreRunsOfTen holds the
// table to that shape.
var digitRanges = func() [][2]rune {
	var out [][2]rune
	for _, r := range unicode.Digit.R16 {
		out = append(out, [2]rune{rune(r.Lo), rune(r.Hi)})
	}
	for _, r := range unicode.Digit.R32 {
		out = append(out, [2]rune{rune(r.Lo), rune(r.Hi)})
	}
	return out
}()

// digitValue returns the value of a decimal digit, or -1 for anything else.
func digitValue(r rune) int {
	for _, rg := range digitRanges {
		if r >= rg[0] && r <= rg[1] {
			return int(r-rg[0]) % 10
		}
	}
	return -1
}

func quoteInSource(quote, source string) bool {
	_, _, found := quoteForms(quote, source)
	return found
}

// quoteForms returns the comparison forms of quote and source, and whether
// the first occurs in the second.
func quoteForms(quote, source string) (normQuote, normSource string, found bool) {
	normQuote, normSource = Normalise(quote), Normalise(source)
	if strings.Contains(normSource, normQuote) {
		return normQuote, normSource, true
	}
	// If the model dropped hyphens or dashes present in the source (e.g.
	// "polynomial-time" vs "polynomialtime", or "score — up" vs "score up"),
	// check if the quote matches the source with dashes collapsed.
	// A quote can never invent dashes: if the quote itself contains dashes
	// that did not match above, it is ungrounded.
	if !containsDash(quote) && containsDash(source) {
		normQuote, normSource = stripDashes(normQuote), stripDashes(normSource)
		return normQuote, normSource, strings.Contains(normSource, normQuote)
	}
	return normQuote, normSource, false
}

func containsDash(s string) bool {
	return strings.ContainsAny(s, "-–—‐‑")
}

func isDash(r rune) bool {
	return strings.ContainsRune("-–—‐‑", r)
}

// stripDashes drops the dashes a model may leave out of a quote, except a
// dash touching a digit. That one is part of a number: dropping it turns the
// range "10-20" into the number 1020 and "-5" into 5, and Verify checks a
// claim's numbers against its quote. Found by FuzzParse.
func stripDashes(s string) string {
	var b strings.Builder
	var pending []rune
	previousDigit := false
	for _, r := range s {
		if isDash(r) {
			pending = append(pending, r)
			continue
		}
		if len(pending) != 0 {
			if previousDigit || unicode.IsDigit(r) {
				b.WriteString(string(pending))
			}
			pending = pending[:0]
		}
		b.WriteRune(r)
		previousDigit = unicode.IsDigit(r)
	}
	if previousDigit {
		b.WriteString(string(pending))
	}
	return strings.Join(strings.Fields(b.String()), " ")
}

// Normalise is the comparison form of source text and quotes. Two strings
// normalise equal when they are the same words in the same order, whatever
// the model or the PDF extractor did to the characters between them.
//
// Every rule here was paid for by a dropped claim. Measured over 3,217
// extraction blocks on 2026-09-06, "quote not found in source" was 552 of
// 953 drops, and the quotes were the source's words with a literal "\n"
// where a line broke, a ligature the PDF rendered as one glyph, or a
// non-breaking space. None of those is a different fact. A quote that differs
// by a word still fails.
func Normalise(s string) string {
	return strings.ToLower(canonical(s))
}

// canonical is Normalise without the case fold, so a caller can slice the
// source's own text at a position found in the folded form.
//
// Each rewrite is guarded by a cheap scan, because the overwhelming majority
// of quotes and source spans are plain ASCII with none of the characters these
// rules touch. Running a Replacer or a regex unconditionally allocates a new
// string every time even when nothing matches; skipping them keeps the common
// path to a single Fields/Join.
func canonical(s string) string {
	if strings.IndexByte(s, '\\') >= 0 {
		s = escapes.Replace(s)
	}
	if strings.IndexByte(s, '\n') >= 0 && strings.IndexByte(s, '-') >= 0 {
		s = joinHyphenBreaks(s)
	}
	if needsGlyphFold(s) {
		s = glyphs.Replace(s)
	}
	return strings.Join(strings.Fields(s), " ")
}

// joinHyphenBreaks joins a word the extractor split at a line end, but not
// digits either side of one: "10-\n20" is a range that wrapped, and joining
// it would ground the number 1020. Found by FuzzParse.
func joinHyphenBreaks(s string) string {
	var b strings.Builder
	last := 0
	for _, m := range hyphenBreak.FindAllStringIndex(s, -1) {
		if (m[0] > 0 && isASCIIDigit(s[m[0]-1])) || (m[1] < len(s) && isASCIIDigit(s[m[1]])) {
			continue
		}
		b.WriteString(s[last:m[0]])
		last = m[1]
	}
	b.WriteString(s[last:])
	return b.String()
}

func isASCIIDigit(c byte) bool { return '0' <= c && c <= '9' }

// needsGlyphFold cheaply scans for a high byte before running the glyph
// replacer (ligatures, curly quotes, invisible spaces).
func needsGlyphFold(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i]&0x80 != 0 {
			return true
		}
	}
	return false
}

var (
	// escapes turns the two-character sequences a model writes for a line
	// break or tab into the whitespace they stood for.
	escapes = strings.NewReplacer(`\n`, " ", `\r`, " ", `\t`, " ")
	// hyphenBreak joins a word the extractor split at a line end.
	hyphenBreak = regexp.MustCompile(`-\s*\n\s*`)
	// glyphs maps typographic variants onto the characters a model types,
	// and removes the invisible characters that separate the same word in
	// two renderings.
	glyphs = strings.NewReplacer(
		"“", `"`, "”", `"`, "‘", "'", "’", "'",
		"ﬁ", "fi", "ﬂ", "fl", "ﬀ", "ff", "ﬃ", "ffi", "ﬄ", "ffl",
		"\u00a0", " ", "\u00ad", "", "\u200b", "", "\ufeff", "",
	)
)

// maxRepairExtension bounds how far a truncated quote may be extended to
// reach the end of its sentence. Past this a "sentence" is a paragraph, and
// the claim was never about it.
const maxRepairExtension = 240

// repair extends a quote that is the source's own words but was cut short:
// a fragment ending on a conjunction, or a span shorter than a claim may
// cite. The extension is taken from the source, never from the model, so a
// repaired quote is verbatim by construction; Verify then judges it like any
// other. A quote the source does not contain word for word is left alone.
func repair(rec Record, source string) Record {
	quote := strings.TrimSpace(rec.SourceQuote)
	if !needsRepair(quote) {
		return rec
	}
	// Search the canonicalised source in a case fold; slice the same
	// canonicalised source, un-folded, so the result is the source's text.
	flat := canonical(source)
	low := strings.ToLower(flat)
	if len(low) != len(flat) {
		return rec // a case fold that moves bytes cannot be sliced safely
	}
	needle := strings.ToLower(canonical(quote))
	if needle == "" {
		return rec // invisible formatting is not a source span to extend
	}
	start := strings.Index(low, needle)
	if start < 0 {
		return rec
	}
	if stop := sentenceStop(flat, start+len(needle)); stop != -1 {
		rec.SourceQuote = flat[start : stop+1]
	}
	return rec
}

// needsRepair reports whether quote is one repair may extend: present, not
// already longer than an extension, and too short or cut off mid-sentence.
func needsRepair(quote string) bool {
	if quote == "" || len(quote) > maxRepairExtension {
		return false
	}
	return utf8.RuneCountInString(quote) < rules.MinQuoteChars || danglingTail.MatchString(quote)
}

// sentenceStop is the index of the first sentence-ending mark in flat at or
// after end and within maxRepairExtension of it, or -1 when there is none.
func sentenceStop(flat string, end int) int {
	limit := min(end+maxRepairExtension, len(flat))
	for i := end; i < limit; i++ {
		c := flat[i]
		if (c == '.' || c == '!' || c == '?') && (i+1 == len(flat) || flat[i+1] == ' ') {
			return i
		}
	}
	return -1
}
