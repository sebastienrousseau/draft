// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package validate

import (
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"

	"github.com/sebastienrousseau/draft/claims"
	"github.com/sebastienrousseau/draft/provenance"
)

// polarityGroup is a pair of opposite words. An action has an object ("avoid
// static tokens"); a property has only a subject ("the tokens are encrypted").
type polarityGroup struct {
	// cues are parts of the group's words, in lower case. A text with none
	// of them is passed over before any pattern runs: most are.
	cues               []string
	pos, neg           *regexp.Regexp
	posLabel, negLabel string
	action             bool
	// frameOnly groups compare: whether two such sentences are about the same
	// thing is for comparisonDirections, unless they are word for word alike.
	frameOnly bool
}

var polarityGroups = []polarityGroup{
	{
		cues:     []string{"embrac", "adopt", "endors", "recommend", "avoid", "reject", "abandon", "deprecat", "forbid", "prohibit"},
		pos:      regexp.MustCompile(`(?i)\b(?:embrac(?:e|es|ed|ing)|adopt(?:s|ed|ing)?|endors(?:e|es|ed|ing)|recommend(?:s|ed|ing)?)\b`),
		neg:      regexp.MustCompile(`(?i)\b(?:avoid(?:s|ed|ing)?|reject(?:s|ed|ing)?|abandon(?:s|ed|ing)?|deprecat(?:e|es|ed|ing)|forbid(?:s|den)?|prohibit(?:s|ed)?)\b`),
		posLabel: "adopt/recommend",
		negLabel: "avoid/reject",
		action:   true,
	},
	{
		cues:     []string{"vulnerable", "breakable", "quantum-safe", "tamper-proof", "insecure", "broken", "obsolete"},
		pos:      regexp.MustCompile(`(?i)\b(?:invulnerable|unbreakable|quantum-safe|tamper-proof)\b`),
		neg:      regexp.MustCompile(`(?i)\b(?:vulnerable|insecure|breakable|broken|obsolete)\b`),
		posLabel: "invulnerable/safe",
		negLabel: "vulnerable/broken",
	},
	{
		cues:     []string{"authenticated", "encrypted"},
		pos:      regexp.MustCompile(`(?i)\b(?:authenticated|encrypted)\b`),
		neg:      regexp.MustCompile(`(?i)\b(?:unauthenticated|unencrypted)\b`),
		posLabel: "authenticated/encrypted",
		negLabel: "unauthenticated/unencrypted",
	},
	{
		cues:     []string{"higher", "greater", "larger", "more", "lower", "smaller", "less", "fewer"},
		pos:      regexp.MustCompile(`(?i)\b(?:higher|greater|larger|more)\b`),
		neg:      regexp.MustCompile(`(?i)\b(?:lower|smaller|less|fewer)\b`),
		posLabel: "higher", negLabel: "lower", frameOnly: true,
	},
	{
		cues:     []string{"better", "worse"},
		pos:      regexp.MustCompile(`(?i)\bbetter\b`),
		neg:      regexp.MustCompile(`(?i)\bworse\b`),
		posLabel: "better", negLabel: "worse", frameOnly: true,
	},
	{
		cues:     []string{"faster", "slower"},
		pos:      regexp.MustCompile(`(?i)\bfaster\b`),
		neg:      regexp.MustCompile(`(?i)\bslower\b`),
		posLabel: "faster", negLabel: "slower", frameOnly: true,
	},
}

var (
	polarityGuard = regexp.MustCompile(`(?i)\b(?:not|never|no|without|neither|nor|unlike|instead|rather|while|whereas|although|though|but|however|if|unless|whether|until|except|against)\b|n['’]t\b`)

	// linking ends the words before a passive or a property: "is", "were
	// widely", "remain".
	linking = regexp.MustCompile(`(?i)\b(?:is|are|was|were|be|been|being|remain(?:s|ed)?|stay(?:s|ed)?|became|becomes?)(?:\s+(?:still|also|now|\w+ly))*\s*$`)
	// describing ends the words before a participle used as an adjective:
	// "the rejected model".
	describing = regexp.MustCompile(`(?i)\b(?:the|an?|our|its|their|this|these|each|any|most|newly|widely|of|with|for)\s*$`)
	// opening words before a comma set a condition ("After the patch,"),
	// except these, which only connect.
	connective = regexp.MustCompile(`(?i)\b(?:in (?:practice|fact|short|summary|general|other words)|indeed|overall|finally|first|second|also|today|as a result)\b`)
	clauseMark = regexp.MustCompile(`[,;:.()]`)
	// sayers are words that say nothing about who or what: modals, and the
	// speakers a report puts a recommendation in the mouth of.
	sayers = regexp.MustCompile(`(?i)\b(?:must|should|can|could|may|might|will|shall|to|still|also|now|always|therefore|we|you|they|it|one|papers?|authors?|stud(?:y|ies)|reports?|works?|researchers?|articles?)\b`)
)

// minFrameWords is how long a sentence must be to be recognised as a claim
// with one word turned round.
const minFrameWords = 5

// maxFrameGap is how far apart in length a sentence and a claim can be and
// still differ by one word: "adopt" for "deprecated", and some marks.
const maxFrameGap = 12

// stance is what one sentence says with a word of a group. Two stances can
// contradict each other only when they are about the same thing (about) and
// said of the same party (who).
type stance struct {
	pos     bool
	passive bool // the thing comes before the word: a passive, or a property
	about   string
	who     string
	rest    map[string]bool // every other word said of it
}

// claimedStances is what the claims say with one group's words.
type claimedStances struct {
	read []stance
	// frames holds each claim's words with the group's word blanked, by the
	// side that word was on.
	frames map[bool]map[string]bool
}

// actionPolarity refuses a sentence that turns a claim's stance or security
// property round (findings F85 and F95: "embrace" what the claim says to
// avoid). Either it is the claim but for the opposite word, or both say it of
// the same thing. A sentence about something slightly different may be true,
// and is left alone.
func actionPolarity(article string, records []claims.Record) []string {
	if len(records) == 0 {
		return nil
	}
	sentences := lowered(provenance.Sentences(tagPat.ReplaceAllString(article, "")))
	var texts []loweredText
	for _, r := range records {
		texts = append(texts, lowered([]string{r.Claim, r.SourceQuote})...)
	}
	var errs []string
	for _, g := range polarityGroups {
		said := g.mentioned(sentences)
		if len(said) == 0 {
			continue
		}
		claimed := g.claimed(g.mentioned(texts), said)
		for _, s := range said {
			if !g.inverts(s, claimed) {
				continue
			}
			stated, opposite := g.posLabel, g.negLabel
			if !g.pos.MatchString(s) {
				stated, opposite = opposite, stated
			}
			errs = append(errs, fmt.Sprintf("inverts claim polarity (%s vs %s): %q", stated, opposite, snippet(s, 90)))
		}
	}
	return errs
}

// loweredText is a text beside its lower case, kept so each is made once.
type loweredText struct{ text, low string }

func lowered(texts []string) []loweredText {
	out := make([]loweredText, len(texts))
	for i, t := range texts {
		out[i] = loweredText{text: t, low: strings.ToLower(t)}
	}
	return out
}

// mentioned returns the texts that may hold one of the group's words.
func (g polarityGroup) mentioned(texts []loweredText) []string {
	var out []string
	for _, t := range texts {
		if slices.ContainsFunc(g.cues, func(c string) bool { return strings.Contains(t.low, c) }) {
			out = append(out, t.text)
		}
	}
	return out
}

// claimed reads what the claims say, for comparison with the sentences said.
func (g polarityGroup) claimed(texts, said []string) claimedStances {
	out := claimedStances{frames: map[bool]map[string]bool{true: {}, false: {}}}
	for _, text := range texts {
		if st, ok := g.read(text); ok {
			out.read = append(out.read, st)
		}
		alike := func(s string) bool { return max(len(s)-len(text), len(text)-len(s)) <= maxFrameGap }
		if !slices.ContainsFunc(said, alike) {
			continue
		}
		if frame, pos, ok := g.frame(text); ok {
			out.frames[pos][frame] = true
		}
	}
	return out
}

func (g polarityGroup) inverts(s string, claimed claimedStances) bool {
	if frame, pos, ok := g.frame(s); ok && claimed.frames[!pos][frame] {
		return !claimed.frames[pos][frame]
	}
	said, ok := g.read(s)
	return ok && contradicted(said, claimed.read)
}

// frame is a sentence's words, in order and with its negations, with the
// group's word blanked. A few words could match by chance and are not enough.
func (g polarityGroup) frame(s string) (frame string, pos, ok bool) {
	pos = g.pos.MatchString(s)
	if pos == g.neg.MatchString(s) {
		return "", false, false
	}
	const blank = " 0blank0 " // a word to paragraphWords, so its place counts
	blanked := g.neg.ReplaceAllString(g.pos.ReplaceAllString(s, blank), blank)
	words := paragraphWords(blanked)
	return strings.Join(words, " "), pos, len(words) >= minFrameWords
}

// read finds the one stance a sentence takes. A sentence with both words of
// the group, or one that hedges or contrasts, takes none that can be compared.
func (g polarityGroup) read(s string) (stance, bool) {
	at, neg := g.pos.FindStringIndex(s), g.neg.FindStringIndex(s)
	pos := at != nil
	if g.frameOnly || pos == (neg != nil) || polarityGuard.MatchString(s) {
		return stance{}, false
	}
	if !pos {
		at = neg
	}
	opening, before, after := clauseAround(s, at)
	who := key(meaning(before))
	rest := meaning(after + " " + connective.ReplaceAllString(opening, " "))
	if linking.MatchString(before) {
		return stance{pos: pos, passive: true, about: who, rest: rest}, who != ""
	}
	about := objectHead(after)
	ok := g.action && about != "" && !describing.MatchString(before)
	return stance{pos: pos, about: about, who: who, rest: rest}, ok
}

// clauseAround splits a sentence at a word: what opens it before the word's
// own clause, and that clause before and after the word.
func clauseAround(s string, at []int) (opening, before, after string) {
	before, after = s[:at[0]], s[at[1]:]
	if marks := clauseMark.FindAllStringIndex(before, -1); marks != nil {
		last := marks[len(marks)-1]
		opening, before = before[:last[0]], before[last[1]:]
	}
	if mark := clauseMark.FindStringIndex(after); mark != nil {
		after = after[:mark[0]]
	}
	return opening, before, after
}

func contradicted(said stance, claimed []stance) bool {
	found := false
	for _, c := range claimed {
		if c.passive != said.passive || c.about != said.about {
			continue
		}
		if c.pos == said.pos {
			return false
		}
		found = found || ((said.who == "" || said.who == c.who) && sharedTokens(said.rest, c.rest) == len(said.rest))
	}
	return found
}

// meaning is the words of text that say who or what.
func meaning(text string) map[string]bool {
	return writerTokens(sayers.ReplaceAllString(linking.ReplaceAllString(text, " "), " "))
}

func key(tokens map[string]bool) string {
	return strings.Join(slices.Sorted(maps.Keys(tokens)), " ")
}

// objectHead is the first two words of meaning after a verb: enough to tell
// "avoid static tokens" from "recommend replacing static tokens".
func objectHead(after string) string {
	var head []string
	for _, w := range strings.Fields(after) {
		if t := key(meaning(w)); t != "" && len(head) < 2 {
			head = append(head, t)
		}
	}
	return strings.Join(head, " ")
}
