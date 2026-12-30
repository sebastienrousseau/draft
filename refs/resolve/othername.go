// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package resolve

import (
	"regexp"
	"slices"
	"strings"

	"github.com/sebastienrousseau/draft/refs"
)

var (
	// anyJournal are words so many journals have that sharing one does not
	// make two names one.
	anyJournal = regexp.MustCompile(`^(?:advances?|annals|international|journal|letters|of|and|in|the|for|proceedings|research|reviews?|sciences?|studies)$`)
	// cutShort is a name that ends in a small word, where a number inside
	// it stopped the reading: "Proceedings of the 2021 ...".
	cutShort = regexp.MustCompile(`\s\p{Ll}{1,3}$`)
	// acronym is a journal called by its initials: "PNAS".
	acronym = regexp.MustCompile(`^\p{Lu}+$`)
)

// otherJournal reports an entry that puts its work in a journal whose name has
// nothing of the record's, though both give one place or one identifier. A
// journal that shortens its name keeps the start of a word of it.
func otherJournal(ref refs.Reference, w Work) bool {
	name := journalOf(ref)
	if name == "" || cutShort.MatchString(name) || acronym.MatchString(name) || !SameID(ref, w) && !locatedIn(ref, w) && !sameVolume(ref, w) {
		return false
	}
	theirs := words(w.Venue)
	return !slices.ContainsFunc(words(name), func(a string) bool {
		return !anyJournal.MatchString(a) && slices.ContainsFunc(theirs, func(b string) bool { return strings.HasPrefix(a, b) || strings.HasPrefix(b, a) })
	})
}

// sameVolume reports an entry that has the whole title, the year and the volume
// of a record without pages, so that only the journal can be another.
func sameVolume(ref refs.Reference, w Work) bool {
	return w.Page == "" && w.Volume != "" && ref.Year == w.Year && squash(ref.Title) == squash(w.Title) && slices.Contains(volumesIn(afterTitle(ref)), w.Volume)
}
