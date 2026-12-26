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
	return w
}

// central is records with the weightiest first, and those of one weight in
// the source's order.
func central(records []claims.Record) []claims.Record {
	opening := map[string]string{} // by source, the section its first claim is in
	weight := map[claims.Record]int{}
	for _, rec := range records {
		src := sourceOf(rec.Section)
		if _, ok := opening[src]; !ok {
			opening[src] = rec.Section
		}
		weight[rec] = weightOf(rec, rec.Section == opening[src])
	}
	out := slices.Clone(records)
	slices.SortStableFunc(out, func(a, b claims.Record) int { return cmp.Compare(weight[b], weight[a]) })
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
