// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package check

import (
	"strings"
	"unicode"

	"github.com/sebastienrousseau/draft/internal/pdf"
)

// sentence is one sentence of the manuscript's body and the line it starts on.
type sentence struct {
	line int
	text string
}

// bodyLines is the manuscript's sentences, without its reference list. A
// sentence may run over several lines, and ends at a blank line.
func bodyLines(text string, doc pdf.Document) []sentence {
	skipFrom, skipTo := listLines(text, doc.References)
	var b sentenceBuilder
	for i, l := range strings.Split(text, "\n") {
		inList := i+1 >= skipFrom && i+1 <= skipTo
		if inList || strings.TrimSpace(l) == "" {
			b.flush()
			continue
		}
		for _, part := range splitSentences(l) {
			b.add(i+1, part)
		}
	}
	b.flush()
	return b.out
}

// sentenceBuilder joins the pieces of a sentence across lines.
type sentenceBuilder struct {
	out   []sentence
	cur   strings.Builder
	start int
}

func (b *sentenceBuilder) add(line int, p piece) {
	if b.start == 0 {
		b.start = line
	}
	if b.cur.Len() > 0 {
		b.cur.WriteByte(' ')
	}
	b.cur.WriteString(p.text)
	if p.ends {
		b.flush()
	}
}

func (b *sentenceBuilder) flush() {
	if t := strings.TrimSpace(b.cur.String()); t != "" {
		b.out = append(b.out, sentence{line: b.start, text: t})
	}
	b.cur.Reset()
	b.start = 0
}

// listLines is the first and last line of the reference list in text, from
// 1, or 0 and 0 when there is none.
func listLines(text, list string) (int, int) {
	list = strings.TrimSpace(list)
	if list == "" {
		return 0, 0
	}
	at := strings.Index(text, list)
	if at < 0 {
		return 0, 0
	}
	from := strings.Count(text[:at], "\n") + 1
	return from, from + strings.Count(list, "\n")
}

// piece is a stretch of one line, and whether a sentence ends with it.
type piece struct {
	text string
	ends bool
}

// splitSentences cuts a line at each sentence end: a full stop, question or
// exclamation mark followed by a space and a capital letter, or by the end
// of the line when the line ends with one.
func splitSentences(line string) []piece {
	var out []piece
	rest := strings.TrimSpace(line)
	start := 0
	// Range advances over the original line even when a boundary is rejected.
	for i := range rest {
		if sentenceBoundary(rest, i) {
			out = append(out, piece{text: strings.TrimSpace(rest[start : i+1]), ends: true})
			start = i + 1
		}
	}
	if tail := strings.TrimSpace(rest[start:]); tail != "" {
		out = append(out, piece{text: tail, ends: endsSentence(tail)})
	}
	return out
}

func sentenceBoundary(s string, i int) bool {
	tail := s[i:]
	return len(tail) >= 3 && strings.IndexByte(".?!", tail[0]) != -1 && tail[1] == ' ' && unicode.IsUpper(rune(tail[2])) && !abbreviation(s[:i])
}

func endsSentence(s string) bool {
	return strings.ContainsAny(s[len(s)-1:], ".?!") && !abbreviation(s[:len(s)-1])
}

// abbreviation reports text ending in "et al", "e.g", "Fig" and the like,
// whose full stop does not end a sentence.
func abbreviation(before string) bool {
	word := before[strings.LastIndexAny(before, " (")+1:]
	switch strings.ToLower(word) {
	case "al", "e.g", "i.e", "fig", "eq", "sec", "vs", "cf", "no", "vol", "pp", "dr", "mr", "ms":
		return true
	}
	return len(word) == 1 && unicode.IsUpper(rune(word[0]))
}
