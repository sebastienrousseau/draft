// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"context"
	"fmt"
	"strings"

	"github.com/sebastienrousseau/draft/claims"
	"github.com/sebastienrousseau/draft/config"
	"github.com/sebastienrousseau/draft/engine"
	"github.com/sebastienrousseau/draft/prompt"
	"github.com/sebastienrousseau/draft/rules"
	"github.com/sebastienrousseau/draft/validate"
)

// Sectioned writing (plan item P1.51). Asked for a whole article, a 4B local
// model overshot the word band on every 2026-12-21 draft, and a revise-the-
// draft retry cut one word or none. Here the writer's claims, in source
// order, are split into a few groups; each becomes one "## " section written
// in its own call to a short budget and shortened alone if it runs over;
// the opening (title, thesis, lead aside, Executive Summary) is written last
// from the sections' leads and the claims they rest on. The joined article then goes through the same
// validation and retries as a whole-article draft, so no rule is relaxed.
//
// Consecutive claims form a section because a source's own order keeps
// related claims together; an outline call was planned instead, but it is
// one more answer a small model can get wrong, so it waits on a measurement
// that shows it is needed.

const (
	// claimsPerSection sets how many sections a ledger makes, within
	// minSections and maxSections.
	claimsPerSection = 6
	minSections      = 3
	maxSections      = 5
	// openingShare is the part of the word budget the opening gets, within
	// minOpeningWords and maxOpeningWords.
	openingShare    = 6
	minOpeningWords = 120
	maxOpeningWords = 350
)

// sectioned says whether this run writes by section: as DRAFT_WRITE_MODE
// says, when --profile tight writes an article, else when the writer is local
// (Ollama or api:local). A skeleton that names its required headings is
// written whole, since sections choose their own headings.
func (r *Runner) sectioned() bool {
	if len(r.cfg.Skeleton.RequiredHeadings) > 0 {
		return false
	}
	switch r.cfg.WriteMode {
	case "sections":
		return true
	case "whole":
		return false
	}
	if r.tightArticles() {
		return true
	}
	e := r.chainFor(engine.KindWrite).active()
	return e != nil && localEngine(e.Name())
}

// localEngine reports an engine that runs its model on this machine.
func localEngine(name string) bool {
	return name == config.EngineOllama || name == config.EngineLocal || name == config.EngineRules
}

// sectionGroups splits the claims, in order, into consecutive groups of
// near-equal size, capped so each section gets at least ~300 words of budget.
func sectionGroups(records []claims.Record) [][]claims.Record {
	return sectionGroupsFor(records, 0)
}

func sectionGroupsFor(records []claims.Record, maxWords int) [][]claims.Record {
	n := min(max(len(records)/claimsPerSection, minSections), maxSections, len(records))
	if maxWords > 0 {
		n = min(n, max(2, maxWords/250))
	}
	groups := make([][]claims.Record, 0, n)
	for i := range n {
		groups = append(groups, records[i*len(records)/n:(i+1)*len(records)/n])
	}
	return groups
}

// openingWords is the opening's part of an article of maxWords.
func openingWords(maxWords int) int {
	return min(max(maxWords/openingShare, minOpeningWords), maxOpeningWords)
}

// writeSections writes the article section by section within maxWords,
// the prompt's aim, then its opening.
func (r *Runner) writeSections(ctx context.Context, records []claims.Record, templates string, style rules.Style, maxWords int) (string, error) {
	shown := writerLedger(records)
	groups := sectionGroupsFor(shown, maxWords)
	if r.tightArticles() {
		groups = tightSectionGroups(shown)
	}
	opening := openingWords(maxWords)
	body := maxWords - opening
	r.log(fmt.Sprintf("writing %d section(s) within %d words, then a %d-word opening", len(groups), body, opening))
	parts := make([]string, 0, len(groups))
	for i, g := range groups {
		budget := body * len(g) / len(shown)
		ledger := r.promptLedger(g) + r.referencesBlock(g)
		sectionPrompt := prompt.SectionWriting(templates, ledger, style, r.cfg.Skeleton, budget, i == len(groups)-1)
		r.instructions += prompt.Instructions(sectionPrompt)
		text, err := r.writeSection(ctx, sectionPrompt, ledger, budget)
		if err != nil {
			return "", err
		}
		parts = append(parts, text)
	}
	ledger := r.openingLedger(parts, groups, shown)
	openingPrompt := prompt.Opening(templates, ledger, sectionLeads(parts), style, r.cfg.Skeleton, opening)
	r.instructions += prompt.Instructions(openingPrompt)
	head, err := r.writePart(ctx, openingPrompt, opening)
	if err != nil {
		return "", err
	}
	// The sections are written: any the opening goes on to are second ones.
	return splitParts(head)[0] + "\n\n" + strings.Join(parts, "\n\n"), nil
}

// writeSection writes one section and, when it runs over budget, asks once
// for it shortened, keeping the shorter of the two.
func (r *Runner) writeSection(ctx context.Context, sectionPrompt, ledger string, budget int) (string, error) {
	text, err := r.writePart(ctx, sectionPrompt, budget)
	text = r.firstSection(text)
	if err != nil || validate.WordCount(text) <= budget {
		return text, err
	}
	r.log(fmt.Sprintf("section ran to %d words against %d; shortening it", validate.WordCount(text), budget))
	short, err := r.writePart(ctx, prompt.ShortenSection(text, ledger, budget), budget)
	short = r.firstSection(short)
	if err != nil {
		return "", err
	}
	if n := validate.WordCount(short); n > 0 && n < validate.WordCount(text) && r.onlyArticle(short) {
		return short, nil
	}
	return text, nil
}

// firstSection is a section call's answer up to its second "## " heading.
// Every section of one answer is made from the same claims: that is how the
// s41598-026-81521-x articles of 2026-12-25 told three results in three
// sections each. A part left short is lengthened by its own retry.
func (r *Runner) firstSection(text string) string {
	parts := splitParts(text)
	if len(parts) == 1 || !strings.HasPrefix(text, "## ") || holdsCode(text) {
		return text
	}
	r.log(fmt.Sprintf("kept the first of %d sections, all written from the same claims", len(parts)))
	return parts[0]
}

// onlyArticle reports whether text is free of the model's working notes and
// of anything copied from the prompt.
func (r *Runner) onlyArticle(text string) bool {
	return validate.WorkingNote(text) == "" && validate.PromptEcho(text) == "" && validate.CopiedSentence(text, r.instructions) == ""
}

// writePart writes one part and, when the answer holds more than article,
// throws it away and asks once more. What comes back then is judged by the
// article's rules like any other text.
func (r *Runner) writePart(ctx context.Context, partPrompt string, words int) (string, error) {
	text, err := r.answerPart(ctx, partPrompt, words)
	if err != nil || r.onlyArticle(text) {
		return text, err
	}
	r.log("the answer held notes or text copied from the prompt; writing it again")
	return r.answerPart(ctx, prompt.Afresh(partPrompt), words)
}

// answerPart makes one writing call sized to words, and trims a part that
// stopped mid-sentence back to its last full one.
func (r *Runner) answerPart(ctx context.Context, partPrompt string, words int) (string, error) {
	res, err := r.generate(ctx, engine.Request{
		Kind:        engine.KindWrite,
		Prompt:      partPrompt,
		Temperature: writeTemperature,
		NumPredict:  writeTokenLimit(words, r.cfg.PredictLength),
		OnChunk:     func(s string) { r.emit(TokenEvent(s)) },
	})
	if err != nil {
		return "", fmt.Errorf("generation failed: %w", err)
	}
	text := strings.TrimSpace(r.finalize(res.Text))
	if looksTruncated(res, text) {
		if trimmed := trimToLastSentence(text); trimmed != "" {
			text = trimmed
		}
	}
	return text, nil
}
