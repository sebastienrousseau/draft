// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package resolve

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"testing"
)

func TestVolumesInTheLayoutsOfDifferentStyles(t *testing.T) {
	for text, want := range map[string]string{
		"Ocean Letters, v. 15, n. 3, p. 293-486, 2016.": "15",
		"Ocean Letters, 43, 299-319.":                   "43",
		"Ocean Letters, 43, pp. 299-319.":               "43",
		"Ocean Letters, 43, e299-e319.":                 "43",
		"Ocean Letters 36:1234-1245.":                   "36",
		"Ocean Letters 2016;36:1234-1245.":              "36",
		"Ocean Letters. 1992;20:437B-397B.":             "20",
		"Ocean Letters. 2019;14:e9-e9.":                 "14",
		"Ocean Letters, 2016, 299-319.":                 "",
		"Ocean Letters, pp. 299-319.":                   "",
		"Ocean Letters, section v 2.":                   "",
	} {
		if got := strings.Join(volumesIn(text), " "); got != want {
			t.Errorf("%s: %q, want %q", text, got, want)
		}
	}
	if got := journalOf(ref("KANE, Bo; VOSS, Else. Rethinking coastal tides. Ocean Letters, v. 15, n. 3, p. 293-486, 2016.")); got != "Ocean Letters" {
		t.Errorf("journal %q", got)
	}
}

// later are works with these volumes, one a year from 2018.
func later(volumes ...string) string {
	var items []string
	for i, v := range volumes {
		items = append(items, fmt.Sprintf(`{"volume":%q,"issued":{"date-parts":[[%d]]}}`, v, 2018+i))
	}
	return journals(items...)
}

// The entry gives volume 12 for 2016.
func TestAVolumeItsJournalHadNotReached(t *testing.T) {
	const name = "Ocean and Coast Letters"
	list := journals(journal(name, "[2018,9]"))
	for _, c := range []struct {
		name, works string
		want        *Holding
	}{
		{"five later works in lower volumes", later("3", "5", "11", "11", "4"), &Holding{Journal: name, Year: 2016, Volume: 11, VolumeYear: 2020}},
		{"works without a number are passed over", later("", "3", "5", "ahead", "11", "4", "4"), &Holding{Journal: name, Year: 2016, Volume: 11, VolumeYear: 2022}},
		{"one later work in the entry's volume", later("3", "5", "12", "4", "4"), nil},
		{"four are too few", later("3", "5", "11", "4"), nil},
	} {
		x, asked := crossrefWith(t, list, c.works)
		got, err := x.MissingFrom(context.Background(), ref(invented))
		if err != nil || (got == nil) != (c.want == nil) || (got != nil && *got != *c.want) {
			t.Errorf("%s: %+v, %v", c.name, got, err)
		}
		if want := "/journals/1111-2222/works?filter=from-pub-date%3A2017&order=asc&rows=20&select=volume%2Cissued&sort=published"; !slices.Contains(*asked, want) {
			t.Errorf("%s: asked %q", c.name, *asked)
		}
	}
	for _, broken := range []string{"", "not json"} {
		x, _ := crossrefWith(t, list, broken)
		if got, err := x.MissingFrom(context.Background(), ref(invented)); got != nil || err == nil {
			t.Errorf("%q: %+v, %v", broken, got, err)
		}
	}
}

// Crossref can hold a journal's works under its second ISSN only.
func TestEveryISSNOfAJournalIsAsked(t *testing.T) {
	x, asked := crossrefWith(t, journals(journal("Ocean and Coast Letters", heldYears)), titled())
	if got, err := x.MissingFrom(context.Background(), ref(invented)); got != nil || err != nil {
		t.Errorf("%+v, %v", got, err)
	}
	if !strings.Contains(strings.Join(*asked, " "), "/journals/3333-4444/works") {
		t.Errorf("asked %q", *asked)
	}
}
