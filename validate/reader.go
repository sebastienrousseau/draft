// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package validate

import (
	"fmt"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/sebastienrousseau/draft/skeleton"
)

// The Reader View rules. Safari's and Firefox's Reader View, feed readers and
// search snippets show an article as one column in source order, without the
// page around it: a reference to a sidebar points at nothing, a second H1
// competes with the title, and the skeleton's limits keep paragraphs short
// and headings frequent enough for a narrow column.

var (
	// spatialPat finds a reference to page layout. It is narrow on purpose:
	// "on the right track" and "moved to the left" are prose, not layout.
	spatialPat = regexp.MustCompile(`(?i)\bside ?bar\b|\b(?:chart|table|figure|graph|image|box|panel|graphic|column)s? (?:on|to) the (?:right|left)\b|\b(?:see|seen|shown|pictured|illustrated|listed|displayed) (?:on|to) the (?:right|left)\b|\b(?:right|left)-hand (?:column|side|panel)\b`)
	// listItemPat is a Markdown list item, which is not a prose paragraph.
	listItemPat = regexp.MustCompile(`^(?:[-*+]|\d+[.)])\s`)
)

// readerErrors reports what would read badly in Reader View or a search
// result: always a second H1 and layout references, and the skeleton's
// limits where it sets them.
func readerErrors(md string, sk skeleton.Skeleton) []string {
	var errs []string
	if n := h1Lines(md); n > 1 {
		errs = append(errs, fmt.Sprintf("has %d H1 headings; an article has exactly one, its title", n))
	}
	if m := layoutRef(md); m != "" {
		errs = append(errs, fmt.Sprintf("refers to page layout (%q), which Reader View and feeds do not show; refer to content in reading order", m))
	}
	if e := titleError(md, sk.MaxTitleChars); e != "" {
		errs = append(errs, e)
	}
	if n := longParagraphs(md, sk.MaxParagraphSentences); n > 0 {
		errs = append(errs, fmt.Sprintf("%d paragraph(s) run past %d sentences; split them", n, sk.MaxParagraphSentences))
	}
	return append(errs, headingGapErrors(md, sk.MaxWordsPerHeading)...)
}

// h1Lines counts the lines that open with "# ".
func h1Lines(md string) int {
	n := strings.Count(md, "\n# ")
	if strings.HasPrefix(md, "# ") {
		n++
	}
	return n
}

// Every layout reference spatialPat finds contains "right", "left" or
// "side", at most layoutBefore bytes into it and ending at most
// layoutAfter bytes past the anchor's start.
const (
	layoutBefore = 24
	layoutAfter  = 24
)

// RefersToLayout reports text that points at a place on a page, as in "the
// right-hand side", which an article's checks refuse.
func RefersToLayout(text string) bool { return layoutRef(text) != "" }

// layoutRef is the first reference to page layout in md, or "". Matching
// spatialPat over a whole article cost five times the rest of validation
// (2026-12-23), so it runs only around each anchor word, on a window
// widened to whole words so its \b boundaries read as they do in md.
func layoutRef(md string) string {
	for i := 0; i < len(md); i++ {
		if !layoutAnchorAt(md, i) {
			continue
		}
		start, end := max(0, i-layoutBefore), min(len(md), i+layoutAfter)
		for start > 0 && wordByte(md[start-1]) {
			start--
		}
		for end < len(md) && wordByte(md[end]) {
			end++
		}
		if m := spatialPat.FindString(md[start:end]); m != "" {
			return m
		}
	}
	return ""
}

// layoutAnchorAt says whether "right", "left" or "side", in any case,
// starts at md[i].
func layoutAnchorAt(md string, i int) bool {
	switch md[i] | 0x20 {
	case 'r', 'l', 's':
	default:
		return false
	}
	for _, w := range [...]string{"right", "left", "side"} {
		if len(md)-i >= len(w) && strings.EqualFold(md[i:i+len(w)], w) {
			return true
		}
	}
	return false
}

// wordByte is a byte \b counts as part of a word: Go's \b is ASCII only.
func wordByte(c byte) bool {
	return c == '_' || '0' <= c && c <= '9' || 'a' <= c|0x20 && c|0x20 <= 'z'
}

func titleError(md string, limit int) string {
	if limit <= 0 || !strings.HasPrefix(md, "# ") {
		return ""
	}
	title, _, _ := strings.Cut(md[2:], "\n")
	title = strings.TrimSpace(strings.ReplaceAll(title, "*", ""))
	if n := utf8.RuneCountInString(title); n > limit {
		return fmt.Sprintf("title is %d characters; keep it within %d so search results show it whole", n, limit)
	}
	return ""
}

// minTitleFields is the fewest fields of a title line that may be left, the
// "#" and three words: "On rails" alone names no subject.
const minTitleFields = 4

// DropSubtitle is md with its title cut at the colon, when the whole title is
// over limit characters and what stands before the colon is within it. A
// small model asked twice for a shorter title gave the same one back.
func DropSubtitle(md string, limit int) (string, bool) {
	if titleError(md, limit) == "" {
		return md, false
	}
	line, _, _ := strings.Cut(md, "\n")
	head, _, ok := strings.Cut(line, ": ")
	if !ok || strings.Contains(head, "*") || len(strings.Fields(head)) < minTitleFields || titleError(head, limit) != "" {
		return md, false
	}
	return strings.Replace(md, line, head, 1), true
}

// proseParagraph says whether a blank-line paragraph is prose: not a
// heading, markup, a quote, a table or a list.
func proseParagraph(p string) bool {
	t := strings.TrimSpace(p)
	if t == "" || listItemPat.MatchString(t) {
		return false
	}
	switch t[0] {
	case '#', '<', '>', '|':
		return false
	}
	return true
}

func longParagraphs(md string, limit int) int {
	if limit <= 0 {
		return 0
	}
	n := 0
	eachParagraph(md, func(p string) {
		if proseParagraph(p) && sentenceCount(p) > limit {
			n++
		}
	})
	return n
}

// headingGapErrors reports each "## " or "### " section whose text runs past
// limit words before the next heading. The opening, before the first
// section, is the skeleton's lead and is not counted.
func headingGapErrors(md string, limit int) []string {
	if limit <= 0 {
		return nil
	}
	var errs []string
	heading, words := "", 0
	flush := func() {
		if heading != "" && words > limit {
			errs = append(errs, fmt.Sprintf("section %q runs %d words without a heading; add a \"### \" subheading at least every %d words", heading, words, limit))
		}
	}
	for line := range strings.SplitSeq(md, "\n") {
		if h, ok := sectionHeading(line); ok {
			flush()
			heading, words = h, 0
			continue
		}
		words += WordCount(line)
	}
	flush()
	return errs
}

// sectionHeading is the text of a "## " to "###### " heading line, as
// `^#{2,6}\s+(.*)$` reads it, without a regexp run on every line.
func sectionHeading(line string) (string, bool) {
	rest := strings.TrimLeft(line, "#")
	if n := len(line) - len(rest); n < 2 || n > 6 || rest == "" || !strings.ContainsRune("\t\n\f\r ", rune(rest[0])) {
		return "", false
	}
	return strings.TrimSpace(rest), true
}

// SentenceEnds is the byte offset just past each sentence in text. A full
// stop, question or exclamation mark ends one when what follows, after
// spaces, closing quotes, brackets or emphasis, starts a new sentence (a
// capital, a digit, an opening quote or bracket) or ends the text; so "3.5"
// and "e.g. this" do not.
func SentenceEnds(text string) []int {
	var ends []int
	eachSentenceEnd(text, func(j int) { ends = append(ends, j) })
	return ends
}

// sentenceCount is len(SentenceEnds(text)) without building the slice.
func sentenceCount(text string) int {
	n := 0
	eachSentenceEnd(text, func(int) { n++ })
	return n
}

// eachSentenceEnd calls f with each offset SentenceEnds returns, in order.
func eachSentenceEnd(text string, f func(int)) {
	for i := 0; i < len(text); i++ {
		if !strings.ContainsRune(".!?", rune(text[i])) {
			continue
		}
		if j, ok := sentenceBreak(text, i+1); ok {
			f(j)
			i = j - 1
		}
	}
}

// sentenceBreak says whether a stop just before j ends a sentence, and
// where that sentence ends once closing quotes, brackets and emphasis are
// taken in.
func sentenceBreak(text string, j int) (int, bool) {
	for j < len(text) && strings.ContainsRune(`"'*_)]”’`, rune(text[j])) {
		j++
	}
	if j < len(text) && !unicode.IsSpace(rune(text[j])) {
		return j, false
	}
	rest := strings.TrimLeft(text[j:], " \t\r\n")
	if rest == "" {
		return j, true
	}
	r, _ := utf8.DecodeRuneInString(rest)
	return j, unicode.IsUpper(r) || unicode.IsDigit(r) || strings.ContainsRune(`"'“‘[(*_`, r)
}

// SplitLongParagraphs splits each prose paragraph of more than limit
// sentences into the fewest near-equal paragraphs within it, at sentence
// ends: a deterministic edit that changes no word, where a rewrite would
// cost a generation. It returns the article and how many it split.
func SplitLongParagraphs(md string, limit int) (string, int) {
	if limit <= 0 {
		return md, 0
	}
	parts := strings.SplitAfter(md, "\n\n")
	split := 0
	for i, p := range parts {
		body := strings.TrimRight(p, "\n")
		ends := SentenceEnds(body)
		if !proseParagraph(body) || len(ends) <= limit {
			continue
		}
		parts[i] = splitAt(body, ends, limit) + p[len(body):]
		split++
	}
	return strings.Join(parts, ""), split
}

// splitAt cuts body, whose sentences end at ends, into the fewest
// near-equal paragraphs of at most limit sentences.
func splitAt(body string, ends []int, limit int) string {
	pieces := (len(ends) + limit - 1) / limit
	var b strings.Builder
	start := 0
	for k := 1; k < pieces; k++ {
		cut := ends[k*len(ends)/pieces-1]
		b.WriteString(strings.TrimSpace(body[start:cut]) + "\n\n")
		start = cut
	}
	b.WriteString(strings.TrimSpace(body[start:]))
	return b.String()
}
