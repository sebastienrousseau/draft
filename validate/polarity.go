// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package validate

import (
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/sebastienrousseau/draft/claims"
	"github.com/sebastienrousseau/draft/provenance"
)

type polarityGroup struct {
	posRe, negRe *regexp.Regexp
	posLabel     string
	negLabel     string
	cues         []string
}

var polarityGroups = []polarityGroup{
	{
		posRe:    regexp.MustCompile(`(?i)\b(?:embrac(?:e|es|ed|ing)|adopt(?:s|ed|ing)?|endorse[ds]?|recommend(?:s|ed|ing)?)\b`),
		negRe:    regexp.MustCompile(`(?i)\b(?:avoid(?:s|ed|ing)?|reject(?:s|ed|ing)?|abandon(?:s|ed|ing)?|deprecat(?:e|es|ed|ing)|forbid(?:s|den)?|prohibit(?:s|ed)?)\b`),
		posLabel: "adopt/recommend",
		negLabel: "avoid/reject",
		cues:     []string{"embrac", "adopt", "endors", "recommend", "avoid", "reject", "abandon", "deprecat", "forbid", "prohibit"},
	},
	{
		posRe:    regexp.MustCompile(`(?i)\b(?:invulnerable|unbreakable|quantum-safe|tamper-proof)\b`),
		negRe:    regexp.MustCompile(`(?i)\b(?:vulnerable|insecure|breakable|broken|obsolete)\b`),
		posLabel: "invulnerable/safe",
		negLabel: "vulnerable/broken",
		cues:     []string{"invulnerable", "unbreakable", "quantum-safe", "tamper-proof", "vulnerable", "insecure", "breakable", "broken", "obsolete"},
	},
	{
		posRe:    regexp.MustCompile(`(?i)\b(?:authenticated|encrypted)\b`),
		negRe:    regexp.MustCompile(`(?i)\b(?:unauthenticated|unencrypted)\b`),
		posLabel: "authenticated/encrypted",
		negLabel: "unauthenticated/unencrypted",
		cues:     []string{"authenticated", "encrypted", "unauthenticated", "unencrypted"},
	},
}

var polarityGuard = regexp.MustCompile(`(?i)\b(?:not|never|no|without|neither|nor|unlike|instead|rather|while|whereas|although|though|but|however|if|unless|whether)\b|n['’]t\b`)

// actionPolarity flags sentences that invert an explicit stance or security
// property of their supporting claim (findings F85 and F95).
func actionPolarity(article string, records []claims.Record) []string {
	if len(records) == 0 {
		return nil
	}
	low := strings.ToLower(article)
	var active []polarityGroup
	for _, g := range polarityGroups {
		if slices.ContainsFunc(g.cues, func(c string) bool { return strings.Contains(low, c) }) {
			active = append(active, g)
		}
	}
	if len(active) == 0 {
		return nil
	}
	var errs []string
	for _, s := range provenance.Sentences(tagPat.ReplaceAllString(article, "")) {
		if polarityGuard.MatchString(s) {
			continue
		}
		for _, g := range active {
			if msg := sentencePolarityFault(s, g, records); msg != "" {
				errs = append(errs, msg)
				break
			}
		}
	}
	return errs
}

func sentencePolarityFault(s string, g polarityGroup, records []claims.Record) string {
	hasPos, hasNeg := g.posRe.MatchString(s), g.negRe.MatchString(s)
	if hasPos == hasNeg {
		return ""
	}
	wantRe, oppRe, stated, opposite := g.poleFor(hasPos)
	if contradictsAllClaims(g.subjectTokens(s), g, wantRe, oppRe, records) {
		return fmt.Sprintf("inverts claim polarity (%s vs %s): %q", stated, opposite, snippet(s, 90))
	}
	return ""
}

func (g polarityGroup) subjectTokens(text string) map[string]bool {
	stripped := g.negRe.ReplaceAllString(g.posRe.ReplaceAllString(text, " "), " ")
	return writerTokens(stripped)
}

func (g polarityGroup) poleFor(pos bool) (*regexp.Regexp, *regexp.Regexp, string, string) {
	if pos {
		return g.posRe, g.negRe, g.posLabel, g.negLabel
	}
	return g.negRe, g.posRe, g.negLabel, g.posLabel
}

func contradictsAllClaims(about map[string]bool, g polarityGroup, wantRe, oppRe *regexp.Regexp, records []claims.Record) bool {
	contradicted := false
	for _, r := range records {
		text := r.Claim + "\n" + r.SourceQuote
		if compDenyPat.MatchString(text) {
			continue
		}
		shared := sharedTokens(about, g.subjectTokens(text))
		if shared >= 3 && wantRe.MatchString(text) {
			return false
		}
		contradicted = contradicted || (shared >= 3 && oppRe.MatchString(text))
	}
	return contradicted
}
