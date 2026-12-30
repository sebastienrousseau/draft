// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package render

import (
	"crypto/sha256"
	"fmt"
	"maps"
	"slices"
	"strings"
	"unicode/utf16"
)

// writeFont writes face as five objects from first: the composite font,
// its glyph-keyed descendant, the descriptor, the subset font file and the
// map from glyph back to text, which copying and searching read.
func (l *layout) writeFont(f *pdfFile, face, first int) {
	tt := faces()[face]
	glyphs := slices.Sorted(maps.Keys(l.used[face]))
	name := subsetTag(face, glyphs) + "+" + faceNames[face]
	per := func(v int) int { return v * 1000 / tt.unitsPerEm }
	f.object(fmt.Sprintf("<< /Type /Font /Subtype /Type0 /BaseFont /%s /Encoding /Identity-H /DescendantFonts [%d 0 R] /ToUnicode %d 0 R >>",
		name, first+1, first+4))
	var w strings.Builder
	for _, g := range glyphs {
		fmt.Fprintf(&w, " %d [%d]", g, per(tt.advances[g]))
	}
	f.object(fmt.Sprintf("<< /Type /Font /Subtype /CIDFontType2 /BaseFont /%s /CIDSystemInfo << /Registry (Adobe) /Ordering (Identity) /Supplement 0 >> /FontDescriptor %d 0 R /W [%s ] /CIDToGIDMap /Identity >>",
		name, first+2, w.String()))
	flags := 32 // non-symbolic: the font's own encoding is Unicode
	if tt.italic != 0 {
		flags |= 64
	}
	f.object(fmt.Sprintf("<< /Type /FontDescriptor /FontName /%s /Flags %d /FontBBox [%d %d %d %d] /ItalicAngle %d /Ascent %d /Descent %d /CapHeight %d /StemV 80 /FontFile2 %d 0 R >>",
		name, flags, per(tt.bbox[0]), per(tt.bbox[1]), per(tt.bbox[2]), per(tt.bbox[3]), tt.italic, per(tt.ascent), per(tt.descent), per(tt.capHeight), first+3))
	sub := tt.subset(glyphs)
	f.stream(fmt.Sprintf(" /Length1 %d", len(sub)), deflate(string(sub)))
	f.stream("", deflate(toUnicode(glyphs, l.used[face])))
}

// subsetTag is the six capitals a subset font's name starts with, which a
// reader uses to tell subsets of one font apart; it comes from the glyphs,
// so the same article gives the same name.
func subsetTag(face int, glyphs []uint16) string {
	h := sha256.New()
	fmt.Fprint(h, face, glyphs)
	sum := h.Sum(nil)
	tag := make([]byte, 6)
	for i := range tag {
		tag[i] = 'A' + sum[i]%26
	}
	return string(tag)
}

// toUnicode is the CMap from each glyph to the character it draws, in
// blocks of at most a hundred, the most a block may hold.
func toUnicode(glyphs []uint16, text map[uint16]rune) string {
	var b strings.Builder
	b.WriteString("/CIDInit /ProcSet findresource begin\n12 dict begin\nbegincmap\n" +
		"/CIDSystemInfo << /Registry (Adobe) /Ordering (UCS) /Supplement 0 >> def\n" +
		"/CMapName /Adobe-Identity-UCS def\n/CMapType 2 def\n" +
		"1 begincodespacerange\n<0000> <FFFF>\nendcodespacerange\n")
	for len(glyphs) > 0 {
		n := min(len(glyphs), 100)
		fmt.Fprintf(&b, "%d beginbfchar\n", n)
		for _, g := range glyphs[:n] {
			fmt.Fprintf(&b, "<%04X> <", g)
			for _, u := range utf16.Encode([]rune{text[g]}) {
				fmt.Fprintf(&b, "%04X", u)
			}
			b.WriteString(">\n")
		}
		b.WriteString("endbfchar\n")
		glyphs = glyphs[n:]
	}
	b.WriteString("endcmap\nCMapName currentdict /CMap defineresource pop\nend\nend\n")
	return b.String()
}
