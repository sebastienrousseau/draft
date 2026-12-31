// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package render

import "strings"

// Unicode has the letters of formulas a second time, as bold, italic and
// bold italic characters of their own, and pdftotext gives those for the
// variables in most papers. DejaVu has no glyphs for them, but it has the
// same letters in the same three styles, so the PDF draws those. The other
// alphabets there (script, fraktur, double-struck, sans-serif, monospace)
// have no such face, and a character of theirs still fails the PDF: 𝔰 set
// as s would be another symbol.

// mathStyles are the styles of the three alphabets, in Unicode's order.
var mathStyles = [...]Style{Bold, Italic, Bold | Italic}

const (
	mathLatin  = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"
	mathGreek  = "ΑΒΓΔΕΖΗΘΙΚΛΜΝΞΟΠΡϴΣΤΥΦΧΨΩ∇αβγδεζηθικλμνξοπρςστυφχψω∂ϵϑϰϕϱϖ"
	mathDigits = "0123456789"
)

// mathAlphabets are where each run of alphabets starts, the characters one
// alphabet holds, and how many of the styles it has.
var mathAlphabets = [...]struct {
	first  rune
	chars  []rune
	styles int
}{
	{0x1D400, []rune(mathLatin), 3},
	{0x1D6A8, []rune(mathGreek), 3},
	{0x1D7CE, []rune(mathDigits), 1},
}

// plainMath is the ordinary character r stands for and the style it adds,
// or r itself and no style when r is not one of these letters.
func plainMath(r rune) (rune, Style) {
	for _, a := range mathAlphabets {
		n := len(a.chars)
		if i := int(r - a.first); i >= 0 && i < n*a.styles {
			return a.chars[i%n], mathStyles[i/n]
		}
	}
	return r, 0
}

// unseen removes the characters that mark a place and draw nothing: the
// zero-width space, the word joiner and the byte order mark.
var unseen = strings.NewReplacer("\u200b", "", "\u2060", "", "\ufeff", "")

// piecesOf splits word where a maths letter changes its style, each piece
// in ordinary characters with the style it is drawn in.
func piecesOf(word string, style Style) []atom {
	var out []atom
	for _, r := range word {
		c, extra := plainMath(r)
		if n := len(out); n > 0 && out[n-1].style == style|extra {
			out[n-1].runes = append(out[n-1].runes, c)
			continue
		}
		out = append(out, atom{runes: []rune{c}, style: style | extra})
	}
	return out
}
