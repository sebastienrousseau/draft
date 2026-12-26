// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package journal

import (
	"errors"
	"testing"
)

// mapStore is a Store in memory, failing Put and Remove when told to.
type mapStore struct {
	m    map[string]string
	fail error
}

func newStore() *mapStore { return &mapStore{m: map[string]string{}} }

func (s *mapStore) Get(k string) (string, bool) { v, ok := s.m[k]; return v, ok }
func (s *mapStore) Put(k, v string) error {
	if s.fail != nil {
		return s.fail
	}
	s.m[k] = v
	return nil
}
func (s *mapStore) Remove(k string) error {
	if s.fail != nil {
		return s.fail
	}
	delete(s.m, k)
	return nil
}

func TestARecordedStepAnswersOnceOnResume(t *testing.T) {
	s := newStore()
	key := Key("ollama/qwen3.5:4b", []string{"b", "a"})
	first := Open(s, key, false)
	if err := first.Record("one", Step{Text: "section", Truncated: true}); err != nil {
		t.Fatal(err)
	}
	if _, ok := first.Lookup("one"); ok {
		t.Error("a run found its own step: only an earlier run's steps answer")
	}
	resumed := Open(s, Key("ollama/qwen3.5:4b", []string{"a", "b"}), true)
	if st, ok := resumed.Lookup("one"); !ok || st.Text != "section" || !st.Truncated {
		t.Fatalf("Lookup = %+v, %v; want the recorded step (sources in any order)", st, ok)
	}
	if _, ok := resumed.Lookup("one"); ok {
		t.Error("a recorded step answered twice")
	}
	// The reused step stays in the journal when the next step is written.
	if err := resumed.Record("two", Step{Text: "opening"}); err != nil {
		t.Fatal(err)
	}
	if steps := Parse(s.m[key]); len(steps) != 2 {
		t.Errorf("journal holds %d steps, want 2", len(steps))
	}
	if Open(s, key, false).prior != nil {
		t.Error("a run without --resume read the journal")
	}
	if err := resumed.Discard(); err != nil || len(s.m) != 0 {
		t.Errorf("Discard left %d entries (%v)", len(s.m), err)
	}
}

func TestKeysSeparateWritersAndCalls(t *testing.T) {
	if Key("ollama/a", []string{"x"}) == Key("ollama/b", []string{"x"}) || Key("w", []string{"x"}) == Key("w", []string{"y"}) {
		t.Error("a run key ignores the writer or the sources")
	}
	base := StepKey(1, 100, 0.3, "p")
	for _, k := range []string{StepKey(2, 100, 0.3, "p"), StepKey(1, 101, 0.3, "p"), StepKey(1, 100, 0.4, "p"), StepKey(1, 100, 0.3, "q")} {
		if k == base {
			t.Error("a step key ignores the kind, token cap, temperature or prompt")
		}
	}
}

func TestADamagedJournalReadsAsEmpty(t *testing.T) {
	for _, raw := range []string{"", "{", `{"version":2,"steps":{"a":{"text":"x"}}}`, `[]`} {
		if got := Parse(raw); got != nil {
			t.Errorf("Parse(%q) = %v, want nothing", raw, got)
		}
	}
	s := newStore()
	s.m["k"] = "{"
	if _, ok := Open(s, "k", true).Lookup("a"); ok {
		t.Error("a damaged journal answered a step")
	}
}

func TestStoreFailuresAreReported(t *testing.T) {
	s := newStore()
	j := Open(s, "k", false)
	s.fail = errors.New("disk full")
	if j.Record("a", Step{}) == nil || j.Discard() == nil {
		t.Error("a store failure was not reported")
	}
}

func TestWithoutAStoreThereIsNoJournal(t *testing.T) {
	j := Open(nil, "k", true)
	if j != nil {
		t.Fatal("Open without a store returned a journal")
	}
	if _, ok := j.Lookup("a"); ok || j.Record("a", Step{}) != nil || j.Discard() != nil {
		t.Error("a nil journal did something")
	}
}

// Whatever a journal file holds, Parse returns or refuses it without
// panicking, and what it returns survives being written and read again.
func FuzzParse(f *testing.F) {
	f.Add(`{"version":1,"steps":{"a":{"text":"## Section\n\nText.","truncated":true}}}`)
	f.Add(`{"version":1,"steps":null}`)
	f.Add(`{"version":1}`)
	f.Add("{")
	f.Fuzz(func(t *testing.T, raw string) {
		steps := Parse(raw)
		if steps == nil {
			return
		}
		s := newStore()
		j := Open(s, "k", false)
		for k, st := range steps {
			if err := j.Record(k, st); err != nil {
				t.Fatal(err)
			}
		}
		again := Parse(s.m["k"])
		for k, st := range steps {
			if again[k] != st {
				t.Fatalf("step %q changed on the way through: %+v to %+v", k, st, again[k])
			}
		}
	})
}
