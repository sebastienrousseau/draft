// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package tui

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/sebastienrousseau/draft/pipeline"
)

var ansiCode = regexp.MustCompile(`\x1b\[[0-9;]*m`)

// words is what a reader gets of a screen: its text without colour, line
// breaks or padding.
func words(s string) string {
	return strings.Join(strings.Fields(ansiCode.ReplaceAllString(s, "")), "")
}

const longSource = "a-first-measurement-study-on-authentication-security-in-remote-servers.pdf"

// screens is each thing the dashboard shows, with long content, and the text
// a reader must be able to reach on it.
func screens(t *testing.T) map[string]struct {
	m    Model
	want []string
} {
	t.Helper()
	running := newModel(t, 3)
	running.results[0].label = longSource
	running.engineName = "ollama"
	running.genStarted = time.Now()
	running = upd(running, pipeline.PhaseEvent{Index: pipeline.PhaseWrite, Status: "running"})
	running = upd(running, pipeline.TokenEvent("# The title\n\n"+strings.Repeat("A sentence of the draft that is long enough to wrap. ", 12)+"日本語のとても長い文章です。\n\nTHE NEWEST WORDS"))
	for i := range 6 {
		running = upd(running, pipeline.LogEvent(fmt.Sprintf("log entry %d that says more than a narrow panel can hold on one line", i)))
	}
	phases := append([]string{longSource, "Queue", "Pipeline", "Live Draft", "THE NEWEST WORDS", "[q] quit", "ollama"}, pipeline.PhaseNames[:]...)

	done := newModel(t, 2)
	done = upd(done, pipeline.DoneEvent{OutputPath: "/a/long/path/to/the/articles/" + longSource, Words: 1234, Engine: "ollama"})
	failed := upd(done, pipeline.ErrEvent("the article failed the rules after two retries because it is too short by far\nmore"))

	picker := newModel(t, 1)
	picker.selectingEngine = true
	return map[string]struct {
		m    Model
		want []string
	}{
		"running": {running, phases},
		"summary": {failed, []string{"Drafted 1, failed 1.", "/a/long/path/to/the/articles/" + longSource, "1234 words", "because it is too short by far", "Next", "queue another", "[q] quit"}},
		"picker":  {picker, []string{"Select LLM Provider", "Enter", "confirm & start", "[q] quit"}},
	}
}

// The sizes of a quarter, a third and a half of common screens, and the
// whole of them, in columns and rows.
func sizes() [][2]int {
	var out [][2]int
	for _, w := range []int{20, 24, 30, 40, 46, 50, 60, 66, 72, 79, 80, 81, 90, 100, 120, 160, 240} {
		for _, h := range []int{6, 10, 12, 16, 20, 24, 30, 31, 32, 40, 50, 70} {
			out = append(out, [2]int{w, h})
		}
	}
	return out
}

// No line is wider than the terminal and no screen taller: a line too long
// is wrapped or cut by the terminal, which pushes the rest out of place.
func TestEveryScreenFitsEverySize(t *testing.T) {
	for name, s := range screens(t) {
		bad := 0
		for _, z := range sizes() {
			m := upd(s.m, tea.WindowSizeMsg{Width: z[0], Height: z[1]})
			lines := strings.Split(m.View().Content, "\n")
			wide := 0
			for _, l := range lines {
				wide = max(wide, lipgloss.Width(l))
			}
			if wide > z[0] || len(lines) > z[1] {
				if bad++; bad <= 3 {
					t.Errorf("%s at %dx%d is drawn %dx%d", name, z[0], z[1], wide, len(lines))
				}
			}
		}
		if bad > 3 {
			t.Errorf("%s: %d of %d sizes do not fit", name, bad, len(sizes()))
		}
	}
}

// columnsOf is a whole screen with its two columns one after the other, so a
// line wrapped in one is not broken up by the other.
func columnsOf(m Model) string {
	body := ansiCode.ReplaceAllString(m.body(), "")
	if m.selectingEngine || m.allDone || !m.twoColumns() {
		return body
	}
	left, _ := panelWidths(m.contentWidth())
	var a, b strings.Builder
	for line := range strings.SplitSeq(body, "\n") {
		r := []rune(line)
		cut := min(len(r), left+4)
		a.WriteString(string(r[:cut]) + "\n")
		b.WriteString(string(r[cut:]) + "\n")
	}
	return a.String() + b.String()
}

// seen is the text of a screen through a whole scroll down it.
func seen(m Model) string {
	var b strings.Builder
	for range 200 {
		view := m.View().Content
		b.WriteString(words(view))
		if next := upd(m, press("down")); next.View().Content == view {
			break
		} else {
			m = next
		}
	}
	return b.String()
}

// Whatever is on a screen can be read at any size down to 30 columns: wrapped
// rather than cut, and within reach of the scroll keys.
func TestEveryScreenCanBeReadAtEverySize(t *testing.T) {
	for name, s := range screens(t) {
		for _, z := range sizes() {
			if z[0] < 30 {
				continue
			}
			m := upd(s.m, tea.WindowSizeMsg{Width: z[0], Height: z[1]})
			text := words(columnsOf(m))
			want := s.want
			if name == "running" && !m.twoColumns() {
				want = append(slices.Clone(want), "log entry 0 that says more than a narrow panel can hold on one line", "log entry 5 that")
			}
			for _, want := range want {
				if !strings.Contains(text, words(want)) {
					t.Errorf("%s at %dx%d has no %q", name, z[0], z[1], want)
				}
			}
			if !m.selectingEngine && z[1] >= 10 {
				if got := seen(m); !strings.Contains(got, "quit") {
					t.Errorf("%s at %dx%d: the last line is out of reach", name, z[0], z[1])
				}
			}
		}
	}
}

// A title with nothing under it says nothing, so the log is left out until a
// line of it fits.
func TestTheLogIsNeverATitleAlone(t *testing.T) {
	m := screens(t)["running"].m
	for h := 20; h <= 70; h++ {
		m = upd(m, tea.WindowSizeMsg{Width: 120, Height: h})
		if text := columnsOf(m); strings.Contains(text, "Log") && !strings.Contains(text, "log entry 5") {
			t.Errorf("height %d:\n%s", h, text)
		}
	}
	m.logs = nil
	if m = upd(m, tea.WindowSizeMsg{Width: 50, Height: 40}); strings.Contains(columnsOf(m), "Log") {
		t.Error("an empty log is titled")
	}
}

// Dragging a window's edge sends a size at every step, and each must hold on
// its own, whatever came before and wherever the view was scrolled to.
func TestResizingWhileScrolled(t *testing.T) {
	m := upd(screens(t)["running"].m, tea.WindowSizeMsg{Width: 50, Height: 12})
	m = upd(m, press("end"))
	bottom := m.scroll
	if bottom == 0 || bottom > 100 {
		t.Fatalf("end scrolled to %d", bottom)
	}
	if up := upd(m, press("up")); up.scroll != bottom-1 {
		t.Errorf("up from the end: %d, want %d", up.scroll, bottom-1)
	}
	if down := upd(m, tea.MouseWheelMsg{Button: tea.MouseWheelDown}); down.scroll != bottom {
		t.Errorf("the wheel went past the end, to %d", down.scroll)
	}
	for w := 50; w <= 200; w += 10 {
		m = upd(m, tea.WindowSizeMsg{Width: w, Height: 12 + (w-50)/3})
	}
	if m.scroll != 0 {
		t.Errorf("scroll = %d on a screen that shows everything", m.scroll)
	}
}

// The engine under the cursor is on the screen however short that is, with
// what it is when there is no room beside its name.
func TestThePickerFollowsItsCursor(t *testing.T) {
	for _, z := range [][2]int{{50, 12}, {120, 10}, {40, 20}} {
		m := upd(screens(t)["picker"].m, tea.WindowSizeMsg{Width: z[0], Height: z[1]})
		for range m.engineChoices {
			c := m.engineChoices[m.engineCursor]
			view := words(m.View().Content)
			if !strings.Contains(view, engineCursorMark+words(c.Name)) || !strings.Contains(view, words(c.Description)) {
				t.Errorf("%s is off the screen at %dx%d:\n%s", c.Name, z[0], z[1], m.View().Content)
			}
			m = upd(m, press("down"))
		}
	}
}

func TestTruncateMeasuresCells(t *testing.T) {
	for _, c := range []struct {
		s     string
		width int
		want  string
	}{{"draft", 5, "draft"}, {"drafts", 5, "draf…"}, {"日本語", 6, "日本語"}, {"日本語", 5, "日本…"}, {"日本語", 4, "日…"}, {"draft", 1, ""}} {
		if got := truncate(c.s, c.width); got != c.want {
			t.Errorf("truncate(%q, %d) = %q, want %q", c.s, c.width, got, c.want)
		}
	}
}

// A path may hold any letter, among them the ones that scroll and quit while
// a job runs.
func TestAnyPathCanBeTyped(t *testing.T) {
	m := upd(newModel(t, 1), pipeline.DoneEvent{OutputPath: "/o/a.md", Words: 500, Engine: "claude"})
	const path = "job book q kq.pdf"
	for _, r := range path {
		key := tea.KeyPressMsg{Code: r, Text: string(r)}
		m = upd(m, key)
	}
	if got := m.input.Value(); got != path {
		t.Errorf("typed %q, the box holds %q", path, got)
	}
	m = upd(upd(m, tea.KeyPressMsg{Code: tea.KeyBackspace}), tea.PasteMsg{Content: "/pasted/q.md"})
	if got := m.input.Value(); got != "job book q kq.pd/pasted/q.md" {
		t.Errorf("after a backspace and a paste the box holds %q", got)
	}
	if running := upd(newModel(t, 1), tea.PasteMsg{Content: "x"}); running.input.Value() != "" {
		t.Error("a paste while a job runs went into the box nobody sees")
	}
	if _, cmd := upd(newModel(t, 1), pipeline.DoneEvent{}).Update(press("q")); cmd == nil {
		t.Error("q from an empty box should quit")
	}
}
