// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

// Package contrast compares a sentence with the text it is said to rest on. It
// finds sentences that say the opposite of the text, and sentences that say more
// than it does. It compares words, so it finds some of them and never all: a
// sentence it passes is not thereby supported.
package contrast

import (
	"regexp"
	"slices"
	"strings"
)

const (
	minShared     = 2 // subjects an opposite needs in common with the text's
	minDenied     = 3 // subjects a denied clause needs in common
	deniedPercent = 60
	alikePercent  = 80
	denialReach   = 5 // words before a word in which a denial counts for it
	around        = 7 // words on each side of an opposite that say of what
	nearest       = 3
)

var (
	clausePat = regexp.MustCompile(`[,;:.()—]|\b(?:while|whereas|although|though|but|however|because|since|which|whose)\b`)
	partPat   = regexp.MustCompile(`[,.;:()—]|\b(?:while|whereas|although|though|but|however|because|since|which|who|when|where|if|despite|so|and|as|until|unless|except)\b`)
	// ownPart begins a part of its own: what it denies is not what came before.
	ownPart = regexp.MustCompile(`\b(?:without|not (?:merely|just|only|simply|because))\b`)
	failPat = regexp.MustCompile(`\bfail(?:s|ed)? to\b`)
	lackPat = regexp.MustCompile(`\b(?:lack(?:s|ed|ing)?|absence of|absent)\b`)
	// veiledPat denies in other words: "unquantified", "leaves out". What a
	// denial beside it amounts to cannot be told.
	veiledPat = regexp.MustCompile(`\bun(?:known|clear|\w+ed)\b|\bmissing\b|\ble(?:ave|aves|aving|ft) out\b|\b(?:exclud|omit)\w+`)
	thanPat   = regexp.MustCompile(`\b(?:outperform\w*|surpass\w*|exceed\w*|beats?|better than|(?:higher|greater|larger|more|faster|lower|smaller|less|fewer|slower|worse|stronger|weaker|longer|shorter)\b[^.;,]{0,40}?\bthan)\b`)
)

// Text is a text read for comparison. It is read once however often it is
// compared.
type Text struct {
	cues    []cue
	parts   []part
	versus  *versus
	words   map[string]bool // every word but plain ones and denials
	denials []string
	veiled  bool
}

// cue is an opposite, with the subjects before and after it.
type cue struct {
	sense
	amount        bool
	before, after []string
}

// part is a piece of a sentence that a denial covers whole.
type part struct {
	denied bool
	about  map[string]bool
}

// versus is a comparison of two things.
type versus struct {
	left, right map[string]bool
	up          bool
}

// Read reads a text.
func Read(text string) Text {
	text = lackPat.ReplaceAllString(failPat.ReplaceAllString(lower(text), " not "), " no ")
	out := Text{cues: readCues(text), parts: readParts(text), versus: readVersus(text), veiled: veiledPat.MatchString(text), words: map[string]bool{}}
	for _, w := range wordPat.FindAllString(text, -1) {
		if denials[w] {
			out.denials = append(out.denials, w)
		} else if !plain[w] {
			out.words[w] = true
		}
	}
	return out
}

func readCues(text string) []cue {
	var out []cue
	for _, clause := range clausePat.Split(text, -1) {
		words := wordPat.FindAllString(clause, -1)
		for i, w := range words {
			s, ok := senses[w]
			if !ok {
				continue
			}
			s.up = s.up != denied(words[:i])
			out = append(out, cue{sense: s, amount: amounts[w], before: subjects(words[max(0, i-around):i]), after: subjects(words[i+1 : min(len(words), i+1+around)])})
		}
	}
	return out
}

// denied reports whether the word after these is denied: "never fails to
// improve" says that it improves.
func denied(before []string) bool {
	out := false
	for _, w := range slices.Backward(before[max(0, len(before)-denialReach):]) {
		if reach[w] {
			break
		}
		out = out != denials[w]
	}
	return out
}

func readParts(text string) []part {
	var out []part
	for _, piece := range partPat.Split(ownPart.ReplaceAllString(text, ",$0"), -1) {
		p := part{about: map[string]bool{}}
		for _, w := range wordPat.FindAllString(piece, -1) {
			if denials[w] {
				p.denied = !p.denied
			} else if !plain[w] && len(w) > 2 {
				p.about[stem(w)] = true
			}
		}
		if len(p.about) >= minDenied {
			out = append(out, p)
		}
	}
	return out
}

// readVersus reads the text's one comparison. With two it cannot be told which
// is meant.
func readVersus(text string) *versus {
	found := thanPat.FindAllStringIndex(text, 2)
	if len(found) != 1 {
		return nil
	}
	at := found[0]
	before, after := text[:at[0]], text[at[1]:]
	before = before[strings.LastIndex(before, ",")+1:]
	if end := strings.IndexAny(after, ",;."); end >= 0 {
		after = after[:end]
	}
	// The pattern begins with the word that says which side is up.
	out := &versus{up: senses[wordPat.FindString(text[at[0]:])].up}
	left, right := setOf(subjects(wordPat.FindAllString(before, -1))), setOf(subjects(wordPat.FindAllString(after, -1)))
	out.left, out.right = without(left, right), without(right, left)
	return out
}

func without(a, b map[string]bool) map[string]bool {
	out := map[string]bool{}
	for w := range a {
		if !b[w] {
			out[w] = true
		}
	}
	return out
}

// Reverses reports that said says the opposite of source: a contrary word or a
// denial for the same thing, or two things compared the other way round.
func Reverses(said, source Text) bool {
	if len(said.denials) != len(source.denials) && (said.veiled || source.veiled) {
		return false
	}
	if said.versus.compares(source.versus, false) {
		return false
	}
	return slices.ContainsFunc(said.cues, func(c cue) bool {
		return (!said.holdsBoth(c.pair) || !source.holdsBoth(c.pair)) && c.reverses(source.cues)
	}) ||
		said.versus.compares(source.versus, true) || said.denies(source)
}

// holdsBoth reports both words of a pair in one text: "worst when it is small
// and best when it is large". Which goes with what cannot be told by the words
// around them.
func (t Text) holdsBoth(pair int) bool {
	var up, down bool
	for _, c := range t.cues {
		if c.pair == pair {
			up, down = up || c.up, down || !c.up
		}
	}
	return up && down
}

// tally holds how much the closest agreeing and the closest contrary passage of
// a source have in common with what is said.
type tally struct{ same, opposite int }

func (t *tally) add(n int, agrees bool) {
	if agrees {
		t.same = max(t.same, n)
	} else {
		t.opposite = max(t.opposite, n)
	}
}

// contrary reports a contrary passage that is clearly the closer one.
func (t *tally) contrary(least int) bool { return t.opposite >= least && t.same < t.opposite-1 }

// reverses compares the cue with those of its pair about the same thing.
func (c cue) reverses(source []cue) bool {
	about := setOf(slices.Concat(first(c.after), last(c.before)))
	var found tally
	for _, s := range source {
		if s.pair == c.pair && !c.ofOther(s) {
			found.add(shared(about, setOf(slices.Concat(s.after, s.before)))+c.beside(s), s.up == c.up)
		}
	}
	return found.contrary(minShared)
}

// ofOther reports two amounts that are said of different things.
func (c cue) ofOther(s cue) bool {
	return c.amount && s.amount && len(c.after) > 0 && len(s.after) > 0 && shared(c.next(), setOf(first(s.after))) == 0
}

// next is the two subjects after the word.
func (c cue) next() map[string]bool { return setOf(c.after[:min(2, len(c.after))]) }

// beside counts the subjects that stand next to both words.
func (c cue) beside(s cue) int {
	return shared(c.next(), setOf(first(s.after))) +
		shared(setOf(c.before[max(0, len(c.before)-2):]), setOf(last(s.before)))
}

func first(words []string) []string { return words[:min(nearest, len(words))] }
func last(words []string) []string  { return words[max(0, len(words)-nearest):] }

// compares reports a comparison of the same two things as the source's, that
// comes to the contrary or not: with the sides changed over, the contrary word
// says the same.
func (v *versus) compares(source *versus, contrary bool) bool {
	if v == nil || source == nil {
		return false
	}
	left, right := source.left, source.right
	if (v.up == source.up) == contrary {
		left, right = right, left
	}
	kept, crossed := min(shared(v.left, left), shared(v.right, right)), shared(v.left, right)+shared(v.right, left)
	return kept > 0 && crossed <= kept
}

// denies reports a part of t that denies what the source says of the same
// thing, or says what the source denies.
func (t Text) denies(source Text) bool {
	if len(t.denials) == len(source.denials) && 100*shared(t.words, source.words) >= alikePercent*min(len(t.words), len(source.words)) {
		return false
	}
	return slices.ContainsFunc(t.parts, func(p part) bool {
		var found tally
		for _, s := range source.parts {
			found.add(shared(p.about, s.about), s.denied == p.denied)
		}
		return found.contrary(minDenied) && 100*found.opposite >= deniedPercent*len(p.about)
	})
}

// Closeness is how many of t's words other holds, as a percentage.
func (t Text) Closeness(other Text) int {
	return 100 * shared(t.words, other.words) / max(1, len(t.words))
}
