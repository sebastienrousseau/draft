// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package validate

import (
	"regexp"
	"slices"
	"strings"
	"testing"
)

// The Reader View checks replaced three regexps with scans; each scan must
// answer exactly as its regexp did, which these patterns keep on record.
var (
	refBlankLine = regexp.MustCompile(`\n\s*\n`)
	refHeading   = regexp.MustCompile(`^#{2,6}\s+(.*)$`)
	refH1Line    = regexp.MustCompile(`(?m)^# `)
)

func FuzzReaderScansMatchTheirRegexps(f *testing.F) {
	for _, s := range []string{
		"", "\n", "\n\n", "a\n \t\nb\n\n\nc", "x\n \n", "\r\n\r\n",
		"## Heading\nwords", "####### seven", "##\tx", "## ", "#x", "# Title\n# Two",
		"See the chart on the right.", "The flowchart on the right", "a Sidebar here",
		"Right-hand column", "illustrated to the left.", "graphics on the rightmost",
		"listed on the left-hand side bar",
	} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		if got, want := Paragraphs(s), refBlankLine.Split(s, -1); !slices.Equal(got, want) {
			t.Errorf("Paragraphs(%q) = %q, want %q", s, got, want)
		}
		if got, want := layoutRef(s), spatialPat.FindString(s); got != want {
			t.Errorf("layoutRef(%q) = %q, want %q", s, got, want)
		}
		if got, want := h1Lines(s), len(refH1Line.FindAllStringIndex(s, -1)); got != want {
			t.Errorf("h1Lines(%q) = %d, want %d", s, got, want)
		}
		if got, want := sentenceCount(s), len(SentenceEnds(s)); got != want {
			t.Errorf("sentenceCount(%q) = %d, want %d", s, got, want)
		}
		// headingGapErrors gives it one line at a time.
		for line := range strings.SplitSeq(s, "\n") {
			h, ok := sectionHeading(line)
			m := refHeading.FindStringSubmatch(line)
			if ok != (m != nil) || ok && h != strings.TrimSpace(m[1]) {
				t.Errorf("sectionHeading(%q) = %q, %v; regexp %q", line, h, ok, m)
			}
		}
	})
}
