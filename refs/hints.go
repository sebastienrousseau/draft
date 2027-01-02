// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package refs

import (
	"regexp"
	"slices"
	"strings"
)

// hinted is a pattern and what a text must hold for it to match, which is far
// quicker to look for: most entries hold no ISBN, quotation or retrieval date.
// Each match holds one of hints, in small or capital letters. A hint has no "k"
// and no "s", which in Unicode have a third form.
type hinted struct {
	*regexp.Regexp
	hints []string
}

func hint(pat *regexp.Regexp, hints ...string) hinted { return hinted{pat, hints} }

// in reports whether the pattern can match in text.
func (h hinted) in(text string) bool {
	return slices.ContainsFunc(h.hints, func(sub string) bool { return holdsFold(text, sub) })
}

// first is the group of the pattern's first match, or "".
func (h hinted) first(text string, group int) string {
	if !h.in(text) {
		return ""
	}
	return firstMatch(h.Regexp, text, group)
}

// replace is text with the pattern's matches replaced.
func (h hinted) replace(text, with string) string {
	if !h.in(text) {
		return text
	}
	return h.ReplaceAllString(text, with)
}

// holdsFold reports whether text holds sub, which is in small letters, in small
// or capital ones.
func holdsFold(text, sub string) bool {
	for i := range text {
		if len(text[i:]) < len(sub) {
			return false
		}
		if text[i]|0x20 == sub[0]|0x20 && strings.EqualFold(text[i:i+len(sub)], sub) {
			return true
		}
	}
	return false
}
