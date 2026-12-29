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
	// A key result is fairly told in the summary, the results, the discussion
	// and the close; a saved article a person had approved told one in five
	// sentences. The fault this looks for told it nine times (F94).
	maxFigureSentences = 7
	minFigureSections  = 3
)

var distinctiveFigurePat = regexp.MustCompile(`\b(?:\d{1,3}(?:,\d{3})+|\d{4,}|\d+\.\d+)\b`)

// versionPat is a number that names a release: "Python 3.12", "HTTP/1.1",
// "version 2.0", "1.2.3". A capitalised word before a decimal is a name, for
// a result is written "a score of 9.6" or carries a unit.
var versionPat = regexp.MustCompile(`\b(?:[A-Z][\w+.-]*[ /]|(?i:version|release|v)[ .]?)(\d+\.\d+)\b(?:[^%\w ]|$| [^%])|\b(\d+\.\d+)(?:\.\d+)+\b`)

// retoldFigures rejects an article whose ## body sections repeat the same
// distinctive non-year figure across too many sentences and sections (finding
// F94: "7,973" told nine times across every section of a sectioned draft).
func retoldFigures(article string) []string {
	sections := bodyProseSections(article)
	if len(sections) < minFigureSections {
		return nil
	}
	sentCounts, secCounts := countFigures(sections)
	for _, m := range versionPat.FindAllStringSubmatch(article, -1) {
		delete(sentCounts, m[1]+m[2])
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

// countFigures counts the sentences and the sections that tell each figure.
func countFigures(sections []string) (sentences, inSections map[string]int) {
	sentences, inSections = map[string]int{}, map[string]int{}
	for _, sec := range sections {
		inSec := map[string]bool{}
		for _, s := range provenance.Sentences(sec) {
			for _, fig := range distinctiveFiguresIn(s) {
				sentences[fig]++
				inSec[fig] = true
			}
		}
		for fig := range inSec {
			inSections[fig]++
		}
	}
	return sentences, inSections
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
