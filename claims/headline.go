// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package claims

import (
	"regexp"
	"slices"
	"unicode"
	"unicode/utf8"
)

// headlineSections is how many sections must state a figure before it counts
// as a main result. A paper gives its result in the abstract, where it is
// shown and in the conclusion; two sections share a figure by chance or
// because one passage was cut across them.
const headlineSections = 3

// yearPat is a year, which many sections state and which is no result.
var yearPat = regexp.MustCompile(`^(?:19|20)\d\d$`)

// headlines picks up to k of idx that state the source's main results: the
// claims whose figures the most sections repeat, each next one chosen for
// figures the ones before it do not have. A source with no such figure, such
// as a standard, gives none. Mined table cells neither count nor qualify,
// since a table is all figures.
func headlines(records []Record, idx []int, k int) []int {
	figures, sections := figureSections(records, idx)
	var out []int
	for len(out) < k {
		best, most := 0, 0
		for _, i := range idx {
			if n := headlineScore(figures[i], sections); n > most {
				best, most = i, n
			}
		}
		if most == 0 {
			break
		}
		out = append(out, best)
		for _, f := range figures[best] {
			delete(sections, f)
		}
	}
	return out
}

// figureSections is the figures each of idx states, and the sections stating
// each figure.
func figureSections(records []Record, idx []int) (figures map[int][]string, sections map[string]map[string]bool) {
	figures, sections = map[int][]string{}, map[string]map[string]bool{}
	for _, i := range idx {
		if records[i].Kind != "" {
			continue
		}
		figures[i] = resultFigures(records[i].Claim)
		for _, f := range figures[i] {
			if sections[f] == nil {
				sections[f] = map[string]bool{}
			}
			sections[f][records[i].Section] = true
		}
	}
	return figures, sections
}

// headlineScore adds up the sections stating each of figures that is stated
// in enough of them.
func headlineScore(figures []string, sections map[string]map[string]bool) int {
	n := 0
	for _, f := range figures {
		if s := len(sections[f]); s >= headlineSections {
			n += s
		}
	}
	return n
}

// resultFigures is the distinct numbers in s that could be a result: of two
// digits or more, not a year, and not part of a name such as AES-128.
func resultFigures(s string) []string {
	var out []string
	for _, loc := range numberPat.FindAllStringIndex(s, -1) {
		f := canonNumber(s[loc[0]:loc[1]])
		if utf8.RuneCountInString(f) < 2 || yearPat.MatchString(f) || inName(s[:loc[0]]) || slices.Contains(out, f) {
			continue
		}
		out = append(out, f)
	}
	return out
}

// inName reports that a number after before belongs to a name: a letter
// touches it, or a letter and a hyphen.
func inName(before string) bool {
	r, size := utf8.DecodeLastRuneInString(before)
	if r == '-' {
		r, _ = utf8.DecodeLastRuneInString(before[:len(before)-size])
	}
	return unicode.IsLetter(r)
}
