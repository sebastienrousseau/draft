// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package resolve

import (
	"context"
	"strings"
	"testing"
)

// One article, by its volume and first page or by its DOI, is in one journal.
func TestAnArticleIsInOneJournal(t *testing.T) {
	const article = "Kane, B. (2016). Rethinking coastal tides through governance. %, 12(1), 106-112."
	for _, c := range []struct {
		name, journal, doi, venue, page string
		want                            bool
	}{
		{"no word in common, same place", "Annals of Interdisciplinary Studies", "", "Ocean Letters", "106", true},
		{"no word in common, same DOI", "Annals of Interdisciplinary Studies", " https://doi.org/10.1000/tides", "Ocean Letters", "", true},
		{"no word in common, another place", "Annals of Interdisciplinary Studies", "", "Ocean Letters", "400", false},
		{"its own journal", "Ocean Letters", "", "Ocean Letters", "106", false},
		{"shortened words", "Ann Interdiscip Stud", "", "Annals of Interdisciplinary Studies", "106", false},
		{"only words any journal has in common", "International Review of Science", "", "International Journal of Coastal Research", "106", true},
		{"initials", "PNAS", "", "Ocean Letters", "106", false},
		{"a name cut short", "Studies of Marshes in the", "", "Ocean Letters", "106", false},
		{"no venue", "Annals of Interdisciplinary Studies", "", "", "106", false},
	} {
		e := ref(strings.Replace(article, "%", c.journal, 1) + c.doi)
		w := Work{Title: "Rethinking coastal tides through governance", Authors: []string{"Kane"}, Year: 2016, Venue: c.venue, Volume: "12", Page: c.page, DOI: "10.1000/tides"}
		got := strings.Join(Differences(e, w), "; ")
		if want := `the record's venue is "` + c.venue + `"`; (got == want) != c.want {
			t.Errorf("%s: %q", c.name, got)
		}
	}
}

// A journal whose name Crossref writes as HTML is still found.
func TestAJournalNamedInHTML(t *testing.T) {
	x, _ := crossrefWith(t, journals(journal("Ocean &amp; Coast Letters", heldYears)), titled("Salt marsh recovery"))
	if got, err := x.MissingFrom(context.Background(), ref(invented)); err != nil || got == nil || got.Journal != "Ocean & Coast Letters" {
		t.Errorf("%+v, %v", got, err)
	}
}
