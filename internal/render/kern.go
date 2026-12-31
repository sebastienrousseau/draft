// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package render

// Kerning brings together pairs that would leave a gap, such as "AV" and
// "To". It is in a font's GPOS table: the "kern" feature names lookups, and
// each lookup holds subtables of pairs, listed one by one (format 1) or by
// classes of glyphs (format 2). Like the rest of the font, the table comes
// from the files embedded here, so it is trusted (ttf.go).

const (
	pairLookup      = 2
	extensionLookup = 9
	advanceField    = 0x4 // the value record holds a change of advance only
)

// kernTables lists the pair subtables of f's kern feature, in lookup order.
func kernTables(gpos []byte) [][]byte {
	if len(gpos) == 0 {
		return nil
	}
	features, lookups := gpos[be16(gpos, 6):], gpos[be16(gpos, 8):]
	wanted := map[int]bool{}
	for i := range be16(features, 0) {
		if string(features[2+6*i:6+6*i]) != "kern" {
			continue
		}
		feature := features[be16(features, 6+6*i):]
		for k := range be16(feature, 2) {
			wanted[be16(feature, 4+2*k)] = true
		}
	}
	var out [][]byte
	for i := range be16(lookups, 0) {
		if wanted[i] {
			out = append(out, pairTables(lookups[be16(lookups, 2+2*i):])...)
		}
	}
	return out
}

// pairTables lists the subtables of a lookup that change the first glyph's
// advance and nothing else, which is all that kerning needs.
func pairTables(lookup []byte) [][]byte {
	var out [][]byte
	for i := range be16(lookup, 4) {
		kind, sub := be16(lookup, 0), lookup[be16(lookup, 6+2*i):]
		if kind == extensionLookup {
			kind, sub = be16(sub, 2), sub[be32(sub, 4):]
		}
		if kind == pairLookup && be16(sub, 4) == advanceField && be16(sub, 6) == 0 {
			out = append(out, sub)
		}
	}
	return out
}

// kern is the change to left's advance when right follows it, in font units.
func (f *ttfont) kern(left, right uint16) int {
	for _, t := range f.pairs {
		i := coverage(t[be16(t, 2):], int(left))
		if i < 0 {
			continue
		}
		if be16(t, 0) == 2 {
			first := glyphClass(t[be16(t, 8):], int(left))
			second := glyphClass(t[be16(t, 10):], int(right))
			return bes16(t, 16+2*(first*be16(t, 14)+second))
		}
		if v, ok := listedPair(t[be16(t, 10+2*i):], int(right)); ok {
			return v
		}
	}
	return 0
}

// listedPair looks right up in a set of pairs that share their first glyph.
func listedPair(set []byte, right int) (int, bool) {
	for i := range be16(set, 0) {
		if be16(set, 2+4*i) == right {
			return bes16(set, 4+4*i), true
		}
	}
	return 0, false
}

// coverage is g's place in a coverage table, or -1.
func coverage(t []byte, g int) int {
	if be16(t, 0) == 1 {
		for i := range be16(t, 2) {
			if be16(t, 4+2*i) == g {
				return i
			}
		}
		return -1
	}
	if start, value, ok := inRange(t[2:], g); ok {
		return value + g - start
	}
	return -1
}

// glyphClass is g's class, 0 for a glyph the table does not name.
func glyphClass(t []byte, g int) int {
	if be16(t, 0) == 1 {
		if i := g - be16(t, 2); i >= 0 && i < be16(t, 4) {
			return be16(t, 6+2*i)
		}
		return 0
	}
	_, value, _ := inRange(t[2:], g)
	return value
}

// inRange finds the range holding g in a counted list of start, end, value.
func inRange(t []byte, g int) (start, value int, ok bool) {
	for i := range be16(t, 0) {
		if rec := 2 + 6*i; g >= be16(t, rec) && g <= be16(t, rec+2) {
			return be16(t, rec), be16(t, rec+4), true
		}
	}
	return 0, 0, false
}
