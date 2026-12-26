// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package tui

import (
	"path/filepath"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/sebastienrousseau/draft/engine"
	"github.com/sebastienrousseau/draft/pipeline"
)

func (m Model) handleKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	if m.selectingEngine {
		return m.handleEngineKey(msg)
	}
	key := msg.String()
	switch {
	case m.typing(msg):
		return m.toInput(msg)
	case quits(key):
		if m.cancel != nil {
			m.cancel() // stop any in-flight session/Ollama call
		}
		return m, tea.Quit
	case key == "enter" && m.allDone:
		return m.queueNext()
	case m.scrollFor(key):
		return m, nil
	}
	return m.toInput(msg)
}

func quits(key string) bool { return key == "ctrl+c" || key == "q" || key == "esc" }

// typing reports a key that belongs to the path box. Once every job is done
// all the letters do: "q" quits only from an empty box, and none scrolls.
func (m Model) typing(msg tea.KeyPressMsg) bool {
	return m.allDone && msg.Text != "" && (msg.Text != "q" || m.input.Value() != "")
}

// toInput hands a key or a paste to the path box, which is only live once
// every job is done.
func (m Model) toInput(msg tea.Msg) (tea.Model, tea.Cmd) {
	if !m.allDone {
		return m, nil
	}
	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	return m, cmd
}

// scrollFor moves the view for a scrolling key, and reports whether key was
// one.
func (m *Model) scrollFor(key string) bool {
	page := max(1, m.height-4)
	switch key {
	case "down", "j":
		m.scroll++
	case "up", "k":
		m.scroll = max(0, m.scroll-1)
	case "pgdown", "space":
		m.scroll += page
	case "pgup", "b":
		m.scroll = max(0, m.scroll-page)
	case "home":
		m.scroll = 0
	case "end":
		m.scroll += 10000
	default:
		return false
	}
	m.keepScroll()
	return true
}

// handleEngineKey moves through the engine list, or quits, before any job
// has started.
func (m Model) handleEngineKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c", "q", "esc":
		if m.cancel != nil {
			m.cancel()
		}
		return m, tea.Quit
	case "up", "k":
		if m.engineCursor > 0 {
			m.engineCursor--
		} else {
			m.engineCursor = len(m.engineChoices) - 1
		}
		return m, nil
	case "down", "j":
		if m.engineCursor < len(m.engineChoices)-1 {
			m.engineCursor++
		} else {
			m.engineCursor = 0
		}
		return m, nil
	case "enter", "space":
		return m.chooseEngine()
	}
	return m, nil
}

// chooseEngine routes every kind of request to the engine under the cursor
// and starts the first job.
func (m Model) chooseEngine() (tea.Model, tea.Cmd) {
	chosen := m.engineChoices[m.engineCursor].Name
	var startErr error
	if chosen == "ollama" {
		startErr = engine.EnsureOllamaRunning(m.cfg.OllamaHost)
	}
	m.cfg.Engine = chosen
	m.cfg.ExtractEngine = chosen
	m.cfg.WriteEngine = chosen
	if m.runner != nil {
		// The previous runner may hold an agent process open.
		_ = m.runner.Close()
	}
	m.runner = pipeline.NewRoutedRunner(m.cfg, nil)
	m.engineName = chosen
	m.selectingEngine = false
	if len(m.results) > 0 {
		m.results[0].state = stateRunning
	}
	start := m.startJob(0)
	// startJob clears the log, so why Ollama did not start is logged after
	// it, or the user would never see it.
	if startErr != nil {
		m.appendLog("! " + startErr.Error())
	}
	return m, tea.Batch(start, waitForEvent(m.events))
}

// queueNext adds the source typed after every job is done, and starts it.
func (m Model) queueNext() (tea.Model, tea.Cmd) {
	raw := strings.Trim(strings.TrimSpace(m.input.Value()), `"'`)
	if raw == "" {
		return m, nil
	}
	next := resolveInteractiveSource(m.cfg, raw)
	m.input.Reset()
	m.input.Blur()
	m.jobs = append(m.jobs, pipeline.Job{Sources: []string{next}})
	m.results = append(m.results, jobResult{label: filepath.Base(next), state: stateQueued})
	m.allDone = false
	cmd := m.startJob(len(m.jobs) - 1)
	return m, tea.Batch(cmd, waitForEvent(m.events), progressTick())
}
