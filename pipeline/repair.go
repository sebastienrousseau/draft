// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"context"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/sebastienrousseau/draft/claims"
	"github.com/sebastienrousseau/draft/engine"
	"github.com/sebastienrousseau/draft/prompt"
	"github.com/sebastienrousseau/draft/rules"
	"github.com/sebastienrousseau/draft/validate"
)

// repair settles what an edit can before the rules are read, since a rewrite
// is the most expensive call in the run and a small model often returns the
// same fault. Only the headings cost a call, and a short one.
func (r *Runner) repair(ctx context.Context, markdown string, style rules.Style) (string, error) {
	if r.digests() {
		return markdown, nil // laid out by draft, and an edit could only change a quotation
	}
	markdown, cut := validate.DropSubtitle(markdown, r.cfg.Skeleton.MaxTitleChars)
	if cut {
		r.log("cut the title's subtitle, which made it too long")
	}
	if holdsCode(markdown) {
		return r.splitParagraphs(r.dedupe(markdown, style)), nil
	}
	markdown = r.dropOwnCitations(markdown)
	markdown, n := validate.DropRepeatedSentences(markdown)
	if n > 0 {
		r.log(fmt.Sprintf("removed %d sentence(s) an earlier section already states", n))
	}
	markdown = r.dedupe(markdown, style)
	markdown, n = validate.DropEmptyHeadings(markdown)
	if n > 0 {
		r.log(fmt.Sprintf("removed %d heading(s) with no text under them", n))
	}
	markdown, n = validate.DropRepeatedHeadings(markdown)
	if n > 0 {
		r.log(fmt.Sprintf("removed %d heading(s) their section already has", n))
	}
	return r.addSubheadings(ctx, r.splitParagraphs(markdown))
}

// holdsCode says whether an article has a fenced code block. The edits here
// read lines as Markdown, and "## " opens a comment in a shell script, so
// such an article is left to the rules.
func holdsCode(markdown string) bool {
	return strings.Contains(markdown, "\n```") || strings.Contains(markdown, "\n~~~")
}

// ownCitation is one or more numbered citations and the space before them.
// It is narrow, since what it matches is deleted: not the interval [0, 1],
// an index such as x[1], inline code or the text of a link.
var ownCitation = regexp.MustCompile(" \\[[1-9]\\d{0,2}\\](?:,? ?\\[[1-9]\\d{0,2}\\])*([^(\\d`\\[]|$)")

// dropOwnCitations removes numbered citations from an article that was given
// no reference to cite: qwen3.5:4b numbered its claims [1] to [10], which
// point a reader at nothing. One given references is held to them instead
// (see checkCitations).
func (r *Runner) dropOwnCitations(markdown string) string {
	if len(r.citations.given) > 0 {
		return markdown
	}
	n := len(ownCitation.FindAllStringIndex(markdown, -1))
	if n == 0 {
		return markdown
	}
	r.log(fmt.Sprintf("removed %d citation number(s) that name no reference", n))
	return ownCitation.ReplaceAllString(markdown, "$1")
}

const (
	subheadingTokens   = 60
	maxSubheadingWords = 12
)

// addSubheadings heads each passage that runs too long without a heading.
// The passage itself is not touched, and one whose heading is refused is
// left for the rules to report.
func (r *Runner) addSubheadings(ctx context.Context, markdown string) (string, error) {
	gaps := validate.HeadingGaps(markdown, r.cfg.Skeleton.MaxWordsPerHeading)
	added := 0
	// From the last, so the offsets of those before it still hold.
	for _, gap := range slices.Backward(gaps) {
		res, err := r.generate(ctx, engine.Request{
			Kind:        engine.KindWrite,
			Prompt:      prompt.Subheading(gap.Text),
			Temperature: writeTemperature,
			NumPredict:  subheadingTokens,
		})
		if err != nil {
			return markdown, fmt.Errorf("generation failed: %w", err)
		}
		h, ok := r.subheading(r.finalize(res.Text), gap.Text)
		if !ok {
			continue
		}
		headed := markdown[:gap.At] + "### " + h + "\n\n" + markdown[gap.At:]
		if _, again := validate.DropRepeatedHeadings(headed); again == 0 {
			markdown = headed
			added++
		}
	}
	if added > 0 {
		r.log(fmt.Sprintf("added %d subheading(s) to long sections", added))
	}
	return markdown, nil
}

// subheading is the heading in a model's answer, and whether it is fit to
// use: one short line that states no figure its passage does not.
func (r *Runner) subheading(answer, passage string) (string, bool) {
	line, _, _ := strings.Cut(strings.TrimSpace(answer), "\n")
	h := strings.Trim(line, "#*_\"“”'. \t")
	words := len(strings.Fields(h))
	if words < 2 || words > maxSubheadingWords || strings.HasSuffix(h, ":") || !r.onlyArticle(h) {
		return "", false
	}
	stated := claims.Numbers(passage)
	for n := range claims.Numbers(h) {
		if !stated[n] {
			return "", false
		}
	}
	return h, true
}
