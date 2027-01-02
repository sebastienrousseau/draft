// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package review

import (
	"errors"
	"os/exec"
	"regexp"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/sebastienrousseau/draft/provenance"
)

var namedKeys = map[string]tea.KeyPressMsg{
	"enter":  {Code: tea.KeyEnter},
	"esc":    {Code: tea.KeyEscape},
	"ctrl+c": {Code: 'c', Mod: tea.ModCtrl},
	"up":     {Code: tea.KeyUp},
	"down":   {Code: tea.KeyDown},
	"pgup":   {Code: tea.KeyPgUp},
	"pgdown": {Code: tea.KeyPgDown},
}

func press(name string) tea.KeyPressMsg {
	if k, ok := namedKeys[name]; ok {
		return k
	}
	return tea.KeyPressMsg{Code: []rune(name)[0], Text: name}
}

func text() Text {
	return Text{
		Stem:          "stem",
		ArticleSHA256: "ab12",
		Attribution: provenance.Attribution{
			Sentences: []provenance.Sentence{
				{Index: 0, Text: "It reached 0.82.", Claims: []string{"c1"}},
				{Index: 1, Text: "Framing."},
				{Index: 2, Text: "An unclaimed 99.", UngroundedNumbers: []string{"99"}},
			},
			Claims: []provenance.Claim{{ID: "c1", Claim: "Scores 0.82.", Quote: "we reach 0.82"}},
		},
	}
}

// keys sends each key in turn, typing any key longer than one rune as text
// into the note box, and runs any command the model returns that is not
// quitting, so the test sees what the program would.
func keys(t *testing.T, m Model, names ...string) Model {
	t.Helper()
	for _, name := range names {
		msgs := []tea.KeyPressMsg{press(name)}
		if _, named := namedKeys[name]; !named && len([]rune(name)) > 1 {
			msgs = msgs[:0]
			for _, r := range name {
				msgs = append(msgs, tea.KeyPressMsg{Code: r, Text: string(r)})
			}
		}
		for _, msg := range msgs {
			next, _ := m.Update(msg)
			m = next.(Model)
		}
	}
	return m
}

func newModel(t *testing.T, signOff func(provenance.Decisions) (string, error)) Model {
	t.Helper()
	m, err := New(Config{Load: func() (Text, error) { return text(), nil }, SignOff: signOff})
	if err != nil {
		t.Fatal(err)
	}
	return m
}

// The reviewer accepts and flags sentences, writing a note on the flag, and
// signs off: the decisions handed to the sign-off are exactly theirs, for
// this text, and a refused sign-off leaves the model open with the reason
// shown; an accepted one ends the program with what was recorded.
func TestReviewModelSignOffWritesAttestation(t *testing.T) {
	var got provenance.Decisions
	refuse := true
	m := newModel(t, func(d provenance.Decisions) (string, error) {
		got = d
		if refuse {
			return "", errors.New("1 sentence is flagged")
		}
		return "recorded a review by Ada", nil
	})
	m = keys(t, m, "a", "f", "needs a source", "enter", "s")
	want := provenance.Decisions{Schema: provenance.Schema, ArticleSHA256: "ab12", Sentences: []provenance.Decision{
		{Index: 0, Text: "It reached 0.82.", Verdict: "accept"},
		{Index: 1, Text: "Framing.", Verdict: "flag", Note: "needs a source"},
	}}
	if !sameDecisions(got, want) {
		t.Fatalf("decisions = %+v", got)
	}
	if m.Signed() != "" || !strings.Contains(m.View().Content, "1 sentence is flagged") {
		t.Errorf("a refused sign-off: signed %q\n%s", m.Signed(), m.View().Content)
	}

	refuse = false
	m = keys(t, m, "k", "a", "s")
	if got.Sentences[1].Verdict != "accept" || got.Sentences[1].Note != "" {
		t.Errorf("re-decided sentence: %+v", got.Sentences[1])
	}
	next, cmd := m.Update(press("s"))
	if m = next.(Model); m.Signed() != "recorded a review by Ada" || cmd == nil {
		t.Errorf("signed %q, cmd %v", m.Signed(), cmd)
	}
}

func sameDecisions(a, b provenance.Decisions) bool {
	if a.Schema != b.Schema || a.ArticleSHA256 != b.ArticleSHA256 || len(a.Sentences) != len(b.Sentences) {
		return false
	}
	for i := range a.Sentences {
		if a.Sentences[i] != b.Sentences[i] {
			return false
		}
	}
	return true
}

func TestReviewModelShowsTheSentenceAndItsEvidence(t *testing.T) {
	m := newModel(t, nil)
	next, _ := m.Update(tea.WindowSizeMsg{Width: 120, Height: 30})
	m = next.(Model)
	v := m.View().Content
	for _, want := range []string{"Review: stem", "0 of 3 decided", "Scores 0.82.", "we reach 0.82", "It reached 0.82."} {
		if !strings.Contains(v, want) {
			t.Errorf("view lacks %q:\n%s", want, v)
		}
	}
	m = keys(t, m, "j", "j", "a", "u")
	if v = m.View().Content; !strings.Contains(v, "99: found in no verified claim") || !strings.Contains(v, "0 of 3 decided") {
		t.Errorf("third sentence, undone:\n%s", v)
	}
	m = keys(t, m, "f", "x", "esc")
	if v = m.View().Content; !strings.Contains(v, "0 of 3 decided") {
		t.Errorf("a cancelled flag decided:\n%s", v)
	}
	m = keys(t, m, "down", "j", "up", "up", "k")
	if m.cursor != 0 {
		t.Errorf("cursor %d after moving past both ends", m.cursor)
	}
}

func TestReviewModelQuits(t *testing.T) {
	for _, key := range []string{"q", "ctrl+c"} {
		if _, cmd := newModel(t, nil).Update(press(key)); cmd == nil {
			t.Errorf("%s did not quit", key)
		}
	}
	m := keys(t, newModel(t, nil), "f", "q")
	if !m.noting || m.input.Value() != "q" {
		t.Errorf("q while writing a note was not typed: noting %v, %q", m.noting, m.input.Value())
	}
}

// Editing reloads the text. A sentence that reads as it did keeps its
// decision; one the edit changed loses it, since the decision was about
// other words.
func TestReviewModelEditReloadsTheText(t *testing.T) {
	edited := text()
	edited.Attribution.Sentences[0].Text = "It reached 0.83."
	loads := 0
	m, err := New(Config{
		Load: func() (Text, error) {
			loads++
			if loads == 1 {
				return text(), nil
			}
			return edited, nil
		},
		Edit: func() *exec.Cmd { return exec.Command("true") },
	})
	if err != nil {
		t.Fatal(err)
	}
	m = keys(t, m, "a", "a")
	_, cmd := m.Update(press("e"))
	if cmd == nil {
		t.Fatal("e ran no editor")
	}
	next, _ := m.Update(editorDone(nil))
	m = next.(Model)
	if m.verdict[0] != "" || m.verdict[1] != "accept" || !strings.Contains(m.View().Content, "It reached 0.83.") {
		t.Errorf("after the edit: %v\n%s", m.verdict, m.View().Content)
	}
	next, _ = m.Update(editorDone(errors.New("editor exited 1")))
	if v := next.(Model).View().Content; !strings.Contains(v, "editor exited 1") {
		t.Errorf("a failed edit is not shown:\n%s", v)
	}
}

// editorDone is the message the editor's process sends back when it exits.
func editorDone(err error) tea.Msg { return edited(err) }

func TestReviewModelWithoutAnEditorOrAText(t *testing.T) {
	m := keys(t, newModel(t, nil), "e")
	if !strings.Contains(m.View().Content, "set $VISUAL or $EDITOR") {
		t.Errorf("no editor:\n%s", m.View().Content)
	}
	if _, err := New(Config{Load: func() (Text, error) { return Text{}, errors.New("no body") }}); err == nil {
		t.Error("a text that cannot load made a model")
	}
	reload := 0
	m, _ = New(Config{
		Load: func() (Text, error) {
			if reload++; reload > 1 {
				return Text{}, errors.New("gone")
			}
			return text(), nil
		},
		Edit: func() *exec.Cmd { return exec.Command("true") },
	})
	next, _ := m.Update(editorDone(nil))
	if v := next.(Model).View().Content; !strings.Contains(v, "gone") {
		t.Errorf("a failed reload is not shown:\n%s", v)
	}
}

// Text from the source, the article or a note reaches the terminal, so a
// control sequence in it must not; and the view copes with an unknown
// claim, a sentence wider than its pane, a note, and an empty text.
func TestReviewModelViewEdges(t *testing.T) {
	tx := text()
	tx.Note = "re-attributed"
	tx.Attribution.Sentences[0].Text = "It reached 0.82 \x1b]0;pwned\x07" + strings.Repeat(" long", 40)
	tx.Attribution.Sentences[0].Claims = []string{"c1", "c9"}
	m, _ := New(Config{Load: func() (Text, error) { return tx, nil }})
	if m.Init() != nil {
		t.Error("Init started something")
	}
	m = keys(t, m, "f", "a note", "enter", "k", "f")
	v := m.View().Content
	for _, want := range []string{"re-attributed", "c9: not in the attribution file", "…", "Note: a note", "esc to cancel"} {
		if !strings.Contains(v, want) {
			t.Errorf("view lacks %q:\n%s", want, v)
		}
	}
	if strings.Contains(v, "\x1b]0;") || strings.Contains(v, "\x07") {
		t.Errorf("a control sequence from the text reached the view: %q", v)
	}
	empty, _ := New(Config{Load: func() (Text, error) { return Text{Stem: "e"}, nil }})
	empty = keys(t, empty, "a", "j")
	if v := empty.View().Content; !strings.Contains(v, "no sentences to review") {
		t.Errorf("empty text:\n%s", v)
	}
}

var ansiCode = regexp.MustCompile(`\x1b\[[0-9;]*m`)

// words is the text of a view without its colour, line breaks and padding.
func words(s string) string {
	return strings.Join(strings.Fields(strings.ReplaceAll(ansiCode.ReplaceAllString(s, ""), "│", "")), "")
}

func longText() Text {
	tx := text()
	tx.Stem = "2026-12-25-a-first-measurement-study-on-authentication"
	tx.Note = "The attribution was made again for this text, which has changed since draft wrote it."
	tx.Attribution.Sentences[0].Text = "It reached 0.82" + strings.Repeat(" and went on", 20) + "."
	tx.Attribution.Claims[0].Quote = strings.Repeat("we reach 0.82 日本語 ", 20) + "THE QUOTE'S END"
	return tx
}

// At any size no line is wider than the terminal, the view is no taller, and
// all the evidence can be paged to.
func TestReviewFitsAndReadsAtEverySize(t *testing.T) {
	m, err := New(Config{Load: func() (Text, error) { return longText(), nil }})
	if err != nil {
		t.Fatal(err)
	}
	m.status = "2 sentences are not decided yet, so nothing was signed"
	for _, w := range []int{16, 24, 30, 40, 50, 66, 79, 80, 100, 160, 240} {
		for _, h := range []int{5, 10, 16, 20, 24, 31, 50} {
			next, _ := m.Update(tea.WindowSizeMsg{Width: w, Height: h})
			sized := next.(Model)
			for _, screen := range []Model{sized, keys(t, sized, "f", "a note")} {
				view := screen.View().Content
				if got := lipgloss.Width(view); got > w || lipgloss.Height(view) > h {
					t.Errorf("%dx%d is drawn %dx%d", w, h, got, lipgloss.Height(view))
				}
			}
			if w < 30 || h < 20 {
				continue
			}
			seen := words(sized.View().Content)
			if !strings.Contains(seen, words("q quit")) {
				t.Errorf("%dx%d has no key help:\n%s", w, h, sized.View().Content)
			}
			for range 60 {
				sized = keys(t, sized, "pgdown")
				seen += words(sized.View().Content)
			}
			if !strings.Contains(seen, "END”") {
				t.Errorf("%dx%d never shows the end of the quote:\n%s", w, h, sized.View().Content)
			}
		}
	}
}

func TestReviewTakesTheScreen(t *testing.T) {
	if !newModel(t, nil).View().AltScreen {
		t.Error("the review is drawn in the scrollback, where a resize leaves old lines behind")
	}
}

func TestTheEvidenceScrollsWithinItsEnds(t *testing.T) {
	m, _ := New(Config{Load: func() (Text, error) { return longText(), nil }})
	next, _ := m.Update(tea.WindowSizeMsg{Width: 50, Height: 24})
	m = keys(t, next.(Model), "pgdown")
	first := m.offset
	if first == 0 || first != min(m.evidencePage(), m.maxOffset()) {
		t.Errorf("a page down moved to %d", first)
	}
	if m = keys(t, m, "pgdown", "pgdown", "pgdown", "pgdown", "pgdown", "pgdown"); m.offset != m.maxOffset() {
		t.Errorf("offset %d went past the end at %d", m.offset, m.maxOffset())
	}
	if up := keys(t, m, "pgup"); up.offset != max(m.offset-m.evidencePage(), 0) {
		t.Errorf("a page up moved from %d to %d", m.offset, up.offset)
	}
	if m = keys(t, m, "j"); m.offset != 0 {
		t.Errorf("the next sentence's evidence opens at line %d", m.offset)
	}
	if m = keys(t, m, "pgdown"); m.offset != 0 {
		t.Errorf("evidence that fits scrolled to %d", m.offset)
	}
}

func TestReviewNotesTakeAPaste(t *testing.T) {
	paste := tea.PasteMsg{Content: "a pasted reason"}
	next, _ := newModel(t, nil).Update(paste)
	if v := next.(Model).input.Value(); v != "" {
		t.Errorf("a paste outside a note was kept: %q", v)
	}
	next, _ = keys(t, newModel(t, nil), "f").Update(paste)
	if v := next.(Model).input.Value(); v != paste.Content {
		t.Errorf("the note holds %q", v)
	}
}
