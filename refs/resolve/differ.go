// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package resolve

import (
	"cmp"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/sebastienrousseau/draft/refs"
)

// minCloseShare is how much of a record's title an entry must hold for the
// record to be the one it misquotes, when all of its authors are named too.
const minCloseShare = 0.6

// shortened is an author list that says it leaves names out.
var shortened = regexp.MustCompile(`(?i)\bet\.? al\b|\band others\b|\bothers\b|\bu\. ?a\.|…|\.\.\.`)

// Closest is the work an entry names with a detail wrong: one Match refused,
// yet whose title is in the entry beside one of its authors, or most of its
// title beside all of them. It is nil when no work is that close.
func Closest(ref refs.Reference, works []Work) *Work {
	var best *Work
	for i := range works {
		if w := &works[i]; isClose(ref, *w) && (best == nil || nearer(ref, *w, *best)) {
			best = w
		}
	}
	return best
}

func isClose(ref refs.Reference, w Work) bool {
	share, named := titleShare(w.Title, ref.Raw), len(w.Authors)-len(unnamed(words(ref.Raw), w))
	if len(squash(w.Title)) < minSquashed || named == 0 {
		return false
	}
	if share >= MinTitleShare {
		return true
	}
	return share >= minCloseShare && named >= 2 && named == len(w.Authors) && abs(ref.Year-w.Year) <= 1
}

// nearer prefers the fuller title, then the version the entry names, then
// the nearer year: one title can have
// a preprint and a published record.
func nearer(ref refs.Reference, a, b Work) bool {
	sa, sb := titleShare(a.Title, ref.Raw), titleShare(b.Title, ref.Raw)
	return cmp.Or(cmp.Compare(sa, sb), cmp.Compare(named(ref, a), named(ref, b)), cmp.Compare(abs(ref.Year-b.Year), abs(ref.Year-a.Year))) > 0
}

// named is 1 for a record of the version an entry names, arXiv's or a
// conference's, and 0 for any other.
func named(ref refs.Reference, w Work) int {
	if w.Venue == "arXiv" && onArXiv(ref) || AtVenue(ref, w) {
		return 1
	}
	return 0
}

// Differences says how an entry differs from the record of its work, in
// words for a person to check. It reports only what cannot be a matter of
// style: a year two or more apart, title words replaced by others, an author
// misspelt, authors left out of a list that does not say it is shortened or added to it, and
// another conference, volume or first page.
func Differences(ref refs.Reference, w Work) []string {
	var out []string
	if d := yearDifference(ref, w); d != "" {
		out = append(out, d)
	}
	in := words(ref.Raw)
	if replaced(in, ref.Title, w.Title) || slipped(ref.Title, w.Title) || lengthened(ref, w) || reworded(ref, w) || otherNumbered(ref, w) {
		out = append(out, fmt.Sprintf("the record's title is %q", w.Title))
	}
	out = append(out, authorDifferences(ref, w, in)...)
	out = append(out, placeDifferences(ref, w)...)
	return append(out, publicationDifferences(ref, w)...)
}

// authorDifferences is the author an entry misspells, those it leaves out, or
// those it adds. in is the entry's words.
func authorDifferences(ref refs.Reference, w Work, in []string) []string {
	if wrong := misspelt(ref, w); wrong != "" {
		return []string{wrong}
	}
	left := unnamed(in, w)
	if len(left) == len(w.Authors) {
		if other := otherPeople(ref, w); other != "" {
			return []string{other}
		}
		return nil
	}
	if len(left) > 0 {
		return leftOut(ref, w, left)
	}
	if added := addedAuthors(ref, w); len(added) > 0 {
		return []string{"the record does not have the author " + strings.Join(added, " or ")}
	}
	if other := onePerName(ref, w); other != nil {
		return other
	}
	return reordered(ref, w)
}

// leftOut says which of the record's authors, of those the entry does not
// name, its list should have.
func leftOut(ref refs.Reference, w Work, left []string) []string {
	if shortened.MatchString(ref.Raw) || oneLead.MatchString(listOf(ref)) || stopsEarly(ref, w) || !latin([]string{listOf(ref)}) {
		return nil
	}
	in, listed := words(ref.Raw), listedNames(listOf(ref))
	left = slices.DeleteFunc(left, func(a string) bool { return oneSurname(in, words(a)) || underOtherName(listed, a, w) })
	if len(left) == 0 {
		return nil
	}
	return []string{"the entry leaves out " + strings.Join(left, ", ")}
}

// underOtherName reports an author of the record whom the entry has by another
// part of the name than the record takes for the surname: "D. Navon" for a
// "Navon, Dan" filed under Dan, or "Valencia JG" for "Jenny García" cut short.
func underOtherName(listed []string, author string, w Work) bool {
	i := slices.Index(w.Authors, author)
	if i >= len(w.Names) {
		return false
	}
	full := words(w.Names[i])
	return len(full) > 1 && slices.ContainsFunc(listed, func(n string) bool {
		given := words(n)
		return len(given) > 1 && (given[len(given)-1] == firstLetters(full) || oneSurname([]string{surnameOf(n)}, full))
	})
}

// onePerName compares the lists name by name, for two authors with one surname:
// a "Zhang" too many, or a "Yu" too few, is hidden by the other.
func onePerName(ref refs.Reference, w Work) []string {
	added, missing, ok := unmatched(ref, w)
	if !ok || len(added) > maxAdded || len(missing) > maxAdded {
		return nil
	}
	if len(added) > 0 {
		return []string{"the record does not have the author " + strings.Join(added, " or ")}
	}
	if len(missing) > 0 && !stopsEarly(ref, w) {
		return []string{"the entry leaves out " + strings.Join(missing, ", ")}
	}
	return nil
}

// replaced reports that the entry, whose words are in, has other words in
// its title ours where the record's title theirs has its own. Words only
// missing are a subtitle left out, and words only added are a title the
// parser read too much into. A name one of them shortens to its initials is
// the same name.
func replaced(in []string, ours, theirs string) bool {
	record := shortenedAs(ours, words(theirs))
	return lacks(record, shortenedAs(theirs, in)) && lacks(shortenedAs(theirs, words(ours)), record)
}

// lacks reports that a word of ws is not in a text whose words are in,
// however that splits or spells it: "infor- mation" holds "information",
// "summarization" "summarisation". Most words are there as they are, so the
// text is run together only for one that is not.
func lacks(ws, in []string) bool {
	run := ""
	return slices.ContainsFunc(ws, func(w string) bool {
		if slices.Contains(in, w) {
			return false
		}
		if run == "" {
			run = strings.Join(in, "")
		}
		return !strings.Contains(run, w) && !slices.ContainsFunc(in, func(o string) bool { return respelt(w, o) })
	})
}

// respelt reports two spellings of one word: long, of the same length and
// different in one letter, or different where British and American English are:
// "disc" and "disk", "analyse" and "analyze".
func respelt(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	if len(a) < 6 {
		return regional.Replace(a) == regional.Replace(b)
	}
	n := 0
	for i := range len(a) {
		if a[i] != b[i] {
			n++
		}
	}
	return n <= 1
}

// regional writes the letters the two spellings differ in as one.
var regional = strings.NewReplacer("k", "c", "z", "s")

// unnamed are the record's authors that in, an entry's words, does not name.
func unnamed(in []string, w Work) []string {
	var out []string
	for _, a := range w.Authors {
		if !names(in, words(a)) {
			out = append(out, a)
		}
	}
	return out
}

// oneSurname reports that in has one word of a name of several: records keep
// both surnames of "Santos Cruz", or the "Di" of "Di Renzo", where an entry can
// give one. A name of one word that in has never gets here. A short word is a particle, which any entry can have.
func oneSurname(in, name []string) bool {
	return slices.ContainsFunc(name, func(w string) bool { return len(w) > 3 && slices.Contains(in, w) })
}

// names reports that the words of an entry hold a name as whole words, so
// "Kane" is not in "ChavanKane". One word more than the name has is allowed,
// for a name a PDF broke over a line: "Rous- seau".
func names(in, name []string) bool {
	want := strings.Join(name, "")
	for i := range in {
		for n := 1; n <= len(name)+1 && i+n <= len(in); n++ {
			if spells(in[i:i+n], want) {
				return true
			}
		}
	}
	return false
}

// spells reports that ws run together are want.
func spells(ws []string, want string) bool {
	for _, w := range ws {
		rest, ok := strings.CutPrefix(want, w)
		if !ok {
			return false
		}
		want = rest
	}
	return want == ""
}
