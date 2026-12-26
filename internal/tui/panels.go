// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package tui

import (
	"fmt"
	"strings"
	"time"

	"charm.land/lipgloss/v2"

	"github.com/sebastienrousseau/draft/pipeline"
)

// twoColumnsFrom is the terminal width at which the panels sit side by side.
// Below it each would be too narrow to read, so one goes under the other.
const twoColumnsFrom = 80

func (m Model) twoColumns() bool { return m.width >= twoColumnsFrom }

// contentWidth is the terminal's width less a margin of two on each side, up
// to what is comfortable to read.
func (m Model) contentWidth() int { return clamp(m.width-4, 16, 136) }

// panelWidths splits width between the two panels and the margin and gap
// beside them.
func panelWidths(width int) (left, right int) {
	left = clamp(width/2-2, 34, 52)
	return left, width - left - 6
}

const (
	maxPanelHeight = 22
	// minPreviewHeight is the live draft's title, status and bar, and three
	// lines of text.
	minPreviewHeight = 7
)

// renderPanels draws the queue and pipeline beside the live draft, or above
// it, in room lines when they fit. They never lose a line to a short
// terminal: they run on, and the view scrolls.
func (m Model) renderPanels(width, room int) string {
	if m.twoColumns() {
		left, right := panelWidths(width)
		height := clamp(room, minPreviewHeight, maxPanelHeight)
		control := m.renderControlPanel(left, height)
		return lipgloss.JoinHorizontal(lipgloss.Top, "  ", control, "    ", m.renderPreviewPanel(right, max(height, lineCount(control))))
	}
	least := lineCount(m.renderControlPanel(width, 0))
	preview := clamp(room-least-1, minPreviewHeight, maxPanelHeight/2)
	panels := m.renderControlPanel(width, room-preview-1) + "\n\n" + m.renderPreviewPanel(width, preview)
	// The log comes last and whole: its warnings are the reason a run used
	// another engine or saved nothing, and the view scrolls to them.
	if log := m.logSection("", width, maxLogLines*width); log != "" {
		panels += "\n\n" + log
	}
	return indent(panels, "  ")
}

// renderControlPanel draws the queue and the pipeline, whatever height says,
// and spends the lines left of it on the focus timer and the log, in that
// order, and only when they genuinely fit: a half-drawn section is worse
// than none.
func (m Model) renderControlPanel(width, height int) string {
	gap := "\n"
	if m.tight() {
		gap = ""
	}
	var b strings.Builder
	b.WriteString(m.section("Queue", width))
	for i, res := range m.results {
		b.WriteString(m.queueLine(i, res, width))
	}
	b.WriteString(gap)
	b.WriteString(m.section("Pipeline", width))
	for i, name := range pipeline.PhaseNames {
		b.WriteString(m.phaseLine(m.phases[i], name))
	}
	if !m.genStarted.IsZero() && height-lineCount(b.String()) >= 4 {
		b.WriteString(gap + m.focusView(time.Since(m.genStarted), width) + "\n")
	}
	if m.twoColumns() {
		b.WriteString(m.logSection(gap, width, height-lineCount(b.String())))
	}
	return lipgloss.NewStyle().Width(width).Render(strings.TrimRight(b.String(), "\n"))
}

// logSection is the log under its title in rows lines, or nothing when not
// one line of it fits.
func (m Model) logSection(gap string, width, rows int) string {
	head := gap + m.section("Log", width)
	rows -= strings.Count(head, "\n")
	if len(m.logs) == 0 || rows < 1 {
		return ""
	}
	return head + m.logTail(width, rows)
}

// logTail is the newest log entries, wrapped, that fit in rows whole; the
// newest alone is cut when it does not.
func (m Model) logTail(width, rows int) string {
	var lines []string
	for i := len(m.logs) - 1; i >= 0; i-- {
		entry := strings.Split(logStyle.Render(hang("· ", m.logs[i], width)), "\n")
		if len(lines)+len(entry) > rows && len(lines) > 0 {
			break
		}
		lines = append(entry, lines...)
	}
	return strings.Join(lines[:min(len(lines), rows)], "\n")
}

// lineCount counts rendered lines in s, ignoring a single trailing newline.
func lineCount(s string) int {
	return len(strings.Split(strings.TrimRight(s, "\n"), "\n"))
}

func (m Model) renderPreviewPanel(width, height int) string {
	pct := generationPercent(m.article())
	m.progress.SetWidth(clamp(width-6, 4, 48)) // leave room for the appended " 100%"
	head := m.section("Live Draft", width) +
		m.spinner.View() + " " + helpStyle.Render(truncate(m.statusText(), width-2)) + "\n" +
		m.progress.ViewAs(pct) + accentStyle.Render(fmt.Sprintf(" %3.0f%%", pct*100)) + "\n\n"
	preview := strings.TrimSpace(m.preview)
	if preview == "" {
		preview = helpStyle.Render("Waiting for the first Markdown lines.")
	}
	// The end of the draft is what is new, so a narrow panel drops the start.
	lines := strings.Split(wrap(preview, width), "\n")
	lines = lines[max(0, len(lines)-max(1, height-strings.Count(head, "\n"))):]
	return lipgloss.NewStyle().Width(width).Render(head + strings.Join(lines, "\n"))
}
