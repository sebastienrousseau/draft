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

const (
	// minSwapped is the shortest name read as misspelt: of shorter ones, many
	// are another name with its letters in another order.
	minSwapped = 4
	// maxSlipped is how many words in a row are a change of wording. More is
	// another version of the title.
	maxSlipped = 2
	// maxLonger is how many words a title is made longer by. More is a
	// subtitle the record does not keep.
	maxLonger = 3
)

// misspelt says which author of the record the entry has with two letters the
// wrong way round, or "". It looks only before the title, where the authors
// are, and passes over a name that is another author's.
func misspelt(ref refs.Reference, w Work) string {
	list, _, _ := strings.Cut(ref.Raw, ref.Title)
	in, known := words(list), words(strings.Join(w.Authors, " "))
	for _, a := range unnamed(in, w) {
		for _, name := range words(a) {
			i := slices.IndexFunc(in, func(o string) bool { return (swapped(o, name) || oneOff(o, name)) && !slices.Contains(known, o) })
			if i >= 0 {
				return fmt.Sprintf("the entry writes %q, the record %q", in[i], a)
			}
		}
	}
	return ""
}

// swapped reports two words that are one but for two letters side by side
// that changed places.
func swapped(a, b string) bool {
	if len(a) != len(b) || len(a) < minSwapped || a == b {
		return false
	}
	i := 0
	for a[i] == b[i] {
		i++
	}
	return i+1 < len(a) && a[i] == b[i+1] && a[i+1] == b[i] && a[i+2:] == b[i+2:]
}

// slipped reports a title that is the record's but for a word or two inside
// it, where the record has another or none. A title the parser read too much
// or too little into differs at an end, so what is inside is the entry's own.
func slipped(ours, theirs string) bool {
	a, b := words(ours), words(theirs)
	head := shared(a, b)
	a, b = a[head:], b[head:]
	slices.Reverse(a)
	slices.Reverse(b)
	tail := shared(a, b)
	entry, record := a[tail:], b[tail:]
	if head == 0 || tail == 0 || len(entry) > maxSlipped || len(record) > maxSlipped {
		return false
	}
	known := words(theirs)
	if len(entry) == 0 {
		return slices.ContainsFunc(record, func(w string) bool { return len(w) > 3 && lacks([]string{w}, words(ours)) })
	}
	return slices.ContainsFunc(entry, func(w string) bool { return len(w) > 3 && lacks([]string{w}, known) && !kin(w, record) })
}

// reworded reports a record in the entry's volume and on its page whose title
// has the same words and the entry's has more, in another order: neither is the
// other with a subtitle.
func reworded(ref refs.Reference, w Work) bool {
	if !locatedIn(ref, w) {
		return false
	}
	ours, theirs := squash(ref.Title), squash(w.Title)
	if ours == "" || strings.Contains(squash(ref.Raw), theirs) || strings.Contains(theirs, ours) {
		return false
	}
	return slices.ContainsFunc(words(ref.Title), func(s string) bool { return len(s) > 5 && lacks([]string{s}, words(w.Title)) })
}

// otherNumbered reports the very work an entry's identifier names, with one word
// of its title in the plural in one of the two and not in the other.
func otherNumbered(ref refs.Reference, w Work) bool {
	if !SameID(ref, w) {
		return false
	}
	ours, theirs := words(ref.Title), words(w.Title)
	head := shared(ours, theirs)
	if head == len(ours) || head == len(theirs) || !slices.Equal(ours[head+1:], theirs[head+1:]) {
		return false
	}
	return ours[head] == theirs[head]+"s" || theirs[head] == ours[head]+"s"
}

// shared is how many words a and b begin with in common.
func shared(a, b []string) int {
	n := 0
	for n < len(a) && n < len(b) && a[n] == b[n] {
		n++
	}
	return n
}

// kin reports a word that begins as one of ws does: "modelling" and
// "modeling", "marsh" and "marshes".
func kin(w string, ws []string) bool {
	return slices.ContainsFunc(ws, func(o string) bool { return strings.HasPrefix(o, w[:4]) })
}

// lengthened reports a title that goes on past the end of the record's by a few
// words, which are neither its venue's nor a subtitle's: "... reaction rates to
// nuclear uncertainties and impacts".
func lengthened(ref refs.Reference, w Work) bool {
	ours, theirs := words(ref.Title), words(w.Title)
	extra := len(ours) - len(theirs)
	if len(theirs) < 3 || extra < 1 || extra > maxLonger || shared(ours, theirs) != len(theirs) {
		return false
	}
	venue := words(w.Venue + " " + strings.Join(venuesIn(ref.Title), " "))
	return slices.ContainsFunc(ours[len(theirs):], func(w string) bool { return len(w) > 3 && !slices.Contains(venue, w) })
}

// oneOff reports two long words that are one but for a letter added, left out
// or changed. Spellings that names are carried into English with are the same
// word: "Mueller" for "Müller".
func oneOff(a, b string) bool {
	both := []string{a, b}
	slices.SortFunc(both, func(x, y string) int { return len(x) - len(y) })
	a, b = both[1], both[0]
	if len(b) <= minSwapped || len(a)-len(b) > 1 || umlaut.ReplaceAllString(a, "$1") == umlaut.ReplaceAllString(b, "$1") {
		return false
	}
	rest := strings.TrimPrefix(b, commonStart(a, b))
	// What follows the letter that differs: all of rest when it was left out,
	// or all but its own letter there.
	return strings.HasSuffix(a, rest) || len(a) == len(b) && strings.HasSuffix(a, rest[1:])
}

// commonStart is what a and b both begin with.
func commonStart(a, b string) string {
	n := 0
	for n < len(b) && a[n] == b[n] {
		n++
	}
	return b[:n]
}

// umlaut is the two letters one is written as where it cannot be set.
var umlaut = regexp.MustCompile(`([aou])e`)
