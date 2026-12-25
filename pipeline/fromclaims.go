// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"context"
	"fmt"
	"html"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/sebastienrousseau/draft/claims"
	"github.com/sebastienrousseau/draft/engine"
	"github.com/sebastienrousseau/draft/prompt"
	"github.com/sebastienrousseau/draft/refs"
	"github.com/sebastienrousseau/draft/validate"
)

// An article built from its claims (D20, DRAFT_WRITE_MODE=claims). Three
// rounds of four papers on 2026-12-25 found that a 4B model's false
// statements are in the sentences it writes to link the claims, and that no
// rule tells those from true ones. So here the model writes no sentence:
// every one is a verified claim, set in the source's order, and the model is
// asked only which claims matter most and for the title and headings, whose
// words must come from the claims below them.
//
// The price is that a claim keeps close to its quote: in the first trial 107
// of 133 longer sentences held twelve words in a row of the source's, against
// 65 of 448 where the model wrote. So the run warns that the text is not the
// user's to publish as it stands.
//
// It reads as a list of findings rather than an essay, and is shorter: the
// house word floor applies, not the one the number of claims would set.

const (
	// minBuiltClaims is the fewest claims that make an article this way.
	minBuiltClaims = 12
	// leadClaims is how many claims the opening states: one as the thesis,
	// two as the TL;DR, three takeaways and three in the summary.
	leadClaims = 9
	// claimsPerParagraph keeps a paragraph within Reader View's limit.
	claimsPerParagraph = 3
	// headingTries is how often the model is asked for one heading.
	headingTries = 2
	// maxShared is how much of its words two claims may share before the
	// second says the first again.
	maxShared = 0.6
	// The length, in words, of a claim that reads as a sentence.
	minClaimWords, maxClaimWords = 6, 45
)

// builtFromClaims says whether this run builds its article from the claims.
func (r *Runner) builtFromClaims() bool {
	return r.cfg.WriteMode == "claims" && len(r.cfg.Skeleton.RequiredHeadings) == 0
}

// needsContext is a claim that reads as nothing on its own: it opens on a
// word for something said before it, speaks as the source's authors, or
// points at a part of the source the reader does not have. One that opens on
// "-ing" is as often half a sentence as a whole one. It is wide, because a
// paper gives five times the claims an article has room for.
var needsContext = regexp.MustCompile(`(?i)^(?:this|that|these|those|it|its|they|their|such|here|but|yet|so|however|also|then|both|he|she|among them|in this|the answer|\w+ing)\b|\b(?:therefore|thus|hence|instead|the former|the latter|the following|this|these|those)\b|\b(?:and|or) that\b|\b(?:we|our|ours|us|i|my)\b|\b(?:section|figure|fig\.|table|appendix|equation|algorithm|line) ?\(?(?:\d|[A-Z]\b)|\b(?:above|below)[.,]?$|\bas follows\b`)

// standsAlone reports that a claim can be printed as a sentence.
func standsAlone(rec claims.Record) bool {
	n := len(strings.Fields(rec.Claim))
	return rec.Kind == "" && n >= minClaimWords && n <= maxClaimWords && !needsContext.MatchString(rec.Claim)
}

// saysAgain reports two claims that share most of their words: a paper gives
// its main result in the abstract, the introduction and the conclusion. One
// with a figure the other lacks says something else: "97 of 119 servers" and
// "115 of 119 servers" are two results.
func saysAgain(a, b claims.Record) bool {
	theirs := claims.Numbers(b.Claim)
	for n := range claims.Numbers(a.Claim) {
		if !theirs[n] {
			return false
		}
	}
	in, shared := map[string]bool{}, 0
	for _, w := range strings.Fields(strings.ToLower(b.Claim)) {
		in[strings.Trim(w, ".,;:()")] = true
	}
	words := strings.Fields(strings.ToLower(a.Claim))
	for _, w := range words {
		if in[strings.Trim(w, ".,;:()")] {
			shared++
		}
	}
	return float64(shared) > maxShared*float64(min(len(words), len(in)))
}

// buildable is the claims an article can be built from, or an error when
// they are too few to be one.
func (r *Runner) buildable(records []claims.Record) ([]claims.Record, error) {
	if !r.builtFromClaims() {
		return records, nil
	}
	var kept []claims.Record
	for _, rec := range records {
		if standsAlone(rec) && !slices.ContainsFunc(kept, func(k claims.Record) bool { return saysAgain(rec, k) }) {
			kept = append(kept, rec)
		}
	}
	r.log(fmt.Sprintf("%d of %d claim(s) can stand as a sentence of their own", len(kept), len(records)))
	if len(kept) < minBuiltClaims {
		return nil, fmt.Errorf("only %d claim(s) can stand as a sentence of their own; an article built from claims needs %d", len(kept), minBuiltClaims)
	}
	return kept, nil
}

// buildFromClaims is the article made of records, which buildable passed.
func (r *Runner) buildFromClaims(ctx context.Context, records []claims.Record) (string, error) {
	shown := writerLedger(records)
	r.referencesBlock(shown) // records what the article may cite
	lead, err := r.pickClaims(ctx, shown)
	if err != nil {
		return "", err
	}
	title, err := r.nameOf(ctx, plainClaims(lead), r.cfg.Skeleton.MaxTitleChars, "What the Source Reports")
	if err != nil {
		return "", err
	}
	parts := []string{r.builtOpening(title, lead)}
	for i, group := range sectionGroups(shown) {
		heading, err := r.nameOf(ctx, plainClaims(group), 0, fmt.Sprintf("Findings, part %d", i+1))
		if err != nil {
			return "", err
		}
		parts = append(parts, "## "+heading)
		n := (len(group) + claimsPerParagraph - 1) / claimsPerParagraph
		for p := range n {
			parts = append(parts, sentences(group[p*len(group)/n:(p+1)*len(group)/n]))
		}
	}
	r.warn("most sentences here are close to the source's own words, since each is a claim taken from it: quote or reword them before you publish")
	return r.finalize(strings.Join(parts, "\n\n")), nil
}

// sentence is a claim as the article prints it: without the source's own
// citation markers, closed, and with the references its quote cites.
func sentence(rec claims.Record) string {
	s := strings.TrimRight(refs.StripMarkers(bracketedWork.ReplaceAllString(rec.Claim, "")), " .")
	s = strayComma.ReplaceAllString(s, ",")
	for _, id := range strings.Fields(rec.Cites) {
		s += " [" + id + "]"
	}
	return s + "."
}

var (
	// bracketedWork is an author-year citation in square brackets, which
	// refs reads as a label and leaves.
	bracketedWork = regexp.MustCompile(` ?\[[^\[\]]*\b(?:19|20)\d{2}[a-z]?\]`)
	// strayComma is what a citation marker taken from a list leaves.
	strayComma = regexp.MustCompile(`,(?: ?,)+`)
)

func sentences(records []claims.Record) string {
	out := make([]string, len(records))
	for i, rec := range records {
		out[i] = sentence(rec)
	}
	return strings.Join(out, " ")
}

// plainClaims is records' sentences as the model and the checks on its
// answers read them, without citations.
func plainClaims(records []claims.Record) string { return stripCitations(sentences(records)) }

// builtOpening is the article's opening, in the skeleton's shape. lead holds
// leadClaims claims.
func (r *Runner) builtOpening(title string, lead []claims.Record) string {
	parts := []string{"# " + title, "**" + sentence(lead[0]) + "**"}
	if r.cfg.Skeleton.PostLead {
		var b strings.Builder
		b.WriteString("<!-- lead-start -->\n<aside class=\"post-lead\" aria-label=\"Article summary\">\n<p class=\"post-lead-tldr\"><strong>TL;DR.</strong> ")
		b.WriteString(html.EscapeString(sentences(lead[1:3])))
		b.WriteString("</p>\n<p class=\"post-lead-heading\"><strong>Key takeaways</strong></p>\n<ul class=\"post-lead-takeaways\">\n")
		for _, rec := range lead[3:6] {
			b.WriteString("  <li>" + html.EscapeString(sentence(rec)) + "</li>\n")
		}
		b.WriteString("</ul>\n</aside>\n<!-- lead-end -->")
		parts = append(parts, b.String())
	}
	if r.cfg.Skeleton.ExecutiveSummary {
		parts = append(parts, "> **Executive Summary**\n>\n> - "+sentence(lead[6])+"\n> - "+sentence(lead[7])+"\n> - "+sentence(lead[8]))
	}
	return strings.Join(parts, "\n\n")
}

var wholeNumber = regexp.MustCompile(`\d+`)

// pickClaims is the claims the opening states: those the model names by
// number, most important first, then results, then whatever is left. An
// answer can choose badly here but cannot state anything.
func (r *Runner) pickClaims(ctx context.Context, shown []claims.Record) ([]claims.Record, error) {
	var list strings.Builder
	for i, rec := range shown {
		fmt.Fprintf(&list, "%d. %s\n", i+1, stripCitations(sentence(rec)))
	}
	res, err := r.generate(ctx, engine.Request{
		Kind: engine.KindWrite, Prompt: prompt.PickClaims(list.String(), leadClaims),
		Temperature: writeTemperature, NumPredict: subheadingTokens,
	})
	if err != nil {
		return nil, fmt.Errorf("generation failed: %w", err)
	}
	order := numbered(res.Text, len(shown))
	r.log(fmt.Sprintf("the model picked %d claim(s) to lead with", len(order)))
	for i, rec := range shown {
		if rec.Type == "result" {
			order = append(order, i)
		}
	}
	for i := range shown {
		order = append(order, i)
	}
	var lead []claims.Record
	for _, i := range order {
		if len(lead) < leadClaims && !slices.Contains(lead, shown[i]) {
			lead = append(lead, shown[i])
		}
	}
	return lead, nil
}

// numbered is the places in a list of n that answer names, counted from 0,
// in its order.
func numbered(answer string, n int) []int {
	var out []int
	for _, m := range wholeNumber.FindAllString(answer, -1) {
		if at, err := strconv.Atoi(m); err == nil && at >= 1 && at <= n {
			out = append(out, at-1)
		}
	}
	return out
}

// nameOf is a title or heading for passage from the model, or fallback when
// no answer keeps to the passage. maxChars bounds it; 0 sets no bound.
func (r *Runner) nameOf(ctx context.Context, passage string, maxChars int, fallback string) (string, error) {
	for range headingTries {
		res, err := r.generate(ctx, engine.Request{
			Kind: engine.KindWrite, Prompt: prompt.Subheading(passage),
			Temperature: writeTemperature, NumPredict: subheadingTokens,
		})
		if err != nil {
			return "", fmt.Errorf("generation failed: %w", err)
		}
		h, ok := r.subheading(r.finalize(res.Text), passage)
		if ok && validate.KeepsToPassage(h, passage) && (maxChars == 0 || len([]rune(h)) <= maxChars) {
			return strings.ToUpper(h[:1]) + h[1:], nil
		}
	}
	r.log("no heading kept to its claims' own words; using a plain one")
	return fallback, nil
}
