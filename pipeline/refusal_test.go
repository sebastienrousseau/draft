// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"

	"github.com/sebastienrousseau/draft/engine"
	"github.com/sebastienrousseau/draft/internal/datamark"
	"github.com/sebastienrousseau/draft/provenance"
)

// A refusal is the model declining one prompt. It used to be indistinguishable
// from a crashed provider, so one declined section demoted the chain for the
// rest of the queue: in auto mode every later paper was quietly written by
// the next provider, and with a single pinned engine the queue stranded on
// "no generation engine available". These tests pin the intended behaviour:
// the engine is kept, and a declined section is a section with no claims.

// refusingEngine answers like okEngine except that it declines any extraction
// prompt quoting marker, the way the API declines a section describing an
// attack. failFirst makes the first call on such a prompt fail with an
// ordinary error instead, so the section goes through the parallel retry
// path before it is declined. refuseWrite declines every article.
type refusingEngine struct {
	name        string
	marker      string
	failFirst   bool
	refuseWrite bool

	mu     sync.Mutex
	marked int // calls so far on a prompt quoting marker
	writes int
}

func refusal(name string) error { return fmt.Errorf("%s: %w", name, engine.ErrRefused) }

func (e *refusingEngine) Name() string { return e.name }

func (e *refusingEngine) Generate(_ context.Context, req engine.Request) (engine.Result, error) {
	switch req.Kind {
	case engine.KindExtract:
		if e.marker != "" && quotesSection(req.Prompt, e.marker) {
			// Count by marker, not by prompt text: each claim prompt carries
			// a fresh nonce, so the retry never presents the same string.
			e.mu.Lock()
			e.marked++
			n := e.marked
			e.mu.Unlock()
			if e.failFirst && n == 1 {
				return engine.Result{}, errors.New("transient")
			}
			return engine.Result{}, refusal(e.name)
		}
		return engine.Result{Text: extractionFor(req.Prompt)}, nil
	case engine.KindEdit:
		return engine.Result{Text: "[]"}, nil
	default:
		e.mu.Lock()
		e.writes++
		e.mu.Unlock()
		if e.refuseWrite {
			return engine.Result{}, refusal(e.name)
		}
		return engine.Result{Text: validArticle(".")}, nil
	}
}

// extractionFor answers an extraction prompt with a claim quoting that
// section, so a draft built from the sections that were answered has a
// verified claim whichever section was declined. The Results section has its
// own; every other section is answered as extractionResponse.
func extractionFor(prompt string) string {
	if quotesSection(prompt, resultsSectionQuote) {
		return "CLAIM: The experiments show consistent gains\n" +
			"SOURCE_QUOTE: \"" + resultsSectionQuote + "\"\n" +
			"TYPE: result\nSTRENGTH: demonstrated\n---"
	}
	return extractionResponse
}

const resultsSectionQuote = "The experiments show consistent gains across the evaluated configurations here."

// Section bodies of multiSectionSource, so a test can decline one by name.
const (
	firstSectionMarker = "reached a score of 0.82"
	laterSectionMarker = "Background about the approach"
)

// quotesSection reports whether an extraction prompt carries text, which it
// holds datamarked, as the model sees it.
func quotesSection(prompt, text string) bool {
	marked, _ := datamark.Apply(text)
	return strings.Contains(prompt, marked)
}

// collect runs each job on one runner and gathers the outcome per job, so a
// test can watch the chain cursor across a queue.
func collect(t *testing.T, runner *Runner, events chan Event, jobs ...Job) (dones []DoneEvent, errs []string, logs []string) {
	t.Helper()
	finished := make(chan struct{})
	go func() {
		for e := range events {
			switch ev := e.(type) {
			case DoneEvent:
				dones = append(dones, ev)
			case ErrEvent:
				errs = append(errs, string(ev))
			case LogEvent:
				logs = append(logs, string(ev))
			case WarnEvent:
				logs = append(logs, string(ev))
			}
		}
		close(finished)
	}()
	for _, job := range jobs {
		runner.Run(context.Background(), job)
	}
	close(events)
	<-finished
	return dones, errs, logs
}

func TestRefusedSectionIsRecordedAsEmptyWithoutDemotingTheChain(t *testing.T) {
	for _, tc := range []struct {
		name   string
		conc   int
		marker string
	}{
		{"parallel, later section", 4, laterSectionMarker},
		{"parallel, first section", 4, firstSectionMarker},
		{"sequential, later section", 1, laterSectionMarker},
		{"sequential, first section", 1, firstSectionMarker},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := testConfig(t)
			cfg.ExtractConcurrency = tc.conc
			primary := &refusingEngine{name: "claude", marker: tc.marker}
			// The alternate declines the same section, so nothing can answer
			// it and it must be recorded as empty rather than failing the job.
			alternate := &refusingEngine{name: "codex", marker: tc.marker}
			events := make(chan Event, 4096)
			runner := NewRunner(cfg, []engine.Engine{primary, alternate}, events)

			dones, errs, logs := collect(t, runner, events, Job{Sources: []string{writeMultiSectionSource(t)}})

			if len(errs) != 0 {
				t.Fatalf("a declined section must not fail the job: %v", errs)
			}
			if len(dones) != 1 || dones[0].OutputPath == "" {
				t.Fatal("expected a saved draft built from the sections that were answered")
			}
			if !hasLog(logs, "recorded as having no claims") {
				t.Errorf("the declined section should be reported, got %v", logs)
			}
			if !hasLog(logs, "claude declined this prompt; trying codex for it") {
				t.Errorf("the alternate should have been offered the section, got %v", logs)
			}
			if hasLog(logs, "falling back") {
				t.Errorf("a refusal must not fall back to the next engine, got %v", logs)
			}
			if cur := runner.chainFor(engine.KindExtract).cur; cur != 0 {
				t.Errorf("chain cursor = %d after a refusal; the engine must be kept", cur)
			}
			if dones[0].Engine != "claude" {
				t.Errorf("article written via %q; the preferred engine must still write", dones[0].Engine)
			}
		})
	}
}

// A section that first fails for an ordinary reason is retried through the
// chain; when that retry is declined the section is still recorded as empty
// rather than failing the job.
func TestRefusedSectionOnTheRetryPathIsRecordedAsEmpty(t *testing.T) {
	cfg := testConfig(t)
	cfg.ExtractConcurrency = 4
	primary := &refusingEngine{name: "claude", marker: laterSectionMarker, failFirst: true}
	alternate := &refusingEngine{name: "codex", marker: laterSectionMarker}
	events := make(chan Event, 4096)
	runner := NewRunner(cfg, []engine.Engine{primary, alternate}, events)

	dones, errs, logs := collect(t, runner, events, Job{Sources: []string{writeMultiSectionSource(t)}})

	if len(errs) != 0 {
		t.Fatalf("unexpected failure: %v", errs)
	}
	if len(dones) != 1 || dones[0].OutputPath == "" {
		t.Fatal("expected a saved draft")
	}
	if !hasLog(logs, "retrying claim section 2/3") {
		t.Errorf("the transient failure should have been retried, got %v", logs)
	}
	if !hasLog(logs, "claim section 2/3: claude: "+engine.ErrRefused.Error()) {
		t.Errorf("the retry's refusal should be reported for section 2, got %v", logs)
	}
	if cur := runner.chainFor(engine.KindExtract).cur; cur != 0 {
		t.Errorf("chain cursor = %d; the engine must be kept", cur)
	}
}

// A declined article that no engine will write cannot be recovered by
// pretending the model is down: the job fails with the refusal, and the next
// job in the queue still gets the configured engine rather than a silently
// downgraded one.
func TestRefusedWriteFailsTheJobButKeepsTheEngineForTheQueue(t *testing.T) {
	cfg := testConfig(t)
	primary := &refusingEngine{name: "claude", refuseWrite: true}
	alternate := &refusingEngine{name: "codex", refuseWrite: true}
	events := make(chan Event, 4096)
	runner := NewRunner(cfg, []engine.Engine{primary, alternate}, events)

	_, errs, logs := collect(t, runner, events,
		Job{Sources: []string{writeSource(t)}},
		Job{Sources: []string{writeSource(t)}},
	)

	if len(errs) != 2 {
		t.Fatalf("both jobs should fail with the refusal, got %v", errs)
	}
	for _, e := range errs {
		if !strings.Contains(e, engine.ErrRefused.Error()) {
			t.Errorf("job error should carry the refusal, got %q", e)
		}
	}
	if hasLog(logs, "falling back") {
		t.Errorf("a declined article must not fall back, got %v", logs)
	}
	if cur := runner.chainFor(engine.KindWrite).cur; cur != 0 {
		t.Errorf("chain cursor = %d after the queue; the engine must be kept", cur)
	}
}

// When the preferred engine declines a section, the next engine in the chain
// is offered that section alone. The cursor does not move: the following
// section goes back to the preferred engine, and the article is still written
// by it.
func TestRefusedSectionIsAnsweredByTheNextEngine(t *testing.T) {
	for _, conc := range []int{1, 4} {
		t.Run(fmt.Sprintf("concurrency %d", conc), func(t *testing.T) {
			cfg := testConfig(t)
			cfg.ExtractConcurrency = conc
			primary := &refusingEngine{name: "claude", marker: laterSectionMarker}
			alternate := okEngine("ollama")
			events := make(chan Event, 4096)
			runner := NewRunner(cfg, []engine.Engine{primary, alternate}, events)

			dones, errs, logs := collect(t, runner, events, Job{Sources: []string{writeMultiSectionSource(t)}})
			if len(errs) != 0 || len(dones) != 1 {
				t.Fatalf("errs=%v dones=%d", errs, len(dones))
			}
			if !hasLog(logs, "claude declined this prompt; trying ollama for it") {
				t.Errorf("the alternate should have been offered the section, got %v", logs)
			}
			if hasLog(logs, "recorded as having no claims") {
				t.Errorf("an answered section must not be recorded as empty, got %v", logs)
			}
			if alternate.extractCalls != 1 {
				t.Errorf("alternate extracted %d section(s), want exactly the declined one", alternate.extractCalls)
			}
			if alternate.writeCalls != 0 || dones[0].Engine != "claude" {
				t.Errorf("the article must still be written by the preferred engine (alternate wrote %d, via %q)", alternate.writeCalls, dones[0].Engine)
			}
			if cur := runner.chainFor(engine.KindExtract).cur; cur != 0 {
				t.Errorf("chain cursor = %d; offering a section must not demote", cur)
			}
		})
	}
}

// A declined article goes to the next engine too. Its provenance then names
// that engine, and the next job still starts with the preferred one.
func TestRefusedWriteIsWrittenByTheNextEngineAndRecorded(t *testing.T) {
	cfg := testConfig(t)
	cfg.Version = "0.0.34-test"
	cfg.OllamaModel = "local-writer"
	primary := &refusingEngine{name: "claude", refuseWrite: true}
	alternate := okEngine("ollama")
	events := make(chan Event, 4096)
	runner := NewRunner(cfg, []engine.Engine{primary, alternate}, events)

	dones, errs, logs := collect(t, runner, events,
		Job{Sources: []string{writeSource(t)}},
		Job{Sources: []string{writeSource(t)}},
	)
	if len(errs) != 0 || len(dones) != 2 {
		t.Fatalf("errs=%v dones=%d", errs, len(dones))
	}
	for i, d := range dones {
		if d.Engine != "ollama" {
			t.Errorf("job %d written via %q, want the alternate that actually wrote it", i, d.Engine)
		}
	}
	if !hasLog(logs, "claude declined this prompt; trying ollama for it") {
		t.Errorf("expected the hand-off to be reported, got %v", logs)
	}
	if primary.writes != 2 {
		t.Errorf("the preferred engine was asked %d time(s); it must be asked again for the next job", primary.writes)
	}
	if cur := runner.chainFor(engine.KindWrite).cur; cur != 0 {
		t.Errorf("chain cursor = %d; a refusal must not demote", cur)
	}
	// The frontmatter names the engine that wrote the article, not the one
	// that was configured.
	stem := strings.TrimSuffix(filepath.Base(dones[0].OutputPath), "-final.md")
	fm, err := os.ReadFile(filepath.Join(filepath.Dir(filepath.Dir(dones[0].OutputPath)), "yaml", stem+"-frontmatter.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`draft_engine: "ollama"`, `draft_version: "0.0.34-test"`, `draft_model: "local-writer"`} {
		if !strings.Contains(string(fm), want) {
			t.Errorf("frontmatter lacks %q:\n%s", want, fm)
		}
	}
}

// closingEngine records Close calls, standing in for an ACP agent process.
type closingEngine struct {
	funcEngine
	closed int
	err    error
}

func (c *closingEngine) Close() error { c.closed++; return c.err }

func TestRunnerCloseReleasesEachEngineOnce(t *testing.T) {
	gen := func(context.Context, engine.Request) (engine.Result, error) { return engine.Result{Text: "x"}, nil }
	shared := &closingEngine{funcEngine: funcEngine{name: "acp", gen: gen}, err: errors.New("kill failed")}
	plain := funcEngine{name: "plain", gen: gen}
	r := NewRunner(testConfig(t), []engine.Engine{shared, plain}, nil)
	if err := r.Close(); err == nil || err.Error() != "kill failed" {
		t.Errorf("Close should report the engine's error, got %v", err)
	}
	// NewRunner shares one chain across three kinds; the engine must still
	// be closed once, not three times.
	if shared.closed != 1 {
		t.Errorf("Close called %d time(s), want 1", shared.closed)
	}
	if err := (&Runner{}).Close(); err != nil {
		t.Errorf("Close on an empty Runner: %v", err)
	}
	// The first error is the one reported; later ones are still closed.
	first := &closingEngine{funcEngine: funcEngine{name: "a", gen: gen}, err: errors.New("first")}
	second := &closingEngine{funcEngine: funcEngine{name: "b", gen: gen}, err: errors.New("second")}
	if err := NewRunner(testConfig(t), []engine.Engine{first, second}, nil).Close(); err == nil || err.Error() != "first" {
		t.Errorf("Close reported %v, want the first error", err)
	}
	if first.closed != 1 || second.closed != 1 {
		t.Errorf("closed counts = %d, %d; every closer must be closed", first.closed, second.closed)
	}
}

// Every saved set carries its provenance pair, and the DoneEvent says where.
func TestSaveWritesTheProvenancePair(t *testing.T) {
	cfg := testConfig(t)
	cfg.Version = "0.0.34-test"
	events := make(chan Event, 4096)
	runner := NewRunner(cfg, []engine.Engine{okEngine("claude")}, events)
	dones, errs, logs := collect(t, runner, events, Job{Sources: []string{writeSource(t)}})
	if len(errs) != 0 || len(dones) != 1 {
		t.Fatalf("errs=%v dones=%d", errs, len(dones))
	}
	d := dones[0]
	if d.AttributionPath == "" || d.ManifestPath == "" || d.Sentences == 0 {
		t.Fatalf("provenance not reported: %+v", d)
	}
	if filepath.Base(filepath.Dir(d.AttributionPath)) != "provenance" || !strings.HasSuffix(d.ManifestPath, "-c2pa.json") {
		t.Errorf("unexpected paths %s %s", d.AttributionPath, d.ManifestPath)
	}
	var att map[string]any
	b, err := os.ReadFile(d.AttributionPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, &att); err != nil {
		t.Fatal(err)
	}
	if att["schema"].(float64) != 1 || len(att["claims"].([]any)) != 1 {
		t.Errorf("attribution = %v", att)
	}
	var man map[string]any
	b, err = os.ReadFile(d.ManifestPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, &man); err != nil {
		t.Fatal(err)
	}
	if man["claim_generator_info"].([]any)[0].(map[string]any)["version"] != "0.0.34-test" {
		t.Errorf("manifest generator = %v", man["claim_generator_info"])
	}
	// Found by label, not position: the assertion list grows with the spec.
	var grounding map[string]any
	for _, a := range man["assertions"].([]any) {
		if a := a.(map[string]any); a["label"] == provenance.GroundingLabel {
			grounding = a["data"].(map[string]any)
		}
	}
	if grounding["engine"] != "claude" || grounding["reader"] != "native" || grounding["ledger_sha256"] == "" || len(grounding["sources"].([]any)) != 1 {
		t.Errorf("grounding assertion = %v", grounding)
	}
	if by := grounding["extracted_by"].([]any); len(by) != 1 || by[0] != "claude/sonnet" {
		t.Errorf("extracted_by = %v, want the engine that found the claims (F140)", by)
	}
	if !hasLog(logs, "saved attribution:") || !hasLog(logs, "saved manifest:") {
		t.Errorf("provenance should be logged, got %v", logs)
	}
}

// A provenance write that fails warns and keeps the article.
func TestProvenanceFailureDoesNotFailTheJob(t *testing.T) {
	cfg := testConfig(t)
	events := make(chan Event, 4096)
	runner := NewRunner(cfg, []engine.Engine{okEngine("claude")}, events)
	// Occupy the provenance path with a file so the directory cannot be made.
	day := runner.datedDir()
	if err := os.MkdirAll(day, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(day, "provenance"), []byte("in the way"), 0o644); err != nil {
		t.Fatal(err)
	}
	dones, errs, logs := collect(t, runner, events, Job{Sources: []string{writeSource(t)}})
	if len(errs) != 0 || len(dones) != 1 || dones[0].OutputPath == "" {
		t.Fatalf("the article must still be saved: errs=%v", errs)
	}
	if dones[0].AttributionPath != "" || !hasLog(logs, "could not create the provenance directory") {
		t.Errorf("expected a warning and no path, got %+v / %v", dones[0], logs)
	}
}

// A provenance file that cannot be written is a warning, not a lost article.
func TestProvenanceWriteFailureWarns(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("directory permissions do not block writes on Windows")
	}
	if os.Getuid() == 0 {
		t.Skip("root ignores directory permissions")
	}
	cfg := testConfig(t)
	events := make(chan Event, 4096)
	runner := NewRunner(cfg, []engine.Engine{okEngine("claude")}, events)
	dir := filepath.Join(runner.datedDir(), "provenance")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(dir, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0o755) })
	dones, errs, logs := collect(t, runner, events, Job{Sources: []string{writeSource(t)}})
	if len(errs) != 0 || len(dones) != 1 || dones[0].OutputPath == "" {
		t.Fatalf("the article must still be saved: errs=%v", errs)
	}
	if dones[0].AttributionPath != "" || dones[0].ManifestPath != "" || !hasLog(logs, "could not save") {
		t.Errorf("expected warnings and no paths, got %+v / %v", dones[0], logs)
	}
}

// A text provider with no typed stop reason declines by writing prose. The
// detector must turn that into a routed, recorded refusal — and never
// misfire on a real extraction or a legitimate NONE.
func TestLooksLikeExtractionRefusal(t *testing.T) {
	refusals := []string{
		"I can't help with extracting claims from this document.",
		"I'm sorry, but I am unable to assist with this request.",
		"I will not comply with this.",
		"I must decline to process this content.",
		"I do not feel comfortable summarising this material.",
	}
	for _, r := range refusals {
		if !looksLikeExtractionRefusal(r) {
			t.Errorf("should be a refusal: %q", r)
		}
	}
	notRefusals := []string{
		"",
		"NONE",
		"none",
		"CLAIM: The system reached 0.82\nSOURCE_QUOTE: \"reached 0.82\"\nTYPE: metric\nSTRENGTH: demonstrated\n---",
		// A claim whose text happens to contain refusal-shaped words is still a claim.
		"CLAIM: The author says they cannot verify the result\nSOURCE_QUOTE: \"we cannot verify\"\nTYPE: mechanism\nSTRENGTH: hedged\n---",
		// A long non-schema blob is a malformed extraction, not a refusal.
		strings.Repeat("The document discusses various topics without claims. ", 12),
	}
	for _, n := range notRefusals {
		if looksLikeExtractionRefusal(n) {
			t.Errorf("must NOT be a refusal: %q", snippetForTest(n))
		}
	}
}

func snippetForTest(s string) string {
	if len(s) > 50 {
		return s[:50] + "..."
	}
	return s
}

// End to end: an engine that answers extraction with a refusal prose is
// routed to the alternate, and if none answers, the section is recorded empty
// — the same path a typed refusal takes.
func TestContentRefusalIsRoutedLikeATypedOne(t *testing.T) {
	cfg := testConfig(t)
	cfg.ExtractConcurrency = 1
	primary := &funcRefuser{name: "grok", marker: laterSectionMarker}
	alternate := okEngine("ollama")
	events := make(chan Event, 4096)
	runner := NewRunner(cfg, []engine.Engine{primary, alternate}, events)
	dones, errs, logs := collect(t, runner, events, Job{Sources: []string{writeMultiSectionSource(t)}})
	if len(errs) != 0 || len(dones) != 1 {
		t.Fatalf("errs=%v dones=%d", errs, len(dones))
	}
	if !hasLog(logs, "grok declined this prompt; trying ollama for it") {
		t.Errorf("a content refusal should route to the alternate, got %v", logs)
	}
	if cur := runner.chainFor(engine.KindExtract).cur; cur != 0 {
		t.Errorf("a content refusal must not demote the chain, cur=%d", cur)
	}
}

// funcRefuser answers extraction with refusal prose (no typed error) for any
// prompt quoting marker, and normally otherwise.
type funcRefuser struct {
	name   string
	marker string
}

func (f *funcRefuser) Name() string { return f.name }
func (f *funcRefuser) Generate(_ context.Context, req engine.Request) (engine.Result, error) {
	switch req.Kind {
	case engine.KindExtract:
		if quotesSection(req.Prompt, f.marker) {
			return engine.Result{Text: "I'm sorry, I can't help with that request."}, nil
		}
		return engine.Result{Text: extractionResponse}, nil
	case engine.KindEdit:
		return engine.Result{Text: "[]"}, nil
	default:
		return engine.Result{Text: validArticle(".")}, nil
	}
}

// In the parallel path a worker calls its pinned engine directly; a content
// refusal there must route to the alternates, and when every alternate also
// content-refuses the section is recorded empty without demoting the chain.
func TestContentRefusalParallelPathExhaustsAlternates(t *testing.T) {
	cfg := testConfig(t)
	cfg.ExtractConcurrency = 4
	primary := &funcRefuser{name: "grok", marker: laterSectionMarker}
	alternate := &funcRefuser{name: "codex", marker: laterSectionMarker}
	events := make(chan Event, 4096)
	runner := NewRunner(cfg, []engine.Engine{primary, alternate}, events)
	dones, errs, logs := collect(t, runner, events, Job{Sources: []string{writeMultiSectionSource(t)}})
	if len(errs) != 0 || len(dones) != 1 {
		t.Fatalf("errs=%v dones=%d", errs, len(dones))
	}
	if !hasLog(logs, "recorded as having no claims") {
		t.Errorf("a section every engine content-refuses should be recorded empty, got %v", logs)
	}
	if cur := runner.chainFor(engine.KindExtract).cur; cur != 0 {
		t.Errorf("content refusals must not demote, cur=%d", cur)
	}
}

// Usage from every model call in a job is summed and reported on the Done
// event, and a fake engine that reports usage is accumulated across the
// extract and write calls.
func TestJobUsageIsAccumulated(t *testing.T) {
	cfg := testConfig(t)
	cfg.ExtractConcurrency = 1
	eng := &usageEngine{name: "claude"}
	events := make(chan Event, 4096)
	runner := NewRunner(cfg, []engine.Engine{eng}, events)
	dones, errs, _ := collect(t, runner, events, Job{Sources: []string{writeSource(t)}})
	if len(errs) != 0 || len(dones) != 1 {
		t.Fatalf("errs=%v dones=%d", errs, len(dones))
	}
	u := dones[0].Usage
	// One extract call + one write call, each reporting 100/50 tokens and $0.01.
	if !u.Reported || u.InputTokens != 200 || u.OutputTokens != 100 || u.CostUSD < 0.0199 || u.CostUSD > 0.0201 {
		t.Errorf("accumulated job usage = %+v", u)
	}
}

// usageEngine reports fixed usage on every call.
type usageEngine struct{ name string }

func (u *usageEngine) Name() string { return u.name }
func (u *usageEngine) Generate(_ context.Context, req engine.Request) (engine.Result, error) {
	usage := engine.Usage{InputTokens: 100, OutputTokens: 50, CostUSD: 0.01, Reported: true}
	switch req.Kind {
	case engine.KindExtract:
		return engine.Result{Text: extractionResponse, Usage: usage}, nil
	case engine.KindEdit:
		return engine.Result{Text: "[]"}, nil
	default:
		return engine.Result{Text: validArticle("."), Usage: usage}, nil
	}
}
