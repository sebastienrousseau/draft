// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pdf

import (
	"context"
	"maps"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// DrawnList is the reference list of the PDF at path in the order the page was
// drawn, or "" when path is no PDF or the list is not found. text is the PDF
// in reading order, which every quote is checked against and which this leaves
// alone. Reading order serves prose, but on a two-column page it can put
// another column under the "References" heading, and it can set the entry
// numbers in a column of their own, away from their entries.
func DrawnList(ctx context.Context, path, text string) string {
	drawn, ok := drawnText(ctx, path)
	if !ok {
		return "" // the list in reading order is still there
	}
	return SplitDocument("", respace(NormaliseSpace(drawn), text)).References
}

// respace gives each line of drawn, a PDF's text in the order it was drawn,
// the spaces the same line has in read, its text in reading order. pdftotext
// keeps a reference with its number in the first and with its spaces in the
// second: "probedbyopticalsecondharmonicgeneration" is one word in drawn.
func respace(drawn, read string) string {
	spaced := map[string]string{}
	for _, line := range strings.Split(wholeDOI(read), "\n") {
		key := strings.Join(strings.Fields(line), "")
		if strings.Count(line, " ") > strings.Count(spaced[key], " ") {
			spaced[key] = line
		}
	}
	lines := strings.Split(drawn, "\n")
	for i, line := range lines {
		lines[i] = respaced(line, spaced)
	}
	return strings.Join(lines, "\n")
}

// brokenDOI is a DOI up to a space that reading order put after a hyphen. The
// line can end after its first slash.
var brokenDOI = regexp.MustCompile(`(\b10\.\d{4,9}/\n?\S*-) `)

// wholeDOI is text without the spaces inside its DOIs. No DOI has more hyphens
// than the passes made, and a text made to have them costs no more.
func wholeDOI(text string) string {
	for range 8 {
		text = brokenDOI.ReplaceAllString(text, "$1")
	}
	return text
}

// respaced is line with the spacing found for it: for all of it, or for what
// follows its first word, the entry number that reading order sets apart.
func respaced(line string, spaced map[string]string) string {
	if s, ok := spaced[strings.Join(strings.Fields(line), "")]; ok && strings.Count(s, " ") > strings.Count(line, " ") {
		return s
	}
	first, rest, ok := strings.Cut(line, " ")
	if !ok {
		return line
	}
	if s, ok := spaced[strings.Join(strings.Fields(rest), "")]; ok && strings.Count(s, " ") > strings.Count(rest, " ") {
		return first + " " + s
	}
	return line
}

var (
	lineHyphen = regexp.MustCompile(`(\p{L}{2,})-\n(\p{L}+)`)
	letterRun  = regexp.MustCompile(`\p{L}+`)
	// signHyphen is one before a number or a bracket on the next line, or after
	// a number before a word, which pdftotext leaves out too: "COVID-\n19",
	// "394,336-\nparameter" (2612.49418, 2027-01-02).
	signHyphen = regexp.MustCompile(`(\p{L}{2,})-\n(\p{N}+|\()|(\p{N}+)-\n(\p{L}{2,})`)
	// otherHyphen is U+2010 or U+2011, and lineDash a dash, inside a word that
	// two lines share.
	otherHyphen = regexp.MustCompile(`(\p{L})[‐‑]\n(\p{Ll})`)
	lineDash    = regexp.MustCompile(`([\p{L}\p{N}%][‒–—])\n([\p{L}\p{N}])`)
	softInside  = regexp.MustCompile(`\x{AD}+([^\n\x{AD}])`)
	// freePrefix is one that is written with a hyphen and without: "non-clinical".
	freePrefix = regexp.MustCompile(`^(?:anti|co|inter|intra|micro|mid|multi|non|over|post|pre|pseudo|quasi|re|semi|sub|super|ultra|under)$`)
	// afterHyphen is what follows a hyphen inside a line.
	afterHyphen  = regexp.MustCompile(`\p{L}-(\p{L}+)`)
	hyphenedWord = regexp.MustCompile(`\p{L}+-\p{L}+`)
)

// JoinedWords is the words of text, the PDF at path in reading order, that
// pdftotext made by joining the ends of two lines where the page may have a
// hyphen: it reads "disease-driving" and "initial-ization" alike, as one word.
// A word is listed, in lower case, when its first part is a prefix like "non",
// or a word of the text too, or is with an s, and the whole is found nowhere in
// it but at such breaks. Empty when path is no PDF.
func JoinedWords(ctx context.Context, path, text string) map[string]bool {
	out := map[string]bool{}
	drawn, ok := drawnText(ctx, path)
	if !ok {
		return out
	}
	for w := range joinedAt(drawn, text) {
		out[w] = true
	}
	small := strings.ToLower(text)
	for _, m := range signHyphen.FindAllStringSubmatch(strings.ToLower(drawn), -1) {
		word := m[1] + m[2] + m[3] + m[4]
		if strings.Contains(small, word) {
			out[strings.TrimSuffix(word, "(")] = true
		}
	}
	return out
}

// wholeWords is text with the words whole that pdftotext leaves broken at the
// end of a line, since it knows only the plain hyphen: "dis‑\ntinct" is
// "distinct", and "parent–\nchild" is one word with its dash. A soft hyphen
// inside a line is not on the page; at its end it is the sign of a broken word,
// which the reference reader looks for. Each regex pass is guarded so plain
// text pays no full-document copy.
func wholeWords(text string) string {
	if strings.Contains(text, "\u2010\n") || strings.Contains(text, "\u2011\n") {
		text = otherHyphen.ReplaceAllString(text, "$1$2")
	}
	if strings.Contains(text, "\u00ad") {
		text = softInside.ReplaceAllString(text, "$1")
	}
	if strings.Contains(text, "\u2012\n") || strings.Contains(text, "\u2013\n") || strings.Contains(text, "\u2014\n") {
		text = lineDash.ReplaceAllString(text, "$1$2")
	}
	return text
}

// joinedAt is those words, each with the length of its first part.
func joinedAt(drawn, text string) map[string]int {
	seen := map[string]int{}
	for _, w := range letterRun.FindAllString(strings.ToLower(text), -1) {
		seen[w]++
	}
	follows := map[string]bool{}
	for _, m := range afterHyphen.FindAllStringSubmatch(strings.ToLower(text), -1) {
		follows[m[1]] = true
	}
	joined, first := map[string]int{}, map[string]int{}
	for _, m := range lineHyphen.FindAllStringSubmatch(strings.ToLower(NormaliseSpace(otherHyphen.ReplaceAllString(drawn, "$1-\n$2"))), -1) {
		for w := range seen {
			at := joinOf(w, m[1], m[2])
			if at > 0 && (freePrefix.MatchString(w[:at]) || seen[w[:at]]+seen[w[:at]+"s"] > 0 || follows[w[at:]]) {
				joined[w]++
				first[w] = at
			}
		}
	}
	maps.DeleteFunc(first, func(w string, _ int) bool { return seen[w] > joined[w] })
	return first
}

// WithHyphens is text, the PDF at path in reading order, with the hyphens that
// pdftotext left out at the ends of lines, where the source shows that the page
// has them: it writes the word with a hyphen elsewhere, and never without one.
// "real-world" was read as "realworld" (2611.10664, 2027-01-01).
func WithHyphens(ctx context.Context, path, text string) string {
	drawn, ok := drawnText(ctx, path)
	if !ok {
		return text
	}
	return rehyphened(text, joinedAt(drawn, text))
}

// rehyphened is text with a hyphen after the first part of each word of first
// that text also writes as a whole hyphenated word.
func rehyphened(text string, first map[string]int) string {
	hyphened := map[string]bool{}
	for _, m := range hyphenedWord.FindAllString(strings.ToLower(text), -1) {
		hyphened[m] = true
	}
	return letterRun.ReplaceAllStringFunc(text, func(w string) string {
		small := strings.ToLower(w)
		at, ok := first[small]
		// A letter can take more bytes in lower case, and at counts those.
		if !ok || len(small) != len(w) || !hyphened[small[:at]+"-"+small[at:]] {
			return w
		}
		return w[:at] + "-" + w[at:]
	})
}

// joinOf is the length of the part of w that ends the line first and is carried
// on by next, or 0. Drawn text may run on without spaces: the line then ends on
// more than that part, and next begins with the rest.
func joinOf(w, first, next string) int {
	limit := min(len(first), len(w))
	for step := range limit {
		at := limit - step
		rest := len(w) - at
		if rest == 0 {
			continue
		}
		whole := at == len(first) || at >= minGluedPart
		wholeNext := rest == len(next) || rest >= minGluedPart
		if whole && wholeNext && strings.HasSuffix(first, w[:at]) && strings.HasPrefix(next, w[at:]) {
			return at
		}
	}
	return 0
}

// minGluedPart is the fewest letters that tell a word's part from a chance
// likeness: "trans-port" has all of "sport".
const minGluedPart = 5

// drawnText is the PDF at path in the order it was drawn, with the hyphens at
// its lines' ends.
func drawnText(ctx context.Context, path string) (string, bool) { return textOf(ctx, path, "-raw") }

// textOf is what pdftotext prints of the PDF at path in the given mode.
func textOf(ctx context.Context, path, mode string) (string, bool) {
	abs, err := filepath.Abs(path)
	if err != nil || !strings.EqualFold(filepath.Ext(path), ".pdf") {
		return "", false
	}
	out, err := runTool(ctx, 120*time.Second, "pdftotext", mode, abs, "-")
	return out, err == nil
}
