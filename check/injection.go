// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package check

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/sebastienrousseau/draft/internal/pdf"
	"github.com/sebastienrousseau/draft/internal/planted"
	"github.com/sebastienrousseau/draft/internal/runes"
	"github.com/sebastienrousseau/draft/provenance"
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

// minHiddenWords and minHiddenRunes are how much text a page must hide before it
// is reported whatever it says. Over 21 real papers and reports no page hid
// three words in a row, only single marks drawn too light to count as ink.
// Runes stand in for words in a script written without spaces.
const (
	minHiddenWords = 5
	minHiddenRunes = 40
)

// hiddenFindings reports what a manuscript's pages hold and do not show (plan
// item P1.20): an error when it is addressed to a model, else a warning, since
// the wording of an instruction need not be one draft knows.
func hiddenFindings(hidden []pdf.Hidden) []Finding {
	var out []Finding
	for _, h := range hidden {
		if !strings.ContainsFunc(h.Text, unicode.IsLetter) {
			continue // the dashes of a drawn line say nothing to anyone
		}
		f := Finding{Code: Injection, Severity: Warn, Page: h.Page, Sentence: clip(h.Text, 400),
			Reason: "the page holds this text but does not show it"}
		for _, s := range append(provenance.Sentences(h.Text), h.Text) {
			if m := planted.Instruction(s); m != "" {
				f.Severity, f.Evidence = Error, m
				f.Reason += ", and it addresses a model reading it"
				break
			}
		}
		if f.Severity == Error || len(strings.Fields(h.Text)) >= minHiddenWords || utf8.RuneCountInString(h.Text) >= minHiddenRunes {
			out = append(out, f)
		}
	}
	return out
}
