// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

// Package rules holds the shared editorial constants that both the prompt
// builder and the validator depend on: word limits, the banned vocabulary,
// metric vocabulary, and the accepted claim taxonomy. Keeping them in one
// place guarantees the writer is told exactly what the validator enforces.
package rules

import "strings"

// WordForm is a surface form of a banned word paired with the inflection kind that
// produced it, so a replacement can be inflected the same way.
type WordForm struct {
	Form string
	Kind string // "base", "s", "ed", or "ing"
}

// WordForms returns the base banned word and its common inflections — plural or
// third-person ("s"), past ("ed"), and gerund ("ing") — so the validator and the
// style repair catch "leverages" and "leveraging", not only "leverage". Duplicate
// forms are returned in a stable order. It intentionally omits adverbial "-ly":
// the replacements do not carry adverb forms, so those are handled separately.
func WordForms(w string) []WordForm {
	return []WordForm{
		{w, "base"},
		{InflectLike(w, "s"), "s"},
		{InflectLike(w, "ed"), "ed"},
		{InflectLike(w, "ing"), "ing"},
		{InflectLike(w, "ly"), "ly"},
	}
}

// InflectLike inflects word to the given kind using regular English spelling
// rules (silent-e drop before "-ing", "-es" after a sibilant). An unknown kind —
// including "base" — returns word unchanged, so a banned form and its replacement
// stay aligned: "leverages" (kind "s") maps to InflectLike("use", "s") = "uses".
func InflectLike(word, kind string) string {
	switch kind {
	case "s":
		if endsSibilant(word) {
			return word + "es"
		}
		return word + "s"
	case "ed":
		if strings.HasSuffix(word, "e") {
			return word + "d"
		}
		return word + "ed"
	case "ing":
		if strings.HasSuffix(word, "e") {
			return word[:len(word)-1] + "ing"
		}
		return word + "ing"
	case "ly":
		return adverb(word)
	default:
		return word
	}
}

// adverb is word with -ly, spelled as English spells it.
func adverb(word string) string {
	switch {
	case strings.HasSuffix(word, "ic"): // basic -> basically
		return word + "ally"
	case strings.HasSuffix(word, "le") && len(word) > 2: // gentle -> gently
		return word[:len(word)-1] + "y"
	case strings.HasSuffix(word, "y") && len(word) > 1 && !isVowel(word[len(word)-2]): // busy -> busily
		return word[:len(word)-1] + "ily"
	default: // smooth -> smoothly, strong -> strongly, essential -> essentially
		return word + "ly"
	}
}

func isVowel(b byte) bool {
	switch b {
	case 'a', 'e', 'i', 'o', 'u', 'A', 'E', 'I', 'O', 'U':
		return true
	}
	return false
}

func endsSibilant(w string) bool {
	for _, s := range []string{"s", "x", "z", "ch", "sh"} {
		if strings.HasSuffix(w, s) {
			return true
		}
	}
	return false
}

// Word-count bounds for a finished body-only draft.
const (
	MinWords = 500
	MaxWords = 3000
)

// MinQuoteChars is the shortest verbatim source span a claim may cite.
const MinQuoteChars = 12

// Structural markers the writer must emit and the validator checks for. They live
// here so the output template (the prompt package) and the validator share a single
// definition and cannot silently drift apart; TestSkeletonMatchesStructureMarkers
// enforces that the skeleton embeds each one.
const (
	// PostLeadAsideMarker opens the summary aside that carries the TL;DR and key
	// takeaways.
	PostLeadAsideMarker = `<aside class="post-lead"`
	// ExecSummaryMarker labels the executive-summary blockquote.
	ExecSummaryMarker = "Executive Summary"
	// ContentType opens the note of what kind of piece a digest is, on the
	// topic line above its H1.
	ContentType = "*Content Type: "
	// H1Prefix begins the single title line; H2Prefix begins each section heading.
	H1Prefix = "# "
	H2Prefix = "## "
)

// BannedWords are single tokens the house style forbids. They are matched on
// word boundaries, case-insensitively.
var BannedWords = []string{
	"delve", "underscore", "testament", "foster", "maximize", "navigate",
	"tapestry", "catalyst", "elevate", "paradigm", "revolutionize",
	"paramount", "leverage", "harness", "unlock", "seamless", "robust",
	"realm", "landscape", "beacon", "game-changer", "cutting-edge",
	"utilize", "myriad", "vibrant", "bustling", "whimsical", "profound",
}

// BannedPhrases are multi-word clichés the house style forbids.
var BannedPhrases = []string{
	"in today's fast-paced world", "at its core", "it's important to note",
	"furthermore", "moreover", "in conclusion", "in summary", "let's face it",
	"but here's the kicker", "when it comes to", "in the realm of",
	"look no further", "rest assured", "needless to say", "not only",
	"but also", "whether you're", "that said", "in essence", "ultimately",
	"paradigm shift", "the dawn of", "in today's world",
}

// StyleReplacements maps every banned word and phrase to a neutral, in-style
// equivalent, so a draft that trips the banned-vocabulary check can be repaired
// in place rather than regenerated — regeneration is slow and, on a small local
// model, simply produces fresh clichés. Every replacement is itself outside the
// banned lists; matching is case-insensitive and the replacement takes the case
// of the first matched character. Phrases are applied before single words, so a
// phrase that contains a banned word (for example "in the realm of") is rewritten
// whole. Keys must stay in sync with BannedWords and BannedPhrases.
var StyleReplacements = map[string]string{
	// words
	"delve": "examine", "underscore": "highlight", "testament": "sign",
	"foster": "encourage", "maximize": "increase", "navigate": "handle",
	"tapestry": "mix", "catalyst": "trigger", "elevate": "raise",
	"paradigm": "model", "revolutionize": "transform", "paramount": "essential",
	"leverage": "use", "harness": "use", "unlock": "enable", "seamless": "smooth",
	"robust": "strong", "realm": "area", "landscape": "field", "beacon": "example",
	"game-changer": "breakthrough", "cutting-edge": "advanced", "utilize": "use",
	"myriad": "many", "vibrant": "vivid", "bustling": "busy",
	"whimsical": "playful", "profound": "deep",
	// phrases
	"in today's fast-paced world": "today", "at its core": "essentially",
	"it's important to note": "note", "furthermore": "also", "moreover": "also",
	"in conclusion": "finally", "in summary": "overall", "let's face it": "admittedly",
	"but here's the kicker": "but", "when it comes to": "for", "in the realm of": "in",
	"look no further": "stop", "rest assured": "certainly", "needless to say": "clearly",
	"not only": "not just", "but also": "but", "whether you're": "whether you are",
	"that said": "still", "in essence": "essentially", "ultimately": "finally",
	"paradigm shift": "shift", "the dawn of": "the start of", "in today's world": "today",
}

// MetricTerms are evaluation metrics that must never appear in a draft unless a
// verified claim also uses them, guarding against silent metric conversion.
var MetricTerms = []string{
	"perplexity", "ppl", "cross-entropy", "cross entropy", "log-likelihood",
	"log likelihood", "bleu", "rouge", "f1", "wer", "cer",
	"bits per byte", "bits-per-byte",
}

// metricGroups lists the equivalent surface forms of a single metric — an
// abbreviation and its expansion. A draft may use any form when a claim uses any
// other form in the same group: expanding "bpb" to "bits per byte" is grounded,
// whereas switching to a different metric (perplexity for cross-entropy) is not.
var metricGroups = [][]string{
	{"bits per byte", "bits-per-byte", "bpb"},
	{"perplexity", "ppl"},
	{"cross-entropy", "cross entropy"},
	{"log-likelihood", "log likelihood"},
}

// MetricForms returns every surface form equivalent to term (including term
// itself), so a grounding check accepts an abbreviation or expansion of the same
// metric rather than only a byte-for-byte match.
func MetricForms(term string) []string {
	for _, g := range metricGroups {
		for _, f := range g {
			if f == term {
				return g
			}
		}
	}
	return []string{term}
}

// AssertiveVerbs flag sentences that state a result as settled fact; combined
// with a hedged claim they signal a possible hedge upgrade.
var AssertiveVerbs = []string{
	"demonstrates", "demonstrated", "proves", "proven", "proved",
	"establishes", "established", "confirms", "confirmed", "guarantees",
	"guaranteed", "ensures", "ensured", "shows that", "showed that",
}

// PopulationNouns are the groups a survey or study counts, each plural
// mapped to its singular. Two numbers whose quotes count different groups,
// drawn from different parts of a source, are likely from different studies
// and are not one comparison.
var PopulationNouns = populationForms(
	"adult", "bank", "borrower", "business", "ceo", "cfo", "company",
	"consumer", "corporate", "corporation", "customer", "developer",
	"employee", "executive", "firm", "household", "institution", "insurer",
	"investor", "lender", "merchant", "organisation", "organization",
	"participant", "patient", "respondent", "sme", "student", "treasurer",
	"user",
)

func populationForms(singulars ...string) map[string]string {
	forms := make(map[string]string, 2*len(singulars))
	for _, s := range singulars {
		forms[s] = s
		switch {
		case strings.HasSuffix(s, "y"):
			forms[s[:len(s)-1]+"ies"] = s
		case strings.HasSuffix(s, "s"):
			forms[s+"es"] = s
		default:
			forms[s+"s"] = s
		}
	}
	return forms
}

// ClaimTypes and ClaimStrengths are the accepted enumerations for a claim
// record. Anything outside them is dropped during verification.
var (
	ClaimTypes = map[string]bool{
		"metric": true, "mechanism": true, "definition": true,
		"method": true, "result": true, "limitation": true,
	}
	ClaimStrengths = map[string]bool{
		"demonstrated": true, "hedged": true, "speculation-or-future-work": true,
	}
	HedgeStrengths = map[string]bool{
		"hedged": true, "speculation-or-future-work": true,
	}
)

// WriterStopwords are common words ignored when measuring token overlap between
// a draft sentence and a claim, so overlap reflects meaningful shared terms.
var WriterStopwords = map[string]bool{
	"about": true, "above": true, "after": true, "again": true, "against": true,
	"along": true, "among": true, "around": true, "because": true, "before": true,
	"being": true, "below": true, "between": true, "beyond": true, "could": true,
	"does": true, "doing": true, "during": true, "either": true, "every": true,
	"framework": true, "further": true, "hence": true, "however": true, "into": true,
	"itself": true, "loops": true, "might": true, "other": true, "process": true,
	"rather": true, "result": true, "results": true, "since": true, "some": true,
	"such": true, "system": true, "than": true, "that": true, "their": true,
	"them": true, "then": true, "there": true, "these": true, "they": true,
	"those": true, "through": true, "under": true, "until": true, "using": true,
	"value": true, "when": true, "where": true, "which": true, "while": true,
	"with": true, "within": true, "would": true,
}
