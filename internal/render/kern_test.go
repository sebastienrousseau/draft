// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package render

import "testing"

// Pairs with a gap between them are brought together, and others are not.
func TestPairsOfLettersAreKerned(t *testing.T) {
	for pair, closer := range map[string]bool{"AV": true, "To": true, "Ty": true, "nn": false, "HH": false} {
		r := []rune(pair)
		f := faces()[sans]
		if got := f.kern(f.cmap[r[0]], f.cmap[r[1]]); (got < 0) != closer {
			t.Errorf("%s is moved by %d", pair, got)
		}
	}
	if f := faces()[mono]; f.kern(f.cmap['A'], f.cmap['V']) != 0 {
		t.Error("code is kerned")
	}
	a := atom{runes: []rune("AV")}
	if err := shape(&a, 10, false); err != nil {
		t.Fatal(err)
	}
	f := faces()[sans]
	if loose := float64(f.advances[f.cmap['A']]+f.advances[f.cmap['V']]) * 10 / float64(f.unitsPerEm); a.width() >= loose || a.kern[0] >= 0 {
		t.Errorf("AV is %.2f wide, %.2f without kerning", a.width(), loose)
	}
}

// words writes 16-bit numbers as a font table does.
func words16(ns ...int) []byte {
	var b []byte
	for _, n := range ns {
		b = append(b, byte(n>>8), byte(n))
	}
	return b
}

func TestAFontTableNamesItsGlyphs(t *testing.T) {
	listed, ranged := words16(1, 2, 5, 9), words16(2, 2, 5, 7, 0, 10, 12, 3)
	classes, from := words16(2, 1, 5, 7, 4), words16(1, 5, 2, 8, 9)
	for g, want := range map[int][4]int{4: {-1, -1, 0, 0}, 5: {0, 0, 4, 8}, 6: {-1, 1, 4, 9}, 7: {-1, 2, 4, 0}, 8: {-1, -1, 0, 0}, 9: {1, -1, 0, 0}, 11: {-1, 4, 0, 0}} {
		if got := [4]int{coverage(listed, g), coverage(ranged, g), glyphClass(classes, g), glyphClass(from, g)}; got != want {
			t.Errorf("glyph %d: %v, want %v", g, got, want)
		}
	}
	set := words16(2, 5, 0xFFF6, 9, 20)
	for right, want := range map[int]int{5: -10, 9: 20, 7: 0} {
		if got, ok := listedPair(set, right); got != want || ok != (want != 0) {
			t.Errorf("after %d: %d, %v", right, got, ok)
		}
	}
}
