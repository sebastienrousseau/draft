// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/sebastienrousseau/draft/claims"
	"github.com/sebastienrousseau/draft/provenance"
)

// markerRun is one or more markers side by side, which author-year style
// renders as one parenthesis.
var markerRun = regexp.MustCompile(`\[r[0-9a-f]{10}\](?:[ \t]*\[r[0-9a-f]{10}\])*`)

// renderAuthorYear renders each run of markers as "(Lu et al., 2024;
// Smith, 2023)" and adds the list in alphabetical order. Two works that
// would read the same are told apart by a letter after the year.
func (r *Runner) renderAuthorYear(md string) (string, []*citedRef) {
	used := r.usedInOrder(md)
	if len(used) == 0 {
		return md, nil
	}
	labelAuthorYear(used)
	body := markerRun.ReplaceAllStringFunc(md, func(run string) string {
		var labels []string
		for _, m := range citeMarker.FindAllStringSubmatch(run, -1) {
			cr := r.citations.byID[m[1]]
			if cr == nil || !r.citations.given[m[1]] {
				return run // refused by checkCitations before the article is saved
			}
			labels = append(labels, cr.label)
		}
		return "(" + strings.Join(labels, "; ") + ")"
	})
	sort.SliceStable(used, func(i, j int) bool { return strings.ToLower(used[i].label) < strings.ToLower(used[j].label) })
	var b strings.Builder
	b.WriteString(strings.TrimRight(body, "\n") + "\n\n" + referencesTitle + "\n\n")
	for _, cr := range used {
		fmt.Fprintf(&b, "- %s\n", cr.entry())
	}
	return strings.TrimRight(b.String(), "\n"), used
}

// usedInOrder is the given references the article cites, each once, in the
// order first cited.
func (r *Runner) usedInOrder(md string) []*citedRef {
	var used []*citedRef
	seen := map[string]bool{}
	for _, m := range citeMarker.FindAllStringSubmatch(md, -1) {
		cr := r.citations.byID[m[1]]
		if cr == nil || !r.citations.given[m[1]] || seen[m[1]] {
			continue
		}
		seen[m[1]] = true
		used = append(used, cr)
	}
	return used
}

// labelAuthorYear sets each reference's label, adding "a", "b"... to the
// year of those that would otherwise read the same.
func labelAuthorYear(used []*citedRef) {
	count := map[string]int{}
	for _, cr := range used {
		count[cr.authorYear()]++
	}
	next := map[string]int{}
	for _, cr := range used {
		base := cr.authorYear()
		cr.label = base
		if count[base] > 1 {
			cr.label = base + string(rune('a'+next[base]%26))
			next[base]++
		}
	}
}

// authorYear is a reference as author-year style names it: "Lu, 2024",
// "Lu and Lange, 2024" or "Lu et al., 2024", from the resolved record, or
// from the entry when it is cited unchecked; "n.d." when no year is known.
func (cr *citedRef) authorYear() string {
	authors, year := []string{cr.ref.FirstAuthor}, cr.ref.Year
	if w := cr.res.Work; w != nil {
		authors, year = w.Authors, w.Year
	}
	names := "Anonymous"
	if len(authors) > 0 && strings.TrimSpace(authors[0]) != "" {
		names = authors[0]
	}
	if len(authors) == 2 {
		names += " and " + authors[1]
	}
	if len(authors) > 2 {
		names += " et al."
	}
	y := "n.d."
	if year > 0 {
		y = strconv.Itoa(year)
	}
	return names + ", " + y
}

// attributeAuthorYear is attribute for an article rendered in author-year
// style: each label inside a rendered parenthesis is a citation.
func attributeAuthorYear(saved string, records []claims.Record, cited []*citedRef) provenance.Attribution {
	labels := make([]string, len(cited))
	byLabel := map[string]*citedRef{}
	for i, cr := range cited {
		labels[i] = cr.label
		byLabel[cr.label] = cr
	}
	att := provenance.AttributeCitedAs(saved, records, labels)
	markers := provenance.AuthorYearMarkers(labels)
	for _, s := range att.Sentences {
		for _, group := range markers.FindAllString(s.Text, -1) {
			for _, label := range strings.Split(strings.Trim(group, "()"), "; ") {
				cr := byLabel[label]
				att.Citations = append(att.Citations, provenance.Citation{Sentence: s.Index, Marker: "(" + label + ")", Ref: cr.ref.ID, Support: cr.supportRecord()})
			}
		}
	}
	return att
}
