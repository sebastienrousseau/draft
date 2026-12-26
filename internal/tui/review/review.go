// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

// Package review is the terminal view of draft review --tui: an article's
// sentences on the left, coloured by what they rest on, the evidence for the
// one under the cursor on the right, and keys to accept, flag, edit and
// sign off. It decides nothing itself: sign-off hands the decisions to the
// same check --attest --decisions applies.
package review

import (
	"os/exec"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"

	"github.com/sebastienrousseau/draft/provenance"
)

// Text is one text under review: its sentences with their claims, and the
// digest the decisions must name.
type Text struct {
	Stem          string
	ArticleSHA256 string
	Attribution   provenance.Attribution
	// Note says how the attribution was obtained when it is not the one
	// draft wrote for this text.
	Note string
}

// Config is what the model needs from outside. Load reads the text, at the
// start and after an edit; SignOff applies the decisions and says what it
// recorded; Edit, when set, is the editor to run on the text.
type Config struct {
	Load    func() (Text, error)
	SignOff func(provenance.Decisions) (string, error)
	Edit    func() *exec.Cmd
}

// Model holds the text, a cursor, and a verdict and note per sentence,
// indexed like the text's sentences.
type Model struct {
	cfg     Config
	text    Text
	claims  map[string]provenance.Claim
	cursor  int
	verdict []string
	notes   []string
	noting  bool
	input   textinput.Model
	offset  int // lines of the evidence scrolled past
	status  string
	signed  string
	width   int
	height  int
}

// editedMsg is the editor's exit.
type editedMsg struct{ err error }

// New loads the text and returns a model over it.
func New(cfg Config) (Model, error) {
	t, err := cfg.Load()
	if err != nil {
		return Model{}, err
	}
	in := textinput.New()
	in.Placeholder = "what is wrong with this sentence"
	in.CharLimit = 2000
	m := Model{cfg: cfg, input: in, width: 100, height: 30}
	m.setText(t, nil)
	return m, nil
}

// setText takes a text, keeping the decision on each sentence that reads as
// it did in prev: a decision is about words, and the edit changed the rest.
func (m *Model) setText(t Text, prev map[string][2]string) {
	m.text = t
	m.claims = map[string]provenance.Claim{}
	for _, c := range t.Attribution.Claims {
		m.claims[c.ID] = c
	}
	n := len(t.Attribution.Sentences)
	m.verdict, m.notes = make([]string, n), make([]string, n)
	for i, s := range t.Attribution.Sentences {
		if d, ok := prev[s.Text]; ok {
			m.verdict[i], m.notes[i] = d[0], d[1]
		}
	}
	m.cursor = min(m.cursor, max(n-1, 0))
}

// Signed is what sign-off recorded, once it succeeded.
func (m Model) Signed() string { return m.signed }

// Init starts nothing: the text is loaded.
func (m Model) Init() tea.Cmd { return nil }

// Update handles a key, the window size and the editor's exit.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
	case tea.PasteMsg:
		if m.noting {
			var cmd tea.Cmd
			m.input, cmd = m.input.Update(msg)
			return m, cmd
		}
	case editedMsg:
		m.reload(msg.err)
	case tea.KeyPressMsg:
		if m.noting {
			return m.noteKey(msg)
		}
		return m.key(msg)
	}
	return m, nil
}

// key handles a key outside the note box.
func (m Model) key(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	if m.move(msg.String()) {
		return m, nil
	}
	m.offset = 0 // a verdict or an edit can move on to other evidence
	switch msg.String() {
	case "q", "ctrl+c":
		return m, tea.Quit
	case "a":
		m.decide("accept", "")
	case "u":
		m.verdict[m.cursor], m.notes[m.cursor] = "", ""
	case "f":
		m.noting = true
		m.input.SetValue(m.notes[m.cursor])
		return m, m.input.Focus()
	case "e":
		return m.edit()
	case "s":
		return m.signOff()
	}
	return m, nil
}

// move goes to another sentence or through the evidence for this one, and
// reports whether key does either.
func (m *Model) move(key string) bool {
	switch key {
	case "pgdown":
		m.offset = min(m.offset+m.evidencePage(), m.maxOffset())
	case "pgup":
		m.offset = max(m.offset-m.evidencePage(), 0)
	case "j", "down":
		m.cursor, m.offset = min(m.cursor+1, max(len(m.verdict)-1, 0)), 0
	case "k", "up":
		m.cursor, m.offset = max(m.cursor-1, 0), 0
	default:
		return false
	}
	return true
}

// noteKey handles a key in the note box: enter flags the sentence with the
// note, esc leaves it as it was.
func (m Model) noteKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "enter":
		m.decide("flag", m.input.Value())
	case "esc":
	default:
		var cmd tea.Cmd
		m.input, cmd = m.input.Update(msg)
		return m, cmd
	}
	m.noting = false
	m.input.Blur()
	return m, nil
}

// decide records a verdict on the sentence under the cursor and moves on.
func (m *Model) decide(verdict, note string) {
	if len(m.verdict) == 0 {
		return
	}
	m.verdict[m.cursor], m.notes[m.cursor] = verdict, note
	m.cursor = min(m.cursor+1, len(m.verdict)-1)
}

// edit runs the editor on the text, if there is one.
func (m Model) edit() (tea.Model, tea.Cmd) {
	if m.cfg.Edit == nil {
		m.status = "set $VISUAL or $EDITOR to edit the text here"
		return m, nil
	}
	return m, tea.ExecProcess(m.cfg.Edit(), edited)
}

// edited reports the editor's exit to the model.
func edited(err error) tea.Msg { return editedMsg{err: err} }

// reload reads the text again after the editor exits.
func (m *Model) reload(err error) {
	if err == nil {
		var t Text
		if t, err = m.cfg.Load(); err == nil {
			prev := map[string][2]string{}
			for i, s := range m.text.Attribution.Sentences {
				if m.verdict[i] != "" {
					prev[s.Text] = [2]string{m.verdict[i], m.notes[i]}
				}
			}
			m.setText(t, prev)
			m.status = "text reloaded; decisions on changed sentences were cleared"
			return
		}
	}
	m.status = "edit: " + err.Error()
}

// decisions are the verdicts given so far, for the text as loaded.
func (m Model) decisions() provenance.Decisions {
	d := provenance.Decisions{Schema: provenance.Schema, ArticleSHA256: m.text.ArticleSHA256}
	for i, s := range m.text.Attribution.Sentences {
		if m.verdict[i] != "" {
			d.Sentences = append(d.Sentences, provenance.Decision{Index: s.Index, Text: s.Text, Verdict: m.verdict[i], Note: m.notes[i]})
		}
	}
	return d
}

// signOff hands the decisions to the sign-off. A refusal is shown and the
// review goes on; success ends the program.
func (m Model) signOff() (tea.Model, tea.Cmd) {
	msg, err := m.cfg.SignOff(m.decisions())
	if err != nil {
		m.status = err.Error()
		return m, nil
	}
	m.signed = msg
	return m, tea.Quit
}
