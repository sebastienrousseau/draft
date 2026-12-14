// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

// Package datamark interleaves a mark between the words of untrusted text,
// the "datamarking" form of Spotlighting (Hines et al., arXiv 2403.14720),
// and takes it back out of what a model copies from that text.
//
// A fence says where the document starts and ends; a mark on every gap
// between its words says so all the way through, so an instruction buried in
// the middle of a long section still reads as document text. In the paper's
// tests the marks cut attack success from over 50% to under 2%. That is
// defence in depth, not a guarantee: no prompt-level measure wins an
// adversarial text game outright.
//
// The extraction prompt is the one place it is used. Its answer is checked
// word for word against the unmarked source, so Remove has to undo exactly
// what Apply did, and only that.
package datamark

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// Mark is the character put between words: U+02C6 MODIFIER LETTER CIRCUMFLEX
// ACCENT, the paper's own choice, and rare in prose.
const Mark = 'ˆ'

// Apply returns body with each run of whitespace inside a line replaced by
// one Mark, and true. Line breaks stay, so headings, lists and tables keep
// their shape.
//
// A body that already holds Mark is returned unchanged with false: an
// answer's mark could then be the document's own character, and Remove could
// not tell which, so that body goes to the model fenced but unmarked.
func Apply(body string) (string, bool) {
	if strings.ContainsRune(body, Mark) {
		return body, false
	}
	var b strings.Builder
	b.Grow(len(body))
	inGap := false
	for i := 0; i < len(body); {
		r, size := utf8.DecodeRuneInString(body[i:])
		if isGap(r) {
			if !inGap {
				b.WriteRune(Mark)
			}
			inGap = true
		} else {
			// Bytes, not the decoded rune: an invalid byte must reach the
			// model as itself, exactly as it stands in the source.
			b.WriteString(body[i : i+size])
			inGap = false
		}
		i += size
	}
	return b.String(), true
}

// Remove returns s with each Mark replaced by a space, so a quote copied
// with its marks compares equal to the source it came from. When source
// itself holds Mark, Apply left it unmarked, and s is returned unchanged.
//
// A space can only widen what the gate already accepts by whitespace: the
// quote must still occur in the source, word for word.
func Remove(s, source string) string {
	if strings.ContainsRune(source, Mark) {
		return s
	}
	return strings.ReplaceAll(s, string(Mark), " ")
}

// isGap reports whether r separates words within a line.
func isGap(r rune) bool {
	return r != '\n' && r != '\r' && unicode.IsSpace(r)
}
