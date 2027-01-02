// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"regexp"
	"slices"
	"strings"

	"github.com/sebastienrousseau/draft/claims"
)

var (
	// changes is a value said to move to a figure, or by one.
	changes = regexp.MustCompile(`(?i)\b(?:rises?|rose|falls?|fell|drops?|dropped|increases?|increased|decreases?|decreased|grows?|grew|climbs?|climbed|improves?|improved|worsens?|worsened|degrades?|degraded)\b(?:[ ,]+(?:sharply|slightly|only|further|from [^ ]*\d[^ ]*(?: [\p{L}%]+)?))*[ ,]+(?:to|by) (?:(?:about|around|roughly|nearly|almost|over|only|just|some|under)[ ,]+)?\d`)
	// sets is a word that says when, or what was altered.
	sets = regexp.MustCompile(`(?i)^with\b|\b(?:when|whenever|if|as|once|until|under|after|at|beyond|because)\b`)
	// setsNothing takes out the phrases that only look like one.
	setsNothing = regexp.MustCompile(`(?i)\bat (?:least|most|(?:(?:about|around|roughly|nearly|only|just) )?\d[\d.,–-]*\s?(?:%|m?s\b|seconds?\b)|(?:about|around|roughly|nearly)\b)|\bas (?:well|much|good) as\b`)
	// narrowScope opens a bounded topology or fault configuration that
	// following figure sentences inherit when they state no condition of their
	// own (finding F105). "In the four-week trial" bounds nothing (F144).
	narrowScope = regexp.MustCompile(`(?i)^(?:in|for|on) the (?:(?:\d+|two|three|four|single)-(?:server|node|edge|hop|client|worker)|worst-case|degraded|adversarial)\b|\b(?:\d+|two|three|four)-(?:edge-)?server topology is\b`)
)

// unsetChange reports a sentence that moves a value to a figure and never says
// when. Its condition is in the sentence before: "latency rises to about 15 s"
// was a key point of a digest, and holds only with two edge servers. It reads
// words, so any "at" passes, and a value merely stated is not looked at.
func unsetChange(s string) bool {
	m := changes.FindStringIndex(s)
	return m != nil && !setsWhen(s[:m[0]]+" "+s[m[1]:])
}

// settingReach is how far back, in bytes, a figure's setting is looked for:
// about six sentences. The reader loses where a paragraph ends.
const settingReach = 800

// setsWhen reports a sentence that says when, or what was altered.
func setsWhen(s string) bool { return sets.MatchString(setsNothing.ReplaceAllString(s, " ")) }

// sharesUnsetChange reports a quote with a figure and no condition that comes
// after an unset change in body, with no condition named in between. It has
// that change's setting, and says as little of it: "DQN and Greedy keep the
// failure rate at about 5%" is of two edge servers too.
func sharesUnsetChange(quote, body string) bool {
	quote, body = claims.Normalise(quote), claims.Normalise(body)
	before, _, found := strings.Cut(body, quote)
	if !found || !figure.MatchString(quote) || setsWhen(quote) {
		return false
	}
	near := before[max(0, len(before)-settingReach):]
	for _, s := range slices.Backward(strings.Split(near, ". ")) {
		if unsetChange(s) || narrowScope.MatchString(strings.TrimSpace(s)) {
			return true
		}
		if setsWhen(s) {
			return false
		}
	}
	return false
}
