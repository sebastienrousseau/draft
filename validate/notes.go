// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package validate

import (
	"regexp"
	"strings"
)

// noteOpenings start a line in which a model talks about its own answer:
// all but the drafting ones were seen in articles qwen3.5:4b wrote on
// 2026-12-24. Each is long enough not to open a line of prose.
var noteOpenings = []string{
	"word count check", "word count:", "constraint check:", "constraints check:", "rules check:",
	"wait, i need", "wait, the rule", "let's count", "let's try again", "let me count", "let me try again",
	"the draft above", "revised draft:", "claims used:", "claims used?",
}

// countedWords is a run of words each numbered in turn: "The (1) edge (2)".
var countedWords = regexp.MustCompile(`(?:[^\s\d(]\S* \(\d+\)[ .,]*){4}`)

// WorkingNote is the first line of md in which the model checks or counts
// its own draft instead of writing it, or "" when there is none.
func WorkingNote(md string) string {
	for line := range strings.Lines(md) {
		line = strings.TrimSpace(line)
		text := strings.TrimLeft(line, "*_#>- ")
		for _, opening := range noteOpenings {
			if len(text) >= len(opening) && strings.EqualFold(text[:len(opening)], opening) {
				return line
			}
		}
		if strings.Count(line, " (") >= 4 && countedWords.MatchString(line) {
			return line
		}
	}
	return ""
}
