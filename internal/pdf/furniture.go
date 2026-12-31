// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pdf

import (
	"regexp"
	"strings"
)

const (
	// furnitureCopies is how many pages must carry a line for it to be their
	// header or footer.
	furnitureCopies = 3
	// edgeLines is how near a page's edge a header or footer stands.
	edgeLines = 3
	// maxFurnitureLen is the longest line taken for one.
	maxFurnitureLen = 120
	// minFurnitureLetters keeps out lines that are only numbers, which entries
	// share: "2020." or "12-19.".
	minFurnitureLetters = 6
)

var (
	digitRuns = regexp.MustCompile(`\d+`)
	letters   = regexp.MustCompile(`\p{L}`)
)

// withoutFurniture takes the running headers and footers of text's pages out
// of list, a stretch of it: "Scientific Reports | (2026) 16:34488 | https://
// doi.org/..." otherwise becomes part of the entry two pages share. Only a
// line beside a page break can be one, so a line that many entries share
// ("2026. URL https://arxiv.org/abs/") stays.
func withoutFurniture(list, text string) string {
	copies := map[string]int{}
	eachPageEdge(text, func(line string) { copies[furnitureKey(line)]++ })
	drop := map[string]bool{}
	// The list was cut out of its last page, so its end counts as an edge.
	eachPageEdge(list+"\f", func(line string) {
		if key := furnitureKey(line); key != "" && copies[key] >= furnitureCopies {
			drop[line] = true
		}
	})
	var kept []string
	// In drawn text a page starts on the line that ended the one before it.
	apart := strings.ReplaceAll(strings.ReplaceAll(list, "\n\f", "\f"), "\f", "\n\f")
	for _, line := range strings.Split(apart, "\n") {
		if !drop[strings.Trim(line, "\f")] {
			kept = append(kept, line)
		}
	}
	return strings.Join(kept, "\n")
}

// eachPageEdge calls f with the edgeLines first and last non-blank lines of
// every page of text.
func eachPageEdge(text string, f func(string)) {
	pages := strings.Split(text, "\f")
	for i, page := range pages {
		lines := nonBlankLines(page)
		for j, l := range lines {
			if (i > 0 && j < edgeLines) || (i < len(pages)-1 && j >= len(lines)-edgeLines) {
				f(l.text)
			}
		}
	}
}

// furnitureKey is a line with its numbers taken out, so the footers of two
// pages compare equal, or "" when the line cannot be one.
func furnitureKey(line string) string {
	line = strings.Join(strings.Fields(line), "")
	if len(line) > maxFurnitureLen {
		return ""
	}
	key := digitRuns.ReplaceAllString(line, "#")
	if len(letters.FindAllString(key, minFurnitureLetters)) < minFurnitureLetters {
		return ""
	}
	return key
}
