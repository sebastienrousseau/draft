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
	h1LinePat  = regexp.MustCompile(`(?m)^# `)
	// listItemPat is a Markdown list item, which is not a prose paragraph.
	listItemPat = regexp.MustCompile(`^(?:[-*+]|\d+[.)])\s`)
	headingPat  = regexp.MustCompile(`^#{2,6}\s+(.*)$`)
)

// readerErrors reports what would read badly in Reader View or a search
// result: always a second H1 and layout references, and the skeleton's
// limits where it sets them.
func readerErrors(md string, sk skeleton.Skeleton) []string {
	var errs []string
	if n := len(h1LinePat.FindAllStringIndex(md, -1)); n > 1 {
		errs = append(errs, fmt.Sprintf("has %d H1 headings; an article has exactly one, its title", n))
	}
	if m := spatialPat.FindString(md); m != "" {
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
	for _, p := range Paragraphs(md) {
		if proseParagraph(p) && len(SentenceEnds(p)) > limit {
			n++
		}
	}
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
	for _, line := range strings.Split(md, "\n") {
		if m := headingPat.FindStringSubmatch(line); m != nil {
			flush()
			heading, words = strings.TrimSpace(m[1]), 0
			continue
		}
		words += WordCount(line)
	}
	flush()
	return errs
}

// SentenceEnds is the byte offset just past each sentence in text. A full
// stop, question or exclamation mark ends one when what follows, after
// spaces, closing quotes, brackets or emphasis, starts a new sentence (a
// capital, a digit, an opening quote or bracket) or ends the text; so "3.5"
// and "e.g. this" do not.
func SentenceEnds(text string) []int {
	var ends []int
	for i := 0; i < len(text); i++ {
		if !strings.ContainsRune(".!?", rune(text[i])) {
			continue
		}
		if j, ok := sentenceBreak(text, i+1); ok {
			ends = append(ends, j)
			i = j - 1
		}
	}
	return ends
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
