// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"context"
	"fmt"
	"math"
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
	ledgers := partClaims(parts, shown, len(statesNoLimitation(parts, shown)) > 0)
	templates := loadTemplates(r.cfg)
	targets := lengthTargets(parts, style)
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
		text, err := r.writePart(ctx, prompt.RetryPart(base, parts[i], f, i == 0), limit)
		if err != nil {
			return "", err
		}
		if next, ok := samePart(text, i == 0); ok {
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
// its words or drafts twice is none: it would put the notes in the article.
func samePart(text string, opening bool) (string, bool) {
	parts := splitParts(text)
	if opening {
		return parts[0], strings.HasPrefix(text, rules.H1Prefix) && validate.WorkingNote(parts[0]) == ""
	}
	return text, strings.HasPrefix(text, "## ") && len(parts) == 1 && validate.WorkingNote(text) == ""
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
		if targets[i] > 0 {
			faults[i] = append(faults[i], fmt.Sprintf("this section is %d words; write about %d", validate.WordCount(p), targets[i]))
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

// lengthTargets is how long each section should be to bring an article
// outside its band back to the middle of it, in proportion to its length
// now. All are 0 for an article inside the band; the opening's always is.
func lengthTargets(parts []string, style rules.Style) []int {
	targets := make([]int, len(parts))
	total := validate.WordCount(strings.Join(parts, "\n\n"))
	if total >= style.MinWords && total <= style.MaxWords {
		return targets
	}
	low, high := promptBudget(style.MinWords, style.MaxWords)
	opening := validate.WordCount(parts[0])
	for i := 1; i < len(parts); i++ {
		targets[i] = validate.WordCount(parts[i]) * ((low+high)/2 - opening) / max(total-opening, 1)
	}
	return targets
}

// partClaims is the claims each part is shown when it is revised: those it
// rests on, then claims no part uses, up to an even share, so a part asked
// for more has something to say. The opening also gets what the sections'
// leads rest on. limits gives the last part the limitations.
func partClaims(parts []string, shown []claims.Record, limits bool) [][]claims.Record {
	last := len(parts) - 1
	share := (len(shown) + last - 1) / last
	rests := make([]map[string]bool, len(parts))
	used := map[string]bool{}
	for i, p := range parts {
		if i == 0 {
			p += "\n\n" + sectionLeads(parts[1:])
		}
		rests[i] = restsOn(p, shown)
		for id := range rests[i] {
			used[id] = true
		}
	}
	out := make([][]claims.Record, len(parts))
	for i := range parts {
		out[i] = pickClaims(shown, share, func(rec claims.Record) bool {
			return rests[i][provenance.ClaimID(rec)] || (limits && i == last && isLimitation(rec))
		}, used)
	}
	return out
}

// pickClaims is the records wanted, topped up to share with those not in
// used, in ledger order.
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
		}
		out = append(out, rec)
	}
	return out
}

func isLimitation(rec claims.Record) bool {
	return strings.EqualFold(strings.TrimSpace(rec.Type), "limitation")
}
