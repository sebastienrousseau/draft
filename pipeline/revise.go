// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"context"
	"fmt"
	"maps"
	"math"
	"slices"
	"strings"

	"github.com/sebastienrousseau/draft/claims"
	"github.com/sebastienrousseau/draft/prompt"
	"github.com/sebastienrousseau/draft/provenance"
	"github.com/sebastienrousseau/draft/rules"
	"github.com/sebastienrousseau/draft/validate"
)

// Revising by part. An article written section by section used to be
// retried whole: every rule, every claim and the full draft in one prompt,
// for the full article back. That is the longest call of a run, on the
// machines least able to hold it, and the 2B model it was measured on
// (2026-12-24, F75) returned a shorter article with the same faults. Here
// the article is split at its "## " headings, each part is checked on its
// own, and only the parts at fault are written again, each with the prompt
// it was first written with, the rules it broke and its text. The joined
// article is then validated whole, as before.

// Stand-ins for the rest of the article while one part is checked alone.
const (
	standInTitle   = "# The article\n\n"
	standInSection = "\n\n## The first section\n\nThe text follows."
)

// splitParts is the article's opening, then each of its "## " sections.
func splitParts(article string) []string {
	parts := strings.Split(article, "\n## ")
	for i, p := range parts {
		if i > 0 {
			p = "## " + p
		}
		parts[i] = strings.TrimSpace(p)
	}
	return parts
}

// reviseParts rewrites the parts of a failed article that break a rule.
// errs is what the whole article failed, for a fault no part shows alone.
func (r *Runner) reviseParts(ctx context.Context, parts []string, records []claims.Record, style rules.Style, errs []string) (string, error) {
	shown := writerLedger(records)
	faults := r.partFaults(parts, records, style, errs)
	targets := lengthTargets(parts, style)
	ledgers := partClaims(parts, shown, faults, targets, len(statesNoLimitation(parts, shown)) > 0)
	templates := loadTemplates(r.cfg)
	revised := append([]string{}, parts...)
	for i, f := range faults {
		if len(f) == 0 {
			continue
		}
		r.log(fmt.Sprintf("revising part %d of %d", i+1, len(parts)))
		ledger := r.promptLedger(ledgers[i]) + r.referencesBlock(ledgers[i])
		limit := max(targets[i], validate.WordCount(parts[i])) * 5 / 4
		base := ""
		if i == 0 {
			limit = max(limit, openingWords(style.MaxWords))
			base = prompt.Opening(templates, ledger, sectionLeads(parts[1:]), style, r.cfg.Skeleton, limit)
		} else {
			base = prompt.SectionWriting(templates, ledger, style, r.cfg.Skeleton, limit, i == len(parts)-1)
		}
		again := prompt.RetryPart(base, parts[i], f, i == 0)
		if !r.onlyArticle(parts[i]) {
			again = prompt.Afresh(base) // a draft holding the claims list would be copied
		}
		text, err := r.writePart(ctx, again, limit)
		if err != nil {
			return "", err
		}
		if next, ok := r.samePart(text, i == 0); ok {
			revised[i] = next
		}
	}
	// The other parts may cite any reference the article was shown.
	r.referencesBlock(shown)
	return strings.Join(revised, "\n\n"), nil
}

// samePart is a revision cut to the part asked for, and whether it is one:
// an opening starts at the title and ends before the first section, and a
// section is one heading and its text. An answer in which the model counts
// its words, drafts twice or copies its prompt is none: that would go into
// the article.
func (r *Runner) samePart(text string, opening bool) (string, bool) {
	parts := splitParts(text)
	if opening {
		return parts[0], strings.HasPrefix(text, rules.H1Prefix) && r.onlyArticle(parts[0])
	}
	return text, strings.HasPrefix(text, "## ") && len(parts) == 1 && r.onlyArticle(text)
}

// partFaults lists, for each part, the rules it breaks. What no part shows
// alone goes to the last section, which closes the article: limitations it
// never states, or errs when nothing could be placed.
func (r *Runner) partFaults(parts []string, records []claims.Record, style rules.Style, errs []string) [][]string {
	faults := make([][]string, len(parts))
	targets := lengthTargets(parts, style)
	repeats, placed := 0, 0
	for i, p := range parts {
		faults[i] = r.partErrors(p, i == 0, records, style)
		before := repeats
		repeats = len(validate.DuplicateParagraphIndexes(strings.Join(parts[:i+1], "\n\n")))
		if n := repeats - before - len(validate.DuplicateParagraphIndexes(p)); n > 0 {
			faults[i] = append(faults[i], fmt.Sprintf("%d paragraph(s) repeat an earlier section; replace them with what only these CLAIMS say", n))
		}
		faults[i] = append(faults[i], tellsAgain(parts[:i+1])...)
		if e := lengthFault(validate.WordCount(p), targets[i]); e != "" {
			faults[i] = append(faults[i], e)
		}
		placed += len(faults[i])
	}
	last := len(parts) - 1
	limits := statesNoLimitation(parts, writerLedger(records))
	faults[last] = append(faults[last], limits...)
	if placed+len(limits) == 0 {
		faults[last] = errs
	}
	return faults
}

// tellsAgain are the faults the last of parts has only beside the earlier
// ones: a heading of theirs, or a sentence told once too often.
func tellsAgain(parts []string) []string {
	return append(headedLikeEarlier(parts), retoldLast(parts)...)
}

// retoldLast is the fault of the last of parts when it states a sentence of
// the ones before a third time. One it states three times by itself is
// already among its own errors.
func retoldLast(parts []string) []string {
	last := len(parts) - 1
	if len(validate.RetoldFault(parts[last])) > 0 || len(validate.RetoldFault(strings.Join(parts[:last], "\n\n"))) > 0 {
		return nil
	}
	return validate.RetoldFault(strings.Join(parts, "\n\n"))
}

// headedLikeEarlier is the fault of the last of parts when an earlier one
// has its heading.
func headedLikeEarlier(parts []string) []string {
	h := validate.RepeatedHeading(strings.Join(parts, "\n\n"))
	if h == "" || !strings.HasPrefix(parts[len(parts)-1], "## "+h) {
		return nil
	}
	return []string{fmt.Sprintf("an earlier section is already headed %q; head this one with, and write about, what only these CLAIMS say", h)}
}

// lengthFault asks for a section of n words to be cut or extended to
// target, or is "" when it has none.
func lengthFault(n, target int) string {
	if target == 0 {
		return ""
	}
	if target > n {
		return fmt.Sprintf("extend this section from %d to about %d words with CLAIMS it does not state yet", n, target)
	}
	return fmt.Sprintf("this section is %d words; write about %d", n, target)
}

// statesNoLimitation is the error for an article that carries none of the
// limitations its writer was shown, if it does not.
func statesNoLimitation(parts []string, shown []claims.Record) []string {
	errs, _ := validate.LimitationRetention(stripDerivations(stripCitations(strings.Join(parts, "\n\n"))), shown)
	return errs
}

// partErrors checks one part by the article's rules, with stand-ins for
// the rest and without the rules only a whole article can meet.
func (r *Runner) partErrors(part string, opening bool, records []claims.Record, style rules.Style) []string {
	sk := r.cfg.Skeleton
	sk.MinSections = 0
	style.MinWords, style.MaxWords = 0, math.MaxInt
	md := part + standInSection
	if !opening {
		sk.PostLead, sk.ExecutiveSummary = false, false
		md = standInTitle + part
	}
	return r.inspect(md, records, style, sk).errors()
}

// oneSectionTakes is how many words one section is asked to add; an article
// shorter than that is extended in two.
const oneSectionTakes = 150

// lengthTargets is how long each section should be to bring an article
// outside its band back to the middle of it. An article over it is cut in
// every section, in proportion to its length. One under it is extended in
// its shortest section or two, so the rest stay as they passed. All are 0
// for an article inside the band; the opening's always is.
func lengthTargets(parts []string, style rules.Style) []int {
	targets := make([]int, len(parts))
	total := validate.WordCount(strings.Join(parts, "\n\n"))
	low, high := promptBudget(style.MinWords, style.MaxWords)
	aim := (low + high) / 2
	if total < style.MinWords {
		extend(targets, parts, aim-total)
	}
	if total > style.MaxWords {
		opening := validate.WordCount(parts[0])
		for i := 1; i < len(parts); i++ {
			targets[i] = validate.WordCount(parts[i]) * (aim - opening) / max(total-opening, 1)
		}
	}
	return targets
}

// extend sets the targets that add missing words to the shortest section,
// or to the two shortest when that is more than one takes.
func extend(targets []int, parts []string, missing int) {
	var order []int
	for i := range parts[1:] {
		order = append(order, i+1)
	}
	slices.SortStableFunc(order, func(a, b int) int {
		return validate.WordCount(parts[a]) - validate.WordCount(parts[b])
	})
	n := 1
	if missing > oneSectionTakes {
		n = min(2, len(order))
	}
	for _, i := range order[:n] {
		targets[i] = validate.WordCount(parts[i]) + (missing+n-1)/n
	}
}

// partClaims is the claims each part at fault is shown: those it rests on,
// then, for a section, claims no part uses, up to its share of the article
// by length, so one asked for more has something to say. A claim is handed
// out once, or two sections would both state it. The opening also gets what
// the sections' leads rest on. limits gives the last part the limitations.
func partClaims(parts []string, shown []claims.Record, faults [][]string, targets []int, limits bool) [][]claims.Record {
	rests, used := claimsUsed(parts, shown)
	total := max(validate.WordCount(strings.Join(parts, "\n\n")), 1)
	out := make([][]claims.Record, len(parts))
	for i, p := range parts {
		if len(faults[i]) == 0 {
			continue
		}
		share := 0
		if i > 0 {
			share = len(shown)*max(targets[i], validate.WordCount(p))/total + 1
		}
		out[i] = pickClaims(shown, share, func(rec claims.Record) bool {
			return rests[i][provenance.ClaimID(rec)] || (limits && i == len(parts)-1 && isLimitation(rec))
		}, used)
	}
	return out
}

// claimsUsed is the claims each part rests on, and those any part does.
func claimsUsed(parts []string, shown []claims.Record) (rests []map[string]bool, used map[string]bool) {
	used = map[string]bool{}
	for i, p := range parts {
		if i == 0 {
			p += "\n\n" + sectionLeads(parts[1:])
		}
		rests = append(rests, restsOn(p, shown))
		maps.Copy(used, rests[i])
	}
	return rests, used
}

// pickClaims is the records wanted, topped up to share with those not in
// used, in ledger order. It adds those to used.
func pickClaims(shown []claims.Record, share int, wanted func(claims.Record) bool, used map[string]bool) []claims.Record {
	spare := share
	for _, rec := range shown {
		if wanted(rec) {
			spare--
		}
	}
	var out []claims.Record
	for _, rec := range shown {
		if !wanted(rec) {
			if spare <= 0 || used[provenance.ClaimID(rec)] {
				continue
			}
			spare--
			used[provenance.ClaimID(rec)] = true
		}
		out = append(out, rec)
	}
	return out
}

func isLimitation(rec claims.Record) bool {
	return strings.EqualFold(strings.TrimSpace(rec.Type), "limitation")
}
