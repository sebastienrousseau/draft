// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package review

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/sebastienrousseau/draft/internal/brand"
	"github.com/sebastienrousseau/draft/internal/runes"
	"github.com/sebastienrousseau/draft/provenance"
)

var (
	grounded = lipgloss.NewStyle().Foreground(lipgloss.Color("42"))
	framing  = brand.Subtle
	numbers  = brand.Err
)

// safe is text from the article, the source or a note, made fit for the
// terminal: none of it may move the cursor or retitle the window.
func safe(s string) string { return runes.TerminalSafe(s) }

// View draws the header, the two panes and the key help.
func (m Model) View() tea.View {
	left := max(m.width*11/20, 20)
	right := max(m.width-left-3, 20)
	rows := max(m.height-6, 3)
	panes := lipgloss.JoinHorizontal(lipgloss.Top,
		lipgloss.NewStyle().Width(left).Render(m.sentencesPane(left, rows)),
		brand.Sep.Render(" │ "),
		lipgloss.NewStyle().Width(right).Render(m.evidencePane(right)),
	)
	return tea.NewView(m.header() + "\n\n" + panes + "\n\n" + m.footer())
}

func (m Model) header() string {
	decided, flagged := 0, 0
	for _, v := range m.verdict {
		if v != "" {
			decided++
		}
		if v == "flag" {
			flagged++
		}
	}
	h := brand.Title.Render("Review: "+safe(m.text.Stem)) +
		brand.Help.Render(fmt.Sprintf("  %d of %d decided, %d flagged", decided, len(m.verdict), flagged))
	if m.text.Note != "" {
		h += "\n" + brand.Help.Render(safe(m.text.Note))
	}
	return h
}

// sentencesPane lists the sentences around the cursor, each marked with its
// verdict and coloured by what it rests on.
func (m Model) sentencesPane(width, rows int) string {
	ss := m.text.Attribution.Sentences
	start := max(min(m.cursor-rows/2, len(ss)-rows), 0)
	var b strings.Builder
	for i := start; i < len(ss) && i < start+rows; i++ {
		mark := map[string]string{"": "[ ]", "accept": "[✓]", "flag": "[!]"}[m.verdict[i]]
		line := fmt.Sprintf("%s %s", mark, safe(ss[i].Text))
		if len([]rune(line)) > width-2 {
			line = string([]rune(line)[:width-3]) + "…"
		}
		cursor := "  "
		if i == m.cursor {
			cursor = brand.Accent.Render("› ")
		}
		b.WriteString(cursor + style(ss[i]).Render(line) + "\n")
	}
	return b.String()
}

func style(s provenance.Sentence) lipgloss.Style {
	switch {
	case len(s.UngroundedNumbers) > 0:
		return numbers
	case len(s.Claims) > 0:
		return grounded
	}
	return framing
}

// evidencePane shows the sentence under the cursor in full, the claims and
// quotes it rests on, the numbers no claim holds, and its note.
func (m Model) evidencePane(width int) string {
	ss := m.text.Attribution.Sentences
	if len(ss) == 0 {
		return brand.Help.Render("This text has no sentences to review.")
	}
	s := ss[m.cursor]
	wrap := lipgloss.NewStyle().Width(width)
	var b strings.Builder
	b.WriteString(wrap.Render(brand.Value.Render(safe(s.Text))) + "\n\n")
	if len(s.Claims) == 0 {
		b.WriteString(brand.Help.Render("Rests on no claim.") + "\n")
	}
	for _, id := range s.Claims {
		c, ok := m.claims[id]
		if !ok {
			b.WriteString(brand.Help.Render(safe(id)+": not in the attribution file") + "\n")
			continue
		}
		b.WriteString(wrap.Render(grounded.Render(safe(c.Claim))) + "\n")
		b.WriteString(wrap.Render(brand.Subtle.Render("“"+safe(c.Quote)+"”")) + "\n\n")
	}
	for _, n := range s.UngroundedNumbers {
		b.WriteString(numbers.Render(safe(n)+": found in no verified claim") + "\n")
	}
	if note := m.notes[m.cursor]; note != "" {
		b.WriteString("\n" + wrap.Render(brand.Accent.Render("Note: "+safe(note))) + "\n")
	}
	return b.String()
}

func (m Model) footer() string {
	if m.noting {
		return brand.Help.Render("Flag with a note, then enter; esc to cancel") + "\n" + m.input.View()
	}
	f := brand.Help.Render("j/k move · a accept · f flag · u undo · e edit · s sign off · q quit")
	if m.status != "" {
		f += "\n" + brand.Accent.Render(safe(m.status))
	}
	return f
}
