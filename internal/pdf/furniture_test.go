// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pdf

import (
	"slices"
	"strings"
	"testing"
)

// Only the lines beside a page break can be a header or a footer: the first
// page has no break above it, and the last has none below.
func TestOnlyLinesBesideAPageBreakAreEdges(t *testing.T) {
	page := func(name string) string {
		var lines []string
		for _, n := range strings.Split("12345678", "") {
			lines = append(lines, name+n)
		}
		return strings.Join(lines, "\n") + "\n"
	}
	var got []string
	eachPageEdge(page("a")+"\f"+page("b")+"\f"+page("c"), func(l string) { got = append(got, strings.Trim(l, "\f")) })
	want := strings.Fields("a6 a7 a8 b1 b2 b3 b6 b7 b8 c1 c2 c3")
	if !slices.Equal(got, want) {
		t.Errorf("edges = %v, want %v", got, want)
	}
}

// A running title is never as long as a sentence that fills two lines.
func TestALineOver120CharactersIsNoRunningTitle(t *testing.T) {
	if longest := strings.Repeat("a", 120); furnitureKey(longest) != longest || furnitureKey(longest+"a") != "" {
		t.Error("the longest running title is not 120 characters")
	}
}
