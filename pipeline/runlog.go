// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"bytes"
	"context"
	"fmt"
	"log/slog"
	"path/filepath"
	"time"

	"github.com/sebastienrousseau/draft/engine"
	"github.com/sebastienrousseau/draft/internal/atomicfile"
	"github.com/sebastienrousseau/draft/prompt"
)

// runLog records one job as JSON Lines, saved beside the article it produced
// so a slow or failed run can be read afterwards, and attached to a bug
// report. Every value in it is draft's own: a phase, an engine or model
// name, a duration, a count or a failure's class. No text from a document,
// a claim, the article or a provider's error message is ever passed to it,
// which is what lets it travel. Keys follow OpenTelemetry's names where one
// exists (error.type, gen_ai.*) so the log can become spans later without
// renaming; draft's own keys sit under draft.*.
type runLog struct {
	buf bytes.Buffer
	l   *slog.Logger
}

// phaseKeys name the phases in the log, in PhaseNames order.
var phaseKeys = [phaseCount]string{"resolve", "read", "claims", "write", "save"}

func newRunLog() *runLog {
	rl := &runLog{}
	rl.l = slog.New(slog.NewJSONHandler(&rl.buf, nil))
	return rl
}

func (rl *runLog) phase(index int, status string, d time.Duration, engineName string) {
	if rl == nil {
		return
	}
	rl.l.Info("phase",
		slog.String("draft.phase", phaseKeys[index]),
		slog.String("draft.phase.status", status),
		slog.Int64("duration_ms", d.Milliseconds()),
		slog.String("draft.engine", engineName))
}

func (rl *runLog) engine(name string) {
	if rl == nil {
		return
	}
	rl.l.Info("engine.switch", slog.String("draft.engine", name))
}

// failure records that an engine failed, by class only: the error's message
// can quote the prompt, and so the document.
func (rl *runLog) failure(engineName string, c engine.Class) {
	if rl == nil {
		return
	}
	rl.l.Warn("engine.failure", slog.String("draft.engine", engineName), slog.String("error.type", errorType(c)))
}

// ruleCounts is one validation attempt: how many violations each rule
// family found, and the article's length against its band. Counts and the
// band, never the violations' messages, which quote the article.
type ruleCounts struct {
	style, facts, limitations, citations, derivations int
	words, minWords, maxWords                         int
}

// validation records one attempt at the house rules, so a run that fails
// them says which family failed and, for length, by how much.
func (rl *runLog) validation(attempt int, c ruleCounts) {
	if rl == nil {
		return
	}
	level := slog.LevelInfo
	if c.style+c.facts+c.limitations+c.citations+c.derivations > 0 {
		level = slog.LevelWarn
	}
	rl.l.LogAttrs(context.Background(), level, "validate",
		slog.Int("draft.attempt", attempt),
		slog.Int("draft.rules.style", c.style),
		slog.Int("draft.rules.facts", c.facts),
		slog.Int("draft.rules.limitations", c.limitations),
		slog.Int("draft.rules.citations", c.citations),
		slog.Int("draft.rules.derivations", c.derivations),
		slog.Int("draft.words", c.words),
		slog.Int("draft.words.min", c.minWords),
		slog.Int("draft.words.max", c.maxWords))
}

// endFacts are what a finished run reports about itself.
type endFacts struct {
	model, promptVersion         string
	words, sentences, attributed int
	sources                      int
	usage                        engine.Usage
}

func (rl *runLog) end(outcome string, d time.Duration, f endFacts) {
	if rl == nil {
		return
	}
	attrs := []slog.Attr{
		slog.String("draft.outcome", outcome),
		slog.Int64("duration_ms", d.Milliseconds()),
		slog.Int("draft.sources", f.sources),
		slog.String("draft.prompt_version", f.promptVersion),
	}
	if outcome == "done" {
		attrs = append(attrs,
			slog.String("gen_ai.request.model", f.model),
			slog.Int("draft.words", f.words),
			slog.Int("draft.sentences", f.sentences),
			slog.Int("draft.attributed", f.attributed))
	}
	if f.usage.Reported {
		attrs = append(attrs,
			slog.Int("gen_ai.usage.input_tokens", f.usage.InputTokens),
			slog.Int("gen_ai.usage.output_tokens", f.usage.OutputTokens))
	}
	rl.l.LogAttrs(context.Background(), slog.LevelInfo, "run.end", attrs...)
}

func (rl *runLog) bytes() []byte {
	if rl == nil {
		return nil
	}
	return rl.buf.Bytes()
}

// errorType is a class as a short, stable identifier, for error.type.
func errorType(c engine.Class) string {
	switch c {
	case engine.Transient:
		return "transient"
	case engine.RateLimited:
		return "rate_limited"
	case engine.Auth:
		return "auth"
	case engine.Refused:
		return "refused"
	case engine.ModelMissing:
		return "model_missing"
	}
	return "unclassified"
}

// facts gathers what the run log's last line reports.
func (r *Runner) facts() endFacts {
	return endFacts{
		model: r.writerModel(), promptVersion: prompt.ClaimVersion(),
		words: r.words, sentences: r.sentences, attributed: r.attributed,
		sources: len(r.sourceDigests), usage: r.currentUsage(),
	}
}

// saveRunLog ends the log of a run that saved its article and writes it
// with the provenance pair, under the set's stem. Like them it cannot fail
// the job.
func (r *Runner) saveRunLog(outputDir string) {
	r.runLog.end("done", time.Since(r.started), r.facts())
	path := filepath.Join(outputDir, "provenance", r.stem+"-run.jsonl")
	if err := atomicfile.Write(path, r.runLog.bytes(), 0o644); err != nil {
		r.warn(fmt.Sprintf("could not save %s: %v", filepath.Base(path), err))
		return
	}
	r.log("saved run log: " + shortPath(r.cfg, path))
}

// saveFailedRunLog ends the log of a failed run and keeps it in the day
// folder, private like the failed run's raw output. A run that failed
// before it had a folder leaves nothing, as it leaves nothing else.
func (r *Runner) saveFailedRunLog() {
	if r.outputDir == "" {
		return
	}
	r.runLog.end("failed", time.Since(r.started), r.facts())
	name := time.Now().Format("2006-01-02") + "-failed-run.jsonl"
	if _, err := createPrivate(filepath.Join(r.outputDir, name), r.runLog.bytes()); err != nil {
		r.warn(fmt.Sprintf("could not save %s: %v", name, err))
	}
}
