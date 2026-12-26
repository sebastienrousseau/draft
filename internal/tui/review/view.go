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

// twoColumnsFrom is the terminal width at which the evidence sits beside the
// sentences. Below it, it goes under them.
const twoColumnsFrom = 80

// layout is where the panes go in a terminal of the model's size.
type layout struct {
	stacked                    bool
	width                      int // of the whole view
	left, right                int // widths of the panes
	sentenceRows, evidenceRows int
}

func (m Model) layout() layout {
	l := layout{width: max(m.width, 16), stacked: m.width < twoColumnsFrom}
	rows := max(m.height-lipgloss.Height(m.header(l.width))-lipgloss.Height(m.footer(l.width))-2, 2)
	if l.stacked {
		l.left, l.right = l.width, l.width
		l.sentenceRows = max(min(rows/3, len(m.verdict)), 1)
		l.evidenceRows = max(rows-l.sentenceRows-1, 1)
		return l
	}
	l.left = m.width * 11 / 20
	l.right = m.width - l.left - 3
	l.sentenceRows, l.evidenceRows = rows, rows
	return l
}

// View draws the header, the two panes and the key help, no wider or taller
// than the terminal.
func (m Model) View() tea.View {
	l := m.layout()
	sentences := lipgloss.NewStyle().Width(l.left).Render(strings.TrimRight(m.sentencesPane(l.left, l.sentenceRows), "\n"))
	evidence := m.evidenceShown(l)
	panes := sentences + "\n" + brand.Sep.Render(strings.Repeat("─", l.width)) + "\n" + evidence
	if !l.stacked {
		panes = lipgloss.JoinHorizontal(lipgloss.Top, sentences, brand.Sep.Render(" │ "), evidence)
	}
	view := m.header(l.width) + "\n\n" + panes + "\n\n" + m.footer(l.width)
	// A terminal too small for one line of each part shows the top of them.
	v := tea.NewView(lipgloss.NewStyle().MaxWidth(max(m.width, 1)).MaxHeight(max(m.height, 1)).Render(view))
	// Drawn among the shell's lines, a view the terminal reflows on a resize
	// leaves its old lines behind.
	v.AltScreen = true
	return v
}

// evidenceShown is the part of the evidence scrolled to, over a line that
// says there is more when it does not all fit.
func (m Model) evidenceShown(l layout) string {
	lines := m.evidenceLines(l)
	if len(lines) <= l.evidenceRows {
		return strings.Join(lines, "\n")
	}
	page := max(l.evidenceRows-1, 1)
	from := min(m.offset, len(lines)-page)
	more := brand.Help.Render(fmt.Sprintf("%d-%d of %d · pgup/pgdn", from+1, from+page, len(lines)))
	return strings.Join(lines[from:from+page], "\n") + "\n" + more
}

func (m Model) evidenceLines(l layout) []string {
	pane := lipgloss.NewStyle().Width(l.right).Render(strings.TrimRight(m.evidencePane(l.right), "\n"))
	return strings.Split(pane, "\n")
}

// evidencePage is how far pgup and pgdn move the evidence.
func (m Model) evidencePage() int { return max(m.layout().evidenceRows-1, 1) }

// maxOffset is the offset that shows the end of the evidence.
func (m Model) maxOffset() int {
	l := m.layout()
	if n := len(m.evidenceLines(l)); n > l.evidenceRows {
		return n - m.evidencePage()
	}
	return 0
}

func (m Model) header(width int) string {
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
	return lipgloss.NewStyle().Width(width).Render(h)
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
		if lipgloss.Width(line) > width-2 {
			line = lipgloss.NewStyle().MaxWidth(width-3).Render(line) + "…"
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

func (m Model) footer(width int) string {
	wrap := lipgloss.NewStyle().Width(width)
	if m.noting {
		m.input.SetWidth(max(width-4, 8)) // the prompt and the cursor take the rest
		return wrap.Render(brand.Help.Render("Flag with a note, then enter; esc to cancel")) + "\n" + m.input.View()
	}
	f := brand.Help.Render("j/k move · a accept · f flag · u undo · e edit · s sign off · q quit")
	if m.status != "" {
		f += "\n" + brand.Accent.Render(safe(m.status))
	}
	return wrap.Render(f)
}
