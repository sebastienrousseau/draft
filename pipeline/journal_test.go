// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/sebastienrousseau/draft/config"
	"github.com/sebastienrousseau/draft/engine"
	"github.com/sebastienrousseau/draft/internal/extractcache"
	"github.com/sebastienrousseau/draft/internal/journal"
	"github.com/sebastienrousseau/draft/prompt"
)

// interrupter writes as inner does, records every writing prompt, and
// cancels the run as writing call stopAt begins (0 never stops), as Ctrl+C,
// a closed lid or the memory guard does between two steps.
type interrupter struct {
	inner  engine.Engine
	stopAt int
	cancel context.CancelFunc

	mu      sync.Mutex
	writes  int
	prompts []string
}

func (e *interrupter) Name() string { return e.inner.Name() }

func (e *interrupter) Generate(ctx context.Context, req engine.Request) (engine.Result, error) {
	if req.Kind == engine.KindWrite {
		e.mu.Lock()
		e.writes++
		stop := e.writes == e.stopAt
		if !stop {
			// Without its fence nonces, fresh on every call, a prompt is
			// the same each time the same step is asked.
			e.prompts = append(e.prompts, prompt.Stable(req.Prompt))
		}
		e.mu.Unlock()
		if stop {
			e.cancel()
			return engine.Result{}, context.Canceled
		}
	}
	return e.inner.Generate(ctx, req)
}

// failThenPass writes a draft the rules reject, then a valid one: two
// writing steps, the write and its retry.
func failThenPass(call int) (string, bool) {
	if call == 1 {
		return "# Bad\n\n## S\n\ntoo short.", false
	}
	return validArticle("."), false
}

func journalConfig(t *testing.T) config.Config {
	t.Helper()
	cfg := testConfig(t)
	cfg.WriteRetries = 1
	cfg.CacheDir = t.TempDir()
	return cfg
}

// runOnce runs job against e, cancelling through e when it says so, and
// returns the saved article without its frontmatter, whose dates are the
// clock's, or "" when the run did not finish.
func runOnce(t *testing.T, cfg config.Config, e *interrupter, job Job) string {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	e.cancel = cancel
	events := make(chan Event, 512)
	finished := make(chan DoneEvent, 1)
	go func() {
		var done DoneEvent
		for ev := range events {
			if d, ok := ev.(DoneEvent); ok {
				done = d
			}
		}
		finished <- done
	}()
	NewRunner(cfg, []engine.Engine{e}, events).Run(ctx, job)
	close(events)
	done := <-finished
	if done.OutputPath == "" {
		return ""
	}
	saved, err := os.ReadFile(done.OutputPath)
	if err != nil {
		t.Fatal(err)
	}
	_, body, _ := strings.Cut(strings.TrimPrefix(string(saved), "---\n"), "\n---\n")
	if body == "" {
		t.Fatalf("fixture: no article below the frontmatter of %s", done.OutputPath)
	}
	return body
}

// P1.53: a run stopped before any writing step and resumed with --resume
// asks the model for no step the stopped run finished, and saves the same
// article an uninterrupted run saves. Every reused step is validated again,
// as a fresh one is.
func TestResumeAfterEachStep(t *testing.T) {
	cfg := journalConfig(t)
	job := Job{Sources: []string{writeSource(t)}}
	whole := &interrupter{inner: &fakeEngine{name: "fake", writer: failThenPass}}
	want := runOnce(t, cfg, whole, job)
	if want == "" || len(whole.prompts) != 2 {
		t.Fatalf("fixture: an uninterrupted run saved %d bytes after %d writing steps", len(want), len(whole.prompts))
	}
	for stopAt := 1; stopAt <= len(whole.prompts); stopAt++ {
		cfg := journalConfig(t)
		cfg.Resume = false
		stopped := &interrupter{inner: &fakeEngine{name: "fake", writer: failThenPass}, stopAt: stopAt}
		if got := runOnce(t, cfg, stopped, job); got != "" {
			t.Fatalf("stopped at step %d, the run still saved an article", stopAt)
		}
		cfg.Resume = true
		// The resumed engine writes the second step's answer first: had it
		// been asked again for a finished step, the article would differ.
		resumed := &interrupter{inner: &fakeEngine{name: "fake", writer: func(call int) (string, bool) { return failThenPass(call + stopAt - 1) }}}
		got := runOnce(t, cfg, resumed, job)
		if got != want {
			t.Errorf("stopped at step %d: the resumed article differs from an uninterrupted one", stopAt)
		}
		for _, p := range stopped.prompts {
			if slices.Contains(resumed.prompts, p) {
				t.Errorf("stopped at step %d: a finished step was asked again", stopAt)
			}
		}
		if len(resumed.prompts) != len(whole.prompts)-(stopAt-1) {
			t.Errorf("stopped at step %d: the resumed run made %d writing call(s), want %d", stopAt, len(resumed.prompts), len(whole.prompts)-(stopAt-1))
		}
	}
}

// A run without --resume writes every step afresh, and so does a resumed
// run after one that finished: a saved article leaves no journal behind.
func TestTheJournalIsUsedOnlyToResumeAnUnfinishedRun(t *testing.T) {
	cfg := journalConfig(t)
	job := Job{Sources: []string{writeSource(t)}}
	stopped := &interrupter{inner: &fakeEngine{name: "fake", writer: failThenPass}, stopAt: 2}
	runOnce(t, cfg, stopped, job)
	fresh := &interrupter{inner: &fakeEngine{name: "fake", writer: failThenPass}}
	if runOnce(t, cfg, fresh, job) == "" || len(fresh.prompts) != 2 {
		t.Fatalf("a run without --resume made %d writing call(s), want 2", len(fresh.prompts))
	}
	cfg.Resume = true
	again := &interrupter{inner: &fakeEngine{name: "fake", writer: failThenPass}}
	if runOnce(t, cfg, again, job) == "" || len(again.prompts) != 2 {
		t.Errorf("after a finished run, --resume made %d writing call(s), want 2", len(again.prompts))
	}
}

// A run the rules reject after its retries leaves no journal: resuming it
// would only replay the same rejected drafts.
func TestARejectedRunLeavesNoJournal(t *testing.T) {
	cfg := journalConfig(t)
	cfg.WriteRetries = 0
	cfg.KeepArtifacts = true
	job := Job{Sources: []string{writeSource(t)}}
	bad := func(int) (string, bool) { return failThenPass(1) }
	if runOnce(t, cfg, &interrupter{inner: &fakeEngine{name: "fake", writer: bad}}, job) != "" {
		t.Fatal("fixture: the rejected draft was saved")
	}
	cfg.Resume = true
	again := &interrupter{inner: &fakeEngine{name: "fake", writer: bad}}
	runOnce(t, cfg, again, job)
	if len(again.prompts) != 1 {
		t.Errorf("a resumed rejected run made %d writing call(s), want 1", len(again.prompts))
	}
}

// Written by section, every section, shortening and the opening is a step:
// a run stopped before any of them carries on from it, asking the model
// only for the steps it had not finished.
func TestResumedSectionsAreNotWrittenAgain(t *testing.T) {
	records := bandRecords(24)
	write := func(cfg config.Config, e *interrupter) (string, error) {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		e.cancel = cancel
		r := NewRunner(cfg, []engine.Engine{e}, nil)
		r.sourceDigests = []SourceDigest{{SHA256: "0a"}}
		markdown, _, _, err := r.compose(ctx, records, r.writerText(records))
		return markdown, err
	}
	cfg := testConfig(t)
	cfg.WriteMode = "sections"
	cfg.CacheDir = t.TempDir()
	whole := &interrupter{inner: &overshooter{name: "fake"}}
	want, err := write(cfg, whole)
	if err != nil || len(whole.prompts) < 7 {
		t.Fatalf("fixture: %d writing steps, %v", len(whole.prompts), err)
	}
	for stopAt := 2; stopAt <= len(whole.prompts); stopAt++ {
		cfg.CacheDir, cfg.Resume = t.TempDir(), false
		stopped := &interrupter{inner: &overshooter{name: "fake"}, stopAt: stopAt}
		if _, err := write(cfg, stopped); err == nil {
			t.Fatalf("stopped at step %d, writing still finished", stopAt)
		}
		cfg.Resume = true
		resumed := &interrupter{inner: &overshooter{name: "fake"}}
		got, err := write(cfg, resumed)
		if err != nil || got != want {
			t.Errorf("stopped at step %d: the resumed article differs (%v)", stopAt, err)
		}
		if len(resumed.prompts) != len(whole.prompts)-(stopAt-1) {
			t.Errorf("stopped at step %d: %d writing call(s) on resuming, want %d", stopAt, len(resumed.prompts), len(whole.prompts)-(stopAt-1))
		}
	}
}

// A step whose recorded answer was changed is checked like a fresh one: a
// draft naming a metric no claim states is sent back, and the article
// saved is the model's.
func TestATamperedJournalStepIsCheckedLikeAFreshOne(t *testing.T) {
	cfg := journalConfig(t)
	job := Job{Sources: []string{writeSource(t)}}
	runOnce(t, cfg, &interrupter{inner: &fakeEngine{name: "fake", writer: failThenPass}, stopAt: 2}, job)
	tampered := validArticle(" It also improved the BLEU score.")
	tamperJournal(t, cfg.CacheDir, tampered)
	cfg.Resume = true
	resumed := &interrupter{inner: &fakeEngine{name: "fake", writer: func(int) (string, bool) { return failThenPass(2) }}}
	got := runOnce(t, cfg, resumed, job)
	if got == "" || strings.Contains(got, "BLEU") {
		t.Errorf("saved %d bytes, BLEU kept %v", len(got), strings.Contains(got, "BLEU"))
	}
	// The one call is the retry of the journal's draft, not the first step.
	if len(resumed.prompts) != 1 || !strings.Contains(resumed.prompts[0], "BLEU") {
		t.Errorf("on resuming, %d writing call(s), want one retry carrying the tampered draft", len(resumed.prompts))
	}
}

// tamperJournal replaces the text of every step in the run journal under
// the cache dir.
func tamperJournal(t *testing.T, dir, text string) {
	t.Helper()
	paths, _ := filepath.Glob(filepath.Join(dir, "*", "*.json"))
	cache := extractcache.Open(dir)
	found := false
	for _, p := range paths {
		key := strings.TrimSuffix(filepath.Base(p), ".json")
		raw, _ := cache.Get(key)
		steps := journal.Parse(raw)
		if steps == nil {
			continue
		}
		j := journal.Open(cache, key, false)
		for k := range steps {
			if err := j.Record(k, journal.Step{Text: text}); err != nil {
				t.Fatal(err)
			}
		}
		found = true
	}
	if !found {
		t.Fatal("fixture: no run journal in the cache")
	}
}

// brokenStore holds nothing and fails every write, as a full disk does.
type brokenStore struct{}

func (brokenStore) Get(string) (string, bool) { return "", false }
func (brokenStore) Put(string, string) error  { return errTest }
func (brokenStore) Remove(string) error       { return errTest }

// A journal that cannot be written costs the next resume, not this run:
// the step's answer is used and the failure is a warning.
func TestAJournalThatCannotBeWrittenOnlyWarns(t *testing.T) {
	events := make(chan Event, 8)
	r := NewRunner(testConfig(t), []engine.Engine{okEngine("fake")}, events)
	r.journal = journal.Open(brokenStore{}, "k", false)
	res, err := r.journaled(context.Background(), engine.Request{Kind: engine.KindWrite, Prompt: "write"})
	if err != nil || res.Text == "" {
		t.Fatalf("journaled = %q, %v", res.Text, err)
	}
	r.discardJournal()
	close(events)
	var warned int
	for ev := range events {
		if w, ok := ev.(WarnEvent); ok && strings.Contains(string(w), "run journal") {
			warned++
		}
	}
	if warned != 2 {
		t.Errorf("%d journal warning(s), want 2 (record and remove)", warned)
	}
}

// memStore is a journal store in memory.
type memStore map[string]string

func (m memStore) Get(k string) (string, bool) { v, ok := m[k]; return v, ok }
func (m memStore) Put(k, v string) error       { m[k] = v; return nil }
func (m memStore) Remove(k string) error       { delete(m, k); return nil }

// A reused step is shown as it streams in, as a fresh answer is, and a
// call that streams nothing is answered all the same.
func TestAReusedStepIsShownAsItWasWritten(t *testing.T) {
	store := memStore{}
	req := engine.Request{Kind: engine.KindWrite, Prompt: "write"}
	step := journal.StepKey(int(req.Kind), req.NumPredict, req.Temperature, req.Prompt)
	if err := journal.Open(store, "k", false).Record(step, journal.Step{Text: "## Kept"}); err != nil {
		t.Fatal(err)
	}
	r := NewRunner(testConfig(t), []engine.Engine{okEngine("fake")}, nil)
	r.journal = journal.Open(store, "k", true)
	var shown string
	req.OnChunk = func(s string) { shown += s }
	if res, err := r.journaled(context.Background(), req); err != nil || res.Text != "## Kept" || shown != "## Kept" {
		t.Errorf("journaled = %q, %v; shown %q", res.Text, err, shown)
	}
	r.journal = journal.Open(store, "k", true)
	req.OnChunk = nil
	if res, err := r.journaled(context.Background(), req); err != nil || res.Text != "## Kept" {
		t.Errorf("without a stream, journaled = %q, %v", res.Text, err)
	}
}
