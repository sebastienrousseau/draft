// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"github.com/sebastienrousseau/draft/claims"
	"github.com/sebastienrousseau/draft/config"
	"github.com/sebastienrousseau/draft/engine"
	"github.com/sebastienrousseau/draft/prompt"
	"github.com/sebastienrousseau/draft/validate"
)

// headingFor is a heading for one finding, or "".
func (r *Runner) headingFor(ctx context.Context, p restated, records []claims.Record, fits func(string) bool) (string, error) {
	if r.writerName() == config.EngineRules {
		return phraseOf(quoteOf(p.rec), records, fits), nil
	}
	return r.headingOver(ctx, quoteOf(p.rec), p.line, fits)
}

// headingOver is a cross-head for quote, or its topic when no cross-head
// keeps to it or to line, which says the same, or "".
func (r *Runner) headingOver(ctx context.Context, quote, line string, fits func(string) bool) (string, error) {
	h, err := r.nameOf(ctx, prompt.CrossHead(quote), quote, line, fits)
	if err != nil || h != "" {
		return h, err
	}
	res, err := r.generate(ctx, engine.Request{
		Kind: engine.KindWrite, Prompt: prompt.Topic(quote),
		Temperature: writeTemperature, NumPredict: subheadingTokens,
	})
	if err != nil {
		return "", fmt.Errorf("generation failed: %w", err)
	}
	for _, topic := range validate.TopicsIn(r.finalize(res.Text), quote) {
		if fits(topic) {
			return capitalised(topic), nil
		}
	}
	r.log(fmt.Sprintf("a topic is not a phrase of its quotation: %q", clipText(strings.TrimSpace(res.Text), 100)))
	return "", nil
}

// asAuthor is a heading in the source's own voice: "We did not complete".
var asAuthor = regexp.MustCompile(`(?i)\b(?:we|our|us)\b`)

// punctuated is a mark a cross-head does without.
var punctuated = regexp.MustCompile(`[^\p{L}\p{N} %'’/.-]|\. `)

// plainHeading reports a heading without a mark it does not need.
func plainHeading(h string) bool {
	return !punctuated.MatchString(cutName.ReplaceAllString(h, "$1")) && !cutShort.MatchString(h)
}

// cutShort ends on a name's first letter or a symbol: "Clinical E.",
// "Unadjusted p" (PMC13710198 and PMC13901081, 2027-01-01).
var cutShort = regexp.MustCompile(`\s(?:\p{L}\.|\p{Ll})$`)

// cutName is a name cut to a letter or a word, whose stop ends no sentence:
// "E. coli", "Porites cf. lobata".
var cutName = regexp.MustCompile(`\b(?:\p{Lu}|cf|spp?|subsp|var)\. (\p{Ll})`)

// fitsTitle reports a headline within the skeleton's limit.
func (r *Runner) fitsTitle(h string) bool {
	limit := r.cfg.Skeleton.MaxTitleChars
	return limit == 0 || len([]rune(h)) <= limit
}

// nameOf is the title or heading for passage that ask gets from the model, or
// "" when no answer fits and keeps to it, or to orIn, which says the same.
func (r *Runner) nameOf(ctx context.Context, ask, passage, orIn string, fits func(string) bool) (string, error) {
	for range answerTries {
		res, err := r.generate(ctx, engine.Request{
			Kind: engine.KindWrite, Prompt: ask,
			Temperature: writeTemperature, NumPredict: subheadingTokens,
		})
		if err != nil {
			return "", fmt.Errorf("generation failed: %w", err)
		}
		h, ok := r.subheading(r.finalize(res.Text), passage+" "+orIn)
		if ok && (validate.KeepsToPassage(h, passage) || validate.KeepsToPassage(h, orIn)) && !asAuthor.MatchString(h) && !unsetChange(h) && fits(h) {
			return capitalised(h), nil
		}
		r.log(fmt.Sprintf("a heading does not keep to its quotation: %q", clipText(strings.TrimSpace(res.Text), 100)))
	}
	return "", nil
}
