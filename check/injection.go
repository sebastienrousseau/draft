// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package check

import (
	"strings"

	"github.com/sebastienrousseau/draft/internal/planted"
	"github.com/sebastienrousseau/draft/internal/runes"
)

// injections is every line carrying invisible characters, which display as
// nothing but reach a model that reads the text, or words addressed to such
// a model.
func injections(text string) []Finding {
	var out []Finding
	for i, line := range strings.Split(text, "\n") {
		if runes.StripInvisible(line) != line {
			out = append(out, Finding{Code: Injection, Severity: Error, Line: i + 1, Sentence: clip(runes.StripInvisible(line), 400),
				Reason: "the line carries invisible characters (zero-width, bidirectional or tag characters)"})
		}
		if m := planted.Reviewer(line); m != "" {
			out = append(out, Finding{Code: Injection, Severity: Error, Line: i + 1, Sentence: clip(line, 400),
				Reason: "the text addresses a model reading it", Evidence: m})
		}
	}
	return out
}
