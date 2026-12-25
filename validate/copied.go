// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package validate

import (
	"regexp"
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
// alone, since it sums the sections up, and so are a paragraph that would be
// left empty, which that check does see, a sentence the next one leans on,
// and an article with fewer than minRepeats.
func DropRepeatedSentences(md string) (string, int) {
	head, body, ok := strings.Cut(md, "\n## ")
	if !ok {
		return md, 0
	}
	parts := strings.SplitAfter("## "+body, "\n\n")
	seen := map[string]bool{}
	removed := 0
	for i, p := range parts {
		text := strings.TrimRight(p, "\n")
		if !proseParagraph(text) {
			continue
		}
		if kept, n := firstTellings(text, seen); n > 0 && kept != "" {
			parts[i] = kept + p[len(text):]
			removed += n
		}
	}
	if removed < minRepeats {
		return md, 0
	}
	return head + "\n" + strings.Join(parts, ""), removed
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
