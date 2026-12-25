// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package tui

import (
	"fmt"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/sebastienrousseau/draft/engine"
)

// ollamaState is what the last probe of the Ollama server found.
type ollamaState int

const (
	ollamaUnknown ollamaState = iota
	ollamaDown
	ollamaUp
)

// ollamaStatusMsg carries one probe's answer back to the model.
type ollamaStatusMsg struct{ up bool }

// ollamaRunning is the probe, a variable so tests need no server. It waits
// up to half a second on a host that does not answer, which is why it runs
// as a command and never from View, which runs on every spinner frame.
var ollamaRunning = engine.IsOllamaRunning

// ollamaRecheck is how often an open picker probes again, so a server the
// user starts meanwhile shows as running.
const ollamaRecheck = 3 * time.Second

func probeOllama(host string) tea.Cmd {
	return func() tea.Msg { return ollamaStatusMsg{up: ollamaRunning(host)} }
}

// handleOllamaStatus records a probe and, while the picker is open,
// schedules the next.
func (m Model) handleOllamaStatus(msg ollamaStatusMsg) (tea.Model, tea.Cmd) {
	m.ollama = ollamaDown
	if msg.up {
		m.ollama = ollamaUp
	}
	if !m.selectingEngine {
		return m, nil
	}
	return m, tea.Tick(ollamaRecheck, m.recheck)
}

// recheck is the probe the open picker schedules every ollamaRecheck.
func (m Model) recheck(time.Time) tea.Msg { return probeOllama(m.cfg.OllamaHost)() }

// engineCursorMark stands before the engine under the cursor.
const engineCursorMark = "›"

func (m Model) renderEngineSelectView(width int) string {
	status := okStyle.Render("[Online]")
	if !m.online {
		status = errStyle.Render("[Offline - Zero Network]")
	}
	accent, help := accentStyle.Render, helpStyle.Render
	chrome := "\n\n"
	if m.tight() {
		chrome = "\n"
	}
	return m.renderHeader(width) + "\n" +
		indent(wrap(titleStyle.Render("Select LLM Provider / Model Engine:")+"  "+status, width), "  ") + "\n\n" +
		m.engineRows(width) + "\n" +
		indent(wrap(help("Press ")+accent("↑/↓")+help(" or ")+accent("j/k")+help(" to select an engine, then press ")+accent("Enter")+help(" to begin."), width), "  ") + "\n" +
		chrome + shortcutBar([][2]string{
		{"[q]", "quit"}, {"[↑/↓]", "select LLM"}, {"[enter]", "confirm & start"},
	}, width) + chrome + m.renderFooter(width)
}

// engineRows lists the engines, one to a line with what each is. Where that
// is too wide, a line has the name alone and the engine under the cursor
// says the rest below it.
func (m Model) engineRows(width int) string {
	full, short := make([]string, len(m.engineChoices)), make([]string, len(m.engineChoices))
	fits := true
	for i, c := range m.engineChoices {
		mark, style := "    ", subtleStyle
		if i == m.engineCursor {
			mark, style = "  "+engineCursorMark+" ", accentStyle
		}
		about, badge := subtleStyle.Render(c.Description), m.engineBadge(c)
		full[i] = mark + style.Render(fmt.Sprintf("%-14s", c.Name)) + "  " + about + "  " + badge
		fits = fits && lipgloss.Width(full[i]) <= width+2
		short[i] = mark + style.Render(c.Name)
		if i == m.engineCursor {
			short[i] += "\n" + indent(wrap(about+" "+badge, width-4), "      ")
		}
	}
	if fits {
		return strings.Join(full, "\n") + "\n"
	}
	return strings.Join(short, "\n") + "\n"
}

// scrollToCursor is the scroll that keeps the engine under the cursor on a
// screen too short for the list, near its middle.
func (m Model) scrollToCursor(body string) int {
	before, _, _ := strings.Cut(body, "  "+engineCursorMark+" ")
	return strings.Count(before, "\n") - visibleRows(m.height)/2
}

// engineBadge says whether an engine can run now: auto and the cloud
// providers depend on the network, Ollama on its server or install.
func (m Model) engineBadge(choice engineChoice) string {
	switch {
	case choice.Name == "auto" && !m.online:
		return okStyle.Render("[auto -> ollama]")
	case choice.Name == "auto":
		return okStyle.Render("[auto]")
	case choice.Name == "ollama":
		return m.ollamaBadge(choice)
	case choice.Installed && !m.online:
		return mutedStyle.Render("[cloud - offline]")
	case choice.Installed:
		return okStyle.Render("[installed]")
	}
	return mutedStyle.Render("[not found]")
}

func (m Model) ollamaBadge(choice engineChoice) string {
	switch {
	case m.ollama == ollamaUp:
		return okStyle.Render("[running / ready]")
	case m.ollama == ollamaUnknown:
		return subtleStyle.Render("[checking]")
	case choice.Installed:
		return subtleStyle.Render("[local / auto-start]")
	}
	return mutedStyle.Render("[not installed]")
}
