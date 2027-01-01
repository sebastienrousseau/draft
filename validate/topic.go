// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package validate

import (
	"regexp"
	"slices"
	"strings"
)

// The length, in words, of a topic, and the longest one made of a part of an
// answer.
const minTopicWords, maxTopicWords, maxPartWords = 2, 7, 3

// maxPhraseWords is the longest phrase Phrases gives.
const maxPhraseWords = 4

// states is a word that makes a statement of a phrase, or takes sides in one.
// A topic only names a thing, so it can be neither false nor lack its
// condition.
var states = regexp.MustCompile(`\b(?:is|are|was|were|be|been|has|have|had|can|will|would|do|does|did|if|when|that|which|rises?|falls?|drops?|grows?)\b`)

// asides open a part that names nothing on its own: "under both budgets".
var asides = map[string]bool{"under": true, "over": true, "after": true, "before": true, "during": true, "between": true, "within": true, "across": true, "among": true, "through": true, "against": true, "also": true, "being": true}

func links(w string) bool { return linkWords[strings.ToLower(w)] || asides[strings.ToLower(w)] }

// phraseWord is a word of a passage as it is written, without the marks at its
// ends, and whether one of them parts it from the word after it.
type phraseWord struct {
	text  string
	parts bool
}

// TopicsIn is the phrases of passage that answer names, as the passage writes
// them, the best first. Asked for a cross-head, a small model often gives the
// whole sentence back; asked for its topic, it answered "security levels" and
// "execution failure" (49 quotations, 2026-12-26). When the answer as a whole
// does not stand in the passage, its parts that do are given, the longest
// first and then the last: "Burp plugin vulnerability checks" has two.
func TopicsIn(answer, passage string) []string {
	words := phraseWords(passage)
	said := slices.DeleteFunc(phraseWords(answer), func(w phraseWord) bool { return isArticle(w.text) })
	from, to := runOf(said, words)
	from, to = wholePhrase(words, from, to)
	topics := topicParts(said, words)
	if topic := topicOf(words[from:to]); topic != "" {
		topics = []string{topic}
	}
	return slices.DeleteFunc(topics, func(topic string) bool { return denied(topic, passage) })
}

// deniesNext is what makes a phrase after it the opposite of what it names.
var deniesNext = regexp.MustCompile(`(?i)\b(?:without|not|no|nor|never|cannot|rather than|instead of|whether)(?: \p{L}+)?\s*$`)

// denied reports a topic its passage says there is none of: "without requiring
// the EPM minimum" was headed "Requiring the EPM" (2611.04748, 2026-12-31).
func denied(topic, passage string) bool {
	before, _, found := strings.Cut(passage, topic)
	return found && deniesNext.MatchString(before)
}

// topicOf is words as a topic, without an article or a count in front, or "".
func topicOf(words []phraseWord) string {
	for len(words) > 0 && (isArticle(words[0].text) || strings.ContainsAny(words[0].text[:1], "0123456789")) {
		words = words[1:]
	}
	topic := joinPhrase(words)
	if len(words) < minTopicWords || len(words) > maxTopicWords || links(words[0].text) || saysMore(topic) {
		return ""
	}
	return topic
}

// saysMore reports a phrase that does more than name a thing.
func saysMore(phrase string) bool {
	lowered := strings.ToLower(phrase)
	return slices.ContainsFunc([]*regexp.Regexp{states, judgements, wholes, denials, hedges, firstPerson},
		func(more *regexp.Regexp) bool { return more.MatchString(lowered) })
}

// topicParts is the longest runs of said that stand together in words. A run
// ends at a word that says more than a name does, or that only links.
func topicParts(said, words []phraseWord) []string {
	var out []string
	keep := func(run []phraseWord) {
		from, to := runOf(run, words)
		if n := len(run); n >= minTopicWords && n <= maxPartWords {
			if topic := topicOf(words[from:to]); topic != "" {
				out = append(out, topic)
			}
		}
	}
	start := 0
	for i, w := range said {
		if links(w.text) || saysMore(w.text) {
			keep(said[start:i])
			start = i + 1
		} else if _, to := runOf(said[start:i+1], words); to == 0 {
			keep(said[start:i])
			start = i
		}
	}
	keep(said[start:])
	slices.Reverse(out)
	slices.SortStableFunc(out, func(a, b string) int { return len(strings.Fields(b)) - len(strings.Fields(a)) })
	return out
}

// notNoun ends or opens a phrase that names nothing: "isolates showed",
// "significantly higher".
var notNoun = regexp.MustCompile(`(?i)^(?:\p{L}+ly|\p{L}{3,}(?:ed|ing)|show\w*|found|such|than|other|others|more|most|less|least|both|each|all|any|no|not|our|their|its|his|her|we|it|they|this|these|those|same|similar|different|several|many|few|some|only|very|based|due|respectively|[\d.,%]+|\p{L})$`)

// Phrases are the phrases of passage that can name what it is about, two to
// four words that no mark, link or verb parts. None is of the model's making.
func Phrases(passage string) []string {
	words := phraseWords(passage)
	var out []string
	for from := range words {
		for to := from + minTopicWords; to <= min(len(words), from+maxPhraseWords); to++ {
			if run := words[from:to]; namesThing(run) {
				out = append(out, joinPhrase(run))
			}
		}
	}
	return out
}

func namesThing(run []phraseWord) bool {
	for i, w := range run {
		if links(w.text) || notNoun.MatchString(w.text) || w.parts && i+1 < len(run) {
			return false
		}
	}
	return !saysMore(joinPhrase(run))
}

// shortened is a name cut to a letter or a word, whose stop ends nothing:
// "Clinical E" was the heading of a finding on clinical E. coli (PMC13710198,
// 2027-01-01).
var shortened = regexp.MustCompile(`^(?:\p{Lu}|cf|spp?|subsp|var)\. \p{Ll}`)

func phraseWords(text string) []phraseWord {
	var out []phraseWord
	fields := strings.Fields(text)
	for i, f := range fields {
		if i+1 < len(fields) && shortened.MatchString(f+" "+fields[i+1]) {
			out = append(out, phraseWord{f, false})
			continue
		}
		w := strings.TrimRight(strings.TrimLeft(f, "(\"'“‘"), ".,;:!?)\"'”’")
		if w == "" {
			continue
		}
		if n := len(out); n > 0 && strings.HasPrefix(f, "(") {
			out[n-1].parts = true
		}
		out = append(out, phraseWord{w, !strings.HasSuffix(f, w)})
	}
	return out
}

// JoinsList reports a heading that sets side by side two words the passage
// parts with a mark: "ML-DSA FN-DSA SLH-DSA achieve SUF-CMA security".
func JoinsList(heading, passage string) bool {
	h, p := phraseWords(heading), phraseWords(passage)
	for i := 1; i < len(h); i++ {
		for j := 1; j < len(p); j++ {
			if p[j-1].parts && strings.EqualFold(p[j-1].text, h[i-1].text) && strings.EqualFold(p[j].text, h[i].text) {
				return true
			}
		}
	}
	return false
}

func joinPhrase(words []phraseWord) string {
	out := make([]string, len(words))
	for i, w := range words {
		out[i] = w.text
	}
	return strings.Join(out, " ")
}

func isArticle(w string) bool {
	return slices.Contains([]string{"a", "an", "the"}, strings.ToLower(w))
}

// runOf is where the words of phrase, which has no articles, stand together in
// words, articles aside.
func runOf(phrase, words []phraseWord) (from, to int) {
	for from := range words {
		if n := runAt(phrase, words[from:]); n > 0 {
			return from, from + n
		}
	}
	return 0, 0
}

// runAt is how many of words the phrase takes up at their start, or 0.
func runAt(phrase, words []phraseWord) int {
	next := 0
	for i, w := range words {
		if next == len(phrase) {
			return i
		}
		if !isArticle(w.text) {
			if !strings.EqualFold(w.text, phrase[next].text) {
				return 0
			}
			next++
		}
		if w.parts && next < len(phrase) {
			return 0
		}
	}
	if next < len(phrase) {
		return 0
	}
	return len(words)
}

// wholePhrase takes a last part off words[from:to] when the passage goes on
// past it: "authentication security in real-world" goes on "remote servers".
func wholePhrase(words []phraseWord, from, to int) (int, int) {
	if to == len(words) || to == 0 || words[to-1].parts {
		return from, to
	}
	for i := to - 1; i > from; i-- {
		if w := strings.ToLower(words[i].text); links(w) && !isArticle(w) && w != "and" && w != "or" {
			return from, i
		}
	}
	return from, to
}
