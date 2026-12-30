// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/sebastienrousseau/draft/claims"
	"github.com/sebastienrousseau/draft/config"
	"github.com/sebastienrousseau/draft/internal/contrast"
)

var (
	entailQuoteHedge  = regexp.MustCompile(`(?i)\b(?:may|might|could|suggests?|appears? to|preliminar\w+|potential(?:ly)?|possibl[ey]|likely|can|tends? to|hypothesi[sz]\w+)\b`)
	entailQuoteNarrow = regexp.MustCompile(`(?i)\b(?:in our (?:sample|trial|dataset|study)|on (?:this|one) benchmark|among learning methods|for english|under nominal conditions|some|certain|preliminary)\b`)
	entailClaimGlobal = regexp.MustCompile(`(?i)\b(?:all|every|universally|always|across all|in every)\b`)
)

// EntailmentWarning compares an already-verified claim with its quote, word
// for word and without a model: does it say the opposite, or more than the
// quote does? It returns a warning or "". It never modifies or drops a claim
// (plan item P2.3, ADR 0029), and a claim it passes may still be wrong.
func EntailmentWarning(rec claims.Record) string {
	c, q := rec.Claim, rec.SourceQuote
	if c == "" || q == "" || strings.EqualFold(c, q) {
		return ""
	}
	said := func(what string) string { return fmt.Sprintf("local entailment: %s (%q)", what, trimSnippet(c)) }
	if contrast.Reverses(contrast.Read(c), contrast.Read(q)) {
		return said("claim may say the opposite of its quote")
	}
	if beyond := contrast.Overstates(c, q); beyond != "" {
		return said("claim says more than its quote: " + beyond)
	}
	if dropsHedge(rec) {
		return said("claim states a hedged quote as settled fact")
	}
	if universalisesScope(c, q) {
		return said("claim makes a narrowly scoped quote general")
	}
	return ""
}

func dropsHedge(rec claims.Record) bool {
	return strings.EqualFold(strings.TrimSpace(rec.Strength), "demonstrated") &&
		entailQuoteHedge.MatchString(rec.SourceQuote) && !entailQuoteHedge.MatchString(rec.Claim)
}

func universalisesScope(c, q string) bool {
	return entailQuoteNarrow.MatchString(q) && entailClaimGlobal.MatchString(c) && !entailClaimGlobal.MatchString(q)
}

func trimSnippet(s string) string {
	s = strings.TrimSpace(s)
	if len(s) > 80 {
		return strings.ToValidUTF8(s[:80], "") + "..." // a cut inside a character drops it
	}
	return s
}

func (r *Runner) checkLocalEntailment(records []claims.Record) {
	if r.cfg.Entailment != config.EntailmentLocal {
		return
	}
	for _, rec := range records {
		if w := EntailmentWarning(rec); w != "" {
			r.warn(w)
		}
	}
}
