// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

// Package skeleton holds the shapes an article can take: what the writer is
// asked to produce and what the validator then requires of it.
//
// A skeleton is data, not code: a JSON file naming the output structure the
// writer is shown, the format rule and task it is given, the word band, and
// the structural rules the draft is held to. The built-in "article" is the
// shape every draft had before skeletons existed, word for word; "landscape",
// "related-work", "brief", "explainer", "digest" and "abstract" are the others. A file of the same
// name under ~/.config/draft/skeletons/ replaces a built-in, and a path to a
// .json file names one of the user's own.
package skeleton

import (
	"bytes"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

// Skeleton is one article shape.
type Skeleton struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	// Format is the FORMAT rule that describes the body, after the H1 rule.
	Format string `json:"format"`
	// Template is the OUTPUT SKELETON the writer is shown.
	Template string `json:"template"`
	// Task is the TASK sentence; {min} and {max} are the word band.
	Task string `json:"task"`
	// MinWords and MaxWords set the word band; 0 keeps the house style's.
	MinWords int `json:"min_words,omitempty"`
	MaxWords int `json:"max_words,omitempty"`
	// PostLead and ExecutiveSummary require the lead aside and the
	// Executive Summary blockquote.
	PostLead         bool `json:"post_lead"`
	ExecutiveSummary bool `json:"executive_summary"`
	// MinSections is the least number of "## " sections.
	MinSections int `json:"min_sections"`
	// RequiredHeadings must each be a section heading, matched without case.
	RequiredHeadings []string `json:"required_headings,omitempty"`
	// MinCitations is the least number of distinct works the article must
	// cite, when references were given to cite.
	MinCitations int `json:"min_citations,omitempty"`
	// The Reader View and search limits; 0 sets none. Reader View shows an
	// article as one narrow column, so a long paragraph becomes a wall and
	// a long run without a heading loses the reader; search results cut a
	// title past about 70 characters (the site's TITLE_MAX).
	MaxTitleChars         int `json:"max_title_chars,omitempty"`
	MaxParagraphSentences int `json:"max_paragraph_sentences,omitempty"`
	MaxWordsPerHeading    int `json:"max_words_per_heading,omitempty"`
	// Digest has the pipeline lay the article out from quotations of the
	// source, asking the writer for headings and takeaways alone, under a
	// topic line that stands above the H1 (pipeline/digest.go).
	Digest bool `json:"digest,omitempty"`
}

//go:embed builtin/*.json
var builtin embed.FS

// Default is the name of the shape a draft takes unless asked otherwise, and
// Digest that of an offline one.
const (
	Default = "article"
	Digest  = "digest"
	// Abstract is the shape of a digest made without a model.
	Abstract = "abstract"
)

// Article is the default skeleton. It is embedded in the binary, so it
// always loads; TestEveryBuiltInLoads fails the build if it ever does not.
func Article() Skeleton {
	s, _ := readBuiltin(Default)
	return s
}

// Names is the built-in skeletons, sorted.
func Names() []string {
	entries, _ := builtin.ReadDir("builtin")
	var out []string
	for _, e := range entries {
		out = append(out, strings.TrimSuffix(e.Name(), ".json"))
	}
	sort.Strings(out)
	return out
}

// Load finds a skeleton by name or path: a path ending in .json is read as
// it is; a name is looked for in userDir first, then among the built-ins.
func Load(name, userDir string) (Skeleton, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		name = Default
	}
	if strings.HasSuffix(name, ".json") {
		return readFile(name)
	}
	if userDir != "" {
		s, err := readFile(filepath.Join(userDir, name+".json"))
		if err == nil || !errors.Is(err, os.ErrNotExist) {
			return s, err
		}
	}
	s, err := readBuiltin(name)
	if err != nil {
		return Skeleton{}, fmt.Errorf("no skeleton %q: the built-ins are %s", name, strings.Join(Names(), ", "))
	}
	return s, nil
}

func readBuiltin(name string) (Skeleton, error) {
	data, err := builtin.ReadFile("builtin/" + name + ".json")
	if err != nil {
		return Skeleton{}, err
	}
	return parse(data, name)
}

func readFile(path string) (Skeleton, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Skeleton{}, err
	}
	return parse(data, path)
}

// parse reads a skeleton, refusing unknown fields, as a misspelled rule
// silently ignored would hold the draft to a shape its author did not mean.
func parse(data []byte, from string) (Skeleton, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	var s Skeleton
	if err := dec.Decode(&s); err != nil {
		return Skeleton{}, fmt.Errorf("%s: %w", from, err)
	}
	if err := s.validate(); err != nil {
		return Skeleton{}, fmt.Errorf("%s: %w", from, err)
	}
	return s, nil
}

func (s Skeleton) validate() error {
	if strings.TrimSpace(s.Name) == "" || strings.TrimSpace(s.Template) == "" || strings.TrimSpace(s.Task) == "" || strings.TrimSpace(s.Format) == "" {
		return errors.New("a skeleton needs a name, a format, a template and a task")
	}
	if !strings.HasPrefix(s.Template, "# ") {
		return errors.New("the template must open with a Markdown H1")
	}
	if s.MinWords < 0 || s.MaxWords < 0 || (s.MaxWords > 0 && s.MaxWords < s.MinWords) {
		return fmt.Errorf("word band %d-%d is not a band", s.MinWords, s.MaxWords)
	}
	return s.validateReaderLimits()
}

func (s Skeleton) validateReaderLimits() error {
	if min(s.MaxTitleChars, s.MaxParagraphSentences, s.MaxWordsPerHeading) < 0 {
		return errors.New("a Reader View limit cannot be negative")
	}
	return nil
}

// TaskFor is the TASK sentence for a word band. It builds the sentence in
// one buffer: it runs for every writing prompt, and a Replacer per call
// cost the prompt more allocations than the rest of it.
func (s Skeleton) TaskFor(minWords, maxWords int) string {
	var b strings.Builder
	b.Grow(len(s.Task) + 8)
	rest := s.Task
	for {
		before, after, found := strings.Cut(rest, "{")
		if !found {
			b.WriteString(rest)
			return b.String()
		}
		b.WriteString(before)
		if tail, ok := strings.CutPrefix(after, "min}"); ok {
			b.WriteString(strconv.Itoa(minWords))
			rest = tail
		} else if tail, ok := strings.CutPrefix(after, "max}"); ok {
			b.WriteString(strconv.Itoa(maxWords))
			rest = tail
		} else {
			b.WriteByte('{')
			rest = after
		}
	}
}

// Band is the skeleton's word band over the house style's: either bound the
// skeleton leaves at 0 is the style's.
func (s Skeleton) Band(styleMin, styleMax int) (int, int) {
	lo, hi := styleMin, styleMax
	if s.MinWords > 0 {
		lo = s.MinWords
	}
	if s.MaxWords > 0 {
		hi = s.MaxWords
	}
	return lo, hi
}
