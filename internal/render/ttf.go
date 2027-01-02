// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package render

import (
	"encoding/binary"
	"sort"
)

// A TrueType font is a directory of tables. The PDF needs four things from
// one: which glyph draws a character (cmap), how wide each glyph is (hmtx,
// and GPOS for pairs, see kern.go),
// the font's overall metrics (head, hhea, post), and the outlines of
// the glyphs it uses (glyf, loca), which subset copies into a smaller font
// with the same glyph IDs.
//
// The only fonts read are the ones embedded in this package, so the reader
// trusts its input: TestTheEmbeddedFontsHaveSaneMetrics proves each one parses and holds the
// tables used here, and nothing else ever reaches it.

// ttfont is a parsed TrueType font. Lengths are in font units.
type ttfont struct {
	tables     map[string][]byte
	unitsPerEm int
	numGlyphs  int
	advances   []int
	cmap       map[rune]uint16
	pairs      [][]byte // the kerning subtables (kern.go)
	ascent     int
	descent    int
	capHeight  int
	italic     int // the post table's italic angle, whole degrees
	bbox       [4]int
}

func be16(b []byte, at int) int  { return int(binary.BigEndian.Uint16(b[at:])) }
func bes16(b []byte, at int) int { return int(int16(binary.BigEndian.Uint16(b[at:]))) }
func be32(b []byte, at int) int  { return int(binary.BigEndian.Uint32(b[at:])) }

func parseTTF(data []byte) *ttfont {
	f := &ttfont{tables: map[string][]byte{}}
	for i := range be16(data, 4) {
		rec := 12 + 16*i
		off := be32(data, rec+8)
		f.tables[string(data[rec:rec+4])] = data[off : off+be32(data, rec+12)]
	}
	head, hhea := f.tables["head"], f.tables["hhea"]
	f.unitsPerEm = be16(head, 18)
	f.bbox = [4]int{bes16(head, 36), bes16(head, 38), bes16(head, 40), bes16(head, 42)}
	f.ascent, f.descent = bes16(hhea, 4), bes16(hhea, 6)
	f.italic = bes16(f.tables["post"], 4)
	f.numGlyphs = be16(f.tables["maxp"], 4)
	metrics, hmtx := be16(hhea, 34), f.tables["hmtx"]
	f.advances = make([]int, f.numGlyphs)
	for g := range f.numGlyphs {
		f.advances[g] = be16(hmtx, 4*min(g, metrics-1))
	}
	f.cmap = readCmap(f.tables["cmap"])
	f.pairs = kernTables(f.tables["GPOS"])
	// Not every OS/2 table here has a cap-height field, so the cap height is
	// where the outline of H tops out.
	start, _ := f.glyphRange(int(f.cmap['H']))
	f.capHeight = bes16(f.tables["glyf"], start+8)
	return f
}

// readCmap reads the full-repertoire Unicode subtable (platform 3,
// encoding 10, format 12), which every embedded font has.
func readCmap(c []byte) map[rune]uint16 {
	m := map[rune]uint16{}
	for i := range be16(c, 2) {
		rec := 4 + 8*i
		if be16(c, rec) != 3 || be16(c, rec+2) != 10 {
			continue
		}
		readGroups(c[be32(c, rec+4):], m)
	}
	return m
}

// readGroups adds a format 12 subtable's groups to m: each maps a range of
// characters to consecutive glyphs.
func readGroups(t []byte, m map[rune]uint16) {
	for k := range be32(t, 12) {
		g := 16 + 12*k
		start, end, glyph := be32(t, g), be32(t, g+4), be32(t, g+8)
		for r := start; r <= end; r++ {
			m[rune(r)] = uint16(glyph + r - start)
		}
	}
}

// glyphRange is where glyph g's outline lies in glyf. Every embedded font,
// and every subset, uses long (four-byte) loca offsets.
func (f *ttfont) glyphRange(g int) (int, int) {
	loca := f.tables["loca"]
	return be32(loca, 4*g), be32(loca, 4*g+4)
}

// Flags of a composite glyph's component record.
const (
	argWords   = 0x01
	scale      = 0x08
	more       = 0x20
	scaleXY    = 0x40
	twoByTwo   = 0x80
	headerSize = 10 // a glyph's contour count and bounding box
)

// components lists the glyphs a composite glyph (an accented letter, say)
// is built from, which a subset must keep for it to draw.
func (f *ttfont) components(g int) []int {
	start, end := f.glyphRange(g)
	glyf := f.tables["glyf"]
	if end == start || bes16(glyf, start) >= 0 {
		return nil
	}
	var out []int
	for at, flags := start+headerSize, more; flags&more != 0; {
		flags = be16(glyf, at)
		out = append(out, be16(glyf, at+2))
		at += 6 + 2*(flags&argWords) + 2*(flags&scale>>3) + 4*(flags&scaleXY>>6) + 8*(flags&twoByTwo>>7)
	}
	return out
}

// subset writes a font that draws only the glyphs in used, those they are
// built from and glyph 0 (the missing-glyph box), with every glyph ID
// unchanged, so the PDF names a glyph by the same ID in either font.
func (f *ttfont) subset(used []uint16) []byte {
	keep := map[int]bool{}
	var walk func(int)
	walk = func(g int) {
		if keep[g] {
			return
		}
		keep[g] = true
		for _, c := range f.components(g) {
			walk(c)
		}
	}
	walk(0)
	for _, g := range used {
		walk(int(g))
	}
	var glyf []byte
	loca := make([]byte, 4*(f.numGlyphs+1))
	for g := range f.numGlyphs {
		binary.BigEndian.PutUint32(loca[4*g:], uint32(len(glyf)))
		if keep[g] {
			start, end := f.glyphRange(g)
			glyf = append(glyf, f.tables["glyf"][start:end]...)
			glyf = append(glyf, make([]byte, -len(glyf)&3)...)
		}
	}
	binary.BigEndian.PutUint32(loca[4*f.numGlyphs:], uint32(len(glyf)))
	head := append([]byte(nil), f.tables["head"]...)
	binary.BigEndian.PutUint32(head[8:], 0) // checkSumAdjustment: a PDF reader does not check it
	tables := map[string][]byte{"head": head, "glyf": glyf, "loca": loca}
	for _, t := range []string{"hhea", "maxp", "hmtx", "cvt ", "fpgm", "prep"} {
		if f.tables[t] != nil { // the last three hold hinting, which not every font has
			tables[t] = f.tables[t]
		}
	}
	return writeSFNT(tables)
}

// writeSFNT writes tables as a TrueType file, in tag order.
func writeSFNT(tables map[string][]byte) []byte {
	tags := make([]string, 0, len(tables))
	for t := range tables {
		tags = append(tags, t)
	}
	sort.Strings(tags)
	out := sfntHeader(len(tags))
	for i, t := range tags {
		b := tables[t]
		rec := 12 + 16*i
		copy(out[rec:], t)
		binary.BigEndian.PutUint32(out[rec+4:], checksum(b))
		binary.BigEndian.PutUint32(out[rec+8:], uint32(len(out)))
		binary.BigEndian.PutUint32(out[rec+12:], uint32(len(b)))
		out = append(out, b...)
		out = append(out, make([]byte, -len(out)&3)...)
	}
	return out
}

// sfntHeader is the file header and room for n table records. The search
// fields let a reader binary-search the records: the largest power of two
// not above n, and its logarithm.
func sfntHeader(n int) []byte {
	pow, log := 1, 0
	for pow*2 <= n {
		pow, log = pow*2, log+1
	}
	out := make([]byte, 12+16*n)
	binary.BigEndian.PutUint32(out, 0x00010000)
	binary.BigEndian.PutUint16(out[4:], uint16(n))
	binary.BigEndian.PutUint16(out[6:], uint16(16*pow))
	binary.BigEndian.PutUint16(out[8:], uint16(log))
	binary.BigEndian.PutUint16(out[10:], uint16(16*(n-pow)))
	return out
}

func checksum(b []byte) uint32 {
	var sum uint32
	for i := 0; i < len(b); i += 4 {
		var w [4]byte
		copy(w[:], b[i:])
		sum += binary.BigEndian.Uint32(w[:])
	}
	return sum
}
