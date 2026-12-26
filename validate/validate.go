// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

// Package validate enforces the house article rules before a draft is saved:
// required structure, length, banned vocabulary, emoji, truncation, and
// faithfulness to the verified claim ledger.
package validate

import (
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/sebastienrousseau/draft/internal/mdspan"
	"github.com/sebastienrousseau/draft/rules"
	"github.com/sebastienrousseau/draft/skeleton"
)

var (
	h2Pat                = regexp.MustCompile(`(?m)^##\s+.+$`)
	tagPat               = regexp.MustCompile(`<[^>]+>`)
	mdNoisePat           = regexp.MustCompile("[#>*`_]+")
	wordTokenPat         = regexp.MustCompile(`[a-z][a-z-]{4,}`)
	paraWordPat          = regexp.MustCompile(`[a-z0-9]+`)
	defaultBannedScanner = newBannedScanner(bannedWordForms())
	placeholderPat       = regexp.MustCompile(`(?mi)^(#{1,6}[ \t]*(\.{2,}|…)[ \t]*$|\*\*[ \t]*(\.{2,}|…)[ \t]*\*\*|\*\*opening thesis paragraph)`)
)

// Duplicate-detection tuning.
const (
	duplicateThreshold = 0.8
	shingleK           = 4
	duplicateMinWords  = 20
)

// Errors returns the hard rule violations that must block a save. An empty
// slice means the draft is publishable.
// defaultStyle is built once. Errors runs on every draft and every retry, and
// rules.DefaultStyle copies the banned-word and phrase slices; computing it per
// call added two allocations to the hot path for a value that never changes.
var defaultStyle = rules.DefaultStyle()

// Errors reports the house-rule violations in a finished body under the default
// house style. See ErrorsWithStyle for the per-style variant.
func Errors(md string) []string {
	return ErrorsWithStyle(md, defaultStyle)
}

// ErrorsWithStyle checks a body against a specific editorial style: the word
// band and banned vocabulary come from the style, the structural rules do not,
// because an H1, a lead aside, an executive summary and section headings are
// the shape of a grounded article rather than a matter of taste.
//
// The default style takes the fast path — a package-level regex compiled once
// — so the common case pays nothing for the configurability. A custom style
// compiles its banned-word matcher on demand.
func ErrorsWithStyle(md string, style rules.Style) []string {
	return ErrorsWithSkeleton(md, style, articleSkeleton)
}

// articleSkeleton is the default shape, loaded once.
var articleSkeleton = skeleton.Article()

// ErrorsWithSkeleton is ErrorsWithStyle for an article shape: the structure
// a draft is held to comes from sk, the word band and vocabulary from the
// style. The "article" skeleton holds a draft to what ErrorsWithStyle always
// did.
func ErrorsWithSkeleton(md string, style rules.Style, sk skeleton.Skeleton) []string {
	if sk.Digest {
		md = belowKicker(md)
	}
	errs := append(structureErrors(md, sk), readerErrors(md, sk)...)
	if e := lengthError(md, style); e != "" {
		errs = append(errs, e)
	}
	if ContainsEmoji(md) {
		errs = append(errs, "contains emoji")
	}
	if note := WorkingNote(md); note != "" {
		errs = append(errs, fmt.Sprintf("the model's working notes are in the text: %q; write only the article", note))
	}
	if echo := PromptEcho(md); echo != "" {
		errs = append(errs, fmt.Sprintf("text from the writing prompt is in the article: %q; write only the article", echo))
	}
	if unsafe := UnsafeMarkup(md); len(unsafe) > 0 {
		errs = append(errs, "contains unsafe markup: "+strings.Join(unsafe, ", "))
	}
	return append(append(errs, RetoldFault(md)...), vocabularyErrors(md, style)...)
}

// belowKicker is md without the topic line a digest has above its H1.
func belowKicker(md string) string {
	if first, rest, ok := strings.Cut(md, "\n"); ok && strings.Contains(first, rules.ContentType) {
		return strings.TrimLeft(rest, "\n")
	}
	return md
}

// emptySummary is a summary aside with its label and nothing after it. The
// 2605.22333v1 article of 2026-12-25 opened with one, and so had five more
// of 123 saved ones, since the aside itself was there.
var emptySummary = regexp.MustCompile(`TL;DR\.?</strong>\s*</p>`)

// summaryErrors reports a summary aside that is there but broken. One closed
// after its TL;DR leaves the takeaways outside it: two of 137 saved articles.
func summaryErrors(md string) []string {
	var errs []string
	if emptySummary.MatchString(md) {
		errs = append(errs, "the TL;DR is empty; sum the article up in it")
	}
	if strings.Count(md, "</aside>") > strings.Count(md, "<aside") {
		errs = append(errs, "the summary aside is closed twice; close it once, after the key takeaways")
	}
	return errs
}

// structureErrors reports the parts of the skeleton's shape that are
// missing or left as placeholders.
func structureErrors(md string, sk skeleton.Skeleton) []string {
	var errs []string
	if !strings.HasPrefix(md, rules.H1Prefix) {
		errs = append(errs, "body-only mode must start with a Markdown H1")
	}
	if sk.PostLead && !strings.Contains(md, rules.PostLeadAsideMarker) {
		errs = append(errs, "missing post-lead aside")
	}
	errs = append(errs, summaryErrors(md)...)
	if sk.ExecutiveSummary && !strings.Contains(md, rules.ExecSummaryMarker) {
		errs = append(errs, "missing Executive Summary")
	}
	errs = append(errs, sectionErrors(md, sk)...)
	if h := RepeatedHeading(md); h != "" {
		errs = append(errs, fmt.Sprintf("two sections are headed %q; each subject has one section", h))
	}
	if placeholderPat.MatchString(md) {
		errs = append(errs, "contains an unfilled skeleton placeholder (title, heading, or thesis)")
	}
	return errs
}

// sectionErrors reports too few "## " sections, or a required one missing.
// No sections at all keeps the message it always had.
func sectionErrors(md string, sk skeleton.Skeleton) []string {
	if sk.MinSections <= 1 && len(sk.RequiredHeadings) == 0 {
		// Any one section will do, as the article needs: say so without
		// listing every heading, as this runs on every draft and retry.
		if h2Pat.MatchString(md) {
			return nil
		}
		return []string{"missing section headings"}
	}
	headings := h2Pat.FindAllString(md, -1)
	if len(headings) == 0 {
		return []string{"missing section headings"}
	}
	var errs []string
	if len(headings) < sk.MinSections {
		errs = append(errs, fmt.Sprintf("has %d sections; the %s skeleton needs at least %d", len(headings), sk.Name, sk.MinSections))
	}
	for _, want := range sk.RequiredHeadings {
		if !hasHeading(headings, want) {
			errs = append(errs, fmt.Sprintf("missing the %q section the %s skeleton requires", want, sk.Name))
		}
	}
	return errs
}

// RepeatedHeading is the first "## " heading that an earlier section already
// has, or "" when each has its own. A 4B model told to write only an opening
// wrote every section in it too (2026-12-25), so the article told its subject
// twice, in different enough words to pass the near-duplicate check.
func RepeatedHeading(md string) string {
	// Room for more sections than an article has, so this stays off the heap:
	// every draft is read here, and most repeat nothing.
	seen := make([]string, 0, 32)
	for line := range strings.Lines(md) {
		heading, ok := strings.CutPrefix(line, "## ")
		if !ok {
			continue
		}
		heading = strings.TrimSpace(heading)
		if slices.ContainsFunc(seen, func(h string) bool { return strings.EqualFold(h, heading) }) {
			return heading
		}
		seen = append(seen, heading)
	}
	return ""
}

func hasHeading(headings []string, want string) bool {
	for _, h := range headings {
		if strings.EqualFold(strings.TrimSpace(strings.TrimLeft(h, "#")), want) {
			return true
		}
	}
	return false
}

// lengthError reports a word count outside the style's band, or "".
//
// Both bounds, not just the floor. The writing prompt asks for
// MinWords–MaxWords and the style declares that as the band for a finished
// draft, but only the minimum was ever checked — so a runaway draft was
// told one thing and held to another.
func lengthError(md string, style rules.Style) string {
	w := WordCount(md)
	if w < style.MinWords {
		return fmt.Sprintf("article is %d words; minimum is %d: add at least %s", w, style.MinWords, words(style.MinWords-w))
	}
	if w > style.MaxWords {
		return fmt.Sprintf("article is %d words; maximum is %d: cut at least %s", w, style.MaxWords, words(w-style.MaxWords))
	}
	return ""
}

// words is n with "word" or "words". A retry told only that a draft is
// over the maximum cut too little; told how many words, it can aim.
func words(n int) string {
	if n == 1 {
		return "1 word"
	}
	return fmt.Sprintf("%d words", n)
}

// vocabularyErrors reports banned words and phrases in the writer's prose.
//
// Scan the writer's own prose only. Code and quoted spans are exempt
// because enforceStyle refuses to rewrite them — attributing different
// words to a source is worse than a cliché — and a rule the repair pass
// cannot satisfy would otherwise drive an unfixable rewrite loop.
//
// The spans are located only once something has been found to exonerate.
// Locating them costs a scan of the whole document, and the overwhelming
// majority of drafts reach here with no banned vocabulary at all — the
// repair pass has already removed it — so paying up front made every
// clean draft subsidise the rare dirty one.
func vocabularyErrors(md string, style rules.Style) []string {
	lowered := strings.ToLower(md)
	scanner := defaultBannedScanner
	bannedPhrases := rules.BannedPhrases
	if !isDefaultVocabulary(style) {
		scanner = newBannedScanner(style.BannedWordForms())
		bannedPhrases = style.BannedPhrases
	}
	wordHits := scanner.findAll(lowered)
	var phrases []string
	for _, p := range bannedPhrases {
		if strings.Contains(lowered, p) {
			phrases = append(phrases, p)
		}
	}

	var errs []string
	if len(wordHits) > 0 || len(phrases) > 0 {
		// Spans are located in the lowered text so offsets agree: lowercasing
		// cannot move a quote or a backtick, which are all the delimiters
		// involved.
		protected := mdspan.Protected(lowered)
		if words := unprotectedWords(lowered, wordHits, protected); len(words) > 0 {
			errs = append(errs, "contains banned words: "+strings.Join(dedupeStrings(words), ", "))
		}
		phrases = unprotectedPhrases(lowered, phrases, protected)
	}
	if len(phrases) > 0 {
		errs = append(errs, "contains banned phrases: "+strings.Join(phrases, ", "))
	}
	return errs
}

// unprotectedWords is the banned-word hits that fall outside a protected span.
func unprotectedWords(lowered string, hits [][]int, protected [][]int) []string {
	var words []string
	for _, loc := range hits {
		if mdspan.Covers(protected, loc[0]) {
			continue
		}
		words = append(words, lowered[loc[0]:loc[1]])
	}
	return words
}

// unprotectedPhrases is the banned phrases that occur outside a protected span.
func unprotectedPhrases(lowered string, phrases []string, protected [][]int) []string {
	kept := phrases[:0]
	for _, p := range phrases {
		if indexOutsideProtected(lowered, p, protected) >= 0 {
			kept = append(kept, p)
		}
	}
	return kept
}

func wordBoundaryContains(s, term string) bool {
	for idx := 0; idx <= len(s)-len(term); {
		j := strings.Index(s[idx:], term)
		if j < 0 {
			return false
		}
		pos := idx + j
		before := pos == 0 || !isWordByte(s[pos-1])
		end := pos + len(term)
		after := end >= len(s) || !isWordByte(s[end])
		if before && after {
			return true
		}
		idx = pos + 1
	}
	return false
}

func isWordByte(b byte) bool {
	return b == '_' || (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z') || (b >= '0' && b <= '9')
}

// bannedWordForms expands the banned vocabulary to include common inflections, so
// "leverages" and "leveraging" are caught, not only the base "leverage".
func bannedWordForms() []string {
	var forms []string
	for _, w := range rules.BannedWords {
		for _, f := range rules.WordForms(w) {
			forms = append(forms, f.Form)
		}
	}
	return forms
}

// isDefaultVocabulary reports whether a style's banned lists are the built-in
// ones, so the default path can reuse the package-level compiled regex instead
// of building one per call.
func isDefaultVocabulary(style rules.Style) bool {
	return sameStrings(style.BannedWords, rules.BannedWords) && sameStrings(style.BannedPhrases, rules.BannedPhrases)
}

// compileWordBoundary matches any of words as a whole word. words must not be
// empty, or the empty alternation would match at every word boundary;
// newBannedScanner, its one caller, compiles a pattern only when it has a
// form that needs one.
func compileWordBoundary(words []string) *regexp.Regexp {
	quoted := make([]string, len(words))
	for i, w := range words {
		quoted[i] = regexp.QuoteMeta(w)
	}
	return regexp.MustCompile(`\b(?:` + strings.Join(quoted, "|") + `)\b`)
}

func containsAny(s string, terms []string) bool {
	for _, t := range terms {
		if strings.Contains(s, t) {
			return true
		}
	}
	return false
}
