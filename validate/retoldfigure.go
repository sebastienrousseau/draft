// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package validate

import (
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/sebastienrousseau/draft/provenance"
)

const (
	maxFigureSentences = 5
	minFigureSections  = 3
)

var distinctiveFigurePat = regexp.MustCompile(`\b(?:\d{1,3}(?:,\d{3})+|\d{4,}|\d+\.\d+)\b`)

// retoldFigures rejects an article whose ## body sections repeat the same
// distinctive non-year figure across too many sentences and sections (finding
// F94: "7,973" told nine times across every section of a sectioned draft).
func retoldFigures(article string) []string {
	sections := bodyProseSections(article)
	if len(sections) < minFigureSections {
		return nil
	}
	sentCounts := map[string]int{}
	secCounts := map[string]int{}
	for _, sec := range sections {
		inSec := map[string]bool{}
		for _, s := range provenance.Sentences(sec) {
			for _, fig := range distinctiveFiguresIn(s) {
				sentCounts[fig]++
				inSec[fig] = true
			}
		}
		for fig := range inSec {
			secCounts[fig]++
		}
	}
	var offenders []string
	for fig, count := range sentCounts {
		if count >= maxFigureSentences && secCounts[fig] >= minFigureSections {
			offenders = append(offenders, fig)
		}
	}
	slices.Sort(offenders)
	var errs []string
	for _, fig := range offenders {
		errs = append(errs, fmt.Sprintf("repeats figure %s in %d body sentences across %d sections", fig, sentCounts[fig], secCounts[fig]))
	}
	return errs
}

func bodyProseSections(article string) []string {
	parts := strings.Split(tagPat.ReplaceAllString(article, ""), "\n## ")
	if len(parts) <= 1 {
		return nil
	}
	var out []string
	for _, raw := range parts[1:] {
		heading, rest, _ := strings.Cut(raw, "\n")
		if strings.EqualFold(strings.TrimSpace(heading), "References") {
			continue
		}
		var prose []string
		for _, line := range strings.Split(rest, "\n") {
			trimmed := strings.TrimSpace(line)
			if trimmed != "" && !strings.HasPrefix(trimmed, "|") && !strings.HasPrefix(trimmed, "```") {
				prose = append(prose, trimmed)
			}
		}
		if len(prose) > 0 {
			out = append(out, strings.Join(prose, " "))
		}
	}
	return out
}

func distinctiveFiguresIn(sentence string) []string {
	cleaned := notFigurePat.ReplaceAllString(sentence, " ")
	var out []string
	for _, raw := range distinctiveFigurePat.FindAllString(cleaned, -1) {
		canon := strings.ReplaceAll(raw, ",", "")
		if yearLike(canon) || slices.Contains(out, canon) {
			continue
		}
		out = append(out, canon)
	}
	return out
}
