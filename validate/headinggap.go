// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package validate

import (
	"slices"
	"strings"
)

// HeadingGap is a passage that needs a heading of its own: where in the
// article it starts, and its text.
type HeadingGap struct {
	At   int
	Text string
}

// HeadingGaps divides each section that runs past limit words without a
// heading, at paragraph starts, into near-equal passages within it, and
// returns every passage after the first. With a heading before each, the
// article keeps the rule headingGapErrors enforces. A single paragraph past
// the limit cannot be divided here and is left for that rule to report.
func HeadingGaps(md string, limit int) []HeadingGap {
	if limit <= 0 {
		return nil
	}
	var gaps []HeadingGap
	var paras []paragraphAt
	headed, blank, at := false, true, 0
	for line := range strings.SplitAfterSeq(md, "\n") {
		_, heading := sectionHeading(strings.TrimRight(line, "\n"))
		switch {
		case heading:
			if headed {
				gaps = append(gaps, passages(md[:at], paras, limit)...)
			}
			headed, blank, paras = true, true, nil
		case strings.TrimSpace(line) == "":
			blank = true
		default:
			if blank {
				paras = append(paras, paragraphAt{at: at, prose: proseParagraph(line)})
			}
			blank = false
			paras[len(paras)-1].words += WordCount(line)
		}
		at += len(line)
	}
	if headed {
		gaps = append(gaps, passages(md, paras, limit)...)
	}
	return gaps
}

// paragraphAt is a paragraph by where it starts. Only prose may follow a
// new heading: a list or table belongs to the paragraph that introduces it.
type paragraphAt struct {
	at, words int
	prose     bool
}

// passages cuts one section, the last of md, whose paragraphs are paras.
func passages(md string, paras []paragraphAt, limit int) []HeadingGap {
	starts := passageStarts(paras, limit)
	gaps := make([]HeadingGap, len(starts))
	end := len(md)
	for i, at := range slices.Backward(starts) {
		gaps[i] = HeadingGap{At: at, Text: strings.TrimSpace(md[at:end])}
		end = at
	}
	return gaps
}

// passageStarts is where each passage after the first starts: as few as
// keep within limit words, at near-equal shares of the section.
func passageStarts(paras []paragraphAt, limit int) []int {
	total := 0
	for _, p := range paras {
		total += p.words
	}
	if total <= limit {
		return nil
	}
	share := total / (total/limit + 1)
	var starts []int
	words := 0
	for i, p := range paras {
		if i > 0 && p.prose && (words >= share || words+p.words > limit) {
			starts = append(starts, p.at)
			words = 0
		}
		words += p.words
	}
	return starts
}

// DropEmptyHeadings removes each "##" to "######" heading with nothing under
// it: the next heading is of its own level or above, or the article ends. A
// repeated passage that is taken out leaves its heading behind, and an
// article passed on 2026-12-25 with one as its section's last line.
func DropEmptyHeadings(md string) (string, int) {
	lines := strings.SplitAfter(md, "\n")
	const ends = 1 // the article's end closes every heading, as a title would
	next, removed := ends, 0
	for i, line := range slices.Backward(lines) {
		if strings.TrimSpace(line) == "" {
			continue
		}
		level := headingLevel(line)
		if level > 0 && next > 0 && next <= level {
			lines[i] = ""
			if i+1 < len(lines) && strings.TrimSpace(lines[i+1]) == "" {
				lines[i+1] = ""
			}
			removed++
			continue
		}
		next = level
	}
	return strings.Join(lines, ""), removed
}

// DropRepeatedHeadings removes each "###" to "######" heading its "## "
// section already has, in any capitals, and leaves the text under it. Under
// two sections the same heading can be structure, so it stays.
func DropRepeatedHeadings(md string) (string, int) {
	lines := strings.SplitAfter(md, "\n")
	seen, removed := map[string]bool{}, 0
	for i, line := range lines {
		level := headingLevel(line)
		if level == 0 {
			continue
		}
		if level == 2 {
			clear(seen)
		}
		key := wordsOnly(line)
		if seen[key] {
			lines[i] = ""
			if i+1 < len(lines) && strings.TrimSpace(lines[i+1]) == "" {
				lines[i+1] = ""
			}
			removed++
		}
		seen[key] = true
	}
	return strings.Join(lines, ""), removed
}

// headingLevel is how many "#" open a section heading, 0 for other text.
func headingLevel(line string) int {
	line = strings.TrimRight(line, "\n")
	if _, ok := sectionHeading(line); !ok {
		return 0
	}
	return len(line) - len(strings.TrimLeft(line, "#"))
}
