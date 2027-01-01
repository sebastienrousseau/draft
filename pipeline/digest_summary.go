// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"regexp"
	"strings"

	"github.com/sebastienrousseau/draft/internal/pdf"
)

// summaryChars is how much text an abstract or a conclusion runs to at most,
// where no heading ends it.
const summaryChars = 4000

var (
	// summaryHead is a line that opens a source's own summary.
	summaryHead = regexp.MustCompile(`(?i)^[ivx\d. ]*(?:abstract|summary|conclusions?|concluding remarks)\b.{0,30}$`)
	// summaryOver is a line that ends one.
	summaryOver = regexp.MustCompile(`(?i)^[ivx\d. ]*(?:introduction\b.{0,10}$|(?:keywords?|index terms|references|acknowledge?ments?|funding|data availability|author contributions|appendix|supplementary)\b)`)
)

// summaryOf is what sources say of themselves in short, on one line: each
// one's text up to its introduction, where the abstract is, and its
// conclusion.
func summaryOf(sections []pdf.Section) string {
	var out strings.Builder
	source, room := "", 0
	for _, sec := range sections {
		if src := sourceOf(sec.Label); src != source {
			source, room = src, summaryChars
		}
		for _, line := range strings.Split(sec.Body, "\n") {
			line = strings.Join(strings.Fields(line), " ")
			switch {
			case summaryHead.MatchString(line):
				room = summaryChars
			case summaryOver.MatchString(line):
				room = 0
			case room > 0:
				room -= len(line)
				out.WriteString(line + " ")
			}
		}
	}
	return out.String()
}
