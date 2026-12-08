// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package tui

import (
	"fmt"
	"strings"

	"github.com/sebastienrousseau/draft/engine"
)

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
	case engine.IsOllamaRunning(m.cfg.OllamaHost):
		return okStyle.Render("[running / ready]")
	case choice.Installed:
		return subtleStyle.Render("[local / auto-start]")
	}
	return mutedStyle.Render("[not installed]")
}
