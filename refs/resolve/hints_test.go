// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package resolve

import (
	"regexp/syntax"
	"slices"
	"strings"
	"testing"
)

// spelled are texts a pattern matches: one for each way through it, with every
// optional part left out and put in.
func spelled(re *syntax.Regexp) []string {
	switch re.Op {
	case syntax.OpLiteral:
		return []string{string(re.Rune)}
	case syntax.OpCharClass:
		return []string{string(re.Rune[0])}
	case syntax.OpAlternate:
		var out []string
		for _, sub := range re.Sub {
			out = append(out, spelled(sub)...)
		}
		return out
	case syntax.OpQuest:
		return append([]string{""}, spelled(re.Sub[0])...)
	case syntax.OpCapture:
		return spelled(re.Sub[0])
	case syntax.OpConcat:
		out := []string{""}
		for _, sub := range re.Sub {
			var next []string
			for _, head := range out {
				for _, tail := range spelled(sub) {
					next = append(next, head+tail)
				}
			}
			out = next
		}
		return out
	}
	return []string{""} // an edge of a word or text, or what may be repeated no times
}

func TestEveryNameOfAVenueOrAPublisherHoldsItsHint(t *testing.T) {
	names := func(pattern string) []string {
		re, err := syntax.Parse(pattern, syntax.Perl)
		if err != nil {
			t.Fatal(err)
		}
		return spelled(re)
	}
	for name, v := range venues {
		for _, text := range names(v.name.String()) {
			if !v.name.MatchString(text) {
				t.Fatalf("%q is not a name of %s", text, name)
			}
			if !holdsAny(strings.ToUpper(text), v.hints) {
				t.Errorf("no hint of %s is in its name %q", name, text)
			}
		}
	}
	for house, pat := range houses {
		for _, text := range names(pat.String()) {
			if !pat.MatchString(text) {
				t.Fatalf("%q is not a name of %s", text, house)
			}
			if !holdsAny(text, houseHints) {
				t.Errorf("no hint is in %q, a name of %s", text, house)
			}
		}
	}
	for _, text := range []string{"HTTPS://a.org/x", "http://a.org", "doi: 10.1038/x", "arXiv 2604.05018"} {
		if !addresses.MatchString(text) || !holdsAny(text, addressHints) {
			t.Errorf("no hint is in the address %q", text)
		}
	}
	if holdsAny("Lane, P. A plain book", slices.Concat(houseHints, addressHints)) {
		t.Error("a plain entry holds a hint")
	}
}
