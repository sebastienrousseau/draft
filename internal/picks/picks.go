// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

// Package picks lets a model pick a section's findings by number.
//
// Asked for claims with their quotes, a model writes each finding twice:
// once as the claim, once more copied out of the source. On a local model
// that is where an extraction's time goes: qwen3.5:4b on an 8 GB machine
// reads 170 tokens a second and writes 13, and a claim cost it 90 to 190
// tokens (2026-12-26). Here the program numbers the sentences, the model
// answers with the numbers of those that state a finding, and the program
// copies the sentence. A claim costs four tokens, and it cannot misquote or
// reword its source, because the model never writes any of it.
//
// Nothing is trusted for that. The records built here go through the same
// gate as every other claim (claims.Parse), against the same section.
package picks

import (
	"regexp"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	// minWords is the shortest sentence offered. Below it a line is a
	// heading, a figure's label or a list marker the reader left behind.
	minWords = 6
	// headingWords is the longest line taken for a heading.
	headingWords = 12
	// tokensPerPick bounds an answer: a pick is about four tokens, and one
	// that needs more than this has started to loop.
	tokensPerPick = 8
	answerTokens  = 64
)

// Label matches the name of an abstract's part, which stands before a colon on
// the line of its first sentence.
const Label = `(?:Aims?|Background|Conclusions?|Discussion|Findings|Interpretation|Introduction|Methods?|Objectives?|Purpose|Results)`

var (
	paragraphs = regexp.MustCompile(`\n[^\S\n]*\n|\f`)
	// itemStart is a list item, a statement of its own whatever ends it.
	// So is a part of an abstract after its label.
	itemStart = WithLabel(`^\s*(?:[-*+•]|\d{1,2}[.)]|LABEL:)\s+`)
	// gluedLabel is that label without its colon, as BMC sets it.
	gluedLabel = WithLabel(`^(\s*LABEL\s+)\p{Lu}`)
	// partLabel is that label in the middle of a paragraph.
	partLabel = WithLabel(`^LABEL: `)
	// structure is a line that is not prose: a heading, a table row, a tag.
	structure = regexp.MustCompile(`^\s*(?:#|\||<)`)
	// caption is a figure's or table's own line, which names and does not
	// state. "Table 2 shows that ..." goes on in lower case and is a sentence.
	caption = regexp.MustCompile(`^(?:Figure|Fig\.|Table|Algorithm|Listing)\s+\d+[a-z]?(?:[.:|]|\s+[A-Z])`)
	// label is a caption's own number, whose full stop ends no sentence.
	label = regexp.MustCompile(`^(?:Figure|Fig\.|Table|Algorithm|Listing)\s+\d+[a-z]?\.$`)
	// numbering opens a numbered heading, and a numbered list item too.
	numbering = regexp.MustCompile(`^\s*(?:\d{1,2}|[A-Z])\.(?:\d{1,2}\.?)*\s+`)
	// signpost is a sentence that only says where something else is. The
	// prompt asks for these to be left out, and qwen3.5:4b picks them.
	signpost = regexp.MustCompile(`^(?:In this (?:section|subsection|appendix), we\b|(?:Section|Appendix) [\w.]+ (?:describes|presents|discusses|provides|reports|outlines|introduces|gives|covers|details|reviews)\b|The (?:rest|remainder) of (?:this|the) (?:paper|section|document|article) is (?:organi[sz]ed|structured)\b)|\b(?:is|are) (?:shown|discussed|described|listed|summari[sz]ed|presented|given|provided|detailed) (?:below|in (?:Section|Figure|Fig\.|Table|Appendix) [\w.]+)\.$`)
	// abbreviation is a full stop that ends no sentence.
	abbreviation = regexp.MustCompile(`(?:^|[\s(])(?:al|e\.g|i\.e|cf|vs|etc|Fig|Figs|Eq|Eqs|Sec|Sect|App|Assump|Cor|Def|Defs|Lem|Prop|Rem|Thm|Ref|Refs|No|Dr|Prof|Mr|Ms|Mrs|St|[A-Z])\.$`)
	// dependent opens a sentence that says nothing without the one before.
	dependent = regexp.MustCompile(`^(?:It|Its|They|Their|Them|This|These|Those|Such|He|She|Here|Both|However|Thus|Therefore|Hence|Moreover|Furthermore|Similarly|Conversely|Otherwise|Consequently|As a result|In contrast)\b`)
	pick      = regexp.MustCompile(`"(\d{1,4}) ([a-z]+)"`)
	future    = regexp.MustCompile(`(?i)\b(?:future work|we plan to|we intend to|remains? to be|is left (?:to|for))\b`)
	hedge     = regexp.MustCompile(`(?i)\b(?:may|might|could|suggests?|suggesting|likely|unlikely|possibly|perhaps|appears? to|seems?|potentially|probably|preliminary|expected to)\b`)
)

// WithLabel is pat with Label in LABEL's place.
func WithLabel(pat string) *regexp.Regexp {
	return regexp.MustCompile(strings.ReplaceAll(pat, "LABEL", Label))
}

// Sentences are the statements of body a model may pick, in order. Text that
// is no whole sentence (headings, captions, table rows, the labels of a
// figure) is left out: a small model offered it picks it.
//
// Each is a run of body with its whitespace folded to single spaces, which is
// how the gate compares a quote. A sentence that leans on the one before it
// ("This raises the cost") carries that one with it.
func Sentences(body string) []string {
	var out []string
	for _, para := range paragraphs.Split(body, -1) {
		for _, block := range blocks(para) {
			out = append(out, statements(block)...)
		}
	}
	return out
}

// blocks splits a paragraph where a line starts something of its own, and
// drops the lines that are not prose.
func blocks(para string) []string {
	var out []string
	open := false  // a line may continue the last block
	ended := false // the last line closed its sentence
	lines := strings.Split(para, "\n")
	for i, line := range lines {
		if structure.MatchString(line) || i+1 < len(lines) && heading(line, lines[i+1], open, ended) {
			open = false
			continue
		}
		mark := itemStart.FindString(line)
		if m := gluedLabel.FindStringSubmatch(line); m != nil {
			mark = m[1]
		}
		text := strings.Join(strings.Fields(line[len(mark):]), " ")
		ended = ends(text)
		if open && mark == "" {
			out[len(out)-1] += " " + text
			continue
		}
		out = append(out, text)
		open = true
	}
	return out
}

// heading reports whether line is a heading that the reader left on top of
// its text, next. Joined to it, the heading becomes the start of a sentence
// the source does not have. A line of a wrapped sentence must not be taken
// for one, or the sentence loses its beginning. So a heading never follows
// an unfinished sentence; a numbered one is all capitalised words; and a
// plain one opens a block and is far shorter than the line under it, where a
// wrapped line is about as long.
func heading(line, next string, open, ended bool) bool {
	words := strings.Fields(line)
	if open && !ended {
		return false
	}
	if len(words) == 0 || len(words) > headingWords || !opens(strings.TrimSpace(next)) || strings.ContainsAny(line[len(strings.TrimRight(line, " \t"))-1:], ".,;:!?-") {
		return false
	}
	if number := numbering.FindString(line); number != "" {
		return titled(strings.Fields(line[len(number):]))
	}
	return !open && 5*len(line) < 3*len(next)
}

// titled reports whether every longer word is capitalised.
func titled(words []string) bool {
	for _, w := range words {
		if r, _ := utf8.DecodeRuneInString(w); len(w) > 3 && unicode.IsLower(r) {
			return false
		}
	}
	return true
}

// statements are the whole sentences of one block.
func statements(block string) []string {
	var out []string
	previous := ""
	for _, s := range split(block) {
		s = partLabel.ReplaceAllString(s, "")
		if !whole(s) {
			previous = ""
			continue
		}
		joined := s
		if previous != "" && dependent.MatchString(s) {
			joined = previous + " " + s
		}
		out = append(out, joined)
		previous = s
	}
	return out
}

// split cuts block after each full stop, question or exclamation mark that a
// new sentence follows.
func split(block string) []string {
	words := strings.Fields(block)
	var out []string
	start := 0
	for i, w := range words {
		last := i+1 == len(words)
		if !last && (!ends(w) || !opens(words[i+1]) || abbreviation.MatchString(w)) {
			continue
		}
		so := strings.Join(words[start:i+1], " ")
		if !last && label.MatchString(so) {
			continue
		}
		out = append(out, so)
		start = i + 1
	}
	return out
}

func ends(word string) bool {
	w := strings.TrimRight(word, `"'”’)]`)
	return w != "" && strings.ContainsRune(".!?", rune(w[len(w)-1]))
}

func opens(word string) bool {
	r, _ := utf8.DecodeRuneInString(strings.TrimLeft(word, `"'“‘([`))
	return unicode.IsUpper(r) || unicode.IsDigit(r)
}

// whole reports whether s reads as a full sentence of prose.
func whole(s string) bool {
	words := strings.Fields(s)
	if len(words) < minWords || !ends(s) || !opens(s) || caption.MatchString(s) || signpost.MatchString(s) {
		return false
	}
	prose := 0
	for _, w := range words {
		if r, _ := utf8.DecodeRuneInString(w); unicode.IsLower(r) {
			prose++
		}
	}
	return 2*prose >= len(words)
}

// AnswerTokens is the most an answer about n sentences may need. It is what
// stops a model that loops after a second instead of a minute.
func AnswerTokens(n int) int { return answerTokens + n*tokensPerPick }

// Schema is the JSON Schema of an answer: {"facts": ["3 metric", ...]}. One
// list in the source's order, so a repeat is seen the moment it comes.
func Schema() map[string]any {
	return map[string]any{
		"type": "object", "additionalProperties": false, "required": []any{"facts"},
		"properties": map[string]any{
			"facts": map[string]any{"type": "array", "items": map[string]any{"type": "string", "minLength": 1}},
		},
	}
}

// Claims turns a model's answer about sentences into the claim blocks
// an extraction answers with, so that everything after it (the cache, the
// gate, the pool) reads one format.
//
// Numbers must climb. The first that does not is where a small model has
// begun to repeat itself, and the rest of the answer is ignored; an answer
// cut short keeps the picks it had. A number with no sentence is ignored.
func Claims(answer string, sentences []string) string {
	var out []string
	last := 0
	for _, m := range pick.FindAllStringSubmatch(answer, -1) {
		n, _ := strconv.Atoi(m[1]) // the pattern admits only digits
		if n <= last {
			break
		}
		last = n
		if n > len(sentences) {
			break
		}
		s := sentences[n-1]
		out = append(out, "CLAIM: "+s+"\nSOURCE_QUOTE: \""+s+"\"\nTYPE: "+m[2]+"\nSTRENGTH: "+strength(s))
	}
	if out == nil {
		return "NONE"
	}
	return strings.Join(out, "\n---\n")
}

// strength reads how firmly a sentence speaks from its own words. The model
// is not asked: qwen3.5:4b called "an attacker may gain access" demonstrated.
func strength(s string) string {
	switch {
	case future.MatchString(s):
		return "speculation-or-future-work"
	case hedge.MatchString(s):
		return "hedged"
	}
	return "demonstrated"
}
