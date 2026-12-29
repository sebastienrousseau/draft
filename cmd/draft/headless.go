// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/sebastienrousseau/draft/config"
	"github.com/sebastienrousseau/draft/internal/runes"
	"github.com/sebastienrousseau/draft/pipeline"
)

// terminalWriter strips control characters from everything written through
// it. Headless progress is meant for a person at a terminal, and its warnings
// and errors quote provider output and model text, which must not be able to
// drive that terminal. stdout is not wrapped: it carries paths and --json
// records for programs, which keep the text as it was.
type terminalWriter struct{ w io.Writer }

func (t terminalWriter) Write(p []byte) (int, error) {
	if _, err := io.WriteString(t.w, runes.TerminalSafe(string(p))); err != nil {
		return 0, err
	}
	return len(p), nil
}

// runHeadless processes the queue without the Bubble Tea UI. Progress logs go to
// stderr and each finished draft's path is printed to stdout, so the command
// composes in scripts and cron jobs. It returns a count of failed jobs.
func runHeadless(ctx context.Context, cfg config.Config, runner *pipeline.Runner, jobs []pipeline.Job, stdout, stderr io.Writer) int {
	failures := 0
	stderr = terminalWriter{stderr}
	for i, job := range jobs {
		fmt.Fprintf(stderr, "[%d/%d] %v\n", i+1, len(jobs), job.Sources)
		events := make(chan pipeline.Event, 256)
		runner.SetEvents(events)
		go func() {
			runner.Run(ctx, job)
			close(events)
		}()
		ok := printEvents(ctx, events, stdout, stderr)
		if budgetSpent(ctx) {
			break
		}
		if !ok {
			failures++
		}
	}
	return failures
}

// printEvents prints one job's events as they arrive and reports whether
// it produced a draft.
func printEvents(ctx context.Context, events <-chan pipeline.Event, stdout, stderr io.Writer) bool {
	ok, ended := false, false
	for e := range events {
		switch ev := e.(type) {
		case pipeline.LogEvent:
			fmt.Fprintln(stderr, "  ·", string(ev))
		case pipeline.UnsupportedEvent:
			fmt.Fprintln(stderr, "  ?", string(ev))
		case pipeline.WarnEvent:
			fmt.Fprintln(stderr, "  !", string(ev))
		case pipeline.EngineEvent:
			fmt.Fprintln(stderr, "  engine:", string(ev))
		case pipeline.DoneEvent:
			fmt.Fprintf(stderr, "  ✓ %d words via %s in %s%s\n", ev.Words, ev.Engine, ev.Duration.Round(time.Millisecond), usageSuffix(ev.Usage))
			fmt.Fprintln(stdout, ev.OutputPath)
			ok, ended = true, true
		case pipeline.ErrEvent:
			fmt.Fprintln(stderr, "  ×", stopped(ctx, string(ev)))
			ended = true
		}
	}
	if !ended {
		fmt.Fprintln(stderr, "  ×", stopped(ctx, "the run ended without a draft"))
	}
	return ok
}

// stopped is a failed job's error, with why the run was stopped when its
// context was: the run's own error may say only "context canceled", and a
// run stopped mid-call may send none, since events are dropped once the
// context is done.
func stopped(ctx context.Context, msg string) string {
	cause := context.Cause(ctx)
	if errors.Is(cause, pipeline.ErrBudgetSpent) || errors.Is(cause, pipeline.ErrPowerPaused) {
		return cause.Error() + "; the same command with --resume carries on"
	}
	if cause == nil || strings.Contains(msg, cause.Error()) {
		return msg
	}
	return msg + ": " + cause.Error()
}

// usageSuffix renders a compact " · N tokens, $X" tail for a progress line
// when the backends reported usage, and nothing when they did not.
func usageSuffix(u pipeline.Usage) string {
	if !u.Reported {
		return ""
	}
	total := u.InputTokens + u.OutputTokens
	if u.CostUSD > 0 {
		return fmt.Sprintf(" · %d tokens, $%.4f", total, u.CostUSD)
	}
	return fmt.Sprintf(" · %d tokens", total)
}

// jobRecord is one line of --json output: a stable, machine-readable summary
// of a single job's outcome.
type jobRecord struct {
	// Schema versions this record so a consumer can branch on it rather than
	// sniffing for fields.
	Schema int    `json:"schema"`
	Source string `json:"source"`
	Output string `json:"output,omitempty"`
	Engine string `json:"engine,omitempty"`
	Mode   string `json:"mode,omitempty"`
	Words  int    `json:"words,omitempty"`
	OK     bool   `json:"ok"`
	// NeedsReview marks an article a local model wrote: a person has to read
	// it against its source before it is used.
	NeedsReview bool   `json:"needs_review,omitempty"`
	Error       string `json:"error,omitempty"`
	// Warnings are the non-fatal problems seen during the run — a backend
	// that was fallen back from, an artefact that could not be saved — so a
	// script can spot a degraded success, not just a failure.
	Warnings []string `json:"warnings,omitempty"`
	// Timings make a run comparable across invocations rather than only
	// readable. Milliseconds because they are the unit a script wants and
	// because a Go duration serialises as an opaque nanosecond count.
	DurationMS int64            `json:"duration_ms,omitempty"`
	PhasesMS   map[string]int64 `json:"phases_ms,omitempty"`
	// Manifest records what produced the draft. A tool that sells
	// authenticity should be able to answer "what made this?" without the
	// asker having to trust the answer: which model, which version of the
	// extraction instructions, and the digests of the exact bytes that went
	// in and of the ledger they were verified against.
	Manifest *runManifest `json:"manifest,omitempty"`
	// Provenance locates the attribution and C2PA manifest definition
	// written beside the set, with the attribution's coverage.
	Provenance *provenanceRecord `json:"provenance,omitempty"`
	// Usage is what the job's model calls cost, when the backends report it.
	// Omitted entirely when nothing was reported, so a consumer never reads a
	// silent 0 as "free".
	Usage *usageRecord `json:"usage,omitempty"`
}

type usageRecord struct {
	InputTokens  int     `json:"input_tokens,omitempty"`
	OutputTokens int     `json:"output_tokens,omitempty"`
	CostUSD      float64 `json:"cost_usd,omitempty"`
}

// usageFor summarises a job's reported usage, or nil when no backend reported
// any — a local-only run, or a provider that returns no counts.
func usageFor(ev pipeline.DoneEvent) *usageRecord {
	if !ev.Usage.Reported {
		return nil
	}
	return &usageRecord{InputTokens: ev.Usage.InputTokens, OutputTokens: ev.Usage.OutputTokens, CostUSD: ev.Usage.CostUSD}
}

type provenanceRecord struct {
	Attribution string `json:"attribution,omitempty"`
	Manifest    string `json:"manifest,omitempty"`
	Sentences   int    `json:"sentences"`
	Attributed  int    `json:"attributed"`
}

// provenanceFor summarises the provenance pair of a completed job, or nil
// when none was written.
func provenanceFor(ev pipeline.DoneEvent) *provenanceRecord {
	if ev.AttributionPath == "" && ev.ManifestPath == "" {
		return nil
	}
	return &provenanceRecord{Attribution: ev.AttributionPath, Manifest: ev.ManifestPath, Sentences: ev.Sentences, Attributed: ev.Attributed}
}

// jobRecordSchema is the current version of the --json record shape. Bump it
// when a field changes meaning or disappears, never for a pure addition.
const jobRecordSchema = 1

type runManifest struct {
	DraftVersion  string           `json:"draft_version"`
	Model         string           `json:"model,omitempty"`
	PromptVersion string           `json:"prompt_version,omitempty"`
	LedgerSHA256  string           `json:"ledger_sha256,omitempty"`
	Sources       []manifestSource `json:"sources,omitempty"`
}

type manifestSource struct {
	Path   string `json:"path"`
	SHA256 string `json:"sha256"`
}

// manifestFor builds the manifest from a completed job's event.
func manifestFor(ev pipeline.DoneEvent) *runManifest {
	m := &runManifest{
		DraftVersion:  version,
		Model:         ev.Model,
		PromptVersion: ev.PromptVersion,
		LedgerSHA256:  ev.LedgerSHA256,
	}
	for _, s := range ev.Sources {
		m.Sources = append(m.Sources, manifestSource{Path: s.Path, SHA256: s.SHA256})
	}
	return m
}

// phaseMillis flattens per-phase timings into the JSON shape.
func phaseMillis(timings []pipeline.PhaseTiming) map[string]int64 {
	if len(timings) == 0 {
		return nil
	}
	out := make(map[string]int64, len(timings))
	for _, t := range timings {
		out[t.Name] = t.Duration.Milliseconds()
	}
	return out
}

// runHeadlessJSON processes the queue emitting one JSON object per job to
// stdout (JSON Lines), leaving stderr for human progress. It returns a count
// of failed jobs.
func runHeadlessJSON(ctx context.Context, cfg config.Config, runner *pipeline.Runner, jobs []pipeline.Job, stdout, stderr io.Writer) int {
	failures := 0
	stderr = terminalWriter{stderr}
	enc := json.NewEncoder(stdout)
	for i, job := range jobs {
		fmt.Fprintf(stderr, "[%d/%d] %v\n", i+1, len(jobs), job.Sources)
		rec := jobRecord{Schema: jobRecordSchema, Source: strings.Join(job.Sources, ",")}

		events := make(chan pipeline.Event, 256)
		runner.SetEvents(events)
		go func() {
			runner.Run(ctx, job)
			close(events)
		}()
		for e := range events {
			noteEvent(&rec, e, stderr)
		}
		if !rec.OK {
			failures += recordFailure(ctx, &rec)
		}
		if err := enc.Encode(rec); err != nil {
			fmt.Fprintln(stderr, "draft:", err)
		}
		if budgetSpent(ctx) {
			break
		}
	}
	return failures
}

// noteEvent logs e and keeps in rec what the job record reports of it.
func noteEvent(rec *jobRecord, e pipeline.Event, stderr io.Writer) {
	switch ev := e.(type) {
	case pipeline.LogEvent:
		fmt.Fprintln(stderr, "  ·", string(ev))
	case pipeline.UnsupportedEvent:
		fmt.Fprintln(stderr, "  ?", string(ev))
	case pipeline.WarnEvent:
		fmt.Fprintln(stderr, "  !", string(ev))
		rec.Warnings = append(rec.Warnings, string(ev))
	case pipeline.DoneEvent:
		fillJobRecord(rec, ev)
		rec.OK = true
	case pipeline.ErrEvent:
		rec.Error = string(ev)
	}
}

// recordFailure notes why a job gave no draft and returns how many failures
// that is: none when the time budget stopped it, as --resume carries on.
func recordFailure(ctx context.Context, rec *jobRecord) int {
	rec.Error = stopped(ctx, cmp.Or(rec.Error, "the run ended without a draft"))
	if budgetSpent(ctx) {
		return 0
	}
	return 1
}

// fillJobRecord keeps batch and queue records compatible with the same stats
// reader without dropping reported usage or inventing a cost for local work.
func fillJobRecord(rec *jobRecord, ev pipeline.DoneEvent) {
	rec.Output, rec.Engine, rec.Mode, rec.Words = ev.OutputPath, ev.Engine, ev.Mode, ev.Words
	rec.NeedsReview = ev.NeedsReview
	rec.DurationMS = ev.Duration.Milliseconds()
	rec.PhasesMS = phaseMillis(ev.Timings)
	rec.Manifest = manifestFor(ev)
	rec.Provenance = provenanceFor(ev)
	rec.Usage = usageFor(ev)
}
