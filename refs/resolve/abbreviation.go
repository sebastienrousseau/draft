// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package resolve

import (
	"regexp"
	"strings"
)

// abbreviation is a name shortened to its initials, and its plural: "RL", "LLMs".
// The capitals tell it from a word.
var abbreviation = regexp.MustCompile(`\b([A-Z]{2,})s?\b`)

// shortenedAs is ws with each name that title shortens written as title has it,
// so "large language models" and "LLMs" compare equal.
func shortenedAs(title string, ws []string) []string {
	for _, m := range abbreviation.FindAllStringSubmatch(title, -1) {
		ws = shorten(ws, strings.ToLower(m[1]), strings.ToLower(m[0]))
	}
	return ws
}

// shorten puts name in the place of each run of words with those initials.
func shorten(ws []string, letters, name string) []string {
	var out []string
	inName := 0
	for i := range ws {
		if inName > 0 {
			inName--
			continue
		}
		// "AI interaction" has the letters of "AI" and is not what it stands for.
		if ws[i] != letters && strings.HasPrefix(initialsOf(ws[i:]), letters) {
			out = append(out, name)
			inName = len(letters) - 1
			continue
		}
		out = append(out, ws[i])
	}
	return out
}

// initialsOf is the first byte of each word, enough to compare with capitals A
// to Z.
func initialsOf(ws []string) string {
	var b strings.Builder
	for _, w := range ws {
		b.WriteString(w[:1])
	}
	return b.String()
}
