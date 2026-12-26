// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

// Package tui is the Bubble Tea front end. It renders a full-screen dashboard,
// processes a queue of drafting jobs one at a time, and streams each article as
// it is written. All generation work happens in the pipeline package; this
// package only reflects its Event stream and collects user input for the queue.
package tui

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"

	"charm.land/bubbles/v2/progress"
	"charm.land/bubbles/v2/spinner"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/sebastienrousseau/draft/config"
	"github.com/sebastienrousseau/draft/engine"
	"github.com/sebastienrousseau/draft/pipeline"
)

type jobState int

const (
	stateQueued jobState = iota
	stateRunning
	stateDone
	stateFailed
)

type jobResult struct {
	label      string
	state      jobState
	outputPath string
	words      int
	engine     string
	errText    string
}

type engineChoice struct {
	Name        string
	Label       string
	Description string
	Installed   bool
}

func defaultEngineChoices(online bool) []engineChoice {
	autoDesc := "Automatic detection (session CLI online, Ollama fallback offline)"
	if !online {
		autoDesc = "Automatic detection (offline: defaults to local Ollama)"
	}
	base := []engineChoice{
		{Name: "auto", Label: "auto", Description: autoDesc, Installed: true},
		{Name: "claude", Label: "claude", Description: "Claude (Anthropic CLI session)", Installed: engine.IsAvailable("claude")},
		{Name: "agy", Label: "agy", Description: "Antigravity (AGY CLI session)", Installed: engine.IsAvailable("agy")},
		{Name: "codex", Label: "codex", Description: "OpenAI Codex CLI session", Installed: engine.IsAvailable("codex")},
		{Name: "copilot", Label: "copilot", Description: "GitHub Copilot CLI session", Installed: engine.IsAvailable("copilot")},
		{Name: "cursor-agent", Label: "cursor-agent", Description: "Cursor Agent CLI session", Installed: engine.IsAvailable("cursor-agent")},
		{Name: "grok", Label: "grok", Description: "Grok CLI session", Installed: engine.IsAvailable("grok")},
		{Name: "ollama", Label: "ollama", Description: "Ollama (Local offline model)", Installed: engine.IsAvailable("ollama")},
	}
	for _, p := range engine.Providers() {
		found := false
		for _, c := range base {
			if c.Name == p.Name {
				found = true
				break
			}
		}
		if !found {
			desc := p.Name + " CLI session"
			if p.Experimental {
				desc += " (experimental)"
			}
			base = append(base, engineChoice{
				Name:        p.Name,
				Label:       p.Name,
				Description: desc,
				Installed:   engine.IsAvailable(p.Name),
			})
		}
	}
	return base
}

// Model is the Bubble Tea model backing the dashboard.
type Model struct {
	ctx    context.Context
	cancel context.CancelFunc
	cfg    config.Config
	runner *pipeline.Runner

	jobs    []pipeline.Job
	results []jobResult
	current int
	events  chan pipeline.Event

	phases [pipeline.NumPhases]string
	logs   []string
	// out accumulates the streamed article; tail is a bounded window over its
	// end. Concatenating into a string and re-splitting the whole article on
	// every streamed chunk made the cost of a token grow with the length of
	// the article already written.
	//
	// These are []byte and not strings.Builder deliberately: Bubble Tea passes
	// Model by value, and a Builder panics when it is copied after first use.
	out        []byte
	tail       []byte
	preview    string
	words      int
	engineName string
	started    time.Time
	genStarted time.Time
	allDone    bool

	selectingEngine bool
	engineChoices   []engineChoice
	engineCursor    int
	online          bool
	ollama          ollamaState

	width, height int
	spinner       spinner.Model
	progress      progress.Model
	input         textinput.Model
	scroll        int
}

// New constructs the initial model for a set of jobs. cancel, when non-nil, is
// invoked on quit to stop any in-flight pipeline work. If selectEngine is true,
// the dashboard prompts the user to select an LLM engine before drafting starts.
func New(ctx context.Context, cancel context.CancelFunc, cfg config.Config, runner *pipeline.Runner, jobs []pipeline.Job, selectEngine ...bool) Model {
	sp := spinner.New()
	sp.Spinner = spinner.MiniDot
	sp.Style = accentStyle

	results := make([]jobResult, len(jobs))
	for i, j := range jobs {
		results[i] = jobResult{label: label(j), state: stateQueued}
	}

	selecting := len(selectEngine) > 0 && selectEngine[0]
	online := engine.IsOnline()
	choices := defaultEngineChoices(online)
	initialCursor := 0
	if !online {
		for i, c := range choices {
			if c.Name == "ollama" {
				initialCursor = i
				break
			}
		}
	}

	m := Model{
		ctx:             ctx,
		cancel:          cancel,
		cfg:             cfg,
		runner:          runner,
		jobs:            jobs,
		results:         results,
		events:          make(chan pipeline.Event, 256),
		spinner:         sp,
		progress:        newProgress(),
		input:           newInput(),
		started:         time.Now(),
		selectingEngine: selecting,
		engineChoices:   choices,
		engineCursor:    initialCursor,
		online:          online,
	}
	m.resetPhases()
	if runner != nil {
		m.engineName = runner.EngineFor(engine.KindWrite)
	}
	if !selecting && len(results) > 0 {
		m.results[0].state = stateRunning
	}
	return m
}

// newProgress is the generation bar. v2 fills with half blocks unless told
// otherwise; the dashboard has always drawn solid ones.
func newProgress() progress.Model {
	return progress.New(
		progress.WithColors(lipgloss.Color(coral), lipgloss.Color(coralSoft)),
		progress.WithFillCharacters(progress.DefaultFullCharFullBlock, progress.DefaultEmptyCharBlock),
		progress.WithoutPercentage(),
		progress.WithWidth(44),
	)
}

// newInput is the box that queues another source once every job is done.
func newInput() textinput.Model {
	ti := textinput.New()
	ti.Placeholder = "type another source path, then press enter"
	ti.Prompt = accentStyle.Render("› ")
	ti.CharLimit = 500
	ti.SetWidth(70)
	return ti
}

// Init starts the first job or waits for engine selection.
func (m Model) Init() tea.Cmd {
	if m.selectingEngine {
		return tea.Batch(m.spinner.Tick, progressTick(), probeOllama(m.cfg.OllamaHost))
	}
	return tea.Batch(m.startJob(0), waitForEvent(m.events), m.spinner.Tick, progressTick())
}

func (m *Model) startJob(i int) tea.Cmd {
	if i >= len(m.jobs) {
		return nil
	}
	m.current = i
	m.results[i].state = stateRunning
	m.resetPhases()
	m.logs = nil
	m.resetOutput()
	m.started = time.Now()
	m.genStarted = time.Time{}
	job := m.jobs[i]
	runner := m.runner
	runner.SetEvents(m.events)
	return func() tea.Msg {
		go runner.Run(m.ctx, job)
		return nil
	}
}

func (m *Model) resetPhases() {
	for i := range m.phases {
		m.phases[i] = "queued"
	}
}

// previewLines is how many lines the live preview shows, and so how many the
// tail needs to keep. previewTailBytes is a backstop for output that arrives
// with few or no line breaks, where there is nothing to trim on.
const (
	previewLines     = 16
	previewTailBytes = 8 << 10
)

// appendToken accumulates a streamed chunk and refreshes the preview.
//
// Its cost is bounded by the preview window rather than by the length of the
// article already written, which matters because it runs once per streamed
// chunk — thousands of times per draft. Appending to a buffer and previewing
// from a bounded tail replaced a whole-article copy plus a whole-article line
// split per chunk: ~76 MB of allocation for one article's stream became ~23 MB,
// and the time halved (see BenchmarkTokenAppend).
func (m *Model) appendToken(chunk string) {
	m.out = append(m.out, chunk...)
	m.tail = append(m.tail, display(chunk)...)
	m.trimTail()
	m.preview = previewText(string(m.tail), previewLines)
	m.words = wordCount(m.preview)
}

// trimTail keeps the tail to the last previewLines lines. Bounding by lines
// rather than by bytes is what keeps the per-chunk cost genuinely constant:
// the preview can only ever show that many lines, so anything older is copied
// and re-scanned for nothing.
func (m *Model) trimTail() {
	if start := tailStart(m.tail); start > 0 {
		m.tail = append(m.tail[:0], m.tail[start:]...) // copy handles the overlap
	}
}

// tailStart is where the part of tail still worth keeping begins: just after
// the newline that opens the oldest line still visible. For output with few
// or no line breaks, where that finds nothing to trim on, the byte backstop
// keeps the last previewTailBytes. 0 keeps the whole tail.
func tailStart(tail []byte) int {
	end := len(tail)
	for seen := 0; ; seen++ {
		i := bytes.LastIndexByte(tail[:end], '\n')
		if i < 0 {
			break
		}
		if seen == previewLines {
			return i + 1
		}
		end = i
	}
	return runeStartFrom(tail, len(tail)-previewTailBytes)
}

// runeStartFrom is the first rune start in b at or after from, so the
// preview never opens mid-rune; 0 when from is not past the start.
func runeStartFrom(b []byte, from int) int {
	if from <= 0 {
		return 0
	}
	for from < len(b) && !utf8.RuneStart(b[from]) {
		from++
	}
	return from
}

// maxLogLines is how many progress lines the log pane keeps.
const maxLogLines = 8

// appendLog adds a progress line, keeping only the most recent ones.
func (m *Model) appendLog(line string) {
	m.logs = append(m.logs, display(line))
	if len(m.logs) > maxLogLines {
		m.logs = m.logs[len(m.logs)-maxLogLines:]
	}
}

// article returns everything streamed so far.
func (m Model) article() string { return string(m.out) }

// resetOutput clears the accumulated article between jobs. The buffers are
// re-sliced rather than dropped so the next job reuses the capacity.
func (m *Model) resetOutput() {
	m.out = m.out[:0]
	m.tail = m.tail[:0]
	m.preview = ""
	m.words = 0
}

// Update implements tea.Model.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.keepScroll()
	case tea.KeyPressMsg:
		return m.handleKey(msg)
	case tea.PasteMsg:
		return m.toInput(msg)
	case tea.MouseWheelMsg:
		m.wheel(msg)
		return m, nil
	case progress.FrameMsg:
		pm, cmd := m.progress.Update(msg)
		m.progress = pm
		if !m.allDone {
			return m, progressTick()
		}
		return m, cmd
	case spinner.TickMsg:
		sp, cmd := m.spinner.Update(msg)
		m.spinner = sp
		return m, cmd
	case ollamaStatusMsg:
		return m.handleOllamaStatus(msg)
	case eventMsg:
		return m.handleEvent(msg.event)
	}
	return m.handlePipeline(msg)
}

// wheel scrolls the view three lines a notch.
func (m *Model) wheel(msg tea.MouseWheelMsg) {
	switch msg.Button {
	case tea.MouseWheelDown:
		m.scroll += 3
	case tea.MouseWheelUp:
		m.scroll = max(0, m.scroll-3)
	}
	m.keepScroll()
}

// setPhase records a phase's status, and when writing starts, for the focus
// timer.
func (m *Model) setPhase(msg pipeline.PhaseEvent) {
	if msg.Index < 0 || msg.Index >= len(m.phases) {
		return
	}
	m.phases[msg.Index] = msg.Status
	if msg.Index == pipeline.PhaseWrite && msg.Status == "running" {
		m.genStarted = time.Now()
	}
}

// handlePipeline reflects one event from the running job.
func (m Model) handlePipeline(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case pipeline.PhaseEvent:
		m.setPhase(msg)
	case pipeline.LogEvent:
		m.appendLog(string(msg))
	case pipeline.WarnEvent:
		// Marked so a fallback or a failed save is visibly different from
		// ordinary progress in the log pane.
		m.appendLog("! " + string(msg))
	case pipeline.TokenEvent:
		m.appendToken(string(msg))
	case pipeline.EngineEvent:
		m.engineName = string(msg)
	case pipeline.DoneEvent:
		return m.finishJob(jobResult{state: stateDone, outputPath: msg.OutputPath, words: msg.Words, engine: msg.Engine})
	case pipeline.ErrEvent:
		return m.finishJob(jobResult{state: stateFailed, errText: string(msg)})
	default:
		return m, nil
	}
	return m, waitForEvent(m.events)
}

func (m Model) finishJob(res jobResult) (tea.Model, tea.Cmd) {
	res.label = m.results[m.current].label
	if res.engine == "" {
		res.engine = m.engineName
	}
	m.results[m.current] = res
	next := m.current + 1
	if next < len(m.jobs) {
		cmd := m.startJob(next)
		return m, tea.Batch(cmd, waitForEvent(m.events), progressTick())
	}
	m.allDone = true
	m.input.Focus()
	return m, nil
}

// eventMsg is an event from the running job, told apart from the terminal's
// own messages so that listening goes on after one the dashboard does not
// show.
type eventMsg struct{ event pipeline.Event }

func waitForEvent(ch <-chan pipeline.Event) tea.Cmd {
	return func() tea.Msg {
		return eventMsg{<-ch}
	}
}

// handleEvent reflects one event and listens for the next, until the last
// job has ended.
func (m Model) handleEvent(e pipeline.Event) (tea.Model, tea.Cmd) {
	next, cmd := m.handlePipeline(e)
	if cmd == nil && !next.(Model).allDone {
		cmd = waitForEvent(m.events)
	}
	return next, cmd
}

func progressTick() tea.Cmd {
	return tea.Tick(time.Second/8, func(time.Time) tea.Msg { return progress.FrameMsg{} })
}

func label(j pipeline.Job) string {
	names := make([]string, 0, len(j.Sources))
	for _, s := range j.Sources {
		names = append(names, filepath.Base(s))
	}
	return strings.Join(names, ", ")
}

// resolveInteractiveSource expands ~ against cfg.HomeDir and resolves bare
// filenames against cfg.SourcesDir when present on disk, matching CLI argument
// resolution.
func resolveInteractiveSource(cfg config.Config, arg string) string {
	expanded := arg
	if arg == "~" {
		expanded = cfg.HomeDir
	} else if strings.HasPrefix(arg, "~/") {
		expanded = filepath.Join(cfg.HomeDir, arg[2:])
	}
	if !filepath.IsAbs(expanded) && cfg.SourcesDir != "" {
		if _, err := os.Stat(expanded); err != nil {
			inSources := filepath.Join(cfg.SourcesDir, expanded)
			if _, sErr := os.Stat(inSources); sErr == nil {
				expanded = inSources
			}
		}
	}
	return expanded
}

func wordCount(s string) int {
	return len(strings.Fields(s))
}

func previewText(s string, lines int) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	all := strings.Split(s, "\n")
	if len(all) > lines {
		all = all[len(all)-lines:]
	}
	return strings.Join(all, "\n")
}
