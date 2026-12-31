// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package render

import (
	"crypto/sha256"
	"fmt"
	"strings"
	"unicode/utf16"
)

// writeFont writes face as a composite font, whose codes are the places of
// its characters in l.drawn (code), and returns its object number. Two
// characters may share a glyph, such as the Greek delta and the increment
// sign; with a code each, both copy and read out as what they are.
func (l *layout) writeFont(f *pdfFile, face int) int {
	tt, chars := faces()[face], l.drawn[face]
	per := func(v int) string { return number(float64(v) * 1000 / float64(tt.unitsPerEm)) }
	glyphs := make([]uint16, len(chars))
	toGlyph := make([]byte, 2, 2*len(chars)+2) // code 0 is glyph 0
	var widths strings.Builder
	for i, r := range chars {
		glyphs[i] = tt.cmap[r]
		toGlyph = append(toGlyph, byte(glyphs[i]>>8), byte(glyphs[i]))
		fmt.Fprintf(&widths, " %s", per(tt.advances[glyphs[i]]))
	}
	name := subsetTag(face, glyphs) + "+" + faceNames[face]
	flags := 32 // non-symbolic: the font's own encoding is Unicode
	if tt.italic != 0 {
		flags |= 64
	}
	sub := tt.subset(glyphs)
	file := f.packed(fmt.Sprintf(" /Length1 %d", len(sub)), string(sub))
	descriptor := f.add(fmt.Sprintf("<< /Type /FontDescriptor /FontName /%s /Flags %d /FontBBox [%s %s %s %s] /ItalicAngle %d /Ascent %s /Descent %s /CapHeight %s /StemV 80 /FontFile2 %d 0 R >>",
		name, flags, per(tt.bbox[0]), per(tt.bbox[1]), per(tt.bbox[2]), per(tt.bbox[3]), tt.italic, per(tt.ascent), per(tt.descent), per(tt.capHeight), file))
	cid := f.add(fmt.Sprintf("<< /Type /Font /Subtype /CIDFontType2 /BaseFont /%s /CIDSystemInfo << /Registry (Adobe) /Ordering (Identity) /Supplement 0 >> /FontDescriptor %d 0 R /W [1 [%s ]] /CIDToGIDMap %d 0 R >>",
		name, descriptor, widths.String(), f.packed("", string(toGlyph))))
	return f.add(fmt.Sprintf("<< /Type /Font /Subtype /Type0 /BaseFont /%s /Encoding /Identity-H /DescendantFonts [%d 0 R] /ToUnicode %d 0 R >>",
		name, cid, f.packed("", toUnicode(chars))))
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

// toUnicode is the CMap from each code to its character, in blocks of at
// most a hundred, the most a block may hold.
func toUnicode(chars []rune) string {
	var b strings.Builder
	b.WriteString("/CIDInit /ProcSet findresource begin\n12 dict begin\nbegincmap\n" +
		"/CIDSystemInfo << /Registry (Adobe) /Ordering (UCS) /Supplement 0 >> def\n" +
		"/CMapName /Adobe-Identity-UCS def\n/CMapType 2 def\n" +
		"1 begincodespacerange\n<0000> <FFFF>\nendcodespacerange\n")
	for from := 0; from < len(chars); from += 100 {
		block := chars[from:min(from+100, len(chars))]
		fmt.Fprintf(&b, "%d beginbfchar\n", len(block))
		for i, r := range block {
			fmt.Fprintf(&b, "<%04X> <", from+i+1)
			for _, u := range utf16.Encode([]rune{r}) {
				fmt.Fprintf(&b, "%04X", u)
			}
			b.WriteString(">\n")
		}
		b.WriteString("endbfchar\n")
	}
	b.WriteString("endcmap\nCMapName currentdict /CMap defineresource pop\nend\nend\n")
	return b.String()
}
