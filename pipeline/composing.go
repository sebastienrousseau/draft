// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"context"
	"fmt"
	"strings"

	"github.com/sebastienrousseau/draft/claims"
	"github.com/sebastienrousseau/draft/engine"
	"github.com/sebastienrousseau/draft/prompt"
	"github.com/sebastienrousseau/draft/rules"
	"github.com/sebastienrousseau/draft/validate"
)

// finalize applies the standard post-processing to a raw generation: clean it,
// enforce the house vocabulary, and strip any style-calibration guidance the model
// echoed into the body.
func (r *Runner) finalize(raw string) string {
	return stripCalibrationEcho(normalizeDraftExcept(raw, r.sourceTerms), r.styleText)
}

// compose is phase 3: write the article. It sizes the article to the grounded
// material: a handful of claims cannot honestly fill 3000 words, and padding is
// what both slows local generation and trips the faithfulness checks into a
// costly retry. It returns the prompt and style validation needs.
func (r *Runner) compose(ctx context.Context, records []claims.Record, ledger string) (markdown, writePrompt string, style rules.Style, err error) {
	r.phase(PhaseWrite, "running")
	r.journal = r.openJournal()
	minWords, maxWords := writeBudget(len(records), r.cfg.Style)
	r.writeTokens = writeNumPredict(maxWords, r.cfg.PredictLength)
	if r.engineName == "ollama" {
		r.log(fmt.Sprintf("target %d–%d words for %d claim(s) (cap %d tokens)", minWords, maxWords, len(records), r.writeTokens))
	}
	templates := loadTemplates(r.cfg)
	r.styleText = prompt.EffectiveStyle(templates)
	style = r.adoptSourceTerms(r.cfg.Style, records)
	style.MinWords, style.MaxWords = minWords, maxWords
	// The prompt aims below the limit; validation still enforces style.
	aimed := style
	aimed.MinWords, aimed.MaxWords = promptBudget(minWords, maxWords)
	// The whole-article prompt is also what a retry revises against, so it
	// is built either way.
	writePrompt = prompt.WritingWithSkeleton(templates, ledger, aimed, r.cfg.Skeleton)
	if r.sectioned() {
		markdown, err = r.writeSections(ctx, records, templates, aimed, aimed.MaxWords)
	} else {
		markdown, err = r.write(ctx, writePrompt, ledger)
	}
	if err != nil {
		r.phase(PhaseWrite, "failed")
		return "", "", style, err
	}
	r.phase(PhaseWrite, "done")
	return markdown, writePrompt, style, nil
}

// writeBudget scales the target article length to the amount of grounded
// material. Fixed scaffolding (title, lead aside, executive summary, section
// headers) sets a floor; each verified claim then buys a slice of prose. The
// range is clamped to the house minimum and maximum, so a dense source still
// yields a full-length piece while a thin one is not asked to pad.
func writeBudget(claimCount int, style rules.Style) (minWords, maxWords int) {
	target := 350 + claimCount*110
	if target > style.MaxWords {
		target = style.MaxWords
	}
	maxWords = target
	minWords = target * 3 / 4
	if minWords < style.MinWords {
		minWords = style.MinWords
	}
	if maxWords < minWords+150 {
		maxWords = minWords + 150
	}
	return minWords, maxWords
}

// writeNumPredict converts a word budget into an output-token cap (roughly 1.8
// tokens per word plus headroom for markdown and punctuation), never exceeding
// the configured ceiling. Bounding output to the budget is what stops a local
// model from running to its token limit on a thin ledger.
func writeNumPredict(maxWords, ceiling int) int {
	n := maxWords*18/10 + 400
	if ceiling > 0 && n > ceiling {
		n = ceiling
	}
	return n
}

// write runs the initial generation and continues past any length-limit stop.
// ledger is the compact ledger the write prompt carries; a continuation is
// grounded in it too.
func (r *Runner) write(ctx context.Context, writePrompt, ledger string) (string, error) {
	res, err := r.generate(ctx, engine.Request{
		Kind:        engine.KindWrite,
		Prompt:      writePrompt,
		Temperature: writeTemperature,
		NumPredict:  r.writeTokens,
		OnChunk:     func(s string) { r.emit(TokenEvent(s)) },
	})
	if err != nil {
		return "", fmt.Errorf("generation failed: %w", err)
	}
	text := r.finalize(res.Text)
	if looksTruncated(res, text) {
		text = r.continueGeneration(ctx, text, ledger)
	}
	return text, nil
}

// looksTruncated reports whether a generation needs continuing.
//
// Result.Truncated is authoritative when a backend can set it, but only Ollama
// and the stream-json providers can — every other session provider returns
// plain text with no stop reason attached. Relying on the flag alone left the
// continuation machinery dead for most backends, so a length-limited stop
// surfaced far later as a "article appears truncated" rule violation costing a
// whole rewrite. An ending that does not close a sentence is the same signal
// the validator uses, available to every backend, so use it as the fallback.
func looksTruncated(res engine.Result, text string) bool {
	if res.Truncated {
		return true
	}
	trimmed := strings.TrimRight(text, " \t\r\n")
	return trimmed != "" && !validate.EndsSentence(trimmed)
}

// continuePredictTokens bounds each continuation call. A continuation only has
// to finish the current sentence and add a brief conclusion, so it is capped far
// below the main write budget. Giving it the full budget is what made a model
// that ignores length generate another full block and truncate again, looping
// expensively instead of closing out.
const continuePredictTokens = 512

// continueGeneration finishes an article that stopped on a length limit. Each
// continuation is a small, conclusion-focused call; once the continuation budget
// is spent and the model still has not closed on sentence punctuation, the tail
// is trimmed to the last complete sentence. That keeps the draft from being
// rejected as truncated — which would trigger a far more expensive full rewrite —
// while never adding ungrounded text of our own.
func (r *Runner) continueGeneration(ctx context.Context, partial, ledger string) string {
	for i := 0; i < r.cfg.MaxContinue; i++ {
		if validate.EndsSentence(strings.TrimRight(partial, " \t\r\n")) {
			return partial
		}
		r.log(fmt.Sprintf("output hit length limit; concluding (%d/%d)", i+1, r.cfg.MaxContinue))
		res, err := r.generate(ctx, engine.Request{
			Kind:        engine.KindWrite,
			Prompt:      prompt.ContinueWriting(partial, ledger),
			Temperature: writeTemperature,
			NumPredict:  continuePredictTokens,
			OnChunk:     func(s string) { r.emit(TokenEvent(s)) },
		})
		if err != nil {
			r.warn("continuation failed: " + err.Error())
			break
		}
		cont := r.finalize(res.Text)
		if strings.TrimSpace(cont) == "" {
			break
		}
		partial = strings.TrimRight(partial, " \t\r\n") + " " + strings.TrimLeft(cont, " \t\r\n")
		if !res.Truncated {
			return partial
		}
	}
	if !validate.EndsSentence(strings.TrimRight(partial, " \t\r\n")) {
		if trimmed := trimToLastSentence(partial); trimmed != "" {
			r.log("trimmed a ragged tail to the last complete sentence")
			return trimmed
		}
	}
	return partial
}

// validateWithRetry validates the draft and, on rule violations, re-prompts the
// writer to fix the named problems, up to the configured retry budget.
func (r *Runner) validateWithRetry(ctx context.Context, basePrompt, markdown string, records []claims.Record, style rules.Style) (string, error) {
	style = style.OrDefault()
	ledger := r.writerText(records)
	var errs []string
	var failed string
	for attempt := 0; attempt <= r.cfg.WriteRetries; attempt++ {
		if attempt > 0 {
			// One line per rule, so a run that needed retries says why.
			for _, e := range errs {
				r.warn(fmt.Sprintf("write retry %d: %s", attempt, e))
			}
			next, err := r.rewrite(ctx, basePrompt, failed, ledger, errs)
			if err != nil {
				return markdown, err
			}
			markdown = next
		}
		markdown = r.dedupe(markdown, style)
		markdown = r.splitParagraphs(markdown)
		// The draft as the model wrote it, derive markers and all, is what a
		// retry revises: resolved, its markers would come back as bare numbers.
		failed = markdown
		var deriveErrs []string
		markdown, r.derived, deriveErrs = resolveDerivations(markdown, values(writerLedger(records)))
		// The checks read the article as prose, without citation or derive
		// markers, whose hex digits would read as numbers no claim states.
		prose := stripDerivations(stripCitations(markdown))
		styleErrs := validate.ErrorsWithSkeleton(prose, style, r.cfg.Skeleton)
		factErrs, warnings := validate.FaithfulnessWithOptions(prose, records, r.validateOptions())
		limErrs, limWarnings := validate.LimitationRetention(prose, writerLedger(records))
		warnings = append(warnings, limWarnings...)
		citeErrs := r.checkCitations(markdown)
		r.runLog.validation(attempt, ruleCounts{
			style: len(styleErrs), facts: len(factErrs), limitations: len(limErrs),
			citations: len(citeErrs), derivations: len(deriveErrs),
			words: validate.WordCount(prose), minWords: style.MinWords, maxWords: style.MaxWords,
		})
		errs = append(append(append(append(append([]string{}, styleErrs...), factErrs...), limErrs...), citeErrs...), deriveErrs...)
		if len(errs) == 0 {
			for _, w := range warnings {
				r.warn("review: " + w)
			}
			return markdown, nil
		}
	}
	r.discardJournal()
	return markdown, fmt.Errorf("article failed the rules after %d retr(y/ies):\n- %s", r.cfg.WriteRetries, strings.Join(errs, "\n- "))
}

// rewrite asks for the failed draft back, revised just enough to clear its
// violations. Without the draft, a stateless engine wrote a new article each
// time and could break a rule the last one passed; the result is checked by
// the same rules either way.
func (r *Runner) rewrite(ctx context.Context, basePrompt, failed, ledger string, errs []string) (string, error) {
	retryPrompt := prompt.Retry(basePrompt, failed, errs)
	res, err := r.generate(ctx, engine.Request{
		Kind:        engine.KindWrite,
		Prompt:      retryPrompt,
		Temperature: writeTemperature,
		NumPredict:  r.writeTokens,
		OnChunk:     func(s string) { r.emit(TokenEvent(s)) },
	})
	if err != nil {
		return "", fmt.Errorf("generation failed: %w", err)
	}
	markdown := r.finalize(res.Text)
	if looksTruncated(res, markdown) {
		markdown = r.continueGeneration(ctx, markdown, ledger)
	}
	return markdown, nil
}

// dedupe repairs what a deterministic edit can settle before spending another
// generation on it. A rewrite is the most expensive call in the run.
func (r *Runner) dedupe(markdown string, style rules.Style) string {
	repaired, removed := repairDuplicatesWithMin(markdown, style.MinWords)
	if removed == 0 || len(validate.ErrorsWithSkeleton(repaired, style, r.cfg.Skeleton)) > len(validate.ErrorsWithSkeleton(markdown, style, r.cfg.Skeleton)) {
		return markdown
	}
	r.log(fmt.Sprintf("removed %d near-duplicate paragraph(s) without regenerating", removed))
	return repaired
}

// splitParagraphs splits paragraphs longer than the skeleton allows at
// their sentence ends: the words are unchanged, and a rewrite to fix the
// paragraphing alone would cost a whole generation.
func (r *Runner) splitParagraphs(markdown string) string {
	split, n := validate.SplitLongParagraphs(markdown, r.cfg.Skeleton.MaxParagraphSentences)
	if n > 0 {
		r.log(fmt.Sprintf("split %d long paragraph(s) at sentence ends", n))
	}
	return split
}

// promptBudget is the range the write prompt asks for. It ends a tenth below
// the hard maximum the validator enforces, because a model aims at the top of
// the range it is given and lands on or just past it: a dense ledger asked for
// up to 3,000 words came back at 3,001 to 3,029 and was rejected, and asked for
// up to 2,700 came back at 2,964. The headroom lets that overshoot pass.
func promptBudget(minWords, maxWords int) (int, int) {
	aim := maxWords - maxWords/10
	if aim < minWords {
		aim = minWords
	}
	return minWords, aim
}
