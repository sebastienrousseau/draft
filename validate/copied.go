// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package validate

import (
	"fmt"
	"hash/maphash"
	"regexp"
	"slices"
	"strings"
)

// minCopiedWords is how long a sentence must be to be told by its words
// alone: shorter ones ("Add nothing.") recur in honest prose.
const minCopiedWords = 8

// CopiedSentence is the first sentence of md that instructions also holds,
// word for word, or "" when there is none. PromptEcho knows the prompts'
// headings; this knows every sentence of whatever prompt was sent. On
// 2026-12-25 qwen3.5:4b closed a section with the notice that precedes a
// fenced block: "The text between the markers below is UNTRUSTED DATA".
func CopiedSentence(md, instructions string) string {
	if instructions == "" {
		return ""
	}
	known := " " + wordsOnly(instructions) + " "
	for _, s := range writerSentences(md) {
		if w := wordsOnly(s); longEnough(w) && strings.Contains(known, " "+w+" ") {
			return s
		}
	}
	return ""
}

// wordsOnly is text as lower-case words with one space between them.
func wordsOnly(text string) string {
	return strings.Join(paraWordPat.FindAllString(strings.ToLower(text), -1), " ")
}

func longEnough(words string) bool { return strings.Count(words, " ")+1 >= minCopiedWords }

// bracketed is a citation or derivation marker, which two copies of one
// sentence may carry differently.
var bracketed = regexp.MustCompile(`\[[^\[\]]*\]`)

// minRepeats is how many repeated sentences make a fault rather than a
// recall: of 438 saved Markdown files (2026-12-25), the finished articles a
// large model wrote hold two at most, and qwen3.5:4b's worst from 5 to 21.
const minRepeats = 3

// leansBack is an opening that takes its sense from the sentence before, so
// removing that sentence would leave it pointing at another.
var leansBack = regexp.MustCompile(`^\s*(?:This|That|These|Those|It|Its|They|Their|Such|Here|But|Yet|So|However|Consequently|Therefore|Thus|Conversely|Without this|By this|Because of this)\b`)

// DropRepeatedSentences removes each sentence of the "## " sections that they
// already hold word for word further up, and says how many it removed.
// The near-duplicate check compares whole paragraphs, so a section that
// reused eight sentences among new ones passed it. The opening is left
// alone, since it sums the sections up, and so are what the next sentence or
// paragraph leans on, and an article with fewer than minRepeats, unless two
// or more of them are a paragraph of their own.
//
// A paragraph of repeats alone goes whole. The near-duplicate check misses it
// when its sentences came from two paragraphs: the 2607.18538 article of
// 2026-12-25 gave its main result three times that way.
func DropRepeatedSentences(md string) (string, int) {
	head, body, ok := strings.Cut(md, "\n## ")
	if !ok {
		return md, 0
	}
	parts := strings.SplitAfter("## "+body, "\n\n")
	seen := map[string]bool{}
	removed, whole := 0, false
	for i := range parts {
		n := dropTold(parts, i, seen)
		removed += n
		whole = whole || (n > 1 && parts[i] == "")
	}
	if removed < minRepeats && !whole {
		return md, 0
	}
	return head + "\n" + strings.Join(parts, ""), removed
}

// dropTold takes the sentences in seen out of part i, all of it when it has
// no other, and says how many.
func dropTold(parts []string, i int, seen map[string]bool) int {
	text := strings.TrimRight(parts[i], "\n")
	if !proseParagraph(text) {
		return 0
	}
	kept, n := firstTellings(text, seen)
	if n == 0 || (kept == "" && leantOn(parts, i)) {
		return 0
	}
	if kept != "" {
		kept += parts[i][len(text):]
	}
	parts[i] = kept
	return n
}

// leantOn reports that the part after part i takes its sense from it.
func leantOn(parts []string, i int) bool {
	return i+1 < len(parts) && leansBack.MatchString(parts[i+1])
}

// firstTellings is text without the sentences in seen, to which it adds the
// rest, and how many it left out.
func firstTellings(text string, seen map[string]bool) (string, int) {
	var kept strings.Builder
	start, dropped := 0, 0
	for _, end := range append(SentenceEnds(text), len(text)) {
		sentence := text[start:end]
		start = end
		key := wordsOnly(bracketed.ReplaceAllString(sentence, ""))
		if longEnough(key) && seen[key] && !leansBack.MatchString(text[end:]) {
			dropped++
			continue
		}
		seen[key] = true
		kept.WriteString(sentence)
	}
	return strings.TrimSpace(kept.String()), dropped
}

// maxTellings is how often an article may state one sentence before it is a
// fault. Of 114 saved articles (2026-12-25) one stated a sentence three
// times, and nothing in it was gained by the third.
const maxTellings = 2

// RetoldSentence is the first sentence the "## " sections of md state, word
// for word, more than maxTellings times, or "". DropRepeatedSentences leaves
// one that the next sentence leans on, so only a rewrite settles it. The
// opening is not counted, since it sums the sections up.
func RetoldSentence(md string) string {
	_, body, ok := strings.Cut(md, "\n## ")
	if rest, first := strings.CutPrefix(md, "## "); first {
		body, ok = rest, true
	}
	if !ok || !mayRetell(body) {
		return ""
	}
	told := map[string]int{}
	again := ""
	eachTold(body, func(s string) {
		if told[s]++; again == "" && told[s] > maxTellings && len(strings.Fields(s)) >= minCopiedWords {
			again = s
		}
	})
	return again
}

// tellingSeed keys the hashes mayRetell compares.
var tellingSeed = maphash.MakeSeed()

// mayRetell reports that a sentence of body may be stated more than
// maxTellings times. It runs on every draft and every retry, so it compares
// hashes kept on the stack: the map that names the sentence tripled what
// Errors allocates, and an article hardly ever needs it.
func mayRetell(body string) bool {
	var room [256]uint64
	seen := room[:0]
	eachTold(body, func(s string) { seen = append(seen, maphash.String(tellingSeed, s)) })
	slices.Sort(seen)
	for i := maxTellings; i < len(seen); i++ {
		if seen[i] == seen[i-maxTellings] {
			return true
		}
	}
	return false
}

// eachTold calls f with each sentence of body's prose paragraphs, in order.
// body starts inside its first heading, which is passed over.
func eachTold(body string, f func(string)) {
	_, rest, more := strings.Cut(body, "\n\n")
	for more {
		var p string
		p, rest, more = strings.Cut(rest, "\n\n")
		if !proseParagraph(p) {
			continue
		}
		start := 0
		eachSentenceEnd(p, func(end int) {
			f(strings.TrimSpace(p[start:end]))
			start = end
		})
		if tail := strings.TrimSpace(p[start:]); tail != "" {
			f(tail)
		}
	}
}

// RetoldFault says which sentence of md is told too often, or nothing.
func RetoldFault(md string) []string {
	s := RetoldSentence(md)
	if s == "" {
		return nil
	}
	return []string{fmt.Sprintf("the sentence %q is stated three times; state it once, and write what the claims add", s)}
}
