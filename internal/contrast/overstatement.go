// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package contrast

import (
	"regexp"
	"slices"
)

// degree is a way of saying more than a text does: words that go further
// (beyond), and those that show the text goes that far itself (held).
type degree struct {
	name         string
	beyond, held *regexp.Regexp
	// except is a use of those words that goes no further.
	except *regexp.Regexp
}

var hedge = words(`may|might|could|can|would|suggest(?:s|ed|ing)?|indicate[sd]?|indicating|appear(?:s|ed)?|seem(?:s|ed)?|preliminary|potential(?:ly)?|possibl[ey]|probabl[ey]|perhaps|likely|tend(?:s|ed)?|hypothesi[sz]\w+|partly|partially|in part|mostly|mainly|largely|primarily|generally|typically|usually|often|sometimes|some|up to|at least|at most|about|around|approximately|roughly|nearly|almost`)

// Hedges counts the words that keep a statement from being a certain or an
// exact one.
func Hedges(text string) int { return len(hedge.FindAllStringIndex(text, -1)) }

func words(pattern string) *regexp.Regexp { return regexp.MustCompile(`(?i)\b(?:` + pattern + `)\b`) }

var degrees = []degree{
	{
		name:   "never",
		beyond: words(`never|impossible|no (?:\w+ ){0,3}(?:cost|limit\w*|effect|risk|loss|assumptions?)`),
		held:   words(`no|not|none|never|neither|nor|without|cannot|\w+n['’]t|lack\w*|absent|absence|fail\w*|zero|unable|instead|un\w+|prohibit\w*|at most|largest|maximum`),
	},
	{
		name:   "proof",
		beyond: words(`prov(?:es?|ed|en|ing)|guarantee[sd]?|definitive(?:ly)?|conclusive(?:ly)?|unequivocal(?:ly)?|undoubtedly|inevitabl[ey]|certainly`),
		held:   words(`prov(?:e|es|ed|en|ing)|proofs?|guarantee\w*|theorem|lemma|demonstrate\w*|demonstrati\w+|establish\w*|certif\w+|ensur\w+`),
		except: words(`prove[sd]? (?:to be|more|less|\w+er|\w+ful|\w+ble|\w+ive)`),
	},
	{
		name:   "the only one",
		beyond: words(`(?:is|are|was|were|as) the (?:only|sole)|solely`),
		held:   words(`only|sole(?:ly)?|unique(?:ly)?|exclusive(?:ly)?|the one|single|just|merely|alone`),
	},
	{
		name:   "necessity",
		beyond: words(`must|necessary|indispensable`),
		held:   words(`must|need\w*|necessary|necessarily|require\w*|requiring|essential|should|have to|has to|mandatory|only|unless|depend\w*`),
	},
	{
		name:   "completeness",
		beyond: words(`eliminat\w+|completely|entirely|perfect(?:ly)?|virtually (?:all|every|no)|fully (?:solv|resolv|eliminat|explain|remov)\w+|optimal`),
		held:   words(`eliminat\w+|remov\w+|avoid\w*|no|zero|without|complete\w*|entire\w*|full\w*|perfect\w*|optimal\w*|exact\w*|whole|total\w*|prevent\w*|solv\w+|100|thorough\w*|discard\w*|drop\w*|not|partial\w*|best`),
	},
	{
		name:   "a large degree",
		beyond: words(`drastic(?:ally)?|exponentially|dramatic(?:ally)?|vastly|far (?:more|better|less|higher|lower)|enormous(?:ly)?|radical(?:ly)?`),
		held:   words(`drastic\w*|exponential\w*|dramatic\w*|vast\w*|far|substantial\w*|significant\w*|strong\w*|marked\w*|large\w*|order\w*|much|great\w*|considerabl\w+|sharp\w*|highly|extreme\w*`),
	},
	{
		// "every burst" may be context the claim adds; "every method" and
		// "always" make a result general.
		name:   "every case",
		beyond: words(`always|universal(?:ly)?|invariably|regardless of|whatever the|(?:every|any|all)\s+(?:\w+[ -]){0,2}(?:existing|other|known|previous|possible|(?:task|dataset|setting|case|method|model|condition|system|benchmark|problem|scenario|situation|type|kind|domain|application|graph|approach|patient|population|region|environment|context)s?)`),
		held:   words(`always|every\w*|all|any|universal(?:ly)?|invariably|regardless|whatever|each|both|consistently|across|throughout|in general|generally|entire(?:ly)?|whole|fully|complete(?:ly)?`),
	},
}

var (
	clauseEnd = regexp.MustCompile(`[,;:.()]`)
	causePat  = words(`caus\w+|leads? to|led to|results? in|resulted in|prevents?|prevented|because of|due to|drives?|drove|driven by|produces?|responsible for`)
	linkPat   = words(`associate\w*|associati\w+|correlat\w+|linked|related|relationship`)
)

// stated reports that text goes so far, and does not deny it: "does not
// guarantee" claims nothing.
func (d degree) stated(text string) bool {
	if d.except != nil && d.except.MatchString(text) {
		return false
	}
	text = lower(text)
	found := d.beyond.FindAllStringIndex(text, -1)
	return len(found) > 0 && !slices.ContainsFunc(found, func(at []int) bool { return deniedBefore(text[:at[0]]) })
}

// deniedBefore reports a denial among the last words of the clause that text
// breaks off in.
func deniedBefore(text string) bool {
	clauses := clauseEnd.Split(text, -1)
	words := wordPat.FindAllString(clauses[len(clauses)-1], -1)
	return slices.ContainsFunc(words[max(0, len(words)-denialReach):], func(w string) bool { return denials[w] })
}

// Overstates names what said claims beyond source, or returns "".
func Overstates(said, source string) string {
	for _, d := range degrees {
		if d.stated(said) && !d.held.MatchString(source) {
			return d.name
		}
	}
	if linkPat.MatchString(source) && !causePat.MatchString(source) && causePat.MatchString(said) && !linkPat.MatchString(said) {
		return "a cause"
	}
	return ""
}
