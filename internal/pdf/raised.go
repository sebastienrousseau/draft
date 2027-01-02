// SPDX-FileCopyrightText: 2027 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pdf

import (
	"context"
	"regexp"
	"strings"
)

const (
	// raisedSize is the most of its neighbour's height that raised print has.
	raisedSize = 0.8
	// raisedGap is the most space between the two, in points.
	raisedGap = 1.5
	// raisedFoot is how far above its neighbour's foot it ends, as a share of
	// that height. Small capitals stand on the same line.
	raisedFoot = 0.2
)

// raisedText is letters or figures. A prime, a star or a trade mark keeps its
// sense on the line, and so does the end of "19th".
var (
	raisedText = regexp.MustCompile(`[\p{L}\p{N}]`)
	ordinalEnd = regexp.MustCompile(`^(?:st|nd|rd|th)\b`)
)

// RaisedText is raised print, and up to three words on each side of it.
type RaisedText struct{ Before, Text, After string }

// raisedNear is how many words on each side tell where raised print is.
const raisedNear = 3

// Raised is the raised letters and figures of the PDF at path. Its text puts
// them on the line: 10 to the 6th is read as "106". Empty when path is no PDF.
func Raised(ctx context.Context, path string) []RaisedText {
	out, ok := textOf(ctx, path, "-bbox")
	if !ok {
		return nil
	}
	pages, err := boxedPages(out)
	if err != nil {
		return nil
	}
	var found []RaisedText
	for _, p := range pages {
		for i, w := range p.words {
			before, after := p.words[max(0, i-raisedNear):i], p.words[i+1:min(i+1+raisedNear, len(p.words))]
			if w.raisedBy(before, after) {
				found = append(found, RaisedText{wordsOf(before), w.text, wordsOf(after)})
			}
		}
	}
	return found
}

func wordsOf(words []boxedWord) string {
	out := make([]string, len(words))
	for i, w := range words {
		out[i] = w.text
	}
	return strings.Join(out, " ")
}

// raisedBy reports whether w is raised print on the last word before it or the
// first one after.
func (w boxedWord) raisedBy(before, after []boxedWord) bool {
	if !raisedText.MatchString(w.text) || ordinalEnd.MatchString(w.text) {
		return false
	}
	if n := len(before); n > 0 && w.raisedOn(before[n-1], w.x0-before[n-1].x1) {
		return true
	}
	return len(after) > 0 && w.raisedOn(after[0], after[0].x0-w.x1)
}

// raisedOn reports whether w is raised print on the word beside it, gap points
// away. A superscript glyph can carry its neighbour's em-box height while
// sitting shifted above it ("χ²", BMC s12903-026-09223-4, 2027-01-02).
func (w boxedWord) raisedOn(beside boxedWord, gap float64) bool {
	height := beside.y1 - beside.y0
	smallerOrShifted := w.y1-w.y0 < raisedSize*height || w.y0 < beside.y0-raisedFoot*height
	return max(gap, -gap) < raisedGap && smallerOrShifted &&
		w.y1 > beside.y0 && w.y1 < beside.y1-raisedFoot*height
}
