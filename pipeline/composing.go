// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/sebastienrousseau/draft/claims"
	"github.com/sebastienrousseau/draft/engine"
	"github.com/sebastienrousseau/draft/prompt"
	"github.com/sebastienrousseau/draft/provenance"
	"github.com/sebastienrousseau/draft/rules"
	"github.com/sebastienrousseau/draft/skeleton"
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
	if r.digests() {
		minWords, maxWords = r.cfg.Style.MinWords, r.cfg.Style.MaxWords
	} else if r.sectioned() {
		minWords, maxWords = thinSourceBudget(r.sourceWords, minWords, maxWords)
	}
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
	if !r.sectioned() {
		// A model that writes the article in one go ends a little under what
		// it is asked for: seven of nine articles by claude had to be
		// written again for length alone, two of them in vain.
		aimed.MinWords = middleOf(minWords, maxWords)
	}
	// The whole-article prompt is also what a retry revises against, so it
	// is built either way.
	writePrompt = prompt.WritingWithSkeleton(templates, ledger, aimed, r.cfg.Skeleton)
	r.instructions = prompt.Instructions(writePrompt)
	switch {
	case r.digests():
		markdown, err = r.writeDigest(ctx, records)
	case r.sectioned():
		markdown, err = r.writeSections(ctx, records, templates, aimed, aimed.MaxWords)
	default:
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

// thinSourceBudget prevents sectioned local runs from demanding a 2,250-word
// article when the source texts themselves hold far fewer words (finding F90:
// two short sources totalling 503 words extracted 39 claims and forced a 4B
// model to pad 64 ungrounded sentences). Full-length papers (sourceWords >=
// minWords) and standalone compose calls (sourceWords == 0) keep the band.
func thinSourceBudget(sourceWords, minWords, maxWords int) (int, int) {
	if sourceWords <= 0 || sourceWords >= minWords {
		return minWords, maxWords
	}
	capWords := max(650, sourceWords*2)
	if capWords >= maxWords {
		return minWords, maxWords
	}
	return min(minWords, capWords*3/4), capWords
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
	return strings.TrimSpace(text) != "" && !validate.EndsWhole(text)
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
		if validate.EndsWhole(partial) {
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
		if strings.TrimSpace(cont) == "" || validate.WorkingNote(cont) != "" {
			break
		}
		partial = strings.TrimRight(partial, " \t\r\n") + " " + strings.TrimLeft(cont, " \t\r\n")
		if !res.Truncated {
			return partial
		}
	}
	if !validate.EndsWhole(partial) {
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
	retries := r.cfg.WriteRetries
	if r.digests() {
		retries = 0 // a retry has the model write the article, quotations and all
	}
	for attempt := range retries + 1 {
		if attempt > 0 {
			// One line per rule, so a run that needed retries says why.
			r.warnEach(fmt.Sprintf("write retry %d: ", attempt), errs)
			next, err := r.retry(ctx, basePrompt, failed, ledger, errs, records, style)
			if err != nil {
				return markdown, err
			}
			markdown = next
		}
		repaired, err := r.repair(ctx, markdown, style)
		if err != nil {
			return markdown, err
		}
		markdown = repaired
		// The draft as the model wrote it, derive markers and all, is what a
		// retry revises: resolved, its markers would come back as bare numbers.
		failed = markdown
		found := r.inspect(markdown, records, style, r.cfg.Skeleton)
		markdown = found.markdown
		limErrs, limWarnings := r.limitations(found.prose, records)
		warnings := slices.Concat(found.warnings, limWarnings)
		r.runLog.validation(attempt, ruleCounts{
			style: len(found.style), facts: len(found.facts), limitations: len(limErrs),
			citations: len(found.citations), derivations: len(found.derivations),
			words: validate.WordCount(found.prose), minWords: style.MinWords, maxWords: style.MaxWords,
		})
		errs = append(found.errors(), limErrs...)
		if len(errs) == 0 {
			r.warnEach("review: ", warnings)
			return markdown, nil
		}
	}
	r.discardJournal()
	return markdown, fmt.Errorf("article failed the rules after %d retr(y/ies):\n- %s", retries, strings.Join(errs, "\n- "))
}

// limitations is what is wrong with how prose carries its source's limits. A
// digest without one is warned of and saved: it tries one early, but no
// restatement of it may have kept to its sentence.
func (r *Runner) limitations(prose string, records []claims.Record) (errs, warnings []string) {
	errs, warnings = validate.LimitationRetention(prose, writerLedger(records))
	if r.digests() {
		return nil, errs
	}
	return errs, warnings
}

func (r *Runner) warnEach(prefix string, messages []string) {
	for _, m := range messages {
		r.warn(prefix + m)
	}
}

// findings is what the rules say about an article, or one part of it.
type findings struct {
	// markdown is the text with its derivations resolved, and prose that
	// text as the checks read it: without citation or derive markers, whose
	// hex digits would read as numbers no claim states.
	markdown, prose                      string
	style, facts, citations, derivations []string
	warnings                             []string
}

func (f findings) errors() []string {
	return slices.Concat(f.style, f.facts, f.citations, f.derivations)
}

// inspect resolves markdown's derivations and checks it by every rule that
// can be read off one part of an article as well as a whole one.
func (r *Runner) inspect(markdown string, records []claims.Record, style rules.Style, sk skeleton.Skeleton) findings {
	f := r.resolved(markdown, records)
	r.examine(&f, records, style, sk)
	return f
}

// resolved is markdown with its derivations computed, before any check.
func (r *Runner) resolved(markdown string, records []claims.Record) findings {
	var f findings
	f.markdown, r.derived, f.derivations = resolveDerivations(markdown, values(writerLedger(records)))
	f.prose = stripDerivations(stripCitations(f.markdown))
	return f
}

// examine checks a resolved article, whose computed numbers are r.derived.
func (r *Runner) examine(f *findings, records []claims.Record, style rules.Style, sk skeleton.Skeleton) {
	f.style = validate.ErrorsWithSkeleton(f.prose, style, sk)
	if s := validate.CopiedSentence(f.prose, r.instructions); s != "" {
		f.style = append(f.style, fmt.Sprintf("repeats its instructions (%q); write only the article", s))
	}
	stated := f.prose
	if sk.Digest {
		stated = strings.Join(provenance.Sentences(f.prose), "\n\n") // not its dates and page numbers
	}
	f.facts, f.warnings = validate.FaithfulnessWithOptions(stated, records, r.validateOptions())
	f.citations = r.checkCitations(f.markdown)
}

// retry has the failed draft revised: by part when it was written by
// section, so no call is longer than the ones that wrote it, else whole.
func (r *Runner) retry(ctx context.Context, basePrompt, failed, ledger string, errs []string, records []claims.Record, style rules.Style) (string, error) {
	if r.sectioned() {
		if parts := splitParts(failed); len(parts) > 1 {
			return r.reviseParts(ctx, parts, records, style, errs)
		}
	}
	return r.rewrite(ctx, basePrompt, failed, ledger, append(errs, lengthGoal(failed, style)...))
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

// middleOf is the length to aim for: the middle of the range a prompt asks for.
func middleOf(minWords, maxWords int) int {
	low, high := promptBudget(minWords, maxWords)
	return (low + high) / 2
}

// lengthGoal tells the writer how long to make a draft that is outside its
// range. The rule it broke names the least that is missing, and a draft with
// only that added is mostly still short.
func lengthGoal(draft string, style rules.Style) []string {
	words, aim := validate.WordCount(draft), middleOf(style.MinWords, style.MaxWords)
	switch {
	case words < style.MinWords:
		return []string{fmt.Sprintf("make the article about %d words long: add about %d, from claims it does not tell yet, never by padding or repeating", aim, aim-words)}
	case words > style.MaxWords:
		return []string{fmt.Sprintf("make the article about %d words long: cut about %d", aim, words-aim)}
	}
	return nil
}
