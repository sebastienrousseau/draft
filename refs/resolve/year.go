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

// yearDifference says that the entry's year is not one the record can have,
// or "". A record that dates a work once, by year alone, can be a year off:
// it may know the work in print and not online, or the other way round.
func yearDifference(ref refs.Reference, w Work) string {
	if ref.Year == 0 || w.Year == 0 || laterVersion(ref, w) || earlierVersion(ref, w) {
		return ""
	}
	known := append([]int{w.Year}, w.Years...)
	if y := arxivYear(ref.ArXiv); y != 0 {
		known = append(known, y)
	}
	first, last := slices.Min(known), slices.Max(known)
	if len(w.Years) == 0 {
		first, last = first-1, last+1
	}
	if ref.Year >= first && ref.Year <= last {
		return ""
	}
	return fmt.Sprintf("the entry gives the year %d, the record %d", ref.Year, w.Year)
}

// laterVersion reports that the record is a preprint older than the entry,
// which may name a published version the lookups do not have. arXiv's own
// record keeps the preprint's year when it names the published version. A record
// of the conference the entry names is of the published version itself, though
// OpenAlex gives it the preprint's DOI.
func laterVersion(ref refs.Reference, w Work) bool {
	return !w.Published && !onArXiv(ref) && (isPreprint(w) || w.Venue == "arXiv") && w.Year < ref.Year && !share(venuesIn(w.Venue), venuesIn(afterTitle(ref)))
}

// earlierVersion reports an entry that cites the preprint of a work, without its
// id, where the record is of the version published later.
func earlierVersion(ref refs.Reference, w Work) bool {
	return ref.ArXiv == "" && !isPreprint(w) && w.Venue != "arXiv" && w.Year > ref.Year && strings.Contains(strings.ToLower(ref.Raw), "arxiv")
}

// onArXiv reports an entry that gives arXiv as where the work appeared, and so
// no version published elsewhere: "arXiv. 2023" and "arXiv preprint".
func onArXiv(ref refs.Reference) bool {
	_, after, _ := strings.Cut(ref.Raw, ref.Title)
	return arxivName.MatchString(after)
}

// NotOnArXiv reports an entry that gives arXiv as where the work appeared, for
// an entry without an identifier whose title arXiv was searched for and does
// not have. arXiv has every paper that is on it, but its search misses a title
// with an accent, a formula or a decimal in it, so those say nothing.
func NotOnArXiv(ref refs.Reference, works []Work) bool {
	return ref.DOI == "" && searchable.MatchString(ref.Title) && arxivQuery(ref) != "" && onArXiv(ref) && !slices.ContainsFunc(works, func(w Work) bool {
		return w.Venue == "arXiv" && titleShare(w.Title, ref.Raw) >= minCloseShare && titleShare(ref.Title, w.Title) >= minCloseShare
	})
}

// searchable is a title arXiv's search finds as it is written.
var searchable = regexp.MustCompile(`^[A-Za-z0-9 ,:;?!'\x{2019}"\x{201C}\x{201D}()-]+$`)

var arxivName = regexp.MustCompile(`(?i)\barxiv(?:\s+preprint\b|[.,]?\s+(?:19|20)\d\d\b|\.?\s*$)`)

// arxivYear is the year in a new-style arXiv id, 2023 for "2302.08623", or 0.
func arxivYear(id string) int {
	if len(id) < 5 || id[4] != '.' {
		return 0
	}
	if y := atoiPrefix(id[:2]); y > 0 {
		return 2000 + y
	}
	return 0
}

// PublishedAt is the DOI of the published version arXiv's record of a preprint
// names, when the entry's year is not the preprint's, or "".
func PublishedAt(ref refs.Reference, w Work) string {
	if w.Venue != "arXiv" || isPreprint(w) || w.Published || !laterVersion(ref, w) || slices.Contains(w.Years, ref.Year) {
		return ""
	}
	return w.DOI
}
