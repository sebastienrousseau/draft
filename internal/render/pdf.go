// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package render

import (
	"fmt"
	"strconv"
	"strings"
)

// The PDF is set in DejaVu (font.go), embedded as subsets. There is no
// shaping: each character is one glyph at the font's advance width, which
// is right for Latin, Greek and Cyrillic, and the font has no glyphs for
// scripts that need more. A character it has no glyph for fails the PDF.
//
// Each sentence that rests on claims gets one named destination per claim
// where it starts ("c0123456789_s4"), so a reader can jump to it and a tool
// can find it; links are URI annotations.

const (
	pageW, pageH = 595.28, 841.89 // A4 in points
	margin       = 72.0
	bodySize     = 10.0
	indentStep   = 18.0
)

var headingSize = map[int]float64{1: 16, 2: 14, 3: 12}

// atom is a word: what wraps as a unit. Each character is one glyph, with
// its advance in points.
type atom struct {
	runes    []rune
	glyphs   []uint16
	adv      []float64
	face     int
	style    Style
	sentence int
	href     string
	broken   bool    // a line break comes before it
	space    bool    // a space comes before it on the line
	spaceW   float64 // that space's width in its face
}

func (a atom) width() float64 {
	w := 0.0
	for _, x := range a.adv {
		w += x
	}
	return w
}

// lead is the room the space before a might take.
func (a atom) lead() float64 {
	if a.space {
		return a.spaceW
	}
	return 0
}

// slice is the part of a from glyph i to glyph j.
func (a atom) slice(i, j int) atom {
	a.runes, a.glyphs, a.adv = a.runes[i:j], a.glyphs[i:j], a.adv[i:j]
	return a
}

// para is a paragraph as layout sees it.
type para struct {
	atoms  []atom
	size   float64
	bold   bool
	indent float64
	marker string // a list item's bullet or number, hung in the indent
	before float64
	rule   bool // a horizontal rule: a drawn line, not characters
}

func writePDF(a Article, meta Meta) ([]byte, error) {
	var paras []para
	if a.Title != "" {
		paras = append(paras, para{atoms: atoms([]Span{{Text: a.Title, Sentence: -1}}), size: 18, bold: true})
	}
	paras = appendParas(paras, a.Blocks, 0)
	l := &layout{a: a}
	for i := range l.used {
		l.used[i] = map[uint16]rune{}
	}
	for _, p := range paras {
		if err := l.para(p); err != nil {
			return nil, err
		}
	}
	return l.document(meta)
}

// appendParas flattens blocks into paragraphs; a quote or the lead indents
// its own.
func appendParas(out []para, blocks []Block, indent float64) []para {
	for _, bl := range blocks {
		switch bl.Kind {
		case Heading:
			size := headingSize[bl.Level]
			if size == 0 {
				size = bodySize
			}
			out = append(out, para{atoms: atoms(bl.Spans), size: size, bold: true, indent: indent, before: size})
		case List:
			for i, it := range bl.Items {
				marker := "\u2022"
				if bl.Ordered {
					marker = strconv.Itoa(bl.Start+i) + "."
				}
				out = append(out, para{atoms: atoms(it), size: bodySize, indent: indent, marker: marker})
			}
		case Quote, Lead:
			out = appendParas(out, bl.Children, indent+indentStep)
		case Rule:
			out = append(out, para{rule: true, size: bodySize, indent: indent})
		default:
			out = append(out, para{atoms: atoms(bl.Spans), size: bodySize, indent: indent})
		}
	}
	return out
}

// atoms splits spans into words; layout gives them glyphs.
func atoms(spans []Span) []atom {
	var out []atom
	space, broken := false, false
	for _, s := range spans {
		if s.Text == lineBreak {
			broken = true
			continue
		}
		for i, w := range strings.Split(strings.ReplaceAll(unseen.Replace(s.Text), "\t", " "), " ") {
			space = space || i > 0
			for _, a := range piecesOf(w, s.Style) {
				a.sentence, a.href = s.Sentence, s.Href
				a.space, a.broken = space, broken
				out = append(out, a)
				space, broken = false, false
			}
		}
	}
	return out
}

// dest is a named destination; annot a link.
type dest struct {
	name string
	page int
	x, y float64
}

type annot struct {
	page       int
	x0, y0, x1 float64
	y1         float64
	uri        string
}

// layout places paragraphs on pages, and records the glyphs each face
// draws, with the character each stands for, to embed and to map back to
// text.
type layout struct {
	a      Article
	pages  []strings.Builder
	y      float64
	dests  []dest
	seen   map[int]bool
	annots []annot
	used   [faceCount]map[uint16]rune
}

func (l *layout) newPage() {
	l.pages = append(l.pages, strings.Builder{})
	l.y = pageH - margin
}

func (l *layout) para(p para) error {
	if p.rule {
		l.ruleLine(p)
		return nil
	}
	for i := range p.atoms {
		p.atoms[i].face = faceFor(p.atoms[i].style, p.bold)
		if err := shape(&p.atoms[i], p.size); err != nil {
			return err
		}
	}
	marker := p.markerAtom()
	x := margin + p.indent + marker.width() + marker.lead()
	lead := p.size * 1.4
	l.start(p, lead)
	for i, line := range wrap(p.atoms, pageW-margin-x) {
		if l.y-lead < margin {
			l.newPage()
		}
		l.y -= lead
		if i == 0 && p.marker != "" {
			marker.space = false // the hang after it is the space, not one before
			l.line([]atom{marker}, margin+p.indent, p.size)
		}
		l.line(line, x, p.size)
	}
	l.y -= p.size * 0.6
	return nil
}

// markerAtom is the list marker, shaped; for a paragraph without one, an
// empty atom with no width.
func (p para) markerAtom() atom {
	if p.marker == "" {
		return atom{}
	}
	m := atom{runes: []rune(p.marker), face: faceFor(0, p.bold), sentence: -1, space: true}
	_ = shape(&m, p.size) // a bullet or digits, which every face has
	return m
}

// shape gives a its glyphs and their advances at size, or fails on a
// character its face cannot draw.
func shape(a *atom, size float64) error {
	f := faces()[a.face]
	scale := size / float64(f.unitsPerEm)
	a.glyphs, a.adv = make([]uint16, len(a.runes)), make([]float64, len(a.runes))
	for i, r := range a.runes {
		g, ok := f.cmap[r]
		if !ok || g == 0 {
			return fmt.Errorf("render: the article holds %U (%q), which the PDF's font cannot draw; use HTML or DOCX for it", r, r)
		}
		a.glyphs[i], a.adv[i] = g, float64(f.advances[g])*scale
	}
	a.spaceW = float64(f.advances[f.cmap[' ']]) * scale
	return nil
}

// start makes room for a paragraph: its space above, or a new page when
// too little is left. A heading needs room for some of what follows it.
func (l *layout) start(p para, lead float64) {
	need := lead
	if p.bold {
		need = 4 * lead
	}
	if len(l.pages) == 0 || l.y-p.before-need < margin {
		l.newPage()
		return
	}
	l.y -= p.before
}

func (l *layout) ruleLine(p para) {
	if len(l.pages) == 0 || l.y-2*p.size < margin {
		l.newPage()
	}
	l.y -= p.size
	fmt.Fprintf(&l.pages[len(l.pages)-1], "%s %s m %s %s l S\n", number(margin+p.indent), number(l.y), number(pageW-margin), number(l.y))
	l.y -= p.size
}

// wrap breaks atoms into lines at most width points wide; a word wider
// than a line is cut.
func wrap(atoms []atom, width float64) [][]atom {
	w := wrapper{width: width}
	for _, a := range atoms {
		if a.broken {
			w.flush()
		}
		for len(a.glyphs) > 1 && a.width() > width {
			w.flush()
			k := fit(a.adv, width)
			head := a.slice(0, k)
			head.space = false
			w.lines = append(w.lines, []atom{head})
			a = a.slice(k, len(a.glyphs))
			a.space = false
		}
		w.add(a)
	}
	w.flush()
	return w.lines
}

// fit is how many of the advances fit in width, and at least one.
func fit(adv []float64, width float64) int {
	k, used := 1, adv[0]
	for k < len(adv) && used+adv[k] <= width {
		used += adv[k]
		k++
	}
	return k
}

// wrapper is wrap's state: the lines so far, and the one being filled,
// n points wide.
type wrapper struct {
	width float64
	lines [][]atom
	cur   []atom
	n     float64
}

func (w *wrapper) flush() {
	if len(w.cur) > 0 {
		w.lines = append(w.lines, w.cur)
	}
	w.cur, w.n = nil, 0
}

func (w *wrapper) add(a atom) {
	if w.overflows(a) {
		w.turn(a)
	}
	if w.overflows(a) { // the start of its word, moved with it, fills the line
		w.flush()
	}
	if len(w.cur) == 0 {
		a.space = false
	}
	w.n += a.lead() + a.width()
	w.cur = append(w.cur, a)
}

func (w *wrapper) overflows(a atom) bool {
	return w.n+a.lead()+a.width() > w.width
}

// turn ends the line before next. A word may be several atoms, such as a
// bold name and the comma after it: the ones next is joined to move to the
// new line with it, unless the word fills the line.
func (w *wrapper) turn(next atom) {
	k := len(w.cur)
	for joined := !next.space; joined && k > 0; {
		k--
		joined = !w.cur[k].space
	}
	if k == 0 {
		w.flush()
		return
	}
	moved := w.cur[k:]
	w.cur = w.cur[:k]
	w.flush()
	for _, a := range moved {
		w.add(a)
	}
}

// line draws one line from x, a run of same-face words at a time, and
// records the destinations and links in it.
func (l *layout) line(atoms []atom, x, size float64) {
	for i := 0; i < len(atoms); {
		face := atoms[i].face
		start := x
		var run []uint16
		for ; i < len(atoms) && atoms[i].face == face; i++ {
			a := atoms[i]
			if a.space {
				run = append(run, l.use(face, ' '))
				x += a.spaceW
			}
			l.mark(a, x, size)
			for k, g := range a.glyphs {
				l.used[face][g] = a.runes[k]
			}
			run = append(run, a.glyphs...)
			x += a.width()
		}
		l.text(start, l.y, size, face, run)
	}
}

// use records that face draws r, and returns its glyph.
func (l *layout) use(face int, r rune) uint16 {
	g := faces()[face].cmap[r]
	l.used[face][g] = r
	return g
}

// mark records where a claimed sentence starts and where a link lies.
func (l *layout) mark(a atom, x, size float64) {
	if a.sentence >= 0 && !l.seen[a.sentence] {
		l.markSentence(a.sentence, x, size)
	}
	if a.href != "" {
		l.markLink(a, x, x+a.width(), size)
	}
}

// markSentence names the place a claimed sentence starts, once per claim.
func (l *layout) markSentence(sentence int, x, size float64) {
	if l.seen == nil {
		l.seen = map[int]bool{}
	}
	l.seen[sentence] = true
	for _, c := range l.a.Claims(sentence) {
		l.dests = append(l.dests, dest{name: fmt.Sprintf("%s_s%d", c, sentence), page: len(l.pages) - 1, x: x, y: l.y + size})
	}
}

// markLink records a link from x0 to x1 on this line, extending the last
// one when the same link carries on.
func (l *layout) markLink(a atom, x0, x1, size float64) {
	page := len(l.pages) - 1
	if n := len(l.annots); n > 0 {
		if last := &l.annots[n-1]; last.uri == a.href && last.page == page && last.y0 == l.y-2 {
			last.x1 = x1
			return
		}
	}
	l.annots = append(l.annots, annot{page: page, x0: x0, y0: l.y - 2, x1: x1, y1: l.y + size, uri: a.href})
}

// text shows glyphs by ID: the fonts use Identity-H, so each is two bytes.
func (l *layout) text(x, y, size float64, face int, glyphs []uint16) {
	var hex strings.Builder
	for _, g := range glyphs {
		fmt.Fprintf(&hex, "%04X", g)
	}
	fmt.Fprintf(&l.pages[len(l.pages)-1], "BT /F%d %s Tf %s %s Td <%s> Tj ET\n", face+1, number(size), number(x), number(y), hex.String())
}

// number writes a coordinate with two decimals and no trailing zeros, so the
// output does not depend on float formatting defaults.
func number(f float64) string {
	return strings.TrimSuffix(strings.TrimRight(strconv.FormatFloat(f, 'f', 2, 64), "0"), ".")
}

func pdfEscape(s []byte) string {
	r := strings.NewReplacer(`\`, `\\`, `(`, `\(`, `)`, `\)`)
	return r.Replace(string(s))
}
