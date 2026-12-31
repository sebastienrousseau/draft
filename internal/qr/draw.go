// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package qr

// canvas is a code being drawn. fixed marks the modules a reader finds the
// code by, which carry no data.
type canvas struct {
	dark  Code
	fixed Code
}

func square(size int) Code {
	c := make(Code, size)
	for y := range c {
		c[y] = make([]bool, size)
	}
	return c
}

func (c *canvas) set(x, y int, dark bool) { c.dark[y][x], c.fixed[y][x] = dark, true }

// draw places the codewords of version n, under the mask that reads best.
func draw(n int, words []byte) Code {
	size := 17 + 4*n
	c := &canvas{square(size), square(size)}
	c.patterns(n)
	c.fill(words)
	var best Code
	least := 0
	for mask := range masks {
		got := c.masked(mask)
		if p := penalty(got); best == nil || p < least {
			best, least = got, p
		}
	}
	return best
}

// patterns draws the timing lines, the three finders, the alignment marks
// and the version, and keeps the place of the format.
func (c *canvas) patterns(n int) {
	size := len(c.dark)
	for i := range size {
		c.set(6, i, i%2 == 0)
		c.set(i, 6, i%2 == 0)
	}
	for _, at := range [][2]int{{3, 3}, {size - 4, 3}, {3, size - 4}} {
		c.rings(at[0], at[1], 4)
	}
	c.align(centres[n-1])
	c.format(0)
	if n >= 7 {
		c.version(n)
	}
}

// align draws a mark wherever two of the centres cross, except in the three
// corners the finders have.
func (c *canvas) align(marks []int) {
	last := len(marks) - 1
	for i, x := range marks {
		for j, y := range marks {
			if (i > 0 || j > 0) && (i > 0 || j < last) && (i < last || j > 0) {
				c.rings(x, y, 2)
			}
		}
	}
}

// rings draws a finder (reach 4, with its light border) or an alignment mark
// (reach 2) around a centre.
func (c *canvas) rings(cx, cy, reach int) {
	for y := max(0, cy-reach); y <= min(len(c.dark)-1, cy+reach); y++ {
		for x := max(0, cx-reach); x <= min(len(c.dark)-1, cx+reach); x++ {
			d := max(x-cx, cx-x, y-cy, cy-y) // the light rings are the 1st of a mark, the 2nd and 4th of a finder
			c.set(x, y, d != reach && d != reach/2 || reach == 2 && d == 2)
		}
	}
}

// formatAt is where the fifteen format bits stand around the first finder.
var formatAt = [15][2]int{{8, 0}, {8, 1}, {8, 2}, {8, 3}, {8, 4}, {8, 5}, {8, 7}, {8, 8}, {7, 8}, {5, 8}, {4, 8}, {3, 8}, {2, 8}, {1, 8}, {0, 8}}

// format writes the level and the mask, twice.
func (c *canvas) format(mask int) {
	size := len(c.dark)
	bits := (mask<<10 | remainder(mask, 0x537, 10)) ^ 0x5412 // level M is 0
	for i, at := range formatAt {
		on := bits>>i&1 == 1
		c.set(at[0], at[1], on)
		if i < 8 {
			c.set(size-1-i, 8, on)
		} else {
			c.set(8, size-15+i, on)
		}
	}
	c.set(8, size-8, true)
}

// version writes the version number, twice, which codes from 7 on carry.
func (c *canvas) version(n int) {
	bits := n<<12 | remainder(n, 0x1F25, 12)
	for i := range 18 {
		a, b, on := len(c.dark)-11+i%3, i/3, bits>>i&1 == 1
		c.set(a, b, on)
		c.set(b, a, on)
	}
}

// remainder is value's check bits, degree many, for a generator.
func remainder(value, generator, degree int) int {
	r := value
	for range degree {
		r = r<<1 ^ r>>(degree-1)*generator
	}
	return r
}

// fill writes the codewords in columns two wide, from the right, up and down
// in turn. Modules left over stay light.
func (c *canvas) fill(words []byte) {
	up := true
	n := 0
	for right := len(c.dark) - 1; right > 0; right -= 2 {
		if right == 6 { // the timing line has this column
			right--
		}
		n = c.column(right, up, words, n)
		up = !up
	}
}

// column writes words from bit n on into two columns, and returns the bit
// that comes next.
func (c *canvas) column(right int, up bool, words []byte, n int) int {
	last := len(c.dark) - 1
	for k := range 2 * (last + 1) {
		x, y := right-k%2, k/2
		if up {
			y = last - y
		}
		if !c.fixed[y][x] && n < 8*len(words) {
			c.dark[y][x] = words[n/8]<<(n%8)&0x80 != 0
			n++
		}
	}
	return n
}

// masks are the eight patterns one of which is laid over the data.
var masks = [8]func(x, y int) bool{
	func(x, y int) bool { return (x+y)%2 == 0 },
	func(_, y int) bool { return y%2 == 0 },
	func(x, _ int) bool { return x%3 == 0 },
	func(x, y int) bool { return (x+y)%3 == 0 },
	func(x, y int) bool { return (x/3+y/2)%2 == 0 },
	func(x, y int) bool { return x*y%2+x*y%3 == 0 },
	func(x, y int) bool { return (x*y%2+x*y%3)%2 == 0 },
	func(x, y int) bool { return ((x+y)%2+x*y%3)%2 == 0 },
}

func (c *canvas) masked(mask int) Code {
	size := len(c.dark)
	out := &canvas{square(size), square(size)}
	for y := range size {
		for x := range size {
			out.dark[y][x] = c.dark[y][x] != (!c.fixed[y][x] && masks[mask](x, y))
		}
	}
	out.format(mask)
	return out.dark
}

// penalty counts what makes a code hard to read: long runs, blocks of one
// shade, shapes like a finder, and more of one shade than of the other.
func penalty(c Code) int {
	sum, dark, size := 0, 0, len(c)
	for y, row := range c {
		column := make([]bool, size)
		for x, on := range row {
			column[x] = c[x][y]
			if on {
				dark++
			}
			if c.block(x, y) {
				sum += 3
			}
		}
		sum += linePenalty(row) + linePenalty(column)
	}
	all := size * size
	off := 20*dark - 10*all
	return sum + max(off, -off)/all*10
}

// block reports four modules of one shade, the last of them at x, y.
func (c Code) block(x, y int) bool {
	if x == 0 || y == 0 {
		return false
	}
	on := c[y][x]
	return c[y][x-1] == on && c[y-1][x] == on && c[y-1][x-1] == on
}

func linePenalty(line []bool) int {
	sum, run := 0, 0
	seen := 0 // the last eleven modules, as bits
	for i, on := range line {
		if i > 0 && on == line[i-1] {
			run++
		} else {
			run = 1
		}
		if run == 5 {
			sum += 3
		} else if run > 5 {
			sum++
		}
		seen = seen << 1 & 0x7FF
		if on {
			seen |= 1
		}
		if i >= 10 && (seen == 0b10111010000 || seen == 0b00001011101) {
			sum += 40
		}
	}
	return sum
}
