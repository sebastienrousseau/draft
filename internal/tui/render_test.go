// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package tui

import (
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/sebastienrousseau/draft/internal/brand"
	"github.com/sebastienrousseau/draft/pipeline"
)

func TestRenderAllPhaseStates(t *testing.T) {
	m := newModel(t, 3)
	m = upd(m, tea.WindowSizeMsg{Width: 120, Height: 44})
	// Mark queue entries in each state.
	m.results[0].state = stateDone
	m.results[1].state = stateRunning
	m.results[2].state = stateFailed
	// Drive every phase through running so statusText and phaseLine cover all arms.
	for i := 0; i < pipeline.NumPhases; i++ {
		m = upd(m, pipeline.PhaseEvent{Index: i, Status: "running"})
		_ = m.View().Content
		m = upd(m, pipeline.PhaseEvent{Index: i, Status: "done"})
	}
	m.phases[pipeline.PhaseWrite] = "failed"
	v := m.View().Content
	if !strings.Contains(v, brand.Wordmark) {
		t.Error("view should render")
	}
}

func TestLogoVisibleAtStandardTerminal(t *testing.T) {
	// 80x24 is the classic default terminal; the logo must show there and
	// the view must still fit without needing to scroll.
	m := newModel(t, 1)
	m = upd(m, tea.WindowSizeMsg{Width: 80, Height: 24})
	v := m.View().Content
	if !strings.Contains(v, logoLines[0]) {
		t.Errorf("logo missing at 80x24:\n%s", v)
	}
	if strings.Contains(v, "scroll ") {
		t.Errorf("80x24 view should fit without scrolling:\n%s", v)
	}
	if got := len(strings.Split(v, "\n")); got > 24 {
		t.Errorf("view is %d lines, exceeds the 24-row terminal", got)
	}
	if !strings.Contains(v, "Validate and save") {
		t.Error("the whole pipeline must stay visible at 80x24")
	}
}

func TestViewFitsEveryHeight(t *testing.T) {
	// The running view must never need to scroll: at every terminal height
	// the layout gives up decoration, then sections, to fit what is left.
	for h := 20; h <= 60; h++ {
		m := newModel(t, 2)
		m = upd(m, tea.WindowSizeMsg{Width: 100, Height: h})
		m.logs = []string{"resolved 1 source file(s)", "read 8 section(s)", "claim section 3/8"}
		if v := m.View().Content; strings.Contains(v, "scroll ") {
			t.Errorf("height %d needs scrolling:\n%s", h, v)
		}
	}
}

func TestLogoDisabledByEnv(t *testing.T) {
	t.Setenv("DRAFT_SHOW_LOGO", "0")
	m := newModel(t, 1)
	m = upd(m, tea.WindowSizeMsg{Width: 120, Height: 50})
	if v := m.View().Content; strings.Contains(v, logoLines[0]) {
		t.Error("DRAFT_SHOW_LOGO=0 should suppress the logo")
	}
}

func TestScrollViewShortAndTall(t *testing.T) {
	m := newModel(t, 1)
	m.height = 0
	if got := m.scrollView("unchanged"); got != "unchanged" {
		t.Errorf("unsized scroll view changed content: %q", got)
	}
	// Tall terminal: everything fits, no scroll footer.
	m = upd(m, tea.WindowSizeMsg{Width: 120, Height: 200})
	if strings.Contains(m.View().Content, "scroll ") {
		t.Error("tall view should not show a scroll footer")
	}
	// Short terminal: content overflows, scroll footer appears.
	m = upd(m, tea.WindowSizeMsg{Width: 120, Height: 6})
	m = upd(m, press("j"))
	if !strings.Contains(m.View().Content, "scroll ") {
		t.Error("short view should show a scroll footer")
	}
}

func TestNarrowActivityAndCompactSelection(t *testing.T) {
	m := newModel(t, 1)
	m.engineName = strings.Repeat("provider", 8)
	if got := m.activityLine(3); len([]rune(got)) > 3 {
		t.Errorf("activity line exceeds its budget: %q", got)
	}
	if header := m.renderHeader(5); !strings.Contains(header, brand.Wordmark) {
		t.Errorf("narrow header should retain the wordmark: %q", header)
	}

	m.selectingEngine = true
	m.height = 20
	m.width = 80
	if view := m.renderEngineSelectView(76); view == "" {
		t.Error("compact selection view should render")
	}

	rich := "# T\n<aside\nExecutive Summary\n## a\n## b\n## c\n## d\n## e"
	if got := generationPercent(rich); got != 0.94 {
		t.Errorf("generation progress should cap at 0.94, got %v", got)
	}
}

func TestFailedSummaryRendersError(t *testing.T) {
	m := newModel(t, 1)
	m = upd(m, tea.WindowSizeMsg{Width: 100, Height: 40})
	m = upd(m, pipeline.ErrEvent("something broke\nsecond line"))
	v := m.View().Content
	if !strings.Contains(v, "failures") || !strings.Contains(v, "something broke") {
		t.Errorf("failed summary missing error: %s", v)
	}
}

func TestWaitForEventAndTick(t *testing.T) {
	ch := make(chan pipeline.Event, 1)
	ch <- pipeline.LogEvent("x")
	if msg := waitForEvent(ch)(); msg == nil {
		t.Error("waitForEvent should deliver a message")
	}
	if progressTick()() == nil {
		t.Error("progressTick should produce a frame message")
	}
}

func TestEnterWithEmptyInputIsNoop(t *testing.T) {
	m := newModel(t, 1)
	m = upd(m, pipeline.DoneEvent{OutputPath: "/o/a.md", Words: 500, Engine: "claude"})
	before := len(m.jobs)
	m = upd(m, press("enter")) // empty input
	if len(m.jobs) != before {
		t.Error("empty enter should not queue a job")
	}
}

func TestRenderEngineSelectViewOnlineAndOffline(t *testing.T) {
	m := newModel(t, 1)
	m.selectingEngine = true
	m = upd(m, tea.WindowSizeMsg{Width: 100, Height: 30})

	vOnline := m.View().Content
	if !strings.Contains(vOnline, "Select LLM Provider") || !strings.Contains(vOnline, "[Online]") {
		t.Errorf("online view missing expected content: %s", vOnline)
	}

	m.online = false

	vOffline := m.View().Content
	if !strings.Contains(vOffline, "[Offline - Zero Network]") {
		t.Errorf("offline view missing offline header: %s", vOffline)
	}
}

func TestRenderEngineSelectViewOllamaBadges(t *testing.T) {
	m := newModel(t, 1)
	m.selectingEngine = true
	m.online = false
	m.engineChoices = []engineChoice{{Name: "ollama", Installed: true}}
	if view := m.View().Content; !strings.Contains(view, "[checking]") {
		t.Errorf("unprobed Ollama badge missing: %s", view)
	}

	m = upd(m, ollamaStatusMsg{up: true})
	if view := m.View().Content; !strings.Contains(view, "[running / ready]") {
		t.Errorf("running Ollama badge missing: %s", view)
	}

	m = upd(m, ollamaStatusMsg{up: false})
	if view := m.View().Content; !strings.Contains(view, "[local / auto-start]") {
		t.Errorf("Ollama auto-start badge missing: %s", view)
	}

	m.engineChoices[0].Installed = false
	if view := m.View().Content; !strings.Contains(view, "[not installed]") {
		t.Errorf("missing Ollama badge not rendered: %s", view)
	}

	m.engineChoices = []engineChoice{{Name: "missing", Installed: false}}
	if view := m.View().Content; !strings.Contains(view, "[not found]") {
		t.Errorf("missing provider badge not rendered: %s", view)
	}
}

// stubOllama replaces the probe, counting its calls.
func stubOllama(t *testing.T, up bool) *int {
	t.Helper()
	calls := 0
	orig := ollamaRunning
	ollamaRunning = func(string) bool { calls++; return up }
	t.Cleanup(func() { ollamaRunning = orig })
	return &calls
}

// The probe waits up to half a second on a host that does not answer, so
// drawing must never make it: the picker redraws on every spinner frame.
func TestViewNeverProbesOllama(t *testing.T) {
	calls := stubOllama(t, true)
	m := newModel(t, 1)
	m.selectingEngine = true
	m.engineChoices = []engineChoice{{Name: "ollama", Installed: true}}
	for range 5 {
		_ = m.View()
	}
	if *calls != 0 {
		t.Errorf("View probed Ollama %d times", *calls)
	}
}

// The probe runs as a command, and repeats while the picker is open so a
// server started meanwhile shows as running.
func TestOllamaProbeRunsOffTheView(t *testing.T) {
	calls := stubOllama(t, true)
	m := newModel(t, 1)
	m.selectingEngine = true
	m.cfg.OllamaHost = "http://h"
	if msg := probeOllama(m.cfg.OllamaHost)(); msg != (ollamaStatusMsg{up: true}) || *calls != 1 {
		t.Errorf("probe = %#v after %d calls", msg, *calls)
	}
	if _, cmd := m.Update(ollamaStatusMsg{up: true}); cmd == nil {
		t.Error("an open picker should probe again")
	}
	m.selectingEngine = false
	if _, cmd := m.Update(ollamaStatusMsg{up: true}); cmd != nil {
		t.Error("a closed picker should stop probing")
	}
}

// Bubble Tea v2 takes the alternate screen and the mouse from the view, not
// from program options, so without them the dashboard would draw over the
// shell's scrollback and the wheel would not scroll it.
func TestViewTakesTheScreenAndTheMouse(t *testing.T) {
	v := newModel(t, 1).View()
	if !v.AltScreen || v.MouseMode != tea.MouseModeCellMotion {
		t.Errorf("AltScreen = %v, MouseMode = %v; want the alternate screen and cell-motion mouse", v.AltScreen, v.MouseMode)
	}
}

// Bubble Tea v2 names the space bar "space"; v1 reported " ". The bar pages
// the view down, and picks an engine.
func TestSpacePagesAndChooses(t *testing.T) {
	m := newModel(t, 1)
	m = upd(m, tea.WindowSizeMsg{Width: 100, Height: 10})
	if m = upd(m, press("space")); m.scroll != 6 {
		t.Errorf("scroll after space = %d, want a page of 6", m.scroll)
	}
	m.selectingEngine = true
	m.engineChoices = []engineChoice{{Name: "auto", Installed: true}}
	if m = upd(m, press("space")); m.selectingEngine {
		t.Error("space did not choose the engine under the cursor")
	}
}

// Bubble Tea v2's bar fills with half blocks by default; the dashboard keeps
// the solid block it has always drawn.
func TestProgressBarFillsWithSolidBlocks(t *testing.T) {
	bar := newModel(t, 1).progress.ViewAs(0.5)
	if !strings.Contains(bar, "█") || strings.Contains(bar, "▌") {
		t.Errorf("bar = %q, want solid blocks", bar)
	}
}

// A phase index outside the pipeline's is ignored, not a panic.
func TestPhaseEventOutOfRangeIsIgnored(t *testing.T) {
	m := newModel(t, 1)
	want := m.phases
	for _, i := range []int{-1, pipeline.NumPhases} {
		m = upd(m, pipeline.PhaseEvent{Index: i, Status: "running"})
	}
	if m.phases != want || !m.genStarted.IsZero() {
		t.Errorf("phases = %v, genStarted = %v; want both untouched", m.phases, m.genStarted)
	}
}

// The scheduled recheck is the same probe.
func TestOllamaRecheckProbes(t *testing.T) {
	calls := stubOllama(t, false)
	if msg := newModel(t, 1).recheck(time.Time{}); msg != (ollamaStatusMsg{up: false}) || *calls != 1 {
		t.Errorf("recheck = %#v after %d calls", msg, *calls)
	}
}

// An installed cloud provider's badge depends on the network, whatever is
// on the machine running the tests.
func TestRenderEngineSelectViewCloudBadges(t *testing.T) {
	m := newModel(t, 1)
	m.selectingEngine = true
	m.engineChoices = []engineChoice{{Name: "claude", Installed: true}}
	for online, want := range map[bool]string{true: "[installed]", false: "[cloud - offline]"} {
		m.online = online
		if view := m.View().Content; !strings.Contains(view, want) {
			t.Errorf("online=%v: %s badge missing: %s", online, want, view)
		}
	}
}
