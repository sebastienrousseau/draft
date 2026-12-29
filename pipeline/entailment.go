// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/sebastienrousseau/draft/claims"
	"github.com/sebastienrousseau/draft/config"
)

var (
	entailQuoteHedge   = regexp.MustCompile(`(?i)\b(?:may|might|could|suggests?|appears? to|preliminar\w+|potential(?:ly)?|possibl[ey]|likely|can|tends? to|hypothesi[sz]\w+)\b`)
	entailClaimCertain = regexp.MustCompile(`(?i)\b(?:proves?|proved|demonstrates?|establishes?|guarantees?|eliminates?|always|never|causes?|caused|ensures?|confirmed)\b`)
	entailQuoteNarrow  = regexp.MustCompile(`(?i)\b(?:in our (?:sample|trial|dataset|study)|on (?:this|one) benchmark|among learning methods|for english|under nominal conditions|some|certain|preliminary)\b`)
	entailClaimGlobal  = regexp.MustCompile(`(?i)\b(?:all|every|universally|always|across all|in every)\b`)
	entailDenial       = regexp.MustCompile(`(?i)\b(?:no|not|cannot|never|none|without|unable|hardly|barely|rarely|fails?|failed|lacks?|lacked)\b|n['’]t\b`)
)

// EntailmentWarning inspects an already-verified claim and its quote using
// deterministic local linguistic checks (modality upgrade, scope
// universalisation and denial flip). It returns a warning message or "". It
// never modifies or drops a claim (plan item P2.3, ADR 0029).
func EntailmentWarning(rec claims.Record) string {
	c, q := strings.ToLower(rec.Claim), strings.ToLower(rec.SourceQuote)
	if c == "" || q == "" || c == q {
		return ""
	}
	if flippedDenial(c, q) {
		return fmt.Sprintf("local entailment: claim flips negation relative to its quote (%q)", trimSnippet(rec.Claim))
	}
	if overstatesHedge(c, q, rec.Strength) {
		return fmt.Sprintf("local entailment: claim states hedged quote as settled fact (%q)", trimSnippet(rec.Claim))
	}
	if universalisesScope(c, q) {
		return fmt.Sprintf("local entailment: claim universalises a narrowly scoped quote (%q)", trimSnippet(rec.Claim))
	}
	return ""
}

func overstatesHedge(c, q, strength string) bool {
	if !entailQuoteHedge.MatchString(q) || entailQuoteHedge.MatchString(c) {
		return false
	}
	return entailClaimCertain.MatchString(c) || strings.EqualFold(strings.TrimSpace(strength), "demonstrated")
}

func universalisesScope(c, q string) bool {
	return entailQuoteNarrow.MatchString(q) && entailClaimGlobal.MatchString(c) && !entailClaimGlobal.MatchString(q)
}

func flippedDenial(c, q string) bool {
	return entailDenial.MatchString(c) != entailDenial.MatchString(q)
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
