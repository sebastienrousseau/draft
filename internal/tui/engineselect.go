// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package tui

import (
	"fmt"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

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

func (m Model) renderEngineSelectView(width int) string {
	var b strings.Builder
	b.WriteString(m.renderHeader(width))
	b.WriteString("\n")

	statusHeader := "Select LLM Provider / Model Engine:"
	if !m.online {
		statusHeader += "  " + errStyle.Render("[Offline - Zero Network]")
	} else {
		statusHeader += "  " + okStyle.Render("[Online]")
	}
	b.WriteString("  " + titleStyle.Render(statusHeader) + "\n\n")

	for i, choice := range m.engineChoices {
		prefix, style := "    ", subtleStyle
		if i == m.engineCursor {
			prefix, style = "  › ", accentStyle
		}
		nameCol := style.Render(fmt.Sprintf("%-14s", choice.Name))
		descCol := subtleStyle.Render(choice.Description)
		fmt.Fprintf(&b, "%s%s  %s  %s\n", prefix, nameCol, descCol, m.engineBadge(choice))
	}

	b.WriteString("\n  " + helpStyle.Render("Press ") + accentStyle.Render("↑/↓") + helpStyle.Render(" or ") + accentStyle.Render("j/k") + helpStyle.Render(" to select an engine, then press ") + accentStyle.Render("Enter") + helpStyle.Render(" to begin.") + "\n")

	chrome := "\n\n"
	if m.tight() {
		chrome = "\n"
	}
	b.WriteString(chrome + shortcutBar([][2]string{
		{"[q]", "quit"}, {"[↑/↓]", "select LLM"}, {"[enter]", "confirm & start"},
	}))
	b.WriteString(chrome + m.renderFooter(width))
	return m.scrollView(b.String())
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
