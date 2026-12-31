// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

// Package render turns a finished article's Markdown into a small document
// model and writes that model as HTML, DOCX or PDF.
//
// The Markdown stays the article: its digest is what the manifest records
// and what --verify checks, and the model is read from it, never the other
// way round. A renderer therefore cannot change what the article says, only
// how it is laid out, and each rendition is bound to the manifest by its own
// digest (ADR 0024).
//
// The model knows only what the writer is asked to produce: a title,
// headings, paragraphs, lists, the Executive Summary quote, the lead aside
// rules, tables, code and flowcharts (as steps), with bold, italic, code and
// links inside them. Anything else is
// kept as plain text rather than dropped, so a rendition never loses words.
//
// Every span of text carries the attribution sentence it belongs to, so a
// renderer marks claims without reading byte offsets itself.
package render

import "github.com/sebastienrousseau/draft/provenance"

// Article is a parsed article body.
type Article struct {
	// Title is the text of the level-one heading the article opens with,
	// which is not also kept as a block: every renderer sets it apart. A
	// level-one heading anywhere else stays a heading.
	Title  string
	Blocks []Block
	claims map[int][]string
}

// Kind is the sort of a Block.
type Kind int

// The block kinds.
const (
	Paragraph Kind = iota
	Heading
	List
	Quote
	Lead
	Rule
	Table
	CodeBlock
)

var kindNames = [...]string{"paragraph", "heading", "list", "quote", "lead", "rule", "table", "code"}

func (k Kind) String() string { return kindNames[k] }

// Block is one block of the article. Which fields are set depends on Kind:
// Spans for a paragraph or heading, Items for a list's items or
// the lines of code, Rows for a table, Children for a quote or the lead.
type Block struct {
	Kind     Kind
	Level    int // a heading's level, 1 to 6
	Ordered  bool
	Start    int // an ordered list's first number; the rest follow it
	Spans    []Span
	Items    [][]Span
	Rows     [][][]Span // a table's rows of cells; the first is its header
	Sides    []Side     // the side each of a table's columns is set to
	Children []Block
	Flow     *Flow // the flowchart a list has the steps of
}

// Side is where a column's text is set.
type Side uint8

// The sides, as the colons in the row under a table's header say.
const (
	Left Side = iota
	Center
	Right
)

// Style is a set of inline styles.
type Style uint8

// The inline styles.
const (
	Bold Style = 1 << iota
	Italic
	Code
	Sub // lowered, as the index in T<sub>safe</sub>
	Sup // raised
)

// Span is a run of text with one style. Sentence is the index of the
// attribution sentence it belongs to, or -1 for text outside every
// sentence (headings, the lead, the space between two sentences).
type Span struct {
	Text     string
	Style    Style
	Href     string
	Sentence int

	start    int  // byte offset of the text in the body
	verbatim bool // Text is body[start:start+len(Text)]
}

// Claims returns the claim IDs of attribution sentence i.
func (a Article) Claims(i int) []string {
	return a.claims[i]
}

// Parse reads body, the article Markdown the attribution was computed over,
// and attaches each of sentences to the text it covers.
func Parse(body string, sentences []provenance.Sentence) Article {
	a := Article{claims: map[int][]string{}}
	for _, s := range sentences {
		if len(s.Claims) > 0 {
			a.claims[s.Index] = s.Claims
		}
	}
	blocks := parseBlocks(splitLines(body, 0))
	if len(blocks) > 0 && blocks[0].Kind == Heading && blocks[0].Level == 1 {
		a.Title = plain(blocks[0].Spans)
		blocks = blocks[1:]
	}
	a.Blocks = attachAll(blocks, sentences)
	return a
}

// name is what a viewer shows for the article: its title, or for one that
// opens with something else, such as a digest's category line, the first
// level-one heading.
func (a Article) name() string {
	if a.Title != "" {
		return a.Title
	}
	for _, b := range a.Blocks {
		if b.Kind == Heading && b.Level == 1 {
			return plain(b.Spans)
		}
	}
	return ""
}

// plain is the text of spans without their styles.
func plain(spans []Span) string {
	n := 0
	for _, s := range spans {
		n += len(s.Text)
	}
	b := make([]byte, 0, n)
	for _, s := range spans {
		b = append(b, s.Text...)
	}
	return string(b)
}
