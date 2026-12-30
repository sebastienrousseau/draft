// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package resolve

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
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

// in are works with these volumes in one year.
func in(year int, volumes ...string) string {
	var items []string
	for _, v := range volumes {
		items = append(items, fmt.Sprintf(`{"volume":%q,"issued":{"date-parts":[[%d]]}}`, v, year))
	}
	return journals(items...)
}

// volumesAt answers for a journal by the years it is asked about: the entry's
// own, those after it or those before.
func volumesAt(t *testing.T, list, own, after, before string) (*Crossref, *[]string) {
	t.Helper()
	var asked []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		answer, filter := list, r.URL.Query().Get("filter")
		if filter != "" {
			asked = append(asked, r.URL.Path+" "+filter)
			answer = own
			if !strings.Contains(filter, "until") {
				answer = after
			}
			if !strings.Contains(filter, "from") {
				answer = before
			}
		}
		if answer == "" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		_, _ = io.WriteString(w, answer)
	}))
	t.Cleanup(srv.Close)
	return &Crossref{Fetcher: fetcher(nil), BaseURL: srv.URL}, &asked
}

// The entry gives volume 12 for 2016.
func TestAVolumeItsJournalWasNotAt(t *testing.T) {
	const name = "Ocean and Coast Letters"
	list, none := journals(journal(name, "[2018,9]")), journals()
	at := func(volume, year int) *Holding {
		return &Holding{Journal: name, Year: 2016, Volume: volume, VolumeYear: year}
	}
	for _, c := range []struct {
		name, own, after, before string
		want                     *Holding
	}{
		{"another volume that year", in(2016, "24", "24", "24", "24", "24"), none, none, at(24, 2016)},
		{"a lower one that year", in(2016, "3", "3", "3", "3", "3"), none, none, at(3, 2016)},
		{"the next volume of that year", in(2016, "11", "11", "11", "11", "11"), none, none, nil},
		{"the volume before", in(2016, "13", "13", "13", "13", "13"), none, none, nil},
		{"among several that year", in(2016, "8", "9", "10", "8", "9"), none, none, nil},
		{"past several that year", in(2016, "5", "6", "7", "8", "8"), none, none, nil},
		{"far past several", in(2016, "4", "5", "6", "7", "7"), none, none, at(7, 2016)},
		{"far before several", in(2016, "17", "18", "19", "20", "20"), none, none, at(17, 2016)},
		{"five later works in lower volumes", none, later("3", "5", "11", "11", "4"), none, at(11, 2020)},
		{"works without a number are passed over", none, later("", "3", "5", "ahead", "11", "4", "4"), none, at(11, 2022)},
		{"one later work in the entry's volume", none, later("3", "5", "12", "4", "4"), none, nil},
		{"four are too few", none, later("3", "5", "11", "4"), none, nil},
		{"five earlier works in higher volumes", none, none, in(2010, "15", "14", "13", "13", "13"), at(13, 2010)},
		{"one earlier work in the entry's volume", none, none, in(2010, "15", "14", "13", "13", "12"), nil},
	} {
		x, _ := volumesAt(t, list, c.own, c.after, c.before)
		got, err := x.MissingFrom(context.Background(), ref(invented))
		if err != nil || (got == nil) != (c.want == nil) || (got != nil && *got != *c.want) {
			t.Errorf("%s: %+v, %v", c.name, got, err)
		}
	}
	for _, c := range [][3]string{{"", none, none}, {none, "", none}, {none, none, ""}, {"not json", none, none}} {
		x, _ := volumesAt(t, list, c[0], c[1], c[2])
		if got, err := x.MissingFrom(context.Background(), ref(invented)); got != nil || err == nil {
			t.Errorf("%q: %+v, %v", c, got, err)
		}
	}
	x, asked := volumesAt(t, list, none, none, none)
	if _, err := x.MissingFrom(context.Background(), ref(invented)); err != nil {
		t.Fatal(err)
	}
	want := []string{
		"/journals/1111-2222/works from-pub-date:2016,until-pub-date:2016", "/journals/3333-4444/works from-pub-date:2016,until-pub-date:2016",
		"/journals/1111-2222/works from-pub-date:2017", "/journals/3333-4444/works from-pub-date:2017",
		"/journals/1111-2222/works until-pub-date:2015", "/journals/3333-4444/works until-pub-date:2015",
	}
	if !slices.Equal(*asked, want) {
		t.Errorf("asked %q", *asked)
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
