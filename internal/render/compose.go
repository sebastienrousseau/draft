// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package render

import (
	"slices"
	"strconv"
	"strings"
)

// The page is A4 with a 30 mm margin at each side, which leaves room to
// punch or bind it and lines of about 80 characters. Text is 10.5 points on
// one and a half lines, near black; what is secondary is smaller and dark
// grey. Every colour has at least 7:1 contrast on white (WCAG 2.2, AAA).
const (
	pageW, pageH = 595.28, 841.89 // points
	marginX      = 85.0
	marginTop    = 72.0
	marginBottom = 78.0
	bodySize     = 10.5
	noteSize     = 9.0
	indentStep   = 18.0
	bodyGap      = 7.0 // between two paragraphs
)

// The colours, as red, green and blue.
const (
	ink      = "0.114 0.114 0.122"
	grey     = "0.318 0.318 0.329"
	linkBlue = "0 0.329 0.624"
	hairline = "0.75 0.75 0.77"
)

// headingLook is how a heading of each level is set; deeper ones look like
// the last.
var headingLook = [...]struct{ size, before, after float64 }{
	{24, 0, 10}, {15, 26, 6}, {12, 18, 4}, {bodySize, 12, 3},
}

// para is a paragraph as layout sees it.
type para struct {
	atoms         []atom
	size, lead    float64
	line          float64 // in a table's row, the height of one line
	color         string
	bold          bool
	indent        float64
	before, after float64
	marker        string // a list item's bullet or number, hung in the indent
	label         *elem  // the marker's structure element
	elem          *elem
	level         int     // a heading's level, 0 for any other paragraph
	cells         []*cell // a table's row
	rows          int     // on a table's first row, how many it has
	flow          *Flow   // a chart to draw
	drawing       *drawing
	rule          bool // a horizontal rule: a drawn line, not characters
	keep          bool // it stays on the page of what follows
}

// composer turns an article's blocks into paragraphs and their elements.
type composer struct {
	paras   []para
	heading int // the level of the last heading, 0 before the first
}

func compose(a Article, doc *elem) []para {
	c := &composer{}
	if a.Title != "" {
		c.head(doc, 1, []Span{{Text: a.Title, Sentence: -1}}, 0)
	}
	c.blocks(doc, a.Blocks, 0)
	return withoutLooseRules(c.paras)
}

func (c *composer) blocks(in *elem, blocks []Block, indent float64) {
	for i, bl := range blocks {
		switch bl.Kind {
		case Heading:
			c.head(in, bl.Level, bl.Spans, indent)
		case List:
			c.list(in, bl, indent)
		case Quote, Lead:
			c.blocks(in.child(quoteTag(bl)), bl.Children, indent+indentStep)
		case Table:
			c.table(in, bl, indent)
		case CodeBlock:
			c.code(in, bl, indent)
		case Rule:
			c.paras = append(c.paras, para{rule: true, size: bodySize, lead: 1, indent: indent, before: 12, after: 12})
		default:
			c.text(in, bl.Spans, indent)
			c.setPlace(bl, blocks[i+1:])
		}
	}
}

// setPlace gives the paragraph just added the look of its place: next to
// what follows it, as a quotation is to its source and a label to its list,
// or as secondary text.
func (c *composer) setPlace(bl Block, next []Block) {
	p := &c.paras[len(c.paras)-1]
	if len(next) > 0 && isAttribution(next[0]) {
		p.keep = true
	}
	if len(next) > 0 && next[0].Kind == List && isLabel(bl) {
		p.keep, p.before = true, 14
	}
	if isAttribution(bl) || isRecord(bl) {
		c.setNote(len(c.paras) - 1)
	}
}

// isLabel reports a paragraph all in bold, such as "Key takeaways".
func isLabel(b Block) bool {
	return !slices.ContainsFunc(b.Spans, func(s Span) bool { return s.Style&Bold == 0 })
}

// quoteTag is what a quoted block is to a reader: a quotation, or for the
// summaries that hold a list, and the lead, a text beside the main one.
func quoteTag(bl Block) string {
	if bl.Kind == Lead {
		return "Aside"
	}
	for _, b := range bl.Children {
		if b.Kind == List {
			return "Aside"
		}
	}
	return "BlockQuote"
}

// isAttribution reports whether a paragraph names the source of the
// quotation above it.
func isAttribution(b Block) bool {
	return b.Kind == Paragraph && strings.HasPrefix(plain(b.Spans), "— ")
}

// isRecord reports whether a paragraph is set line by line, as the dates,
// the source and the disclosure under a digest's title are: facts to look
// up rather than text to read.
func isRecord(b Block) bool {
	return slices.ContainsFunc(b.Spans, func(s Span) bool { return s.Text == lineBreak })
}

// head adds a heading. Levels never skip one going down, whatever the
// Markdown does, since a reader steps through them.
func (c *composer) head(in *elem, level int, spans []Span, indent float64) {
	if c.heading == 0 { // a line above the title, such as a digest's category
		for i := range c.paras {
			c.setNote(i)
		}
	}
	level = min(level, c.heading+1)
	c.heading = level
	look := headingLook[min(level, len(headingLook))-1]
	e := in.child("H" + strconv.Itoa(level))
	c.paras = append(c.paras, para{atoms: atoms(spans, e), size: look.size, lead: look.size * 1.25, color: ink, bold: true,
		indent: indent, before: look.before, after: look.after, elem: e, level: level, keep: true})
}

func (c *composer) text(in *elem, spans []Span, indent float64) {
	e := in.child("P")
	c.paras = append(c.paras, para{atoms: atoms(spans, e), size: bodySize, lead: bodySize * 1.5, color: ink,
		indent: indent, before: bodyGap, after: bodyGap, elem: e})
}

// setNote sets paragraph i as secondary text.
func (c *composer) setNote(i int) {
	p := &c.paras[i]
	if !p.rule {
		p.size, p.lead, p.color, p.before = noteSize, noteSize*1.5, grey, 4
	}
}

func (c *composer) list(in *elem, bl Block, indent float64) {
	if bl.Flow != nil {
		c.paras = append(c.paras, para{flow: bl.Flow, size: flowSize, indent: indent, before: 10, after: 10, elem: in.child("Figure"), keep: true})
	}
	list := in.child("L")
	list.attr = listNumbering(bl.Ordered)
	for i, it := range bl.Items {
		item := list.child("LI")
		label := item.child("Lbl")
		c.text(item.child("LBody"), it, indent)
		p := &c.paras[len(c.paras)-1]
		p.label, p.marker, p.before, p.after = label, "•", 4, 4
		if bl.Ordered {
			p.marker = strconv.Itoa(bl.Start+i) + "."
		}
	}
}

// code sets lines of code as they are, spaces included.
func (c *composer) code(in *elem, bl Block, indent float64) {
	e := in.child("P")
	inside := e.child("Code")
	p := para{size: noteSize, lead: noteSize * 1.5, color: ink, indent: indent + indentStep, before: 10, after: 10, elem: e}
	for _, l := range bl.Items {
		for k, s := range l {
			text := strings.ReplaceAll(s.Text, "\t", "    ")
			p.atoms = append(p.atoms, atom{runes: []rune(asLetters.Replace(text)), style: Code, sentence: s.Sentence, elem: inside, broken: k == 0})
		}
	}
	c.paras = append(c.paras, p)
}

// withoutLooseRules drops a rule with nothing after it to set apart, or a
// heading, whose own space does that better than a line.
func withoutLooseRules(paras []para) []para {
	var out []para
	for i, p := range paras {
		if p.rule && (len(out) == 0 || i+1 == len(paras) || paras[i+1].level > 0 || paras[i+1].rule) {
			continue
		}
		out = append(out, p)
	}
	return out
}
