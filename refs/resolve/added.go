// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package resolve

import (
	"regexp"
	"slices"
	"strings"

	"github.com/sebastienrousseau/draft/refs"
)

// maxAdded is how many names an entry may have over its record for them to be
// reported. More is a list read wrongly, or a record that is not complete.
const maxAdded = 2

var (
	authorBreak = regexp.MustCompile(`\s*[,;]\s*(?:and\s+|&\s*)?|\s+(?:and|&)\s+`)
	// listNoise is what an author list holds beside names.
	listNoise = regexp.MustCompile(`\([^()]*\)|\bet\.? al\b\.?|\band others\b|\d+|\b(?:Dr|Prof)\.\s`)
	initials  = regexp.MustCompile(`^(?:\p{Lu}\.?[-\s]?){1,4}$`)
)

// addedAuthors are the names in an entry's author list that its record does
// not have. It looks only where the record is borne out, all of its authors
// being in the entry, where the title was read rightly, since the list ends at
// it, and where the list can be read: "Waheed, Shahida" is one
// author, and nothing but initials tells such a list from one of surnames.
func addedAuthors(ref refs.Reference, w Work) []string {
	list, _, found := strings.Cut(ref.Raw, ref.Title)
	if !found || len(w.Authors) < 2 || titleShare(w.Title, ref.Title) < MinTitleShare || len(unnamed(words(list), w)) > 0 {
		return nil
	}
	out := slices.DeleteFunc(listedNames(list), func(name string) bool { return namesAny(name, w.Authors) })
	if len(out) > maxAdded {
		return nil
	}
	return out
}

// namesAny reports a name with a word of the authors in it, joined or spelt
// another way.
func namesAny(name string, authors []string) bool {
	known := words(strings.Join(authors, " "))
	run := strings.Join(known, "")
	return slices.ContainsFunc(words(name), func(n string) bool {
		return len(n) > 1 && (strings.Contains(run, n) || slices.ContainsFunc(known, func(k string) bool { return respelt(n, k) }))
	})
}

// listedNames are the names of an author list, or nil when one of them is a
// single word without initials.
func listedNames(list string) []string {
	list = strings.Trim(listNoise.ReplaceAllString(list, " "), " .,:;[]\"“'‘")
	var out []string
	parts := authorBreak.Split(list, -1)
	for i, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" || initials.MatchString(p) {
			continue
		}
		ahead := i+1 < len(parts) && initials.MatchString(strings.TrimSpace(parts[i+1]))
		if len(strings.Fields(p)) == 1 && !ahead {
			return nil
		}
		out = append(out, p)
	}
	return out
}
