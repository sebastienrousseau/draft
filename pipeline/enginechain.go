// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"context"
	"errors"
	"fmt"

	"github.com/sebastienrousseau/draft/engine"
)

// currentUsage returns a copy of the job's accumulated usage.
func (r *Runner) currentUsage() engine.Usage {
	r.usageMu.Lock()
	defer r.usageMu.Unlock()
	return r.usage
}

// generateTextOn runs a request against an explicitly supplied chain and
// returns its text. The grounding phase calls this with the chain it was
// handed, so extraction generation is a function of that chain rather than of
// whichever chain the Runner's per-kind map happens to resolve.
func (r *Runner) generateTextOn(ctx context.Context, req engine.Request, cs *chainState) (string, error) {
	res, err := r.generateOn(ctx, req, cs)
	if err != nil {
		return "", err
	}
	return res.Text, nil
}

// addUsage accumulates one call's usage into the current job's total.
func (r *Runner) addUsage(u engine.Usage) {
	r.usageMu.Lock()
	r.usage.Add(u)
	r.calls++
	r.usageMu.Unlock()
}

// logExtractionCost says what extraction cost in model calls and tokens:
// input tokens are prefill, output tokens generation, so make
// bench-offline can tell a slow prompt from a slow writer.
func (r *Runner) logExtractionCost() {
	r.usageMu.Lock()
	calls, u := r.calls, r.usage
	r.usageMu.Unlock()
	if !u.Reported {
		r.log(fmt.Sprintf("extraction: %d call(s), tokens not reported", calls))
		return
	}
	r.log(fmt.Sprintf("extraction: %d call(s), %d input token(s), %d output token(s)", calls, u.InputTokens, u.OutputTokens))
}

// generate runs a request against the active engine, advancing along the chain
// on error (a provider that is offline, not logged in, or failing) until one
// succeeds or the chain is exhausted. The advance is sticky: once an engine
// fails the run does not return to it, so a queue of sections is not re-attempted
// against a dead provider.
func (r *Runner) generate(ctx context.Context, req engine.Request) (engine.Result, error) {
	if req.Kind == engine.KindWrite {
		return r.journaled(ctx, req)
	}
	return r.generateOn(ctx, req, r.chainFor(req.Kind))
}

// generateOn is generate against an explicitly supplied chain. generate is the
// common case that resolves the chain from the request's kind; the grounding
// phase uses this form to walk the exact chain it was handed.
//
// Cancellation and timeout of the caller's context are the caller's decision,
// not a sick backend, so they stop the walk. That is decided from ctx, never
// from the returned error: an engine's own per-call timeout also wraps
// context.DeadlineExceeded, and a CLI that hangs until that timeout is
// exactly the sick backend the chain exists to route around.
func (r *Runner) generateOn(ctx context.Context, req engine.Request, cs *chainState) (engine.Result, error) {
	if cs.rehabilitate(timeNow()) {
		r.log("retrying " + cs.engines[cs.cur].Name() + " after its earlier failure")
		r.engineName = cs.engines[cs.cur].Name()
		r.emit(EngineEvent(r.engineName))
	}
	var lastErr error
	for cs != nil && cs.cur < len(cs.engines) {
		// A cancelled run must not keep walking the chain. Without this check
		// Ctrl+C makes every remaining engine fail in turn, each logging a
		// misleading "falling back to ..." on the way out.
		if err := ctx.Err(); err != nil {
			return engine.Result{}, err
		}
		res, err := r.tryWithRetry(ctx, req, cs.engines[cs.cur])
		if err == nil {
			return res, nil
		}
		// The caller gave up; failing over would retry abandoned work.
		if ctx.Err() != nil {
			return engine.Result{}, err
		}
		if errors.Is(err, engine.ErrRefused) {
			return r.offerDeclined(ctx, cs, req, err)
		}
		if loopedOnSection(req, err) {
			return engine.Result{}, err
		}
		lastErr = err
		r.demote(cs, err)
	}
	if lastErr == nil {
		lastErr = errors.New("no engine available")
	}
	return engine.Result{}, lastErr
}

// loopedOnSection reports a model that looped on one section's extraction,
// which says nothing about the next: extractOne retries the section and
// sectionExtractor.refused skips it, and the engine is kept.
func loopedOnSection(req engine.Request, err error) bool {
	return req.Kind == engine.KindExtract && errors.Is(err, engine.ErrRepeatAbort)
}

// tryEngine runs req on e and, when it answers, makes e the engine on show
// and counts its usage.
func (r *Runner) tryEngine(ctx context.Context, req engine.Request, e engine.Engine) (engine.Result, error) {
	res, err := e.Generate(ctx, req)
	if err == nil && contentRefusal(req, res) {
		// A provider with no typed stop reason declined in prose. Treat it
		// exactly as a typed refusal so the routing below offers the prompt
		// to the engines behind this one without demoting the chain.
		err = fmt.Errorf("%s: %w", e.Name(), engine.ErrRefused)
	}
	if err != nil {
		return engine.Result{}, err
	}
	if r.engineName != e.Name() {
		r.engineName = e.Name()
		r.emit(EngineEvent(e.Name()))
	}
	r.addUsage(res.Usage)
	r.answeredWith = e
	return res, nil
}

// offerDeclined handles a refusal, which is the model's verdict on this
// prompt, not on the backend. Demoting the chain here downgrades every
// remaining job in the queue because one section of one paper described
// something the model would not touch, and with a single pinned engine it
// strands the queue with nothing to fall back to. The cursor stays where it
// is and this one prompt is offered to the engines behind it: another model
// may well answer, and the next prompt goes back to the preferred one.
func (r *Runner) offerDeclined(ctx context.Context, cs *chainState, req engine.Request, refusal error) (engine.Result, error) {
	res, alt, ok := r.tryAlternates(ctx, cs, cs.cur, req)
	if !ok {
		return engine.Result{}, refusal
	}
	if req.Kind == engine.KindWrite {
		r.wroteWith = alt
		r.emit(EngineEvent(alt.Name()))
	}
	return res, nil
}

// demote moves the chain past its current engine, which failed with err,
// and says which engine takes over.
func (r *Runner) demote(cs *chainState, err error) {
	r.warn(fmt.Sprintf("%s failed (%v)", cs.engines[cs.cur].Name(), err))
	r.runLog.failure(cs.engines[cs.cur].Name(), engine.Classify(err))
	switch engine.Classify(err) {
	case engine.Auth:
		// Waiting cannot sign the user in, so rehabilitation skips it.
		cs.markSignedOut(cs.cur)
		r.warn("sign in to " + cs.engines[cs.cur].Name() + " to use it; this run will not try it again")
	case engine.ModelMissing:
		// Nor can it pull a model; the error already says how.
		cs.markSignedOut(cs.cur)
		r.warn(cs.engines[cs.cur].Name() + " lacks its model; this run will not try it again")
	}
	cs.cur++
	cs.demotedAt = timeNow()
	if cs.cur < len(cs.engines) {
		r.engineName = cs.engines[cs.cur].Name()
		r.emit(EngineEvent(r.engineName))
		r.warn("falling back to " + r.engineName)
	}
}

// tryAlternates offers one declined request to the engines after position
// from in the chain, in order, without moving the cursor. It reports the
// first answer and the engine that gave it. A further refusal moves on; any
// other failure moves on too, because an alternate that is offline is no
// reason to demote the preferred engine, which is still healthy.
func (r *Runner) tryAlternates(ctx context.Context, cs *chainState, from int, req engine.Request) (engine.Result, engine.Engine, bool) {
	declined := cs.engines[from]
	for j := from + 1; j < len(cs.engines); j++ {
		if ctx.Err() != nil {
			return engine.Result{}, nil, false
		}
		alt := cs.engines[j]
		r.warn(fmt.Sprintf("%s declined this prompt; trying %s for it", declined.Name(), alt.Name()))
		res, err := alt.Generate(ctx, req)
		if err == nil && contentRefusal(req, res) {
			err = fmt.Errorf("%s: %w", alt.Name(), engine.ErrRefused)
		}
		if err == nil {
			r.addUsage(res.Usage)
			r.answeredWith = alt
			return res, alt, true
		}
		r.warn(fmt.Sprintf("%s: %v", alt.Name(), err))
		declined = alt
	}
	return engine.Result{}, nil, false
}
