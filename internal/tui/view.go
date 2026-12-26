// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package tui

import (
	"fmt"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/sebastienrousseau/draft/config"
	"github.com/sebastienrousseau/draft/engine"
	"github.com/sebastienrousseau/draft/internal/brand"
	"github.com/sebastienrousseau/draft/pipeline"
	"github.com/sebastienrousseau/draft/rules"
)

// Version is the build version rendered in the TUI footer, injected by
// cmd/draft; the "dev" fallback makes an un-injected build obvious.
var Version = "dev"

// Palette, logo, and styles come from the shared brand package so the
// dashboard and the command-line surface present the same face.
var (
	accentStyle = brand.Accent
	titleStyle  = brand.Title
	valueStyle  = brand.Value
	subtleStyle = brand.Subtle
	helpStyle   = brand.Help
	logStyle    = brand.Log
	mutedStyle  = brand.Muted
	sepStyle    = brand.Sep
	ruleStyle   = brand.Rule
	okStyle     = brand.OK
	errStyle    = brand.Err

	logoLines = brand.LogoLines
)

const (
	coral     = brand.Coral
	coralSoft = brand.CoralSoft
)

// styledLogo renders the brand logo block.
func styledLogo(compact bool) string { return brand.Logo(compact) }

// View implements tea.Model. Bubble Tea v2 takes the alternate screen and
// the mouse mode from each view rather than from program options, so the
// dashboard asks for them here.
func (m Model) View() tea.View {
	v := tea.NewView(m.render())
	v.AltScreen = true
	v.MouseMode = tea.MouseModeCellMotion
	return v
}

// render draws the whole dashboard as text, no wider or taller than the
// terminal.
func (m Model) render() string {
	m = m.sized()
	body := m.body()
	if m.selectingEngine {
		m.scroll = m.scrollToCursor(body)
	}
	return clipLines(m.scrollView(body), m.width)
}

// sized is m with the size to draw at before the terminal has said its own.
func (m Model) sized() Model {
	if m.width == 0 {
		m.width = 100
	}
	if m.height == 0 {
		m.height = 30
	}
	return m
}

// body is the whole screen, however tall: render shows the part of it that
// fits.
func (m Model) body() string {
	width := m.contentWidth()
	switch {
	case m.selectingEngine:
		return m.renderEngineSelectView(width)
	case m.allDone:
		return m.renderHeader(width) + "\n" + m.renderSummary(width) + "\n\n" + m.renderFooter(width)
	}
	chrome := "\n\n"
	if m.tight() {
		chrome = "\n"
	}
	below := chrome + shortcutBar([][2]string{
		{"[q]", "quit"}, {"[j/k]", "up/down"}, {"[pgup/pgdn]", "page"},
	}, width) + chrome + m.renderFooter(width)
	// What the panels may fill: the terminal less the header, the blank line
	// under it, the lines below and the row scrollView keeps.
	room := m.height - m.headerHeight() - strings.Count(below, "\n") - 2
	return m.renderHeader(width) + "\n" + m.renderPanels(width, room) + below
}

// showLogo reports whether the gradient logo header fits this run. The block
// costs 11 rows, so a standard 24-row terminal is exactly the floor at which
// it can appear without crowding out the queue and pipeline; anything shorter
// falls back to the one-line masthead. With one panel under the other there
// is twice as much to fit. DRAFT_SHOW_LOGO=0 opts out entirely.
func (m Model) showLogo() bool {
	least := 24
	if !m.twoColumns() {
		least = 60
	}
	return brand.ShowLogo() && m.height >= least && m.width >= lipgloss.Width(styledLogo(m.compactLogo()))
}

// compactLogo reports whether the logo block drops its tagline line and
// surrounding padding to save vertical space.
func (m Model) compactLogo() bool { return m.height < 32 }

// headerHeight is the number of lines renderHeader emits, so the panels can
// be sized to fill exactly the rest of the terminal.
func (m Model) headerHeight() int {
	if !m.showLogo() {
		return 2
	}
	if m.compactLogo() {
		return len(logoLines) + 4
	}
	return len(logoLines) + 7
}

// renderHeader draws the corral-style masthead: the gradient logo with an
// activity line when there is room, or a single wordmark line when there is
// not. Both end in a thin divider, and no line may exceed width.
func (m Model) renderHeader(width int) string {
	divider := "  " + ruleStyle.Render(strings.Repeat("─", clamp(width-2, 1, 58)))
	activity := m.activityLine(width - 6)

	if m.showLogo() {
		return styledLogo(m.compactLogo()) + "  " + subtleStyle.Render("⧇ "+activity) + "\n" + divider + "\n"
	}

	activity = m.activityLine(width - lipgloss.Width(brand.Wordmark) - 4)
	line := "  " + accentStyle.Render(brand.Wordmark) + "  " + subtleStyle.Render(activity)
	return line + "\n" + divider + "\n"
}

// activityLine is the one-sentence run status, dropping detail from the right
// (word range first, then model, then the label) until it fits budget.
func (m Model) activityLine(budget int) string {
	status := m.engineName + " · offline"
	if m.engineName != "ollama" {
		status = "online · " + m.engineName
	}
	candidates := []string{
		fmt.Sprintf("Drafting Grounded Articles — %s · %s · %d–%d words",
			status, m.effectiveModel(), rules.MinWords, rules.MaxWords),
		fmt.Sprintf("Drafting Grounded Articles — %s · %s", status, m.effectiveModel()),
		fmt.Sprintf("Drafting Grounded Articles — %s", status),
		status,
	}
	for _, c := range candidates {
		if lipgloss.Width(c) <= budget {
			return c
		}
	}
	return truncate(status, max(1, budget))
}

// effectiveModel is the model label to display for the active engine.
func (m Model) effectiveModel() string {
	if m.engineName == "ollama" {
		return m.cfg.OllamaModel
	}
	if m.cfg.Model != "" {
		return m.cfg.Model
	}
	if p, ok := engine.LookupProvider(m.engineName); ok && p.DefaultModel != "" {
		return p.DefaultModel
	}
	return "session default"
}

// tight reports whether the terminal is short enough that decoration — section
// rules and blank separators — must give way to information.
func (m Model) tight() bool { return m.height < 30 }

// section renders a corral-style section head: coral title over a thin rule.
// In tight mode the rule is dropped, keeping the title alone.
func (m Model) section(title string, width int) string {
	if m.tight() {
		return titleStyle.Render(title) + "\n"
	}
	return titleStyle.Render(title) + "\n" + ruleStyle.Render(strings.Repeat("─", clamp(width, 8, 58))) + "\n"
}

func (m Model) renderSummary(width int) string {
	var b strings.Builder
	done, failed := 0, 0
	for _, r := range m.results {
		switch r.state {
		case stateDone:
			done++
		case stateFailed:
			failed++
		}
	}
	head := okStyle.Render("✓ Done.")
	if failed > 0 {
		head = errStyle.Render("✗ Finished with failures.")
	}
	head += valueStyle.Render(fmt.Sprintf(" Drafted %d, failed %d.", done, failed))
	b.WriteString(indent(wrap(head, width), "  ") + "\n\n")
	for _, r := range m.results {
		b.WriteString(resultLines(r, width))
	}
	b.WriteString("\n  " + titleStyle.Render("Next") + "\n")
	b.WriteString("  " + ruleStyle.Render(strings.Repeat("─", clamp(width-8, 8, 58))) + "\n")
	in := m.input
	in.SetWidth(clamp(width-4, 8, 120)) // the prompt and the cursor take the rest
	b.WriteString("  " + in.View() + "\n\n")
	b.WriteString(shortcutBar([][2]string{
		{"[enter]", "queue another"}, {"[q]", "quit"},
	}, width))
	return b.String()
}

// failureReason is an error in one line: its first, and, when that only
// introduces a list, the list's first item and how many follow.
func failureReason(s string) string {
	head, rest, _ := strings.Cut(s, "\n")
	if !strings.HasSuffix(head, ":") || rest == "" {
		return head
	}
	items := strings.Split(rest, "\n")
	head += " " + strings.TrimPrefix(items[0], "- ")
	if more := len(items) - 1; more > 0 {
		head += fmt.Sprintf(" (and %d more)", more)
	}
	return head
}

// resultLines is how one finished job went, its path or its error in full.
func resultLines(r jobResult, width int) string {
	mark, about, detail := okStyle.Render("✓ "), subtleStyle.Render(fmt.Sprintf("  %d words · %s", r.words, r.engine)), r.outputPath
	switch r.state {
	case stateFailed:
		mark, about, detail = errStyle.Render("✗ "), "", display(failureReason(r.errText))
	case stateDone:
	default:
		return ""
	}
	return indent(hang(mark, valueStyle.Render(r.label)+about, width), "  ") + "\n" +
		indent(helpStyle.Render(wrap(detail, width-3)), "     ") + "\n"
}

// renderFooter right-aligns the signature line under the whole view, in as
// much of it as fits on the line.
func (m Model) renderFooter(width int) string {
	left := "  " + m.engineFootnote()
	for _, right := range []string{fmt.Sprintf("Made with ❤️ in London, UK (v%s)", Version), "v" + Version} {
		if gap := width + 2 - lipgloss.Width(left) - lipgloss.Width(right); gap >= 2 {
			return helpStyle.Render(left + strings.Repeat(" ", gap) + right)
		}
	}
	return helpStyle.Render(left)
}

func (m Model) engineFootnote() string {
	if m.engineName == "" {
		return "draft"
	}
	return "draft · " + m.engineName
}

func (m Model) queueLine(i int, res jobResult, width int) string {
	marker, name := mutedStyle.Render("·"), subtleStyle
	switch res.state {
	case stateRunning:
		marker, name = accentStyle.Render(m.spinner.View()), valueStyle
	case stateDone:
		marker, name = okStyle.Render("✓"), valueStyle
	case stateFailed:
		marker, name = errStyle.Render("✗"), errStyle
	}
	counter := mutedStyle.Render(fmt.Sprintf("[%d/%d] ", i+1, len(m.results)))
	return hang(counter+marker+" ", name.Render(res.label), width) + "\n"
}

func (m Model) phaseLine(status, name string) string {
	marker := mutedStyle.Render("·")
	label := subtleStyle.Render(name)
	switch status {
	case "running":
		marker = accentStyle.Render(m.spinner.View())
		label = valueStyle.Render(name)
	case "done":
		marker = okStyle.Render("✓")
		label = valueStyle.Render(name)
	case "failed":
		marker = errStyle.Render("✗")
		label = errStyle.Render(name)
	}
	return marker + " " + label + "\n"
}

func (m Model) statusText() string {
	for i, s := range m.phases {
		if s == "running" {
			switch i {
			case pipeline.PhaseWrite:
				if m.words > 0 {
					return fmt.Sprintf("writing, %d words visible", m.words)
				}
				return "waiting for tokens"
			default:
				return strings.ToLower(pipeline.PhaseNames[i])
			}
		}
	}
	return "queued"
}

// scrollView is the part of s that fits the terminal, over a line that says
// where in it that is; all of s when it fits.
func (m Model) scrollView(s string) string {
	last := maxScroll(s, m.height)
	if last == 0 {
		return s
	}
	lines := strings.Split(s, "\n")
	scroll := clamp(m.scroll, 0, last)
	footer := ruleStyle.Render(fmt.Sprintf("  scroll %d/%d", scroll, last))
	// The shortcut bar may be off the screen, so this line keeps the way out.
	for _, keys := range []string{"j/k · arrows · pgup/pgdn · wheel · q quit", "j/k · pgup/pgdn · q quit", "j/k · q quit"} {
		if lipgloss.Width(footer)+3+lipgloss.Width(keys) <= m.width {
			footer += sepStyle.Render(" • ") + helpStyle.Render(keys)
			break
		}
	}
	return strings.Join(append(lines[scroll:scroll+visibleRows(m.height):scroll+visibleRows(m.height)], footer), "\n")
}

// visibleRows is the lines of a scrolled view above the line that says where
// it is.
func visibleRows(height int) int { return max(1, height-1) }

// maxScroll is how far down s goes past a terminal of height rows; 0 when it
// fits, or when the height is not known.
func maxScroll(s string, height int) int {
	if height <= 0 {
		return 0
	}
	return max(0, strings.Count(s, "\n")+1-visibleRows(height))
}

// keepScroll holds the scroll to what there is to show. Past the end, each
// line scrolled too far would be a press of "up" that does nothing, and a
// terminal made taller would leave it there.
func (m *Model) keepScroll() {
	s := m.sized()
	m.scroll = clamp(m.scroll, 0, maxScroll(s.body(), s.height))
}

func (m Model) focusView(elapsed time.Duration, width int) string {
	elapsed = elapsed.Round(time.Second)
	remaining := config.FocusBlock - elapsed
	var line string
	if remaining < 0 {
		line = fmt.Sprintf("%s over, stand up", clock((-remaining).Round(time.Second)))
	} else {
		line = fmt.Sprintf("%s / 25:00", clock(elapsed))
	}
	barWidth := clamp(width, 8, 32)
	pct := float64(elapsed) / float64(config.FocusBlock)
	if pct > 1 {
		pct = 1
	}
	filled := int(pct * float64(barWidth))
	bar := accentStyle.Render(strings.Repeat("━", filled)) + ruleStyle.Render(strings.Repeat("─", barWidth-filled))
	return m.section("Focus", barWidth) + bar + "\n" + valueStyle.Render(line)
}

func generationPercent(s string) float64 {
	if strings.TrimSpace(s) == "" {
		return 0.05
	}
	score := 0.18
	if strings.Contains(s, "# ") {
		score = 0.30
	}
	if strings.Contains(s, "<aside") {
		score = 0.46
	}
	if strings.Contains(s, "Executive Summary") {
		score = 0.62
	}
	sections := strings.Count(s, "\n## ")
	score += float64(min(sections, 4)) * 0.08
	// 0.62 + 4 × 0.08 is exactly 0.94, so min keeps the cap without a
	// branch no input can take.
	return min(score, 0.94)
}

func clock(d time.Duration) string {
	if d < 0 {
		d = 0
	}
	total := int(d.Seconds())
	return fmt.Sprintf("%02d:%02d", total/60, total%60)
}

func clamp(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
