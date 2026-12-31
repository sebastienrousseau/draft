// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package render

import (
	"bytes"
	"testing"
)

// The reader trusts its input because the only input is these files: each
// must parse with sane metrics and draw the characters layout relies on.
func TestTheEmbeddedFontsHaveSaneMetrics(t *testing.T) {
	for face, f := range faces() {
		if f.unitsPerEm < 900 || f.numGlyphs < 2000 || f.ascent <= 0 || f.descent >= 0 || f.capHeight <= 0 {
			t.Errorf("%s: metrics %+v", faceNames[face], [5]int{f.unitsPerEm, f.numGlyphs, f.ascent, f.descent, f.capHeight})
		}
		if be16(f.tables["head"], 50) != 1 {
			t.Errorf("%s: short loca offsets, which glyphRange does not read", faceNames[face])
		}
		if (f.italic != 0) != (face == sansItalic || face == sansBoldItalic) {
			t.Errorf("%s: italic angle %d", faceNames[face], f.italic)
		}
		if face == maths { // which only stands in for what the others lack
			continue
		}
		for _, r := range " •0123456789.aZéΔ€" {
			if f.cmap[r] == 0 {
				t.Errorf("%s: no glyph for %q", faceNames[face], r)
			}
		}
		if f.advances[f.cmap['m']] <= f.advances[f.cmap['i']] != (face == mono) {
			t.Errorf("%s: m and i widths %d, %d", faceNames[face], f.advances[f.cmap['m']], f.advances[f.cmap['i']])
		}
	}
}

// A subset keeps the outlines of the glyphs asked for, the glyphs they are
// built from and glyph 0, at the same IDs, and empties every other.
func TestAFontSubsetKeepsTheGlyphsAskedFor(t *testing.T) {
	f := faces()[sans]
	e, a := f.cmap['é'], f.cmap['a']
	parts := f.components(int(e))
	if len(parts) < 2 {
		t.Fatalf("é should be built from parts, got %v", parts)
	}
	// A subset leaves out the tables only the reader uses (cmap, post), so
	// read its table directory here rather than parse it as a whole font.
	data := f.subset([]uint16{e})
	sub := &ttfont{tables: map[string][]byte{}}
	for i := range be16(data, 4) {
		rec := 12 + 16*i
		off := be32(data, rec+8)
		sub.tables[string(data[rec:rec+4])] = data[off : off+be32(data, rec+12)]
		if got := checksum(data[off : off+be32(data, rec+12)]); got != uint32(be32(data, rec+4)) {
			t.Errorf("table %s checksum %#x, recorded %#x", data[rec:rec+4], got, be32(data, rec+4))
		}
	}
	if len(sub.tables) != 6 || len(sub.tables["loca"]) != 4*(f.numGlyphs+1) {
		t.Fatalf("subset has %d tables", len(sub.tables))
	}
	outline := func(tt *ttfont, g int) []byte {
		s, end := tt.glyphRange(g)
		return tt.tables["glyf"][s:end]
	}
	for _, g := range append([]int{0, int(e)}, parts...) {
		want := outline(f, g) // a glyph is padded to four bytes in a subset
		if got := outline(sub, g); !bytes.HasPrefix(got, want) || len(got)-len(want) > 3 {
			t.Errorf("glyph %d not kept as it was", g)
		}
	}
	if len(outline(sub, int(a))) != 0 && !contains(parts, int(a)) {
		t.Error("a glyph not asked for was kept")
	}
	if len(sub.tables["glyf"]) > len(f.tables["glyf"])/100 {
		t.Errorf("subset glyf is %d bytes of %d", len(sub.tables["glyf"]), len(f.tables["glyf"]))
	}
}

func contains(s []int, v int) bool {
	for _, x := range s {
		if x == v {
			return true
		}
	}
	return false
}

func TestAFontTableIsSummedAsWords(t *testing.T) {
	if got := checksum([]byte{0, 0, 0, 1, 0, 0, 0, 2, 1}); got != 3+0x01000000 {
		t.Errorf("got %#x", got)
	}
}
