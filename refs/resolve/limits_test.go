// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package resolve

import (
	"slices"
	"strings"
	"testing"

	"github.com/sebastienrousseau/draft/refs"
)

// Each rule stops somewhere. These hold it to where, one step on either side.

// listed is an entry with a list and a title, read as given.
func listedBy(list, title string) refs.Reference {
	return refs.Reference{Raw: list + title + ". Ocean Letters, 2019.", Title: title}
}

func TestTheEdgesOfReadingNames(t *testing.T) {
	for name, want := range map[string]string{"Zhang LX": "zhang", "Ling Zhang": "zhang", "Bo Kane -": "kane", "LX": "", "": ""} {
		if got := surnameOf(name); got != want {
			t.Errorf("surnameOf(%q) = %q, want %q", name, got, want)
		}
	}
	for name, want := range map[string][2]string{"Del Gallo F": {"Del Gallo", "F"}, " Smith": {"", "Smith"}, "Smith": {"Smith", ""}} {
		if a, b := cutLast(name); [2]string{a, b} != want {
			t.Errorf("cutLast(%q) = %q, %q", name, a, b)
		}
	}
	if got := without([]string{"zhang", "ling"}, []string{"zhang"}); !slices.Equal(got, []string{"ling"}) {
		t.Errorf("without the first: %q", got)
	}
	if got := without([]string{"ling"}, []string{"zhang"}); got != nil {
		t.Errorf("without one it lacks: %q", got)
	}
	// The record has no fuller name to know an author by.
	if underOtherName([]string{"D. Navon"}, "Dan", Work{Authors: []string{"Dan"}}) {
		t.Error("another name, from a record of surnames")
	}
	if underOtherName([]string{"Dan N"}, "Navon", Work{Authors: []string{"Navon"}, Names: []string{"Navon"}}) {
		t.Error("another name, from a record of one word")
	}
	if underOtherName([]string{"ND"}, "Dan", Work{Authors: []string{"Dan"}, Names: []string{"Navon Dan"}}) {
		t.Error("another name, from initials alone")
	}
	// Up to U+024F the letters are Latin; from U+2000 on they are marks.
	for name, want := range map[string]bool{"Bɏrd": true, "Bɐrd": false, "Bo\u2000Kane": true, "Bo\u1fffKane": false} {
		if got := latin([]string{name}); got != want {
			t.Errorf("latin(%q) = %v", name, got)
		}
	}
}

func TestTheEdgesOfAuthorLists(t *testing.T) {
	const title = "Measuring Coastal Tides with Cheap Pressure Sensors"
	six := "Ann Alba, Bea Boro, Cai Coro, Dan Doro, Eva Evro, Fay Foro. "
	w := Work{Title: title, Authors: []string{"Alba", "Boro", "Coro", "Doro", "Evro", "Other"}}
	if stopsEarly(listedBy(six, title), w) {
		t.Error("a list as long as the record's stops early")
	}
	w.Authors = append(w.Authors, "Gora")
	if !stopsEarly(listedBy(six, title), w) {
		t.Error("a list one shorter does not")
	}
	two := Work{Title: title, Authors: []string{"Alba", "Boro"}, Names: []string{"Ann Alba", "Bea Boro"}}
	if _, missing, ok := unmatched(listedBy("Ann Alba. ", title), two); !ok || !slices.Equal(missing, []string{"Boro"}) {
		t.Errorf("a record of two: %q, %v", missing, ok)
	}
	// Two added are reported, three are another way to list.
	added := func(list string) string { return strings.Join(onePerName(listedBy(list, title), two), "") }
	if got := added("Ann Alba, Bea Boro, Cai Coro, Dan Doro. "); got != "the record does not have the author Cai Coro or Dan Doro" {
		t.Errorf("two added: %q", got)
	}
	if got := added("Ann Alba, Bea Boro, Cai Coro, Dan Doro, Eva Evro. "); got != "" {
		t.Errorf("three added: %q", got)
	}
	four := Work{Title: title, Authors: []string{"Alba", "Boro", "Coro"}, Names: []string{"Ann Alba", "Bea Boro", "Cai Coro"}}
	if got := strings.Join(onePerName(listedBy("Ann Alba. ", title), four), ""); got != "the entry leaves out Boro, Coro" {
		t.Errorf("two missing: %q", got)
	}
	four.Authors, four.Names = append(four.Authors, "Doro"), append(four.Names, "Dan Doro")
	if got := onePerName(listedBy("Ann Alba. ", title), four); got != nil {
		t.Errorf("three missing: %q", got)
	}
	// A name of three letters is a name, one of two is initials.
	kim := listedBy("Kim, B. ", title)
	kim.FirstAuthor = "Kim"
	if got := otherPeople(kim, two); got != "the entry names Kim, the record Alba, Boro" {
		t.Errorf("Kim: %q", got)
	}
	li := listedBy("Li, B. ", title)
	li.FirstAuthor = "Li"
	if got := otherPeople(li, two); got != "" {
		t.Errorf("Li: %q", got)
	}
}

func TestTheEdgesOfTitles(t *testing.T) {
	word := func(n int) string { return strings.Repeat(string(rune('a'+n)), 3) }
	from := func(a, b int) string {
		var ws []string
		for n := a; n < b; n++ {
			ws = append(ws, word(n))
		}
		return strings.Join(ws, " ")
	}
	long := strings.Repeat("tide", 8) // 32 letters
	for _, c := range []struct {
		name, ours, theirs string
		want               bool
	}{
		{"32 letters", long, long, true},
		{"31 letters", long[1:], long[1:], false},
		{"a subtitle left out", long, long + " and more", true},
		{"17 words of 20", from(3, 20), from(0, 20), true},
		{"16 words of 20", from(4, 20), from(0, 20), false},
		{"another title", from(0, 12), from(12, 24), false},
	} {
		if got := sameTitle(c.ours, c.theirs); got != c.want {
			t.Errorf("sameTitle, %s: %v", c.name, got)
		}
	}
	if Titled(listedBy("", long), []Work{{Title: long}}) == nil || Titled(listedBy("", long[1:]), []Work{{Title: long[1:]}}) != nil {
		t.Error("a title alone is known from 32 letters on")
	}
	near := func(list, ours, theirs string) bool {
		return NearlyTitled(listedBy(list, ours), []Work{{Title: theirs, Authors: []string{"Alba"}}}) != nil
	}
	if !near("", from(0, 5)+" xxx", from(0, 5)+" yyy") || near("", from(0, 4)+" xxx", from(0, 4)+" yyy") {
		t.Error("a title is near another from six words on")
	}
	if !near("Bo Boro. ", from(0, 9)+" xxx", from(0, 9)+" yyy") || near("Bo Boro. ", from(0, 8)+" xxx", from(0, 8)+" yyy") {
		t.Error("whoever wrote it, from ten words on")
	}
	if same := words(from(0, 8)); nearTitle(same, same) {
		t.Error("a title is near itself")
	}
	if slipped("measuring coastal tides", "measuring big coastal tides") || !slipped("measuring coastal tides", "measuring huge coastal tides") {
		t.Error("a word left out counts from four letters on")
	}
	for _, c := range []struct {
		ours, theirs string
		want         bool
	}{
		{"coastal tides measured cheaply", "coastal tides measured", true},
		{"coastal tides cheaply", "coastal tides", false},
		{"coastal tides measured cheaply over years", "coastal tides measured", true},
		{"coastal tides measured cheaply over many years", "coastal tides measured", false},
		{"coastal tides measured", "coastal tides measured", false},
	} {
		if got := lengthened(refs.Reference{Title: c.ours}, Work{Title: c.theirs}); got != c.want {
			t.Errorf("lengthened(%q, %q) = %v", c.ours, c.theirs, got)
		}
	}
	if got := longest([]string{"aa", "bbbb", "ccc", "dddd"}, 3); !slices.Equal(got, []string{"bbbb", "dddd", "ccc"}) {
		t.Errorf("longest first: %q", got)
	}
}

func TestTheEdgesOfYearsVolumesAndPages(t *testing.T) {
	for year, want := range map[int]bool{2017: true, 2018: false, 2019: false, 2020: false, 2021: true} {
		if got := yearDifference(refs.Reference{Year: year}, Work{Year: 2019, Venue: "Ocean Letters"}); (got != "") != want {
			t.Errorf("%d against 2019: %q", year, got)
		}
	}
	cites := refs.Reference{Raw: "Tides. arXiv, 2019", Year: 2019}
	if earlierVersion(cites, Work{Year: 2019}) || !earlierVersion(cites, Work{Year: 2020}) {
		t.Error("a preprint is earlier than a version of a later year only")
	}
	for id, want := range map[string]int{"2302.": 2023, "2302.08623": 2023, "2302": 0, "0002.1": 0, "math/0309094": 0} {
		if got := arxivYear(id); got != want {
			t.Errorf("arxivYear(%q) = %d, want %d", id, got, want)
		}
	}
	// Of two works in one volume, the first Crossref lists dates it.
	got := spanOf([]Work{{Volume: "5", Year: 2010}, {Volume: "5", Year: 2011}, {Volume: "6", Year: 2012}, {Volume: "6", Year: 2013}, {Volume: "x"}, {Volume: "5", Year: 2014}})
	if got == nil || *got != (volumes{low: 5, lowYear: 2010, high: 6, highYear: 2012}) {
		t.Errorf("volumes %+v", got)
	}
	if spanOf(make([]Work, 9)) != nil {
		t.Error("works without a volume gave some")
	}
	// The pages come last in an entry, after any other range.
	if otherLength("In 2019-2020, 1-9", "101-109") || !otherLength("In 2019-2020, 1-9", "101-102") {
		t.Error("the entry's pages are its last range")
	}
	js, err := journalsNamed([]byte(`{"message":{"items":[{"title":"Ocean Letters"},{"title":"Ocean Letters","ISSN":["1234-5678"]}]}}`), "Ocean Letters")
	if err != nil || len(js) != 1 || len(js[0].ISSN) != 1 {
		t.Errorf("journals %+v, %v", js, err)
	}
}

func TestOneLetterMoreLessOrOther(t *testing.T) {
	for _, c := range []struct {
		a, b string
		want bool
	}{
		{"alvarez", "alvares", true}, {"alvares", "alvarez", true}, {"alvarez", "alvrez", true}, {"alvrez", "alvarez", true},
		{"alvarez", "alvarezs", true}, {"alvarez", "alvarez", false}, {"alvarez", "elvares", false}, {"mueller", "muller", false},
		{"kane", "kanes", false}, {"kanes", "kanet", true}, {"alvarez", "alvar", false},
	} {
		if got := oneOff(c.a, c.b); got != c.want {
			t.Errorf("oneOff(%q, %q) = %v", c.a, c.b, got)
		}
	}
}
