// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package validate

import (
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/sebastienrousseau/draft/claims"
)

// stemLen is how much of a word must agree for two forms of it to count as
// one: "authenticating" is in a passage that has "authentication".
const stemLen = 5

// KeepsToPassage reports that every word of a heading that says something is
// also in the passage it heads, in some form and in the same order, and that
// a "not", "all", "may" or "except" there, or what a "lowest" is measured
// among, is not lost. A heading the model reached for its own words in is
// where it overstates: "The Vulnerable Foundation of Modern Cryptography"
// headed a passage on one scheme's proof. In another order the right words
// can say something else: "where LLMs have advanced fastest" came back as
// "Cryptanalysis advances fastest with LLMs" (2607.18538, 2026-12-25).
//
// It must keep to one sentence: "Full-strength breaks. Across the five
// models, 14 schemes were broken" made "Full-strength breaks five models".
func KeepsToPassage(heading, passage string) bool {
	return slices.ContainsFunc(strings.SplitAfter(passage, ". "), func(s string) bool { return keepsTo(heading, s) })
}

func keepsTo(heading, sentence string) bool {
	h, p := strings.ToLower(heading), strings.ToLower(sentence)
	if losesAPart(h, p) || turnedRound(h, p) || lostBound(h, p) || lostNumber(h, p) || lostWhole(h, p) != "" || lostField(h, p) != "" ||
		slices.ContainsFunc(headingLimits, func(limit *regexp.Regexp) bool { return dropsAny(limit, h, p) }) {
		return false
	}
	if !denies.MatchString(h) {
		return inOrder(h, p)
	}
	// What is denied stays in its clause: "even when models fail, they
	// typically identify the class" was headed "Models fail identify
	// vulnerability class" (2607.18538, 2026-12-31).
	return slices.ContainsFunc(clauseEnd.Split(p, -1), func(clause string) bool { return inOrder(h, clause) })
}

// inOrder reports that the words of h that say something are in p, in h's
// order, and that h does not stop short.
func inOrder(h, p string) bool {
	in := paraWordPat.FindAllString(p, -1)
	for _, w := range paraWordPat.FindAllString(h, -1) {
		if linkWords[w] {
			continue
		}
		at := slices.IndexFunc(in, func(o string) bool { return sameStem(w, o) })
		if at < 0 {
			return false
		}
		in = in[at+1:]
	}
	return !cutShort(h, in)
}

var (
	denies    = regexp.MustCompile(`\b(?:not?|never|none|neither|without|cannot|lacks?|fail(?:s|ed)?)\b`)
	clauseEnd = regexp.MustCompile(`[,;:] `)
	// ofMany is one of several alike: "patient #3".
	ofMany = regexp.MustCompile(`\b(\p{L}+) #\d`)
)

// lostNumber reports that h leaves out which of several p speaks of: what
// "Patient #3 reported" was headed "Patient reported stable symptoms"
// (PMC13869760, 2026-12-31).
func lostNumber(h, p string) bool {
	m := ofMany.FindStringSubmatch(p)
	return m != nil && strings.Contains(h, m[1]) && !ofMany.MatchString(h)
}

// goesOn is a word that a statement needs what follows of: its object,
// its condition or what it is a part of. "Acquisition parameters were" was a
// heading (PMC13534601, 2026-12-31).
var goesOn = map[string]bool{"a": true, "an": true, "the": true, "if": true, "when": true, "unless": true, "that": true, "of": true, "to": true, "from": true, "by": true, "is": true, "are": true, "was": true, "were": true}

// cutShort reports that h stops before its statement does, rest being what
// its sentence goes on with: "Task is counted as broken" left out "if the
// agent produces a working attack" (2607.18538, 2026-12-25).
func cutShort(h string, rest []string) bool {
	words := paraWordPat.FindAllString(h, -1)
	if len(rest) > 0 && strings.HasSuffix(h, "ed") && !linkWords[rest[0]] && !strings.HasSuffix(rest[0], "ly") {
		return true // "Analysis of 404 genomes identified", but what?
	}
	return (len(rest) > 0 && goesOn[rest[0]]) || (len(words) > 0 && (goesOn[words[len(words)-1]] || hedges.MatchString(words[len(words)-1])))
}

var (
	hedges = regexp.MustCompile(`\b(?:may|might|could|potential(?:ly)?|possibl[ey]|likely)\b`)
	// tries is something set out to be done, which is not yet done: "must
	// attempt to break it" was headed "An agent breaks algorithm" (2607.18538,
	// 2026-12-26).
	tries = regexp.MustCompile(`\b(?:must|should|attempt(?:s|ed|ing)? to|tr(?:y|ies|ied|ying) to|aims? to|plans? to)\b`)
	// asked is a question, not its answer: "shows whether units also exhibit
	// concentrated attribution" was headed as if they do (2611.10697,
	// 2026-12-31).
	asked      = regexp.MustCompile(`\bwhether\b`)
	exceptions = regexp.MustCompile(`\b(?:except|unless|if|at the (?:cost|expense))\b`)
	inPart     = regexp.MustCompile(`\b(?:partly|partially|in part|to some (?:extent|degree))\b`)
)

// headingLimits are the kinds of word a heading keeps one of.
var headingLimits = []*regexp.Regexp{hedges, tries, asked, exceptions, inPart}

// dropsAny reports that p has a word of limit and h has none.
func dropsAny(limit *regexp.Regexp, h, p string) bool {
	return limit.MatchString(p) && !limit.MatchString(h)
}

// linkWords carry no fact of their own.
var linkWords = map[string]bool{
	"a": true, "an": true, "and": true, "as": true, "at": true, "by": true, "for": true, "from": true, "how": true, "in": true,
	"is": true, "of": true, "on": true, "or": true, "s": true, "the": true, "to": true, "what": true, "where": true, "with": true, "are": true,
}

func sameStem(a, b string) bool {
	return a == b || (len(a) >= stemLen && len(b) >= stemLen && a[:stemLen] == b[:stemLen])
}

// The length, in words, of a restatement.
const minRestatedWords, maxRestatedWords = 5, 30

// qualifiers are words that limit a statement. One the quotation has and its
// said drops makes it say more: "at least as good as" became
// "outperforms", and "essentially correct" "correct" (2026-12-25).
var qualifiers = regexp.MustCompile(`\b(?:at least|at most|up to|in places|in part|in (?:some|many|most) cases|only|about|around|roughly|approximately|nearly|almost|essentially|typically|generally|usually|often|sometimes|several|primarily|mostly|largely|some|most|may|might|can|likely|partly|partially|mainly|except|excluding|unless)\b`)

// wholes say that a statement holds for each of its subjects: "solved by all
// five models" came back as "five models solve them together".
var wholes = regexp.MustCompile(`\b(?:all|any|both|each|every)\b`)

// signs say that something is evidence and not proof: attacks that "point
// towards genuine cryptanalysis capabilities" came back as "models find
// genuine cryptanalysis capabilities" (2607.18538, 2026-12-30).
var signs = regexp.MustCompile(`\b(?:points? (?:to|towards?)|pointing (?:to|towards?)|suggest\w*|indicate[sd]?|indicating|appears? to|seems? to|hints? at)\b`)

// means says what somebody used to do a thing. Without it the means does it:
// "using search engines, we identify 7,973 servers" came back as "search
// engines identify 7,973 servers" (2605.22333, 2026-12-30).
var means = regexp.MustCompile(`\b(?:using|with|by|through|via)\b`)

// usingWe opens a sentence with the means and goes on with who used it.
var usingWe = regexp.MustCompile(`^(?:by )?using\b[^.]*, we\b`)

// lostWhole is the "all" of q that t leaves out, or "".
func lostWhole(t, q string) string {
	if wholes.MatchString(t) {
		return ""
	}
	return wholes.FindString(q)
}

// comparator stands between the two things a sentence compares.
var comparator = regexp.MustCompile(`\b(?:as [a-z]+ as|than|ahead of|behind|outperform\w*|exceeds?|surpass\w*)\b`)

// turnsComparison reports that t puts a word on the other side of q's
// comparison, or has none: "Greedy is at least as good as the proposed agent"
// came back as "The proposed agent is at least as good as greedy".
func turnsComparison(t, q string) bool {
	a, b := comparator.FindStringIndex(t), comparator.FindStringIndex(q)
	if b == nil {
		return false
	}
	if a == nil {
		return true
	}
	before, after := paraWordPat.FindAllString(q[:b[0]], -1), paraWordPat.FindAllString(q[b[1]:], -1)
	return crosses(t[:a[0]], after, before) || crosses(t[a[1]:], before, after)
}

// crosses reports a word of side that is in there and not in here.
func crosses(side string, there, here []string) bool {
	has := func(in []string, w string) bool {
		return slices.ContainsFunc(in, func(o string) bool { return sameStem(w, o) })
	}
	return slices.ContainsFunc(paraWordPat.FindAllString(side, -1), func(w string) bool {
		return !linkWords[w] && has(there, w) && !has(here, w)
	})
}

// judgements are comparisons and numbers written out. One the quotation does
// not have is the model's own.
var judgements = regexp.MustCompile(`\b(?:higher|lower|better|worse|best|worst|greater|smaller|larger|fewer|faster|slower|stronger|weaker|more|less|highest|lowest|outperform\w*|because|proves?|always|never|every|everywhere|all|none|must|should|minimum|maximum|\w+teen|(?:twen|thir|for|fif|six|seven|eigh|nine)ty(?:-\w+)?|hundred|thousand|million|half|double|twice)\b`)

// counts are small numbers written out, which no check on figures sees:
// "several vendors, and 9 vulnerabilities" came back as "nine vendors"
// (2605.22333, 2026-12-30).
var counts = regexp.MustCompile(`\b(?:two|three|four|five|six|seven|eight|nine|ten|eleven|twelve)\b`)

// denials are the ways to say no. One more or one fewer than the quotation has
// turns it round: "far from saturated" came back as "not far from saturated".
var denials = regexp.MustCompile(`\b(?:no|not|cannot|never|none|nobody|nothing|neither|nor|without|unable|hardly|barely|rarely|seldom|far from|fail(?:s|ed|ing)?|lack(?:s|ed|ing)?)\b|n['’]t\b`)

// turnedRound reports that one of t and q says no and the other does not, or
// that one has a denial more, which cancels another.
func turnedRound(t, q string) bool {
	a, b := len(denials.FindAllString(t, -1)), len(denials.FindAllString(q, -1))
	return (a == 0) != (b == 0) || a%2 != b%2
}

var (
	speaksOfAuthors = regexp.MustCompile(`\bauthors?\b`)
	speaksAsSource  = regexp.MustCompile(`\b(?:we|our|ours|us)\b`)
	speaksOfText    = regexp.MustCompile(`\bthe (?:text|passage|quote|quotation|statement|sentence)\b`)
	firstPerson     = regexp.MustCompile(`\b(?:we|our|ours|us|authors?)\b`)
)

// maxNewWords is the share of a restatement's words, link words aside, that may
// be in no form in its quotation.
const maxNewWords = 1.0 / 3

// RestatementFault is what is wrong with said as a restatement of quote, or "".
// It reads words, not meaning, so one that passes can still be false.
func RestatementFault(said, quote string) string {
	t, q := strings.ToLower(said), strings.ToLower(quote)
	for _, fault := range []string{shapeFault(said), voiceFault(t, q), wordFault(t, q), aimFault(t, q), figureFault(said, quote)} {
		if fault != "" {
			return fault
		}
	}
	if ok, why := claims.Verify(claims.Record{Claim: said, SourceQuote: quote}, quote); !ok {
		return "fails the claim check (" + why + ")"
	}
	if turnedRound(t, q) {
		return "says no where its quotation does not, or the other way round"
	}
	return ""
}

func shapeFault(said string) string {
	n := len(strings.Fields(said))
	if n < minRestatedWords || n > maxRestatedWords || strings.Contains(said, "\n") || sentenceCount(said) != 1 {
		return "is not one short sentence"
	}
	return ""
}

// voiceFault is what is wrong with who speaks in t, or of what, q being lowered too.
func voiceFault(t, q string) string {
	switch {
	case speaksAsSource.MatchString(t):
		return "speaks as the source's authors"
	case speaksOfText.MatchString(t):
		return "speaks of the quotation, not of what it says"
	case speaksOfAuthors.MatchString(t) && !firstPerson.MatchString(q):
		return "brings in the authors"
	}
	return ""
}

// dropFault is what t leaves out of q that its statement rests on.
func dropFault(t, q string) string {
	if w := missingFrom(qualifiers.FindAllString(q, -1), t); w != "" {
		return fmt.Sprintf("drops %q", w)
	}
	if w := lostWhole(t, q); w != "" {
		return fmt.Sprintf("drops %q", w)
	}
	if signs.MatchString(q) && !signs.MatchString(t) && !hedges.MatchString(t) {
		return fmt.Sprintf("drops %q", signs.FindString(q))
	}
	if usingWe.MatchString(q) && !means.MatchString(t) {
		return `drops "using"`
	}
	if w := lostField(t, q); w != "" {
		return fmt.Sprintf("drops what %q is measured among", w)
	}
	return ""
}

var (
	// onlyBound is "only" with the word it limits, and shouldDo a duty.
	onlyBound = regexp.MustCompile(`\bonly (?:if|when|where|after|before|at|for|with|by|in)\b`)
	shouldDo  = regexp.MustCompile(`\bshould \p{Ll}`)
	mustDo    = regexp.MustCompile(`\bmust \p{Ll}`)
	// countOfThings is a figure and the word after it, and listedFigure one
	// that a comma or a bracket closes, with nothing it counts.
	countOfThings = regexp.MustCompile(`\b(\d[\d,.]*) (\p{Ll}+)`)
	closesFigure  = regexp.MustCompile(`^[,;)]`)
	moreFigures   = regexp.MustCompile(`^(?:[,.]\d|, ?(?:(?:and|or) )?\d)`)
	aYear         = regexp.MustCompile(`^(?:19|20)\d\d$`)
)

// boundFault is what t does to a condition, a duty or a bare figure of q:
// "affected only if" came back as "only a chirp is affected if", and "length
// 512, documents/second" as "512 documents per second" (2026-12-30).
func boundFault(t, q string) string {
	if w := onlyBound.FindString(q); w != "" && !strings.Contains(t, w) && strings.Contains(t, "only") {
		return fmt.Sprintf("moves %q", w)
	}
	if shouldDo.MatchString(q) && !mustDo.MatchString(q) && mustDo.MatchString(t) && !shouldDo.MatchString(t) {
		return "turns should into must"
	}
	return madeUpUnit(t, q)
}

// madeUpUnit is what is wrong with a figure t counts things with and q does not.
func madeUpUnit(t, q string) string {
	for _, m := range countOfThings.FindAllStringSubmatch(t, -1) {
		if !linkWords[m[2]] && !aYear.MatchString(m[1]) && standsBare(m[1], q) {
			return "gives " + m[1] + " a unit"
		}
	}
	return ""
}

// standsBare reports that q has the figure n, and that each time a comma or a
// bracket closes it. One in a list of figures shares the unit of the last.
func standsBare(n, q string) bool {
	found := false
	for _, loc := range regexp.MustCompile(`(?:^|[^\d.,])`+regexp.QuoteMeta(n)+`\b`).FindAllStringIndex(q, -1) {
		rest := q[loc[1]:]
		if moreFigures.MatchString(rest) || !closesFigure.MatchString(rest) {
			return false
		}
		found = true
	}
	return found
}

// wordFault is what is wrong with the words t keeps, drops and adds.
func wordFault(t, q string) string {
	if strings.Contains(joinWords(q), joinWords(t)) || longestRun(t, q) >= copiedRun {
		return "only repeats its quotation"
	}
	if fault := dropFault(t, q); fault != "" {
		return fault
	}
	if fault := boundFault(t, q); fault != "" {
		return fault
	}
	if turnsComparison(t, q) {
		return "changes which of two things is compared with the other"
	}
	if w := missingFrom(append(judgements.FindAllString(t, -1), counts.FindAllString(t, -1)...), q); w != "" {
		return fmt.Sprintf("adds %q", w)
	}
	if fault := adverbOrObjectFault(t, q); fault != "" {
		return fault
	}
	if newWords(t, q) > maxNewWords {
		return "is mostly words its quotation lacks"
	}
	return ""
}

var (
	// aim is what something was used for, which says nothing of its success:
	// "Model 4 was applied to establish the mediating effect" came back as
	// "Model 4 established" it, and once that was refused as "Model 4 found" it
	// (PMC13912649, 2026-12-30), so the aim has to be told as one. Only verbs
	// that claim a success count: what was applied to test something did test it.
	aim  = regexp.MustCompile(`\b(?:applied|used|employed|conducted|performed|designed|developed|proposed|intended|introduced|built) to (establish|demonstrate|confirm|prove|show|verify|validate|ensure|improve|reduce|prevent|eliminate|achieve|solve|enhance)\b`)
	toDo = regexp.MustCompile(`\bto (\p{Ll}+)`)
	// runsThrough is what an indirect effect passes through, and indirectly the
	// word that is said to be indirect: an "indirect effect through the
	// activation of motivation" came back as "indirectly activating" it, which
	// is the direct part (the same digest).
	runsThrough = regexp.MustCompile(`\bindirect \p{Ll}+ (?:\p{Ll}+ ){0,6}?(?:through|via|by) (?:the )?(\p{Ll}+)`)
	indirectly  = regexp.MustCompile(`\bindirectly (\p{Ll}+)`)
)

// aimFault is what is wrong with how t tells an aim or an indirect effect of q.
func aimFault(t, q string) string {
	said := toDo.FindAllStringSubmatch(t, -1)
	for _, m := range aim.FindAllStringSubmatch(q, -1) {
		if !slices.ContainsFunc(said, func(s []string) bool { return sameStem(s[1], m[1]) }) {
			return fmt.Sprintf("turns the aim to %q into a result", m[1])
		}
	}
	through, called := runsThrough.FindStringSubmatch(q), indirectly.FindStringSubmatch(t)
	if through != nil && called != nil && sameStem(through[1], called[1]) {
		return `calls what "indirect" runs through indirect`
	}
	return ""
}

// identifier is a name with a number in it: "CVE-2025-61510", "AES-256".
var identifier = regexp.MustCompile(`\b\p{L}[\p{L}\p{N}]*(?:-[\p{L}\p{N}]+)*-\p{N}[\p{L}\p{N}-]*`)

// digits is one run of them.
var digits = regexp.MustCompile(`\d+`)

// cutIdentifier is an identifier of quote that said gives only the number of,
// or "": "CVE-2025-61510" came back as "CVE ID 61510", which names nothing.
func cutIdentifier(said, quote string) string {
	elsewhere := digits.FindAllString(identifier.ReplaceAllString(quote, " "), -1)
	left := said
	names := identifier.FindAllString(quote, -1)
	for _, name := range names {
		left = strings.ReplaceAll(left, name, " ")
	}
	for _, d := range digits.FindAllString(left, -1) {
		if slices.Contains(elsewhere, d) {
			continue
		}
		if i := slices.IndexFunc(names, func(name string) bool { return slices.Contains(digits.FindAllString(name, -1), d) }); i >= 0 {
			return names[i]
		}
	}
	return ""
}

func figureFault(said, quote string) string {
	if name := cutIdentifier(said, quote); name != "" {
		return "cuts short " + name
	}
	stated := claims.Numbers(quote)
	for f := range claims.Numbers(said) {
		if !stated[f] {
			return "adds the figure " + f
		}
	}
	if m := shareOfWhole.FindStringSubmatch(quote); m != nil && !shareOfWhole.MatchString(said) && strings.Contains(said, m[1]) {
		return "does not say what " + m[1] + "% is a share of"
	}
	wholesOf := outOf.FindAllStringSubmatch(quote, -1)
	for _, m := range outOf.FindAllStringSubmatch(said, -1) {
		if !slices.ContainsFunc(wholesOf, func(o []string) bool { return o[1] == m[1] }) {
			return "takes a share of " + m[1] + ", which its quotation does not"
		}
	}
	return ""
}

// outOf is what a share is a share of. "102 of 119 servers (85.7%)" came
// back as "85.7% of the 102 servers": each figure right, and the claim not.
var outOf = regexp.MustCompile(`(?i)\bof (?:the |all |its |these )?(\d[\d,.]*\d|\d)`)

// shareOfWhole is a share with what it is a share of: "22.435% of the total
// variance" came back as "accounts for 22.435%" (PMC13912649, 2026-12-30).
var shareOfWhole = regexp.MustCompile(`(\d[\d.,]*)\s?% of\b`)

// joinWords is lowered text as its words alone, spaced, with one at each end
// so that a word is only ever found whole.
func joinWords(lowered string) string {
	return " " + strings.Join(paraWordPat.FindAllString(lowered, -1), " ") + " "
}

// copiedRun is how many of its sentence's words in a row make a restatement a
// quotation without its marks.
const copiedRun = 12

// longestRun is the most words in a row that t and q share.
func longestRun(t, q string) int {
	a, b := paraWordPat.FindAllString(t, -1), paraWordPat.FindAllString(q, -1)
	longest := 0
	runs := make([]int, len(b)+1) // runs[j+1]: the run that ends at b[j]
	for _, w := range a {
		for j := len(b) - 1; j >= 0; j-- {
			if b[j] != w {
				runs[j+1] = 0
				continue
			}
			runs[j+1] = runs[j] + 1
			longest = max(longest, runs[j+1])
		}
	}
	return longest
}

// missingFrom is the first of words that lowered text does not have, or "".
func missingFrom(words []string, lowered string) string {
	in := joinWords(lowered)
	for _, w := range words {
		if !strings.Contains(in, joinWords(w)) {
			return w
		}
	}
	return ""
}

// newWords is the share of t's words, link words aside, that q has in no form.
func newWords(t, q string) float64 {
	in := paraWordPat.FindAllString(q, -1)
	said, added := 0, 0
	for _, w := range paraWordPat.FindAllString(t, -1) {
		if linkWords[w] {
			continue
		}
		said++
		if !slices.ContainsFunc(in, func(o string) bool { return sameStem(w, o) }) {
			added++
		}
	}
	return float64(added) / float64(max(said, 1))
}
