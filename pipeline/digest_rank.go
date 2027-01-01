// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"cmp"
	"context"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/sebastienrousseau/draft/claims"
	"github.com/sebastienrousseau/draft/config"
	"github.com/sebastienrousseau/draft/engine"
	"github.com/sebastienrousseau/draft/prompt"
)

// shownToPick is how many claims the model picks the findings from. Given
// all hundred of RFC 9958's, qwen3.5:4b led on who funds quantum computing
// and never came to which algorithms it breaks (2026-12-26).
const shownToPick = 24

var (
	// concludes is how a source words what it found or what follows from it.
	concludes = regexp.MustCompile(`(?i)\b(?:we (?:find|found|show|conclude|demonstrate|observe|identif\w+)|results? (?:show|indicate|suggest)|overall|in (?:conclusion|summary)|outperform\w*|achieve[ds]?|attain\w*|obsolete|exhibit\w*|break|broken?|vulnerab\w+|replace\w*|cannot|must)\b`)
	// prepares is how it words its means, its terms and its examples.
	prepares = regexp.MustCompile(`(?i)\b(?:we (?:used?|describe|adopt|consider|assume|introduce|include)|for (?:example|instance)|refers? to|is (?:called|defined|used)|this document|license)\b`)
	// exact is a figure too particular for two findings to share by chance.
	// "119" is not: "97 of 119 servers" and "115 of 119 servers" are two.
	exact = regexp.MustCompile(`\d+[.,]\d+`)
	// limitationCue marks a sentence that states a boundary or caveat in its
	// own words even when Type was labelled "result" or "method" (F106).
	limitationCue = regexp.MustCompile(`(?i)\b(?:limitation|drawback|caveat|restricted to|does not general\w+|future work)\b`)
	headlineFigRe = regexp.MustCompile(`\b(?:\d{1,3}(?:,\d{3})+|\d{2,}(?:\.\d+)?|\d+\.\d+)\b`)
	// howSure is a figure that says how sure a finding is, not what it is: a
	// "95% confidence interval" is in every section of some papers (F144).
	howSure      = regexp.MustCompile(`(?i)\b\d+(?:\.\d+)?\s?%\s*(?:confidence|credible|prediction|CIs?\b)|\bconfidence (?:level|interval)s? (?:of|at) \d+(?:\.\d+)?\s?%|\bp\s?[<=≤]\s?0?\.\d+`)
	headlineYrRe = regexp.MustCompile(`^(?:19|20)\d\d$`)
)

// weightOf is how likely a claim is to be what its source is about, read off
// its wording and whether it is in the opening section.
func weightOf(rec claims.Record, opening bool) int {
	w := 0
	if opening {
		w += 2
	}
	if concludes.MatchString(rec.SourceQuote) {
		w += 2
	}
	if prepares.MatchString(rec.SourceQuote) {
		w -= 2
	}
	if figure.MatchString(rec.SourceQuote) {
		w++
	}
	if rec.Type == "result" || rec.Type == "limitation" {
		w++
	}
	if limitationCue.MatchString(rec.SourceQuote) {
		w++
	}
	return w
}

// central is records with the weightiest first, and those of one weight in
// the source's order. Figures repeated across three or more sections of the
// same source receive a headline boost (F106).
func central(records []claims.Record) []claims.Record {
	opening := map[string]string{} // by source, the section its first claim is in
	headlines := headlineFiguresBySource(records)
	weight := map[claims.Record]int{}
	for _, rec := range records {
		src := sourceOf(rec.Section)
		if _, ok := opening[src]; !ok {
			opening[src] = rec.Section
		}
		w := weightOf(rec, rec.Section == opening[src])
		if hasHeadlineFigure(rec.SourceQuote, headlines[src]) {
			w += 2
		}
		weight[rec] = w
	}
	out := slices.Clone(records)
	slices.SortStableFunc(out, func(a, b claims.Record) int { return cmp.Compare(weight[b], weight[a]) })
	return out
}

func headlineFiguresBySource(records []claims.Record) map[string]map[string]bool {
	secBySrcFig := map[string]map[string]map[string]bool{}
	for _, rec := range records {
		if rec.Kind == "" {
			recordQuoteFigures(secBySrcFig, rec)
		}
	}
	return frequentSourceFigures(secBySrcFig, 3)
}

func recordQuoteFigures(into map[string]map[string]map[string]bool, rec claims.Record) {
	src := sourceOf(rec.Section)
	if into[src] == nil {
		into[src] = map[string]map[string]bool{}
	}
	for _, f := range headlineFigures(rec.SourceQuote) {
		if into[src][f] == nil {
			into[src][f] = map[string]bool{}
		}
		into[src][f][rec.Section] = true
	}
}

func frequentSourceFigures(secBySrcFig map[string]map[string]map[string]bool, minSecs int) map[string]map[string]bool {
	out := map[string]map[string]bool{}
	for src, figs := range secBySrcFig {
		for f, secs := range figs {
			if len(secs) >= minSecs {
				if out[src] == nil {
					out[src] = map[string]bool{}
				}
				out[src][f] = true
			}
		}
	}
	return out
}

func hasHeadlineFigure(quote string, headlines map[string]bool) bool {
	return slices.ContainsFunc(headlineFigures(quote), func(f string) bool { return headlines[f] })
}

// headlineFigures are the figures in a quote that could be its finding, with
// no commas: not a year, nor how sure the finding is.
func headlineFigures(quote string) []string {
	var out []string
	for _, raw := range headlineFigRe.FindAllString(howSure.ReplaceAllString(quote, " "), -1) {
		if f := strings.ReplaceAll(raw, ",", ""); !headlineYrRe.MatchString(f) {
			out = append(out, f)
		}
	}
	return out
}

// toPickFrom is the weightiest of order, as many from each source.
func toPickFrom(order []claims.Record) []claims.Record {
	each := max(minFindings, shownToPick/max(1, len(claims.Sources(order))))
	taken := map[string]int{}
	var out []claims.Record
	for _, rec := range order {
		if src := sourceOf(rec.Section); taken[src] < each {
			taken[src]++
			out = append(out, rec)
		}
	}
	return out
}

// sameFigure reports two claims that give one exact figure: the abstract and
// the evaluation both say "1.027 s", in words too different for saysAgain.
func sameFigure(a, b claims.Record) bool {
	theirs := exact.FindAllString(b.SourceQuote, -1)
	return slices.ContainsFunc(exact.FindAllString(a.SourceQuote, -1), func(f string) bool { return slices.Contains(theirs, f) })
}

// rankClaims is records with those a digest should try first at the front:
// those the model names by number among the weightiest, then the rest by
// weight. An answer can choose badly here but cannot state anything.
func (r *Runner) rankClaims(ctx context.Context, records []claims.Record) ([]claims.Record, error) {
	order := central(records)
	if r.writerName() == config.EngineRules {
		return r.byTitle(order), nil
	}
	shown := toPickFrom(order)
	var list strings.Builder
	for i, rec := range shown {
		fmt.Fprintf(&list, "%d. %s\n", i+1, quoteOf(rec))
	}
	res, err := r.generate(ctx, engine.Request{
		Kind: engine.KindWrite, Prompt: prompt.PickClaims(list.String(), maxFindings),
		Temperature: writeTemperature, NumPredict: subheadingTokens,
	})
	if err != nil {
		return nil, fmt.Errorf("generation failed: %w", err)
	}
	picked := numbered(res.Text, len(shown))
	r.log(fmt.Sprintf("the model picked %d finding(s)", len(picked)))
	var out []claims.Record
	for _, i := range picked {
		if !slices.Contains(out, shown[i]) {
			out = append(out, shown[i])
		}
	}
	for _, rec := range order {
		if !slices.Contains(out, rec) {
			out = append(out, rec)
		}
	}
	return out, nil
}
