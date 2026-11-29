// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package rules

import (
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"sort"
	"strings"
)

// Style is the editorial policy a run enforces: the word band, the banned
// vocabulary, and the language variant. The defaults are this project's house
// style; a Style loaded from a file replaces or extends them, so a different
// publication can use draft's grounding without adopting its voice.
//
// Only what a publication actually changes lives here. The structural rules —
// an H1, a lead aside, an executive summary, section headings — are the shape
// of a grounded article rather than a matter of taste, and stay fixed.
type Style struct {
	MinWords      int      `json:"min_words"`
	MaxWords      int      `json:"max_words"`
	BannedWords   []string `json:"banned_words"`
	BannedPhrases []string `json:"banned_phrases"`
	// English is the language-variant instruction handed to the writer, e.g.
	// "British English" or "American English". Empty means no instruction.
	English string `json:"english"`
	// CitationStyle is how draft renders the citations it adds:
	// CitationNumbered ("[1]", the default) or CitationAuthorYear
	// ("(Lu et al., 2024)").
	CitationStyle string `json:"citation_style"`
}

// The citation styles a style file may name.
const (
	CitationNumbered   = "numbered"
	CitationAuthorYear = "author-year"
)

// DefaultStyle is draft's own house style: the values the prompt and validator
// used before the style file existed. A loaded style starts from this.
func DefaultStyle() Style {
	return Style{
		MinWords:      MinWords,
		MaxWords:      MaxWords,
		BannedWords:   append([]string(nil), BannedWords...),
		BannedPhrases: append([]string(nil), BannedPhrases...),
		English:       "British English",
		CitationStyle: CitationNumbered,
	}
}

// OrDefault returns DefaultStyle when the receiver is a zero value, so a
// Config built as a literal (in a test, or by an embedding caller) still has a
// usable style without every such caller remembering to set one.
func (s Style) OrDefault() Style {
	if s.MaxWords == 0 && s.MinWords == 0 && s.BannedWords == nil {
		return DefaultStyle()
	}
	return s
}

// BannedWordForms expands the style's banned words to their inflections, the
// set the validator matches on.
func (s Style) BannedWordForms() []string {
	var forms []string
	for _, w := range s.BannedWords {
		for _, f := range WordForms(w) {
			forms = append(forms, f.Form)
		}
	}
	return forms
}

// styleFile is the on-disk shape. Replacement fields set a list outright;
// the "also_" fields add to the default, which is what a publication that
// wants draft's clichés plus a few of its own reaches for. A replacement and
// its matching addition compose: the replacement wins the base, the addition
// extends it.
type styleFile struct {
	MinWords          *int     `json:"min_words"`
	MaxWords          *int     `json:"max_words"`
	English           *string  `json:"english"`
	CitationStyle     *string  `json:"citation_style"`
	BannedWords       []string `json:"banned_words"`
	BannedPhrases     []string `json:"banned_phrases"`
	AlsoBannedWords   []string `json:"also_banned_words"`
	AlsoBannedPhrases []string `json:"also_banned_phrases"`
}

// LoadStyle reads a JSON style file and returns it merged onto DefaultStyle,
// so a file that sets only one field keeps the defaults for the rest. An
// unknown field is an error, because a misspelled key that was silently
// ignored would leave the writer held to a rule the author thought they had
// changed.
func LoadStyle(path string) (Style, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return Style{}, err
	}
	dec := json.NewDecoder(strings.NewReader(string(b)))
	dec.DisallowUnknownFields()
	var f styleFile
	if err := dec.Decode(&f); err != nil {
		return Style{}, fmt.Errorf("%s: %w", path, err)
	}

	s := DefaultStyle()
	if f.MinWords != nil {
		s.MinWords = *f.MinWords
	}
	if f.MaxWords != nil {
		s.MaxWords = *f.MaxWords
	}
	if f.English != nil {
		s.English = strings.TrimSpace(*f.English)
	}
	if f.CitationStyle != nil {
		s.CitationStyle = strings.TrimSpace(*f.CitationStyle)
	}
	if f.BannedWords != nil {
		s.BannedWords = f.BannedWords
	}
	if f.BannedPhrases != nil {
		s.BannedPhrases = f.BannedPhrases
	}
	s.BannedWords = mergeLower(s.BannedWords, f.AlsoBannedWords)
	s.BannedPhrases = mergeLower(s.BannedPhrases, f.AlsoBannedPhrases)

	if err := s.validate(); err != nil {
		return Style{}, fmt.Errorf("%s: %w", path, err)
	}
	return s, nil
}

// validate rejects a style that could not admit any article. A band that is
// empty or inverted would fail every draft with a word-count error the author
// could never satisfy.
func (s Style) validate() error {
	if s.MinWords < 1 {
		return fmt.Errorf("min_words must be at least 1, got %d", s.MinWords)
	}
	if s.MaxWords < s.MinWords {
		return fmt.Errorf("max_words (%d) must be at least min_words (%d)", s.MaxWords, s.MinWords)
	}
	if s.CitationStyle != CitationNumbered && s.CitationStyle != CitationAuthorYear {
		return fmt.Errorf("citation_style must be %q or %q, got %q", CitationNumbered, CitationAuthorYear, s.CitationStyle)
	}
	return nil
}

// mergeLower appends additions to base, lower-casing and de-duplicating so the
// banned lists compare against lowered article text without surprises.
func mergeLower(base, add []string) []string {
	seen := map[string]bool{}
	out := make([]string, 0, len(base)+len(add))
	for _, w := range append(append([]string(nil), base...), add...) {
		w = strings.ToLower(strings.TrimSpace(w))
		if w == "" || seen[w] {
			continue
		}
		seen[w] = true
		out = append(out, w)
	}
	sort.Strings(out)
	return out
}

// ExemptSourceTerms returns s without the banned words and phrases that occur in
// quotes, together with the exempted terms in lower case. A banned term that a
// verified source quote uses is the source's own vocabulary, not the writer's
// filler: "DeepSeek Harness" is a name, "ReAct harness" is the paper's term and
// "seamless" may be exactly what a report said. Banning or rewriting those
// changes what the source is reported to have said.
func (s Style) ExemptSourceTerms(quotes []string) (Style, map[string]bool) {
	text := strings.Join(strings.Fields(strings.ToLower(strings.Join(quotes, " "))), " ")
	exempt := make(map[string]bool)
	out := s
	out.BannedWords = keepUnused(s.BannedWords, exempt, func(w string) bool { return usesWord(text, w) })
	out.BannedPhrases = keepUnused(s.BannedPhrases, exempt, func(p string) bool { return strings.Contains(text, p) })
	return out, exempt
}

// keepUnused returns the terms used reports false for, recording the rest.
func keepUnused(terms []string, exempt map[string]bool, used func(string) bool) []string {
	var kept []string
	for _, t := range terms {
		if lower := strings.ToLower(t); used(lower) {
			exempt[lower] = true
			continue
		}
		kept = append(kept, t)
	}
	return kept
}

// usesWord reports whether text contains w or one of its inflections as a
// whole word, the same forms the validator and the rewrite match.
func usesWord(text, w string) bool {
	for _, f := range WordForms(w) {
		if regexp.MustCompile(`\b` + regexp.QuoteMeta(f.Form) + `\b`).MatchString(text) {
			return true
		}
	}
	return false
}
