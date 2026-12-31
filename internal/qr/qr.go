// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

// Package qr makes the QR code of a short text, such as a web address
// (ISO/IEC 18004). It writes bytes at error correction level M, which reads
// with 15% of the code damaged, in versions 1 to 10: up to 213 bytes.
package qr

import "fmt"

// Code is a square of modules, dark where true. It has no margin: a printed
// code needs Margin light modules on each side.
type Code [][]bool

// Margin is the light border a reader needs around a code, in modules.
const Margin = 4

// version is how the codewords of one size of code are cut into blocks: ecc
// correction codewords for each, and data codewords for the short ones. The
// long ones hold one more.
type version struct{ ecc, short, shortData, long int }

// versions are the block tables of level M, from version 1.
var versions = [...]version{
	{10, 1, 16, 0}, {16, 1, 28, 0}, {26, 1, 44, 0}, {18, 2, 32, 0}, {24, 2, 43, 0},
	{16, 4, 27, 0}, {18, 4, 31, 0}, {22, 2, 38, 2}, {22, 3, 36, 2}, {26, 4, 43, 1},
}

// centres are where the alignment patterns stand, along both axes.
var centres = [len(versions)][]int{nil, {6, 18}, {6, 22}, {6, 26}, {6, 30}, {6, 34}, {6, 22, 38}, {6, 24, 42}, {6, 26, 46}, {6, 28, 50}}

func (v version) capacity() int { return v.short*v.shortData + v.long*(v.shortData+1) }

// countBits is how many bits say how long the text is, in version n.
func countBits(n int) int {
	if n < 10 {
		return 8
	}
	return 16
}

// Encode returns the smallest code that holds text.
func Encode(text string) (Code, error) {
	for i, v := range versions {
		if 4+countBits(i+1)+8*len(text) <= 8*v.capacity() {
			return draw(i+1, v.interleave(v.codewords(text, countBits(i+1)))), nil
		}
	}
	return nil, fmt.Errorf("qr: %d bytes are more than a code holds", len(text))
}

// stream is a run of bits, written high bit first.
type stream struct {
	bytes []byte
	n     int
}

func (s *stream) put(value, bits int) {
	for i := bits - 1; i >= 0; i-- {
		if s.n%8 == 0 {
			s.bytes = append(s.bytes, 0)
		}
		s.bytes[s.n/8] |= byte(value >> i & 1 << (7 - s.n%8))
		s.n++
	}
}

// codewords are the data: the byte mode, the length, the text, an end and
// padding. The four bits of the mode and a length in whole bytes leave room
// for the end's four, so that it always closes a byte.
func (v version) codewords(text string, count int) []byte {
	s := &stream{}
	s.put(4, 4)
	s.put(len(text), count)
	for _, b := range []byte(text) {
		s.put(int(b), 8)
	}
	s.put(0, 4)
	for pad := 0xEC; len(s.bytes) < v.capacity(); pad ^= 0xEC ^ 0x11 {
		s.put(pad, 8)
	}
	return s.bytes
}

// interleave cuts data into blocks, adds the correction of each, and takes
// one codeword of each block in turn.
func (v version) interleave(data []byte) []byte {
	var blocks, checks [][]byte
	for i := range v.short + v.long {
		n := v.shortData
		if i >= v.short {
			n++
		}
		blocks, checks = append(blocks, data[:n]), append(checks, correction(data[:n], v.ecc))
		data = data[n:]
	}
	return append(inTurn(blocks), inTurn(checks)...)
}

func inTurn(blocks [][]byte) []byte {
	var out []byte
	for i := range blocks[len(blocks)-1] { // the last block is a longest one
		for _, b := range blocks {
			if i < len(b) {
				out = append(out, b[i])
			}
		}
	}
	return out
}

// times multiplies in GF(256) over x^8 + x^4 + x^3 + x^2 + 1.
func times(a, b byte) byte {
	p := 0
	for i := 7; i >= 0; i-- {
		p = p<<1 ^ p>>7*0x11D
		p ^= int(b>>i&1) * int(a)
	}
	return byte(p)
}

// correction is the Reed-Solomon remainder of data, n codewords long.
func correction(data []byte, n int) []byte {
	divisor, root := make([]byte, n), byte(1)
	divisor[n-1] = 1
	for range n {
		for j := range divisor {
			divisor[j] = times(divisor[j], root)
			if j+1 < n {
				divisor[j] ^= divisor[j+1]
			}
		}
		root = times(root, 2)
	}
	rest := make([]byte, n)
	for _, d := range data {
		lead := d ^ rest[0]
		rest = append(rest[1:], 0)
		for j := range rest {
			rest[j] ^= times(divisor[j], lead)
		}
	}
	return rest
}
