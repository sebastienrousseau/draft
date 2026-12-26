// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package validate

import (
	"regexp"
	"slices"
	"strings"

	"github.com/sebastienrousseau/draft/claims"
	"github.com/sebastienrousseau/draft/provenance"
	"github.com/sebastienrousseau/draft/rules"
)

// SeparatePopulations warns about a sentence that states numbers from two
// claims which look like two studies: their quotes verified in different
// sections and count different groups (banks in one, corporates in the
// other, as rules.PopulationNouns lists them). Put side by side, such numbers
// read as one comparison the source never made: the 2026-11-30 article set
// 60% of banks against 32% of corporates from two separate surveys.
//
// It is a warning, never an error. Sections are where the reader split the
// source, not where its studies begin, so one section can hold two surveys
// and one survey can span two sections; the check is a prompt to look.
func SeparatePopulations(article string, records []claims.Record) []string {
	return separatePopulations(newAttribution(article, records))
}

func separatePopulations(att *attribution) []string {
	// Two claims from different sections that count groups are needed
	// before any sentence can set them side by side. Each is read once
	// here, not again for every sentence.
	byID := map[string]counted{}
	for _, rec := range att.records {
		if groups := populations(rec.SourceQuote); rec.Section != "" && len(groups) > 0 {
			byID[provenance.ClaimID(rec)] = counted{section: rec.Section, groups: groups, numbers: claims.Numbers(rec.Claim)}
		}
	}
	if len(byID) < 2 {
		return nil
	}
	var warnings []string
	for _, s := range att.get().Sentences {
		if groups, ok := juxtaposed(s, byID); ok {
			warnings = append(warnings, "numbers from different populations in one sentence ("+groups+
				"); if they come from separate surveys or studies, say so: \""+snippet(s.Text, 90)+"\"")
		}
	}
	return warnings
}

// counted is a claim the sentence states a number from, with the groups its
// quote counts.
type counted struct {
	section         string
	groups, numbers map[string]bool
}

// juxtaposed reports whether a sentence states numbers from two claims in
// different sections whose quotes count no group in common, and names the
// groups.
func juxtaposed(s provenance.Sentence, byID map[string]counted) (string, bool) {
	stated := claims.Numbers(s.Text)
	var found []counted
	for _, id := range s.Claims {
		c := byID[id] // a claim that counts no group has no numbers here
		if !sharesNumber(c.numbers, stated) {
			continue
		}
		for _, prev := range found {
			if prev.section != c.section && disjoint(prev.groups, c.groups) {
				return names(prev.groups) + " against " + names(c.groups), true
			}
		}
		found = append(found, c)
	}
	return "", false
}

var populationWord = regexp.MustCompile(`\p{L}+`)

// populations returns the groups a text counts, as singular nouns.
func populations(text string) map[string]bool {
	out := map[string]bool{}
	for _, w := range populationWord.FindAllString(strings.ToLower(text), -1) {
		if singular, ok := rules.PopulationNouns[w]; ok {
			out[singular] = true
		}
	}
	return out
}

func sharesNumber(a, b map[string]bool) bool {
	for n := range a {
		if b[n] {
			return true
		}
	}
	return false
}

func disjoint(a, b map[string]bool) bool {
	for g := range a {
		if b[g] {
			return false
		}
	}
	return true
}

func names(groups map[string]bool) string {
	list := make([]string, 0, len(groups))
	for g := range groups {
		list = append(list, g)
	}
	slices.Sort(list)
	return strings.Join(list, ", ")
}
