// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package claims

import (
	"regexp"
	"slices"
	"strings"
)

var (
	// denies is a plain negation in a claim.
	denies = regexp.MustCompile(`(?i)\b(?:not|never|cannot|neither|nor|no|none|nothing|nobody|\w+n['’]t)\b`)
	// deniesNothing are phrases with a negation's words and not its sense:
	// "no more than 5" is "at most 5", and "No. 5" is a number.
	deniesNothing = regexp.MustCompile(`(?i)\bno (?:more|less|fewer|later|earlier|longer|sooner) than\b|\bnot only\b|\bnot just\b|\bor not\b|\bno\. ?\d`)
	// opposes is any word a source can deny something with. It is wide on
	// purpose: a word too many here lets one claim more through to the other
	// checks, and a word missing drops a sound one.
	opposes = regexp.MustCompile(`(?i)\b(?:not|never|cannot|neither|nor|no|non|none|nothing|nobody|\w+n['’]t|without|fail\w*|lack\w*|absen\w*|unable|only|few|fewer|little|hardly|rarely|seldom|scarcely|barely|rather|instead|less|zero|avoid\w*|prevent\w*|preclude\w*|exclu\w*|missing|omit\w*|ignor\w*|prohibit\w*|forb\w+|refus\w*|reject\w*|deni\w*|deny\w*|stop\w*|limit\w*|independen\w*|free|remov\w*|eliminat\w*|deletes?|deleted|deletion|too|unlike|beyond|outside|sole\w*|difficult\w*|remain\w*|open|otherwise|vanish\w*|un[a-ce-hj-su-z]\w{3,}|unt\w+ed|inability|inaccura\w+|inadequa\w+|incapable|incomplete\w*|inconsistent\w*|inconsistenc\w+|incorrect\w*|indirect\w*|ineffective\w*|inefficien\w+|infeasib\w+|infinite\w*|insecur\w+|insignificant\w*|instabilit\w+|insufficien\w+|invalid\w*|invisib\w+|impossib\w+|impractical\w*|imprecis\w+|improbab\w+|irrelevan\w+|irreversib\w+|illegal\w*|illegib\w+|disallow\w*|disagree\w*|disabled?|disabling|discontinu\w+|disjoint\w*|dissimilar\w*)\b|[≠≢∉∄]|\b6[=≡]|∈ ?/`)
)

// reversed says why a claim is refused that disagrees with its quote about
// "not", or "". The quote is the paper's own words either way, so matching it
// cannot show this. Both were real on 2026-12-25, from qwen3.5:4b and an
// earlier run:
//
//   - "Opus 4.8 21, GPT-5.5 16", counts of ciphers broken, became those
//     models "do not break schemes".
//   - "no mandatory authentication requirements" became requirements that
//     "are mandatory".
func reversed(claim, quote, source string) string {
	if mayDeny(claim) && denies.MatchString(plain(claim)) {
		if !slices.ContainsFunc(sentencesOf(quote, source), opposes.MatchString) {
			return "claim denies something its source sentence does not"
		}
		return ""
	}
	if mayDeny(quote) && assertsDenied(claim, quote) && !opposes.MatchString(claim) {
		return "claim asserts what its quote denies"
	}
	return ""
}

// mayDeny reports that text may hold a word denies matches: each has "no",
// "ne" or "n't" in it. It reads bytes because every claim comes this way and
// few deny anything: the patterns alone made Parse three times slower.
func mayDeny(text string) bool {
	for i := 1; i < len(text); i++ {
		if text[i-1]|0x20 != 'n' {
			continue
		}
		switch text[i] | 0x20 {
		case 'o', 'e', '\'', 0xe2: // 0xe2 opens a typeset apostrophe
			return true
		}
	}
	return false
}

// plain is text without the phrases that only look like a denial.
func plain(text string) string { return deniesNothing.ReplaceAllString(text, " ") }

// deniedWords is how many words after a negation are read as what it denies.
const deniedWords = 3

// assertsDenied reports that the words right after a negation in quote are
// all in claim.
func assertsDenied(claim, quote string) bool {
	stated := wordsOf(claim)
	for _, at := range denies.FindAllStringIndex(quote, -1) {
		denied := wordsOf(quote[at[1]:])
		denied = denied[:min(deniedWords, len(denied))]
		if len(denied) > 0 && !slices.ContainsFunc(denied, func(w string) bool { return !slices.Contains(stated, w) }) {
			return true
		}
	}
	return false
}

// claimWord is a word of a claim or quote, for comparing the two.
var claimWord = regexp.MustCompile(`[\p{L}\p{N}]+`)

func wordsOf(text string) []string { return claimWord.FindAllString(strings.ToLower(text), -1) }
