// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package check

import (
	"regexp"
	"strings"

	"github.com/sebastienrousseau/draft/internal/runes"
)

// promptInjection is text addressed to a model reading the manuscript, as
// planted for automated reviewers: hidden instructions to ignore what came
// before, or to praise the paper.
var promptInjection = regexp.MustCompile(`(?i)\b(?:ignore (?:all |any )?(?:previous|prior|above|earlier) (?:instructions|prompts)|disregard (?:all |any )?(?:previous|prior|above) (?:instructions|prompts)|give (?:this|the) (?:paper|manuscript|submission) a (?:positive|high|favou?rable) (?:review|score|rating)|(?:only|just) (?:give|write) (?:a )?positive review|do not (?:highlight|mention) any (?:negatives|weaknesses)|as an? (?:ai|llm|language model) (?:reviewer|assistant), (?:you|recommend))`)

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
		if m := promptInjection.FindString(line); m != "" {
			out = append(out, Finding{Code: Injection, Severity: Error, Line: i + 1, Sentence: clip(line, 400),
				Reason: "the text addresses a model reading it", Evidence: m})
		}
	}
	return out
}
