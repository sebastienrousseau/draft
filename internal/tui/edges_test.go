// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package tui

import (
	"fmt"
	"strings"
	"testing"
)

// When the byte backstop's cut lands inside a rune, the rune's remaining
// bytes go too: the preview opens on the next whole character.
func TestPreviewTailBackstopDropsAHalfRune(t *testing.T) {
	m := newModel(t, 1)
	m.tail = []byte("é" + strings.Repeat("x", previewTailBytes-1))
	m.trimTail()
	if want := strings.Repeat("x", previewTailBytes-1); string(m.tail) != want {
		t.Errorf("tail = %d bytes starting %q, want the %d x's alone", len(m.tail), m.tail[:min(4, len(m.tail))], len(want))
	}
}

// Choosing Ollama when its server cannot be started still selects it and
// starts the job: the request itself reports the server it cannot reach.
// Why Ollama would not start stays in the log, where the user can read it.
func TestChoosingOllamaWhenItCannotStart(t *testing.T) {
	m := newModel(t, 1)
	m.selectingEngine = true
	m.engineChoices = []engineChoice{{Name: "ollama", Installed: true}}
	// Port 0 answers nothing, and EnsureOllamaRunning refuses to start a
	// server there, so the test neither reaches nor launches a real one.
	m.cfg.OllamaHost = "http://127.0.0.1:0"
	m = upd(m, press("enter"))
	if m.selectingEngine || m.engineName != "ollama" || m.cfg.Engine != "ollama" {
		t.Errorf("selecting = %v, engine = %q/%q; want ollama chosen", m.selectingEngine, m.engineName, m.cfg.Engine)
	}
	if m.results[0].state != stateRunning {
		t.Errorf("job state = %v, want running", m.results[0].state)
	}
	if len(m.logs) != 1 || !strings.HasPrefix(m.logs[0], "! ") {
		t.Errorf("logs = %q, want the reason Ollama did not start", m.logs)
	}
}

// While a job runs, a key with no binding does nothing: the input box is
// only live once every job is done.
func TestUnboundKeyWhileRunningIsIgnored(t *testing.T) {
	m := newModel(t, 1)
	tm, cmd := m.handleKey(press("x"))
	if got := tm.(Model); cmd != nil || got.input.Value() != "" || got.scroll != m.scroll {
		t.Errorf("cmd = %v, input = %q, scroll = %d; want nothing changed", cmd, got.input.Value(), got.scroll)
	}
}

// The estimate climbs with each landmark a draft passes, and stays short of
// done however many sections it has.
func TestGenerationPercentStaysBelowDone(t *testing.T) {
	full := "# T\n<aside>\nExecutive Summary" + strings.Repeat("\n## S", 9)
	if got := generationPercent(full); got != 0.94 {
		t.Errorf("generationPercent(full draft) = %v, want 0.94", got)
	}
}

// The tail keeps what follows the newline that opens the oldest line still
// visible, with or without a final newline, and nothing is cut from a tail
// that fits.
func TestTrimTailKeepsTheLinesAfterTheOldestVisibleBreak(t *testing.T) {
	var lines []string
	for i := range previewLines + 3 {
		lines = append(lines, fmt.Sprintf("l%d", i))
	}
	for _, c := range []struct{ in, want string }{
		{strings.Join(lines, "\n"), strings.Join(lines[2:], "\n")},
		{strings.Join(lines, "\n") + "\n", strings.Join(lines[3:], "\n") + "\n"},
		{strings.Join(lines[:previewLines], "\n"), strings.Join(lines[:previewLines], "\n")},
		{"", ""},
	} {
		m := newModel(t, 1)
		m.tail = []byte(c.in)
		m.trimTail()
		if string(m.tail) != c.want {
			t.Errorf("trimTail(%q) = %q, want %q", c.in, m.tail, c.want)
		}
	}
}
