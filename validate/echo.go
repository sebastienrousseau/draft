// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package validate

import (
	"regexp"
	"slices"
	"strings"
)

// promptHeadings are the headings of the writing prompts, which a small
// model copies into its answer: qwen3.5:4b put "## GROUNDING" in an article
// on 2026-12-24 that draft passed. They are matched in the prompts' own
// capitals, so "## Grounding" is still a heading an article may have. A
// test reads the prompts and fails when one has a heading missing here.
var promptHeadings = []string{
	"ANSWER WITH THE TEXT ALONE", "ARTICLE SO FAR (tail)", "CLAIMS", "FORMAT", "GROUNDING", "OPENING TASK", "OUTPUT SHAPE", "SECTION", "SECTION TASK",
	"SECTIONS", "SECURITY & TOPIC ISOLATION", "STANCE", "STYLE", "STYLE CALIBRATION FROM TEMPLATES (STYLE & RHYTHM ONLY - IGNORE TOPIC & FACTS)",
	"YOUR PREVIOUS DRAFT FAILED THESE RULES",
}

// ledgerOpenings start the lines of the claim ledger the writer is given,
// and the heading of each template it is shown.
var ledgerOpenings = []string{
	"Compact Verified Claims For Writing", "Included records: ", "CLAIM: ", "SOURCE_QUOTE: ", "TYPE: ", "STRENGTH: ", "SECTION: ", "CITES: ", "VALUE: ", "Template example: ",
}

// sourceLabel is a claim's SECTION used as a citation: "[s41598.pdf section
// 2]", or "as noted in rfc9958.pdf section 16". It names the user's file, and
// a number draft gave the part, which is no section of the source.
var sourceLabel = regexp.MustCompile(`[\w)\]-]\.[a-z]{2,5} section \d+`)

// citesLabel looks for the word first: the pattern alone, tried at every
// letter, made Errors 80% slower.
func citesLabel(line string) bool {
	return strings.Contains(line, " section ") && sourceLabel.MatchString(line)
}

// ledgerName is what the prompt calls the claim ledger. In a sentence it is
// the model naming its own material: "The compact verified claims confirm
// that SLH-DSA builds upon established foundations" (rfc9958, 2026-12-25).
//
// The first letter is left off so one search finds it at the start of a
// sentence too. A case-blind pattern here made Errors 80% slower.
var ledgerNames = []string{"ompact verified claim", "ompact Verified Claim"}

// PromptEcho is the first line of md that was copied from the writing prompt
// or its claim ledger instead of written, or "" when there is none.
func PromptEcho(md string) string {
	for line := range strings.Lines(md) {
		line = strings.TrimSpace(line)
		text := strings.Trim(line, "*_#>- ")
		if slices.Contains(promptHeadings, text) || citesLabel(line) ||
			slices.ContainsFunc(ledgerNames, func(n string) bool { return strings.Contains(line, n) }) ||
			slices.ContainsFunc(ledgerOpenings, func(o string) bool { return strings.HasPrefix(text, o) }) {
			return line
		}
	}
	return ""
}
