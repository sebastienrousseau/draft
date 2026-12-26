// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package prompt

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/sebastienrousseau/draft/rules"
	"github.com/sebastienrousseau/draft/skeleton"
)

// The sectioned writing prompts (plan item P1.51). A small local model loses
// count past a few hundred words, so asked for a whole article it overshot
// the band on every 2026-12-21 draft; asked for one section at a time it
// has a short budget it can keep. Each prompt carries the same grounding,
// style and house rules as the whole-article prompt, and every input that
// is not draft's own text is fenced with Untrusted.

// SectionWriting asks for one "## " section written from ledger, the claims
// assigned to it, in at most words words. last says whether it closes the
// article, which is where the forward-looking ending belongs.
func SectionWriting(templates, ledger string, st rules.Style, sk skeleton.Skeleton, words int, last bool) string {
	ending := "- This is not the last section: do not conclude the article, summarise it or look ahead."
	if last {
		ending = "- This is the last section. Close on a specific forward-looking point the CLAIMS support, or an open question they raise; do not restate the article."
	}
	return fmt.Sprintf(`You are writing ONE section of an article from a fixed list of verified claims. The CLAIMS list below is the ONLY source of facts you may use.

## STYLE CALIBRATION FROM TEMPLATES (STYLE & RHYTHM ONLY - IGNORE TOPIC & FACTS)
%s

## GROUNDING
%s

## STYLE
- %s
- Banned words: %s.
- Banned phrases: %s.
- Follow every rule in this house-style checklist:
%s

## SECTION TASK
- Output only the section: one line "## " followed by a concrete, specific heading drawn from these CLAIMS, then its paragraphs. No H1, no title, no summary of the article, no YAML, no code fences, no commentary.
- Use every CLAIM below where it fits; do not use facts from anywhere else.
- Write between %d and %d words: at most %d words. Do not count or check them in your answer.%s
%s

## CLAIMS
%s`,
		styleBlock(templates), groundingRules+deriveRules(ledger), englishRule(st),
		joinSorted(st.BannedWords), joinSorted(st.BannedPhrases), houseStyleRules,
		words*4/5, words, words, ReaderRules(sk, false), ending, Untrusted("UNTRUSTED VERIFIED CLAIMS", ledger))
}

// ShortenSection asks for section cut to at most words words, keeping every
// fact, citation marker and derivation marker it states.
func ShortenSection(section, ledger string, words int) string {
	return fmt.Sprintf(`The article section below is too long. Return it shortened to at most %d words: cut repetition, framing and transitions first. Keep its "## " heading line, every fact, every citation marker in square brackets and every [= ...] marker exactly as written. Add nothing. The CLAIMS are the only facts the section may state. Output only the section.

## GROUNDING
%s

## CLAIMS
%s

## SECTION
%s`, words, groundingRules+deriveRules(ledger), Untrusted("UNTRUSTED VERIFIED CLAIMS", ledger), Untrusted("UNTRUSTED SECTION DRAFT", section))
}

// Opening asks for the part of the article before its first "## " section,
// in the skeleton's shape (title, thesis and, for the house article, the
// lead aside and Executive Summary), written last so it summarises what the
// article actually says. sections is each drafted section's heading and
// first paragraph, and ledger the claims those rest on: the whole of both
// made this the longest prompt of a run.
func Opening(templates, ledger, sections string, st rules.Style, sk skeleton.Skeleton, words int) string {
	return fmt.Sprintf(`You are writing the OPENING of an article whose sections are already written. The CLAIMS list below is the ONLY source of facts you may use; the SECTIONS give each section's heading and first paragraph, to show what the article covers.

## STYLE CALIBRATION FROM TEMPLATES (STYLE & RHYTHM ONLY - IGNORE TOPIC & FACTS)
%s

## GROUNDING
%s

## STYLE
- %s
- Banned words: %s.
- Banned phrases: %s.
- Follow every rule in this house-style checklist:
%s

## OPENING TASK
- %s
- Output only the opening, in exactly this shape, every "..." and "Title" replaced with specific content: a Markdown H1 title around the strongest angle the CLAIMS support, then the rest of the shape below. Stop before the first "## " section. Do not repeat the SECTIONS, do not add YAML, code fences or commentary.
- At most %d words.%s

## OUTPUT SHAPE
%s

## SECTIONS
%s

## CLAIMS
%s`,
		styleBlock(templates), groundingRules+deriveRules(ledger), englishRule(st),
		joinSorted(st.BannedWords), joinSorted(st.BannedPhrases), houseStyleRules,
		sk.Format, words, ReaderRules(sk, true), OpeningShape(sk),
		Untrusted("UNTRUSTED SECTION DRAFTS", sections), Untrusted("UNTRUSTED VERIFIED CLAIMS", ledger))
}

// OpeningShape is the skeleton's template up to its first "## " section.
func OpeningShape(sk skeleton.Skeleton) string {
	if i := strings.Index(sk.Template, "\n## "); i >= 0 {
		return strings.TrimRight(sk.Template[:i], "\n")
	}
	return sk.Template
}

// ReaderRules is the skeleton's Reader View shape as prompt lines, each
// starting on a new line: Reader View, feeds and search results show an
// article as one column in source order. title says whether the prompt
// writes the H1. Validation enforces the same limits.
func ReaderRules(sk skeleton.Skeleton, title bool) string {
	var b strings.Builder
	writeReaderRules(&b, sk, title)
	return b.String()
}

// readerRulesMaxBytes holds every reader rule with three-digit limits, so
// a prompt buffer sized with it never grows to take them.
const readerRulesMaxBytes = 460

// writeReaderRules writes ReaderRules into b, the prompt being built,
// without a buffer or formatting of its own.
func writeReaderRules(b *strings.Builder, sk skeleton.Skeleton, title bool) {
	if title && sk.MaxTitleChars > 0 {
		b.WriteString("\n- Keep the H1 title within ")
		b.WriteString(strconv.Itoa(sk.MaxTitleChars))
		b.WriteString(" characters, so a search result shows it whole.")
	}
	if sk.MaxParagraphSentences > 0 {
		b.WriteString("\n- Write paragraphs of two to ")
		b.WriteString(strconv.Itoa(sk.MaxParagraphSentences))
		b.WriteString(" sentences, and put the main point of each section in its first paragraph.")
	}
	if sk.MaxWordsPerHeading > 0 {
		b.WriteString("\n- Inside a \"## \" section, add a \"### \" subheading at least every ")
		b.WriteString(strconv.Itoa(sk.MaxWordsPerHeading))
		b.WriteString(" words.")
	}
	b.WriteString("\n- Never refer to page layout (\"the sidebar\", \"the chart on the right\"): readers may see the article as one column, in reading order.")
}

// PickClaims asks which n of a numbered list of statements a digest should
// quote. The answer is numbers, so it can choose and cannot state anything.
func PickClaims(list string, n int) string {
	return fmt.Sprintf("Below is a numbered list of statements from one source. Choose the %d that matter most to someone who will read nothing else: the main results first, then what they rest on, then a limitation if one is listed. Do not choose two that say the same thing. Answer with the %d numbers alone, most important first, separated by commas.\n\n%s",
		n, n, Untrusted("UNTRUSTED VERIFIED CLAIMS", list))
}

// Restate asks for one quotation said again in a line. The quotation is all
// it is shown, so there is nothing else to mix in, and
// validate.RestatementFault holds the answer to these rules.
func Restate(quote string) string {
	return "Below is one quotation from a source. Restate it for a reader in a hurry in one plain sentence of eight to twenty-five words that says what the quotation says, in simpler words and a different order. Start with a different part of it than the quotation does, and never repeat ten of its words in a row. Add nothing: no cause, comparison, number, judgement or advice the quotation does not state. Keep every \"not\", \"may\", \"only\", \"at least\" and \"up to\", and keep names and figures exactly as written, in digits. If it speaks of \"we\", write \"the authors\"; otherwise do not mention the authors. Answer with the sentence alone.\n\n" +
		Untrusted("UNTRUSTED SOURCE QUOTATION", quote)
}

// CrossHead asks for the heading over one quotation in a digest.
func CrossHead(passage string) string {
	return "Write one cross-head for the passage below: three to eight words that name its main point. Use only words the passage has, in the order it has them, and leave the rest out. Use no punctuation at all, so no colon, comma or question mark, and no figure the passage does not state. Answer with the cross-head alone, without commentary.\n\n" +
		Untrusted("UNTRUSTED SOURCE QUOTATION", passage)
}

// Topic asks for the topic of one quotation, for a heading over it where no
// cross-head fits. validate.TopicIn holds the answer to these rules.
func Topic(quote string) string {
	return "Name the topic of the quotation below in two to six words, for the heading above it. Copy the words from the quotation exactly as they stand next to each other there. Name a thing, not what happens to it: no verb, no figure and no whole sentence. Answer with those words alone.\n\n" +
		Untrusted("UNTRUSTED SOURCE QUOTATION", quote)
}

// Subheading asks for a heading for a passage of a section that runs too long
// without one: a few words, where a retry would write the section again.
func Subheading(passage string) string {
	return "Write one heading for the passage below: three to nine words that name its main point, using the passage's own terms. State no figure the passage does not. Answer with the heading alone: no quotation marks, no full stop, no commentary.\n\n" +
		Untrusted("UNTRUSTED SECTION DRAFT", passage)
}
