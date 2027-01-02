// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package resolve

import (
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/sebastienrousseau/draft/refs"
)

// firstNamed is how many authors a style can list before it stops without
// saying so. A list of fewer that leaves names out has lost them.
const firstNamed = 6

// oneLead is an entry that opens with one surname and a year before its title,
// as the label of a link does: "Littenberg, 2015, ". It names the work by one of
// its authors and lists none.
var oneLead = regexp.MustCompile(`^\W*[\p{L}'’‐-]+(?:,?\s(?:\p{Lu}\.\s?)+)?,?\s(?:1[89]|20)\d{2}[a-z]?,\s*$`)

// listOf is what an entry has before its title: its authors. It is "" when the
// title is not found in the entry.
func listOf(ref refs.Reference) string {
	list, _, found := strings.Cut(ref.Raw, ref.Title)
	if !found || ref.Title == "" {
		return ""
	}
	return list
}

// stopsEarly reports a list of six or more that is the start of the record's: a
// style that stops there without saying so. One name in it can be written another
// way than the record has it.
func stopsEarly(ref refs.Reference, w Work) bool {
	named := listedNames(listOf(ref))
	if len(named) < firstNamed || len(named) >= len(w.Authors) {
		return false
	}
	other := 0
	for i, n := range named {
		if !share(words(n), words(w.Authors[i])) {
			other++
		}
	}
	return other <= 1
}

// organisation is a word for a body and no person, which a list of links can
// give where the author should be: "University, 2025, ".
var organisation = regexp.MustCompile(`(?i)^(?:center|centre|collaboration|college|department|group|institute?|laborator(?:y|ies)|society|team|university)$`)

// otherPeople says that an entry names an author and none of the record's,
// though its title is the record's.
func otherPeople(ref refs.Reference, w Work) string {
	list := words(listNoise.ReplaceAllString(listOf(ref), " "))
	named := words(ref.FirstAuthor)
	if len(w.Authors) == 0 || len(named) == 0 || len(named[len(named)-1]) < 3 || without(list, named) == nil || slices.ContainsFunc(named, organisation.MatchString) || !sameTitle(ref.Title, w.Title) && !sameInPlace(ref, w) || !latin(w.Authors) {
		return ""
	}
	if slices.ContainsFunc(w.Authors, func(a string) bool { return oneSurname(list, words(a)) }) {
		return ""
	}
	return fmt.Sprintf("the entry names %s, the record %s", strings.Trim(ref.FirstAuthor, "[]()"), strings.Join(w.Authors, ", "))
}

// sameInPlace reports a record with the entry's title, however short, in its
// volume and on its page.
func sameInPlace(ref refs.Reference, w Work) bool {
	return squash(ref.Title) == squash(w.Title) && locatedIn(ref, w)
}

// sameTitle reports two titles of some length that are one, or the record's
// with a subtitle the entry leaves out.
func sameTitle(ours, theirs string) bool {
	a, b := squash(ours), squash(theirs)
	return len(a) >= 2*minSquashed && (strings.HasPrefix(b, a) || titleShare(theirs, ours) >= MinTitleShare)
}

// latin reports names that can be compared with an entry's: a record can keep
// an author's own script where the entry has the name in Latin letters.
func latin(names []string) bool {
	return !slices.ContainsFunc(names, func(n string) bool {
		return strings.ContainsFunc(accents.Replace(strings.ToLower(n)), func(r rune) bool { return r > 0x24f && r < 0x2000 })
	})
}

// person is a name as a list gives it, and its words.
type person struct {
	written string
	all     []string
}

// readPerson reads "Ling Zhang", "Zhang, L." and "Zhang LX".
func readPerson(name string) person {
	return person{written: strings.TrimSpace(name), all: words(name)}
}

// matches reports that p, from an entry, can be the record's author with this
// surname and this name in full: the surname is in it, and what is left of it
// begins as one of the author's other names does.
func (p person) matches(surname, full string) bool {
	rest := without(p.all, words(surname))
	if rest == nil {
		return false
	}
	given := without(words(full), words(surname))
	return len(rest) == 0 || len(given) == 0 || strings.ContainsAny(firstLetters(given), firstLetters(rest[:1]))
}

// isNamesake reports that p is another author of the record with the surname of
// the one at i: "Thien Nguyen" where the record has Tuan Nguyen, and Thien
// later.
func (p person) isNamesake(i int, w Work) bool {
	his := words(w.Names[i])
	return slices.ContainsFunc(p.all, func(given string) bool {
		if len(given) < 2 || slices.Contains(his, given) {
			return false
		}
		for j, name := range w.Names {
			if w.Authors[j] == w.Authors[i] && slices.Contains(words(name), given) {
				return true
			}
		}
		return false
	})
}

// without is ws less the words of name, or nil when not all of them are there.
func without(ws, name []string) []string {
	out := slices.Clone(ws)
	for _, n := range name {
		i := slices.Index(out, n)
		if i < 0 {
			return nil
		}
		out = slices.Delete(out, i, i+1)
	}
	return append([]string{}, out...)
}

func firstLetters(ws []string) string {
	out := ""
	for _, w := range ws {
		out += string([]rune(w)[:1])
	}
	return out
}

// unmatched pairs the names of an entry's list with the record's authors and
// says who is left on either side. ok is false when either cannot be read that
// closely: a list of surnames alone, or a record without full names.
func unmatched(ref refs.Reference, w Work) (added, missing []string, ok bool) {
	list := listOf(ref)
	named := listedNames(list)
	if len(named) == 0 || len(w.Names) != len(w.Authors) || len(w.Names) == 0 || shortened.MatchString(list) {
		return nil, nil, false
	}
	left := make([]person, 0, len(named))
	for _, n := range named {
		left = append(left, readPerson(n))
	}
	for i, a := range w.Authors {
		at := slices.IndexFunc(left, func(p person) bool { return p.matches(a, w.Names[i]) })
		if at < 0 {
			missing = append(missing, a)
			continue
		}
		left = slices.Delete(left, at, at+1)
	}
	for _, p := range left {
		added = append(added, p.written)
	}
	return added, missing, true
}

// reordered says that an entry has the record's authors, each of them, in
// another order, whom a citation then credits wrongly.
func reordered(ref refs.Reference, w Work) []string {
	named := listedNames(listOf(ref))
	if len(named) != len(w.Authors) || len(w.Names) != len(w.Authors) || len(named) < 2 {
		return nil
	}
	moved := 0
	for i, n := range named {
		if p := readPerson(n); !p.matches(w.Authors[i], w.Names[i]) || p.isNamesake(i, w) {
			moved++
		}
	}
	// One name that is not at its place is written another way: it takes two to
	// change places.
	if _, missing, ok := unmatched(ref, w); !ok || len(missing) > 0 || moved < 2 {
		return nil
	}
	return []string{"the entry lists the authors in another order than " + strings.Join(w.Authors, ", ")}
}

// Placed is the work an entry gives another title: every author, the year and
// the first page are the record's, which no two works share. One author is not
// enough, so the venue must be the record's too.
func Placed(ref refs.Reference, works []Work) *Work {
	named := listedNames(listOf(ref))
	for i, w := range works {
		if len(named) != len(w.Authors) || len(named) < 2 && !inOnePlace(refs.Reference{}, w, afterTitle(ref)) || ref.Year != w.Year || len(firstPage(w.Page)) < 2 || !startsAt(afterTitle(ref), ref.Year, w) {
			continue
		}
		if _, missing, ok := unmatched(ref, w); ok && len(missing) == 0 {
			return &works[i]
		}
	}
	return nil
}

// Titled is the work with the entry's title in full, for an entry whose author
// is not the record's or cannot be read. It is looked for last: a title of some
// length is seldom used twice.
func Titled(ref refs.Reference, works []Work) *Work {
	for i, w := range works {
		if squash(ref.Title) != squash(w.Title) {
			continue
		}
		if otherPeople(ref, w) != "" || ref.FirstAuthor == "" && len(squash(w.Title)) >= 2*minSquashed {
			return &works[i]
		}
	}
	return nil
}

// minNear is the least words a title must have for another that differs in one
// place to be taken for it: a shorter one is easily another work's.
// Of minSure words, no two works' titles are that much alike.
// One word fewer will do when both have one first author.
const (
	minNearBy = 5
	minNear   = 6
	minSure   = 10
	// minAlike is how many letters two names that are alike begin with.
	minAlike = 5
)

// NearlyTitled is the work whose title the entry has with a word or two
// changed, and nothing against it: an author the entry names is one of the
// record's, unless the title is long. It is nil when there is none.
func NearlyTitled(ref refs.Reference, works []Work) *Work {
	// An entry that is a link has nothing before its title: no author.
	ours, list := words(ref.Title), words(listOf(ref))
	if len(ours) < minNearBy {
		return nil
	}
	for i, w := range works {
		if len(ours) < minNear && !firstAuthorMatches(ref, w) {
			continue
		}
		if nearTitle(ours, words(w.Title)) && (len(ours) >= minSure || len(list) == 0 || len(unnamed(list, w)) < len(w.Authors) || leadAlike(ref, w)) {
			return &works[i]
		}
	}
	return nil
}

// leadAlike reports an entry of the record's year whose first author has a name
// that begins as the record's does: "Dempsey" and "Dempster".
func leadAlike(ref refs.Reference, w Work) bool {
	a, b := words(ref.FirstAuthor), words(strings.Join(w.Authors[:min(1, len(w.Authors))], " "))
	if ref.Year != w.Year || len(a) == 0 || len(b) == 0 {
		return false
	}
	ours, theirs := a[len(a)-1], b[len(b)-1]
	return len(ours) > minAlike && len(theirs) > minAlike && ours[:minAlike] == theirs[:minAlike]
}

// nearTitle reports two titles that share all but a word or two in one place,
// and most of their words.
func nearTitle(a, b []string) bool {
	head, least := shared(a, b), min(minNear, len(a))-1
	a, b = slices.Clone(a[head:]), slices.Clone(b[head:])
	slices.Reverse(a)
	slices.Reverse(b)
	tail := shared(a, b)
	changed := max(len(a), len(b)) - tail
	return changed <= maxSlipped && min(len(a), len(b)) > tail && head+tail >= least
}
