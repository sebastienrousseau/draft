// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package render

import (
	"fmt"
	"strings"
	"unicode"
)

// atom is a word: what wraps as a unit. Each character is one glyph of one
// face, with its advance in points, kerning included.
type atom struct {
	runes    []rune
	faces    []int
	adv      []float64
	kern     []float64
	style    Style
	sentence int
	href     string
	elem     *elem   // the structure element its text belongs to
	face     int     // the face its style asks for, which sets the spaces
	broken   bool    // a line break comes before it
	space    bool    // a space comes before it on the line
	spaceW   float64 // that space's width
	gap      bool    // it ends its line where a space or a break was
}

func (a atom) width() float64 {
	w := 0.0
	for _, x := range a.adv {
		w += x
	}
	return w
}

// set is the size a style is set in beside text of size, and how far above that
// text's line: an index is smaller and lower, a power smaller and higher.
func (s Style) set(size float64) (own, rise float64) {
	switch {
	case s&Sub != 0:
		return size * 0.7, -size * 0.15
	case s&Sup != 0:
		return size * 0.7, size * 0.35
	}
	return size, 0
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
	a.runes, a.faces, a.adv, a.kern = a.runes[i:j], a.faces[i:j], a.adv[i:j], a.kern[i:j]
	return a
}

// asLetters writes out the letters a typesetter joined, which reads the same
// aloud and on the page, and leaves out the characters that mark a place and
// draw nothing: the zero-width space, the word joiner, the byte order mark and
// the control characters a source's PDF can leave in a quotation.
var asLetters = strings.NewReplacer(append(controls(),
	"ﬀ", "ff", "ﬁ", "fi", "ﬂ", "fl", "ﬃ", "ffi", "ﬄ", "ffl", "ﬅ", "st", "ﬆ", "st",
	"\u200b", "", "\u2060", "", "\ufeff", "", "\t", " ",
)...)

// controls pairs each control character but the tab and the line end, which
// are spaces, with nothing.
func controls() []string {
	var out []string
	for c := range rune(0xA0) {
		if unicode.IsControl(c) && c != '\t' && c != '\n' {
			out = append(out, string(c), "")
		}
	}
	return out
}

// atoms splits the spans of a paragraph into words, each in the structure
// element of its style; layout gives them glyphs.
func atoms(spans []Span, in *elem) []atom {
	var out []atom
	space, broken := false, false
	var e *elem
	for i, s := range spans {
		if s.Text == lineBreak {
			broken, e = true, nil
			continue
		}
		if e == nil || !sameLook(s, spans[i-1]) {
			e = in.styled(s)
		}
		for k, w := range strings.Split(asLetters.Replace(s.Text), " ") {
			space = space || k > 0
			if w == "" {
				continue
			}
			out = append(out, atom{runes: []rune(w), style: s.Style, sentence: s.Sentence, href: s.Href, elem: e, space: space, broken: broken})
			space, broken = false, false
		}
	}
	return out
}

// sameLook reports whether two spans are one run to a reader: a sentence
// ending inside a link does not make it two links.
func sameLook(a, b Span) bool { return a.Style == b.Style && a.Href == b.Href }

// shape gives a its glyphs and their advances at size, or fails on a
// character no face can draw.
func shape(a *atom, size float64, bold bool) error {
	a.spaceW = faces()[faceFor(a.style, bold)].advance(' ', size)
	size, _ = a.style.set(size)
	a.face = faceFor(a.style, bold)
	n := len(a.runes)
	a.faces, a.adv, a.kern = make([]int, n), make([]float64, n), make([]float64, n)
	for i, r := range a.runes {
		face, ok := faceWith(a.face, r)
		if !ok {
			return fmt.Errorf("render: the article holds %U (%q), which the PDF's fonts cannot draw; use HTML or DOCX for it", r, r)
		}
		a.faces[i], a.adv[i] = face, faces()[face].advance(r, size)
		if i > 0 && a.faces[i-1] == face {
			a.kern[i-1] = faces()[face].between(a.runes[i-1], r, size)
			a.adv[i-1] += a.kern[i-1]
		}
	}
	return nil
}

// advance is how far r moves the pen at size.
func (f *ttfont) advance(r rune, size float64) float64 {
	return float64(f.advances[f.cmap[r]]) * size / float64(f.unitsPerEm)
}

// between is the kerning of the pair a, b at size.
func (f *ttfont) between(a, b rune, size float64) float64 {
	return float64(f.kern(f.cmap[a], f.cmap[b])) * size / float64(f.unitsPerEm)
}

// wrap breaks atoms into lines at most width points wide; a word wider
// than a line is cut.
func wrap(atoms []atom, width float64) [][]atom {
	w := wrapper{width: width}
	for _, a := range atoms {
		if a.broken {
			w.flush()
		}
		for len(a.runes) > 1 && a.width() > width {
			w.flush()
			k := fit(a.adv, width)
			w.add(a.slice(0, k))
			w.flush()
			a = a.slice(k, len(a.runes))
			a.space, a.broken = false, false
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
		if len(w.lines) > 0 && (a.space || a.broken) {
			above := w.lines[len(w.lines)-1]
			above[len(above)-1].gap = true
		}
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
