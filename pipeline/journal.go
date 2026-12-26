// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"context"

	"github.com/sebastienrousseau/draft/engine"
	"github.com/sebastienrousseau/draft/internal/journal"
	"github.com/sebastienrousseau/draft/prompt"
)

// openJournal starts the current job's journal in the extraction cache,
// keyed by the writer and the sources (see internal/journal). A run with
// no cache keeps none.
func (r *Runner) openJournal() *journal.Journal {
	w := r.chainFor(engine.KindWrite).active()
	if r.cache == nil || w == nil {
		return nil
	}
	sums := make([]string, 0, len(r.sourceDigests))
	for _, d := range r.sourceDigests {
		sums = append(sums, d.SHA256)
	}
	return journal.Open(r.cache, journal.Key(r.origin(w), sums), r.cfg.Resume)
}

// journaled is generate for a writing call: a step an earlier run of these
// sources finished is answered from its journal under --resume, and every
// answer the model gives is recorded. A journal answer goes back through
// the caller's post-processing and validation like a fresh one.
func (r *Runner) journaled(ctx context.Context, req engine.Request) (engine.Result, error) {
	step := journal.StepKey(int(req.Kind), req.NumPredict, req.Temperature, prompt.Stable(req.Prompt))
	if st, ok := r.journal.Lookup(step); ok {
		r.log("reused a finished writing step from the run journal")
		if req.OnChunk != nil {
			req.OnChunk(st.Text)
		}
		return engine.Result{Text: st.Text, Truncated: st.Truncated}, nil
	}
	res, err := r.generateOn(ctx, req, r.chainFor(req.Kind))
	if err == nil {
		if jerr := r.journal.Record(step, journal.Step{Text: res.Text, Truncated: res.Truncated}); jerr != nil {
			r.warn("could not record the step in the run journal: " + jerr.Error())
		}
	}
	return res, err
}

// discardJournal removes the current job's journal once nothing is left to
// resume: the article is saved, or the rules rejected it after every retry.
func (r *Runner) discardJournal() {
	if err := r.journal.Discard(); err != nil {
		r.warn("could not remove the run journal: " + err.Error())
	}
}
