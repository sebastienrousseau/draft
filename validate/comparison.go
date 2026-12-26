// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package validate

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
)

// comparesSources marks a sentence that sets sources against each other.
var comparesSources = regexp.MustCompile(`(?i)\b(?:than|whereas|unlike|both|in contrast|by contrast|compared with|compared to|while|similarly|likewise|differs?|agrees?|disagrees?)\b`)

// comparisons is the comparison-sentence rule: a sentence that compares
// sources by name must rest on a claim from each source it names. The
// commonest fabrication in synthesis is a contrast between two papers that
// neither states; one with a claim from each side at least sets two
// verified facts side by side. names maps each source to the words that
// name it in prose (its lead author, its title's first word).
func comparisons(att *attribution, names map[string][]string) []string {
	if len(names) < 2 {
		return nil
	}
	pats := namePatterns(names)
	var errs []string
	for _, s := range att.get().Sentences {
		if !comparesSources.MatchString(s.Text) {
			continue
		}
		named := namedSources(s.Text, pats)
		if len(named) < 2 {
			continue
		}
		for _, src := range named {
			if !hasSource(s.Sources, src) {
				errs = append(errs, fmt.Sprintf("comparison names %s but rests on no claim from it: %q", src, snippet(s.Text, 90)))
			}
		}
	}
	return errs
}

// namePatterns matches each source's names as whole words. A name two
// sources share, one lead author or one first word of a title, tells
// neither from the other and is left out.
func namePatterns(names map[string][]string) map[string]*regexp.Regexp {
	holders := map[string]int{}
	for _, ns := range names {
		for n := range nameSet(ns) {
			holders[n]++
		}
	}
	out := map[string]*regexp.Regexp{}
	for src, ns := range names {
		var alts []string
		for n := range nameSet(ns) {
			if holders[n] == 1 {
				alts = append(alts, regexp.QuoteMeta(n))
			}
		}
		if len(alts) > 0 {
			out[src] = regexp.MustCompile(`\b(?:` + strings.Join(alts, "|") + `)\b`)
		}
	}
	return out
}

// nameSet is a source's names, each once and without the empty ones.
func nameSet(names []string) map[string]bool {
	set := map[string]bool{}
	for _, n := range names {
		if n = strings.TrimSpace(n); n != "" {
			set[n] = true
		}
	}
	return set
}

// namedSources is the sources whose names occur in text, sorted.
func namedSources(text string, pats map[string]*regexp.Regexp) []string {
	var out []string
	for src, p := range pats {
		if p.MatchString(text) {
			out = append(out, src)
		}
	}
	sort.Strings(out)
	return out
}

func hasSource(list []string, s string) bool {
	for _, x := range list {
		if strings.EqualFold(x, s) {
			return true
		}
	}
	return false
}
