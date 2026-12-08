// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package tui

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"charm.land/bubbles/v2/progress"
	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/sebastienrousseau/draft/config"
	"github.com/sebastienrousseau/draft/engine"
	"github.com/sebastienrousseau/draft/internal/brand"
	"github.com/sebastienrousseau/draft/pipeline"
)

type fakeEngine struct{ name string }

func (f fakeEngine) Name() string { return f.name }
func (f fakeEngine) Generate(context.Context, engine.Request) (engine.Result, error) {
	return engine.Result{}, nil
}

func newModel(t *testing.T, jobs int) Model {
	t.Helper()
	orig := engine.IsOnline
	engine.IsOnline = func() bool { return true }
	defer func() { engine.IsOnline = orig }()

	js := make([]pipeline.Job, jobs)
	for i := range js {
		js[i] = pipeline.Job{Sources: []string{"/tmp/x.pdf"}}
	}
	cfg := config.Config{OllamaModel: "gemma3:4b", HomeDir: "/home/seb"}
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	return New(ctx, cancel, cfg, pipeline.NewRunner(cfg, []engine.Engine{fakeEngine{"claude"}}, nil), js)
}

func upd(m Model, msg tea.Msg) Model {
	tm, _ := m.Update(msg)
	return tm.(Model)
}

// namedKeys are the keys draft binds by name, as Bubble Tea v2 reports them.
var namedKeys = map[string]tea.KeyPressMsg{
	"enter":  {Code: tea.KeyEnter},
	"esc":    {Code: tea.KeyEscape},
	"ctrl+c": {Code: 'c', Mod: tea.ModCtrl},
	"up":     {Code: tea.KeyUp},
	"down":   {Code: tea.KeyDown},
	"pgup":   {Code: tea.KeyPgUp},
	"pgdown": {Code: tea.KeyPgDown},
	"home":   {Code: tea.KeyHome},
	"end":    {Code: tea.KeyEnd},
	"space":  {Code: tea.KeySpace, Text: " "},
}

// press is the key press whose String is name: a named key, or typed text.
func press(name string) tea.KeyPressMsg {
	if k, ok := namedKeys[name]; ok {
		return k
	}
	return tea.KeyPressMsg{Code: []rune(name)[0], Text: name}
}

// The key tests name keys as handleKey matches them, so each press must
// report the name it was built from, or a test would pass on the wrong key.
func TestPressReportsItsName(t *testing.T) {
	for _, name := range []string{"enter", "esc", "ctrl+c", "up", "down", "pgup", "pgdown", "home", "end", "space", "q", "j", "~/new.pdf"} {
		if got := press(name).String(); got != name {
			t.Errorf("press(%q).String() = %q", name, got)
		}
	}
}

func TestInitAndSize(t *testing.T) {
	m := newModel(t, 2)
	if cmd := m.Init(); cmd == nil {
		t.Error("Init should return a command batch")
	}
	m = upd(m, tea.WindowSizeMsg{Width: 120, Height: 40})
	if m.width != 120 || m.height != 40 {
		t.Errorf("size not stored: %d x %d", m.width, m.height)
	}
	if m.results[0].state != stateRunning {
		t.Error("first job should be marked running")
	}
}

func TestPipelineEventsAndView(t *testing.T) {
	m := newModel(t, 1)
	m = upd(m, tea.WindowSizeMsg{Width: 120, Height: 44})
	m = upd(m, pipeline.PhaseEvent{Index: pipeline.PhaseWrite, Status: "running"})
	if m.genStarted.IsZero() {
		t.Error("write phase should start the focus timer")
	}
	m = upd(m, pipeline.LogEvent("hello log"))
	m = upd(m, pipeline.EngineEvent("codex"))
	if m.engineName != "codex" {
		t.Errorf("engine event not applied: %q", m.engineName)
	}
	m = upd(m, pipeline.TokenEvent("# Draft\n\n<aside x>\n\nExecutive Summary\n\n## S\n\nbody words here"))
	if m.words == 0 {
		t.Error("tokens should update word count")
	}
	if v := m.View().Content; !strings.Contains(v, brand.Wordmark) || !strings.Contains(v, "Live Draft") {
		t.Error("running view should render header and preview")
	}
	// Percentage must appear on the progress bar.
	if !strings.Contains(m.View().Content, "%") {
		t.Error("progress percentage missing")
	}
}

func TestManyLogsTrimmed(t *testing.T) {
	m := newModel(t, 1)
	for i := 0; i < 20; i++ {
		m = upd(m, pipeline.LogEvent("line"))
	}
	if len(m.logs) > 8 {
		t.Errorf("logs should be capped, got %d", len(m.logs))
	}
}

func TestDoneAdvancesQueueThenAllDone(t *testing.T) {
	m := newModel(t, 2)
	m = upd(m, tea.WindowSizeMsg{Width: 100, Height: 40})
	m = upd(m, pipeline.DoneEvent{OutputPath: "/out/a.md", Words: 900, Engine: "claude"})
	if m.results[0].state != stateDone {
		t.Error("first job should be done")
	}
	if m.allDone {
		t.Error("should not be all-done with a job remaining")
	}
	m = upd(m, pipeline.ErrEvent("second failed"))
	if !m.allDone {
		t.Error("should be all-done after last job")
	}
	v := m.View().Content
	if !strings.Contains(v, "Done.") && !strings.Contains(v, "failures") || !strings.Contains(v, "failed") {
		t.Errorf("summary view wrong:\n%s", v)
	}
}

func TestQueueAnotherSource(t *testing.T) {
	m := newModel(t, 1)
	sourcesDir := t.TempDir()
	m.cfg.SourcesDir = sourcesDir
	if err := os.WriteFile(filepath.Join(sourcesDir, "bare.pdf"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	m = upd(m, pipeline.DoneEvent{OutputPath: "/out/a.md", Words: 500, Engine: "claude"})
	if !m.allDone {
		t.Fatal("expected all-done")
	}
	// Type a ~/ path then press enter to queue a new job with tilde expanded.
	m = upd(m, press("~/new.pdf"))
	m = upd(m, press("enter"))
	if len(m.jobs) != 2 || m.allDone {
		t.Fatalf("enter should queue a new job and resume, jobs=%d allDone=%v", len(m.jobs), m.allDone)
	}
	if got := m.jobs[1].Sources[0]; got != filepath.Join("/home/seb", "new.pdf") {
		t.Errorf("tilde path should expand against HomeDir, got %q", got)
	}
	if got := resolveInteractiveSource(m.cfg, "~"); got != "/home/seb" {
		t.Errorf("bare tilde = %q, want /home/seb", got)
	}
	if got := resolveInteractiveSource(m.cfg, "bare.pdf"); got != filepath.Join(sourcesDir, "bare.pdf") {
		t.Errorf("bare filename in SourcesDir = %q", got)
	}
}

func TestScrollKeys(t *testing.T) {
	m := newModel(t, 1)
	m = upd(m, tea.WindowSizeMsg{Width: 100, Height: 10})
	for _, k := range []string{"j", "down", "pgdown", "space", "end"} {
		m = upd(m, press(k))
	}
	if m.scroll == 0 {
		t.Error("scroll should have advanced")
	}
	m = upd(m, press("home"))
	if m.scroll != 0 {
		t.Errorf("home should reset scroll, got %d", m.scroll)
	}
	m = upd(m, tea.MouseWheelMsg{Button: tea.MouseWheelDown})
	m = upd(m, tea.MouseWheelMsg{Button: tea.MouseWheelUp})
}

func TestQuitKeys(t *testing.T) {
	m := newModel(t, 1)
	for _, key := range []tea.KeyPressMsg{press("ctrl+c"), press("esc"), press("q")} {
		if _, cmd := m.Update(key); cmd == nil {
			t.Errorf("key %v should quit", key)
		}
	}
}

func TestQuitCancelsWork(t *testing.T) {
	cancelled := false
	js := []pipeline.Job{{Sources: []string{"/tmp/x.pdf"}}}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	m := New(ctx, func() { cancelled = true; cancel() }, config.Config{}, pipeline.NewRunner(config.Config{}, []engine.Engine{fakeEngine{"claude"}}, nil), js)
	if _, cmd := m.Update(press("q")); cmd == nil {
		t.Fatal("q should quit")
	}
	if !cancelled {
		t.Error("quitting should cancel in-flight work")
	}
}

func TestSpinnerAndProgressTicks(t *testing.T) {
	m := newModel(t, 1)
	m = upd(m, spinner.TickMsg{})
	m = upd(m, progress.FrameMsg{})
	m = upd(m, pipeline.WarnEvent("fallback active"))
	if len(m.logs) == 0 || !strings.HasPrefix(m.logs[len(m.logs)-1], "! ") {
		t.Error("warnings should be marked in the activity log")
	}
	m.allDone = true
	m = upd(m, progress.FrameMsg{})
	_ = m.View().Content
}

func TestViewDefaultsWhenUnsized(t *testing.T) {
	m := newModel(t, 1)
	if v := m.View().Content; v == "" {
		t.Error("view should render even before a size message")
	}
}

func TestHeaderFitsNarrow(t *testing.T) {
	m := newModel(t, 1)
	m = upd(m, tea.WindowSizeMsg{Width: 60, Height: 40})
	h := m.renderHeader(56)
	for _, line := range strings.Split(h, "\n") {
		// No rendered line may exceed the width (no bleed).
		if lipgloss.Width(line) > 56 {
			t.Errorf("header line bleeds: width %d > 56: %q", lipgloss.Width(line), line)
		}
	}
}

func TestHelpers(t *testing.T) {
	if wordCount("a b c") != 3 {
		t.Error("wordCount")
	}
	if truncate("hello world", 5) != "hell…" {
		t.Errorf("truncate: %q", truncate("hello world", 5))
	}
	if truncate("hi", 0) != "" {
		t.Error("truncate zero width")
	}
	if clamp(5, 0, 3) != 3 || clamp(-1, 0, 3) != 0 || clamp(2, 0, 3) != 2 {
		t.Error("clamp")
	}
	if firstLine("a\nb") != "a" {
		t.Error("firstLine")
	}
	if clock(-time.Second) != "00:00" || clock(65*time.Second) != "01:05" {
		t.Errorf("clock: %q", clock(65*time.Second))
	}
	if previewText("", 5) != "" {
		t.Error("previewText empty")
	}
	if generationPercent("") >= 0.1 {
		t.Error("empty percent should be low")
	}
	if generationPercent("# T <aside Executive Summary\n## a\n## b") < 0.5 {
		t.Error("rich content should score higher")
	}
	fm := newModel(t, 1)
	_ = fm.focusView(30*time.Second, 40)
	_ = fm.focusView(26*time.Minute, 40) // over-time branch
}

func TestEffectiveModel(t *testing.T) {
	m := newModel(t, 1)
	m.engineName = "claude"
	if got := m.effectiveModel(); got != "sonnet" {
		t.Errorf("claude default = %q", got)
	}
	m.engineName = "ollama"
	if got := m.effectiveModel(); got != "gemma3:4b" {
		t.Errorf("ollama model = %q", got)
	}
	m.cfg.Model = "opus"
	m.engineName = "claude"
	if got := m.effectiveModel(); got != "opus" {
		t.Errorf("override = %q", got)
	}
	m.cfg.Model = ""
	m.engineName = "crush"
	if got := m.effectiveModel(); got != "session default" {
		t.Errorf("crush = %q", got)
	}
}

func TestStartJobOutOfRange(t *testing.T) {
	m := newModel(t, 1)
	if cmd := m.startJob(99); cmd != nil {
		t.Error("out-of-range job index should return nil")
	}
	if msg := m.startJob(0)(); msg != nil {
		t.Errorf("start command should launch asynchronously, got %v", msg)
	}
}

func TestPreviewTailBackstopPreservesUTF8(t *testing.T) {
	m := newModel(t, 1)
	m.tail = append([]byte(strings.Repeat("x", previewTailBytes-1)), []byte("éé")...)
	m.trimTail()
	if len(m.tail) > previewTailBytes || !utf8.Valid(m.tail) {
		t.Fatalf("trimmed preview must be bounded valid UTF-8: len=%d valid=%v", len(m.tail), utf8.Valid(m.tail))
	}
}

func TestPreviewTextTruncates(t *testing.T) {
	in := "l1\nl2\nl3\nl4\nl5"
	if got := previewText(in, 2); got != "l4\nl5" {
		t.Errorf("previewText should keep the last N lines, got %q", got)
	}
}

func TestHandleKeyUpAndPageUp(t *testing.T) {
	m := newModel(t, 1)
	m = upd(m, tea.WindowSizeMsg{Width: 100, Height: 8})
	m.scroll = 50
	m = upd(m, press("k"))
	m = upd(m, press("b"))
	m = upd(m, press("up"))
	m = upd(m, press("pgup"))
	if m.scroll >= 50 {
		t.Error("up/pgup should decrease scroll")
	}
}

func TestEngineSelectionInteractive(t *testing.T) {
	orig := engine.IsOnline
	engine.IsOnline = func() bool { return true }
	defer func() { engine.IsOnline = orig }()

	js := []pipeline.Job{{Sources: []string{"/tmp/x.pdf"}}}
	cfg := config.Config{HomeDir: "/home/seb"}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	m := New(ctx, cancel, cfg, pipeline.NewRunner(cfg, nil, nil), js, true)
	if !m.selectingEngine {
		t.Error("expected selectingEngine to be true when selectEngine flag is passed")
	}

	view := m.View().Content
	if !strings.Contains(view, "Select LLM Provider") {
		t.Errorf("view missing selection title: %s", view)
	}

	// Navigate down
	m = upd(m, press("down"))
	if m.engineCursor != 1 {
		t.Errorf("expected cursor 1, got %d", m.engineCursor)
	}

	// Press enter to confirm selection
	m = upd(m, press("enter"))
	if m.selectingEngine {
		t.Error("expected selectingEngine to become false after enter")
	}
	if m.engineName == "" {
		t.Error("expected engineName to be populated after confirmation")
	}
}

func TestEngineSelectionInitNavigationAndCancel(t *testing.T) {
	orig := engine.IsOnline
	engine.IsOnline = func() bool { return true }
	defer func() { engine.IsOnline = orig }()

	ctx, cancelContext := context.WithCancel(context.Background())
	canceled := false
	cancel := func() {
		canceled = true
		cancelContext()
	}
	cfg := config.Config{HomeDir: "/home/seb"}
	jobs := []pipeline.Job{{Sources: []string{"/tmp/x.pdf"}}}
	m := New(ctx, cancel, cfg, pipeline.NewRunner(cfg, nil, nil), jobs, true)
	if cmd := m.Init(); cmd == nil {
		t.Fatal("selection mode should initialize its animation commands")
	}

	m = upd(m, press("up"))
	if m.engineCursor != len(m.engineChoices)-1 {
		t.Errorf("up from the first choice should wrap to the last, got %d", m.engineCursor)
	}
	m = upd(m, press("down"))
	if m.engineCursor != 0 {
		t.Errorf("down from the last choice should wrap to the first, got %d", m.engineCursor)
	}
	m.engineCursor = 1
	m = upd(m, press("up"))
	if m.engineCursor != 0 {
		t.Errorf("up should move to the previous choice, got %d", m.engineCursor)
	}
	m = upd(m, press("?"))

	m = upd(m, press("esc"))
	if !canceled {
		t.Error("escaping engine selection should cancel the run")
	}
}

func TestEngineSelectionOfflineDefault(t *testing.T) {
	orig := engine.IsOnline
	engine.IsOnline = func() bool { return false }
	defer func() { engine.IsOnline = orig }()

	js := []pipeline.Job{{Sources: []string{"/tmp/x.pdf"}}}
	cfg := config.Config{HomeDir: "/home/seb"}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	m := New(ctx, cancel, cfg, pipeline.NewRunner(cfg, nil, nil), js, true)
	if m.engineChoices[m.engineCursor].Name != "ollama" {
		t.Errorf("offline mode should default cursor to ollama, got %s", m.engineChoices[m.engineCursor].Name)
	}

	// Confirm selecting ollama while offline
	m = upd(m, press("enter"))
	if m.selectingEngine {
		t.Error("expected selectingEngine to become false after enter on ollama")
	}
	if m.engineName != "ollama" {
		t.Errorf("expected engineName to be ollama, got %s", m.engineName)
	}
}
