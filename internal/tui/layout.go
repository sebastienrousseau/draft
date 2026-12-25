// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package tui

import (
	"strings"

	"charm.land/lipgloss/v2"
)

// Every helper here measures in terminal cells, not runes: a CJK character
// takes two.

// wrap breaks s into lines of at most width, a word longer than that too.
func wrap(s string, width int) string {
	lines := strings.Split(lipgloss.NewStyle().Width(max(1, width)).Render(s), "\n")
	for i, l := range lines {
		lines[i] = strings.TrimRight(l, " ")
	}
	return strings.Join(lines, "\n")
}

// indent puts margin before every line of s.
func indent(s, margin string) string {
	return margin + strings.ReplaceAll(s, "\n", "\n"+margin)
}

// hang is s wrapped to width after a mark, its further lines lined up under
// the first.
func hang(mark, s string, width int) string {
	n := lipgloss.Width(mark)
	return mark + strings.ReplaceAll(wrap(s, width-n), "\n", "\n"+strings.Repeat(" ", n))
}

// truncate is s in width cells, ending in "…" when it was longer.
func truncate(s string, width int) string {
	if width <= 1 {
		return ""
	}
	if lipgloss.Width(s) <= width {
		return s
	}
	return lipgloss.NewStyle().MaxWidth(width-1).Render(s) + "…"
}

// clipLines cuts every line of s at width. It is the last resort, for a
// terminal narrower than the narrowest layout: a line the terminal wraps
// itself pushes the rest of the screen out of place.
func clipLines(s string, width int) string {
	return lipgloss.NewStyle().MaxWidth(width).Render(s)
}

// shortcutBar renders corral-style key hints: coral keys, gray descriptions,
// dotted separators, on as many lines as width needs.
func shortcutBar(pairs [][2]string, width int) string {
	var lines []string
	line := ""
	for _, p := range pairs {
		hint := accentStyle.Render(p[0]) + " " + helpStyle.Render(p[1])
		joined := line + sepStyle.Render(" • ") + hint
		switch {
		case line == "":
			line = hint
		case lipgloss.Width(joined) <= width:
			line = joined
		default:
			lines, line = append(lines, line), hint
		}
	}
	return indent(strings.Join(append(lines, line), "\n"), "  ")
}
