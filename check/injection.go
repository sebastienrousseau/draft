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

// hiddenInjections compares primary (for example pdftotext) and alternate (for
// example Docling layout extraction) and flags planted model instructions that
// appear in only one reader because they were hidden visually (plan item P1.20).
func hiddenInjections(primary, alternate string) []Finding {
	if alternate == "" {
		return nil
	}
	out := diffReaderInjections(primary, alternate, true)
	return append(out, diffReaderInjections(alternate, primary, false)...)
}

func diffReaderInjections(have, other string, withLine bool) []Finding {
	normOther := normaliseReaderSpace(other)
	var out []Finding
	for i, rawLine := range strings.Split(have, "\n") {
		clean := normaliseReaderSpace(rawLine)
		if clean == "" || strings.Contains(normOther, clean) {
			continue
		}
		if m := planted.Instruction(rawLine); m != "" && planted.Reviewer(rawLine) == "" {
			lineNum := 0
			if withLine {
				lineNum = i + 1
			}
			out = append(out, Finding{
				Code:     Injection,
				Severity: Error,
				Line:     lineNum,
				Sentence: clip(strings.TrimSpace(rawLine), 400),
				Reason:   "hidden text visible to one reader and omitted by the layout reader addresses a model",
				Evidence: m,
			})
		}
	}
	return out
}

func normaliseReaderSpace(s string) string {
	return strings.ToLower(strings.Join(strings.Fields(s), " "))
}
