// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package qr

import (
	"crypto/sha256"
	"encoding/hex"
	"math/bits"
	"slices"
	"strings"
	"testing"
)

// holds is how many bytes fit in each version at level M (ISO/IEC 18004,
// table 7).
var holds = []int{14, 26, 42, 62, 84, 106, 122, 152, 180, 213}

func text(n int) string {
	return strings.Repeat("https://example.com/a?b=c&", 10)[:n]
}

// read is a decoder of its own: it takes the mask from the code, walks the
// data back out, checks every block and returns the text.
func read(t *testing.T, c Code) string {
	t.Helper()
	n := (len(c) - 17) / 4
	mask := maskOf(t, c)
	empty := &canvas{square(len(c)), square(len(c))}
	empty.patterns(n)
	var words []byte
	word, count := 0, 0
	for column := range (len(c) - 1) / 2 {
		x := len(c) - 1 - 2*column
		if x <= 6 {
			x--
		}
		for k := range 2 * len(c) {
			y := k / 2
			if column%2 == 0 {
				y = len(c) - 1 - y
			}
			if at := x - k%2; !empty.fixed[y][at] {
				word <<= 1
				if c[y][at] != masks[mask](at, y) {
					word |= 1
				}
				if count++; count%8 == 0 {
					words = append(words, byte(word))
				}
			}
		}
	}
	data := blocksOf(t, versions[n-1], words)
	length := int(data[0]&15)<<4 | int(data[1]>>4)
	from := 1
	if countBits(n) == 16 {
		length, from = length<<8|int(data[1]&15)<<4|int(data[2]>>4), 2
	}
	var out []byte
	for i := range length {
		out = append(out, data[from+i]<<4|data[from+i+1]>>4)
	}
	return string(out)
}

// maskOf reads both copies of the format, which must agree and be of level M.
func maskOf(t *testing.T, c Code) int {
	t.Helper()
	size, one, two := len(c), 0, 0
	for i := 14; i >= 0; i-- {
		a := [15][2]int{{8, 0}, {8, 1}, {8, 2}, {8, 3}, {8, 4}, {8, 5}, {8, 7}, {8, 8}, {7, 8}, {5, 8}, {4, 8}, {3, 8}, {2, 8}, {1, 8}, {0, 8}}[i]
		b := [2]int{size - 1 - i, 8}
		if i > 7 {
			b = [2]int{8, size - 15 + i}
		}
		one, two = one<<1, two<<1
		if c[a[1]][a[0]] {
			one |= 1
		}
		if c[b[1]][b[0]] {
			two |= 1
		}
	}
	// The formats of level M, from the standard's own table.
	mask := slices.Index([]int{0x5412, 0x5125, 0x5E7C, 0x5B4B, 0x45F9, 0x40CE, 0x4F97, 0x4AA0}, one)
	if one != two || mask < 0 || !c[size-8][8] {
		t.Fatalf("formats %#x and %#x", one, two)
	}
	return mask
}

// blocksOf undoes the interleaving and checks that each block is a multiple
// of the generator: its value is 0 at every root.
func blocksOf(t *testing.T, v version, words []byte) []byte {
	t.Helper()
	n := v.short + v.long
	blocks := make([][]byte, n)
	next := func(b int) { blocks[b], words = append(blocks[b], words[0]), words[1:] }
	for i := range v.shortData + 1 {
		for b := range n {
			if i < v.shortData || b >= v.short {
				next(b)
			}
		}
	}
	for range v.ecc {
		for b := range n {
			next(b)
		}
	}
	var data []byte
	for _, b := range blocks {
		root := byte(1)
		for range v.ecc {
			sum := byte(0)
			for _, w := range b {
				sum = times(sum, root) ^ w
			}
			if sum != 0 {
				t.Fatalf("a block's check is %d", sum)
			}
			root = times(root, 2)
		}
		data = append(data, b[:len(b)-v.ecc]...)
	}
	return data
}

func TestACodeOfEverySizeIsReadBack(t *testing.T) {
	for i, most := range holds {
		for _, n := range []int{most, most - 1, most - 2} {
			c, err := Encode(text(n))
			if err != nil || len(c) != 21+4*i {
				t.Fatalf("%d bytes: %d modules, %v", n, len(c), err)
			}
			if got := read(t, c); got != text(n) {
				t.Errorf("%d bytes read as %q", n, got)
			}
		}
		if c, _ := Encode(text(most + 1)); len(c) == 21+4*i {
			t.Errorf("%d bytes are in version %d", most+1, i+1)
		}
	}
	if _, err := Encode(text(214)); err == nil {
		t.Error("214 bytes fit")
	}
}

// Versions 7 and up say which they are (ISO/IEC 18004, annex D).
func TestALargeCodeNamesItsVersion(t *testing.T) {
	c, _ := Encode(text(122))
	got := 0
	for i := 17; i >= 0; i-- {
		got <<= 1
		if c[i/3][len(c)-11+i%3] {
			got |= 1
		}
		if c[i/3][len(c)-11+i%3] != c[len(c)-11+i%3][i/3] {
			t.Error("the two copies differ")
		}
	}
	if got != 0x07C94 || bits.OnesCount(uint(got)) != 8 {
		t.Errorf("version bits %#x", got)
	}
}

func picture(c Code) string {
	var b strings.Builder
	for _, row := range c {
		for _, on := range row {
			b.WriteByte(".#"[map[bool]int{true: 1}[on]])
		}
		b.WriteByte('\n')
	}
	return b.String()
}

// The codes recorded here were read by another program, Apple's Vision, on
// 2026-12-31: a decoder beside its encoder could share its mistake.
func TestTheCodesAreTheOnesAnotherProgramRead(t *testing.T) {
	var all strings.Builder
	for _, n := range holds {
		c, _ := Encode(text(n))
		all.WriteString(picture(c) + "\n")
	}
	sum := sha256.Sum256([]byte(all.String()))
	if got := hex.EncodeToString(sum[:]); got != "0357f399c8cd0b46283924fa2bd22ca66bb094af3e0acb3731336121c07e3287" {
		t.Errorf("the codes are %s", got)
	}
}

func TestAPenaltyCountsWhatIsHardToRead(t *testing.T) {
	line := func(s string) []bool {
		var out []bool
		for _, r := range s {
			out = append(out, r == '#')
		}
		return out
	}
	for s, want := range map[string]int{
		"#.#.#.#.#.#.#": 0, "####.": 0, "#####.": 3, "######.": 4, "#.###.#....": 40, "....#.###.#": 40, "...#.###.#.": 0,
	} {
		if got := linePenalty(line(s)); got != want {
			t.Errorf("%s: %d, want %d", s, got, want)
		}
	}
	// Four modules of one shade, and all of them dark: 3 for the block, 100 for the balance.
	if got := penalty(Code{{true, true}, {true, true}}); got != 103 {
		t.Errorf("a dark square: %d", got)
	}
	if got := penalty(Code{{true, false}, {false, true}}); got != 0 {
		t.Errorf("a balanced square: %d", got)
	}
}
