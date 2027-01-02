// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package render

import (
	"fmt"
	"strconv"
	"strings"
)

// The PDF is written for everybody who reads it: tagged for screen readers
// (structure.go), with bookmarks, a title and a language, in fonts that are
// embedded, and archivable. It meets PDF/UA-2 and the accessibility profile
// of Well-Tagged PDF, and PDF/A-4f, as far as a program can check them:
// TestThePDFPassesVeraPDF asks the checker, where it is installed.
//
// Each sentence that rests on claims gets one named destination per claim
// where it starts ("c0123456789_s4"), so a reader can jump to it and a tool
// can find it; links are URI annotations.
//
// There is no shaping: each character is one glyph at the font's advance,
// which is right for Latin, Greek and Cyrillic, and the fonts have no glyphs
// for scripts that need more. A character without a glyph fails the PDF.

// page is a page's content and the elements its marked content belongs to,
// by number.
type page struct {
	b     strings.Builder
	marks []*elem
	id    int
}

// dest is a named destination, annot a link, and bookmark a heading in the
// outline.
type dest struct {
	name string
	page int
	x, y float64
	elem *elem
}

type annot struct {
	page       int
	x0, y0, x1 float64
	y1         float64
	uri, text  string
	elem       *elem
	id         int
}

type bookmark struct {
	level int
	title string
	at    dest
}

// layout places lines on pages, and records the characters each face draws,
// in the order it first does: a character's place in that order is its code.
type layout struct {
	a         Article
	pages     []*page
	y         float64 // the foot of the last line
	fresh     bool    // nothing is on the page yet
	dests     []dest
	named     map[string]bool
	annots    []*annot
	bookmarks []bookmark
	codes     [faceCount]map[rune]int
	drawn     [faceCount][]rune
}

func writePDF(a Article, meta Meta) ([]byte, error) {
	doc := &elem{tag: "Document"}
	l := &layout{a: a, named: map[string]bool{}}
	l.newPage()
	rows, err := setRows(compose(a, doc))
	if err != nil {
		return nil, err
	}
	l.place(rows)
	l.address(doc, meta)
	l.footers()
	return l.document(doc, meta), nil
}

func (l *layout) newPage() {
	l.pages = append(l.pages, &page{})
	l.y, l.fresh = pageH-marginTop, true
}

func (l *layout) page() *page { return l.pages[len(l.pages)-1] }

// row draws one line, or a rule.
func (l *layout) row(r row) {
	if !l.fresh {
		l.y -= r.before
	}
	l.y -= r.para.lead
	l.fresh = false
	x := marginX + r.para.indent
	if r.para.rule {
		l.artifact("/Type /Layout", strokeLine(x, l.y, pageW-marginX, hairline))
		return
	}
	if r.para.cells != nil {
		l.tableRow(r.para)
		return
	}
	if r.para.drawing != nil {
		l.flowchart(r.para)
		return
	}
	if r.first && r.para.level > 0 {
		at := dest{page: len(l.pages) - 1, x: x, y: l.y + r.para.lead, elem: r.para.elem}
		l.bookmarks = append(l.bookmarks, bookmark{level: r.para.level, title: r.para.text(), at: at})
	}
	if r.first && r.para.marker != "" {
		l.marked(r.para.label, r.para.color, l.words([]atom{r.marker}, x, l.y, r.para.size))
	}
	l.line(r.atoms, r.para, x+r.hang)
}

// text is what a paragraph says, for its bookmark.
func (p para) text() string {
	var b strings.Builder
	for _, a := range p.atoms {
		if a.space || a.broken {
			b.WriteByte(' ')
		}
		b.WriteString(string(a.runes))
	}
	return strings.TrimSpace(b.String())
}

// line draws a line's words from x, those of one element at a time.
func (l *layout) line(words []atom, p *para, x float64) {
	for i := 0; i < len(words); {
		start, j := x, i
		for ; j < len(words) && words[j].elem == words[i].elem; j++ {
			x += words[j].lead()
			l.mark(words[j], p.elem, x, p.size)
			x += words[j].width()
		}
		l.run(words[i:j], p, start, x)
		i = j
	}
}

// run draws words of one element, from x0 to x1.
func (l *layout) run(words []atom, p *para, x0, x1 float64) {
	color := p.color
	if words[0].href != "" {
		color = linkBlue
	}
	l.marked(words[0].elem, color, l.words(words, x0, l.y, p.size))
	if words[0].href != "" {
		l.link(words, x0+words[0].lead(), x1, p.size)
	}
}

// words writes the text operators for atoms from x. A line that ends where
// a space was keeps one, so that reading and copying hold its last word
// apart from the next line's first.
func (l *layout) words(atoms []atom, x, y, size float64) string {
	var b strings.Builder
	t := &textRun{l: l, b: &b, size: size, y: y, x: x}
	for _, a := range atoms {
		if a.space {
			t.at(size, y)
			t.glyph(a.face, ' ', a.spaceW, 0)
		}
		own, rise := a.style.set(size)
		t.at(own, y+rise)
		for i, r := range a.runes {
			t.glyph(a.faces[i], r, a.adv[i], a.kern[i])
		}
		if a.gap {
			t.glyph(a.face, ' ', 0, 0)
		}
	}
	t.end()
	return b.String()
}

// textRun collects glyphs of one face into one show operator.
type textRun struct {
	l       *layout
	b       *strings.Builder
	size    float64
	x, y    float64 // where the next glyph goes
	from    float64 // where this run began
	face    int
	show    strings.Builder // the operand of TJ, without its brackets
	hex     strings.Builder // the string being collected
	started bool
}

// at sets the size and height of the glyphs that follow.
func (t *textRun) at(size, y float64) {
	if size != t.size || y != t.y {
		t.end()
		t.size, t.y = size, y
	}
}

func (t *textRun) glyph(face int, r rune, adv, kern float64) {
	if t.started && face != t.face {
		t.end()
	}
	if !t.started {
		t.started, t.face, t.from = true, face, t.x
	}
	fmt.Fprintf(&t.hex, "%04X", t.l.code(face, r))
	if kern != 0 {
		fmt.Fprintf(&t.show, "<%s> %s ", t.hex.String(), number(-kern*1000/t.size))
		t.hex.Reset()
	}
	t.x += adv
}

func (t *textRun) end() {
	if t.hex.Len() > 0 {
		fmt.Fprintf(&t.show, "<%s>", t.hex.String())
	}
	if t.show.Len() > 0 {
		fmt.Fprintf(t.b, "/F%d %s Tf 1 0 0 1 %s %s Tm [%s] TJ\n", t.face+1, number(t.size), number(t.from), number(t.y), strings.TrimSpace(t.show.String()))
	}
	t.show.Reset()
	t.hex.Reset()
	t.started = false
}

// code is the number by which the PDF calls r in face: its place among the
// characters that face draws, from 1.
func (l *layout) code(face int, r rune) int {
	if c, ok := l.codes[face][r]; ok {
		return c
	}
	if l.codes[face] == nil {
		l.codes[face] = map[rune]int{}
	}
	l.drawn[face] = append(l.drawn[face], r)
	l.codes[face][r] = len(l.drawn[face])
	return l.codes[face][r]
}

// marked draws text as content of e.
func (l *layout) marked(e *elem, color, text string) {
	l.draw(e, "BT /RGB cs "+color+" scn\n"+text+"ET\n")
}

// draw puts ops on the page as content of e.
func (l *layout) draw(e *elem, ops string) {
	p := l.page()
	e.attach()
	e.kids = append(e.kids, kid{page: len(l.pages) - 1, mcid: len(p.marks)})
	fmt.Fprintf(&p.b, "/%s << /MCID %d >> BDC\n%sEMC\n", e.tag, len(p.marks), ops)
	p.marks = append(p.marks, e)
}

// artifact draws what is not read out: a line, or the foot of a page.
func (l *layout) artifact(kind, ops string) {
	l.page().artifact(kind, ops)
}

func (p *page) artifact(kind, ops string) {
	fmt.Fprintf(&p.b, "/Artifact << %s >> BDC\n%sEMC\n", kind, ops)
}

func strokeLine(x0, y, x1 float64, color string) string {
	return fmt.Sprintf("/RGB CS %s SCN 0.5 w %s %s m %s %s l S\n", color, number(x0), number(y), number(x1), number(y))
}

// mark records where a claimed sentence starts, once per claim.
func (l *layout) mark(a atom, e *elem, x, size float64) {
	if a.sentence < 0 {
		return
	}
	for _, c := range l.a.Claims(a.sentence) {
		name := fmt.Sprintf("%s_s%d", c, a.sentence)
		if !l.named[name] {
			l.named[name] = true
			l.dests = append(l.dests, dest{name: name, page: len(l.pages) - 1, x: x, y: l.y + size, elem: e})
		}
	}
}

// link makes a line's words a link: underlined, since colour alone does not
// tell everybody, and with a place to click that names its address.
func (l *layout) link(words []atom, x0, x1, size float64) {
	l.artifact("/Type /Layout", strokeLine(x0, l.y-1.6, x1, linkBlue))
	e := words[0].elem.link()
	a := &annot{page: len(l.pages) - 1, x0: x0, y0: l.y - size*0.3, x1: x1, y1: l.y + size, uri: words[0].href, text: para{atoms: words}.text(), elem: e}
	l.annots = append(l.annots, a)
	e.kids = append(e.kids, kid{annot: a})
}

// footers writes the title and the page number at the foot of every page,
// once the number of pages is known.
func (l *layout) footers() {
	const y, size = 44.0, 8.5
	for i, p := range l.pages {
		count := footer(fmt.Sprintf("Page %d of %d", i+1, len(l.pages)), pageW, size)
		right := pageW - marginX - lineWidth(count)
		title := footer(l.a.name(), right-marginX-indentStep, size)
		ops := strokeLine(marginX, y+16, pageW-marginX, hairline) + "BT /RGB cs " + grey + " scn\n" +
			l.words(title, marginX, y, size) + l.words(count, right, y, size) + "ET\n"
		p.artifact("/Type /Pagination /Subtype /Footer", ops)
	}
}

// footer is s as words, cut with an ellipsis where it is wider than width.
func footer(s string, width, size float64) []atom {
	words := atoms([]Span{{Text: s, Sentence: -1}}, &elem{})
	for i := range words {
		_ = shape(&words[i], size, false) // the article's own words, drawn above
	}
	if lineWidth(words) <= width {
		return words
	}
	more := atom{runes: []rune("…"), elem: &elem{}}
	_ = shape(&more, size, false)
	for len(words) > 0 && lineWidth(words)+more.width() > width {
		words = words[:len(words)-1]
	}
	return append(words, more)
}

func lineWidth(words []atom) float64 {
	w := 0.0
	for _, a := range words {
		w += a.lead() + a.width()
	}
	return w
}

// number writes a coordinate with two decimals and no trailing zeros, so the
// output does not depend on float formatting defaults.
func number(f float64) string {
	return strings.TrimSuffix(strings.TrimRight(strconv.FormatFloat(f, 'f', 2, 64), "0"), ".")
}
