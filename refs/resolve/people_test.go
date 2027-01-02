// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package resolve

import (
	"strings"
	"testing"

	"github.com/sebastienrousseau/draft/refs"
)

const coast = "Measuring Coastal Tides with Cheap Pressure Sensors"

// full is tides with its authors' names in full.
func full() Work {
	w := tides
	w.Names = []string{"Ana Álvarez", "Maarten de Rijke", "Bo Kane"}
	return w
}

func differs(t *testing.T, name, entry string, w Work, want string) {
	t.Helper()
	if got := strings.Join(Differences(ref(entry), w), "; "); got != want {
		t.Errorf("%s: %q, want %q", name, got, want)
	}
}

func TestNamesAreComparedOneByOne(t *testing.T) {
	const at = " " + coast + ". Ocean Letters, 2019."
	two := full()
	two.Authors, two.Names = []string{"Zhang", "Zhang", "Kane"}, []string{"Ling Zhang", "Lu Xi Zhang", "Bo Kane"}
	differs(t, "both", "Ling Zhang, Lu Xi Zhang, Bo Kane."+at, two, "")
	differs(t, "by initials", "Zhang L, Zhang LX, Kane B."+at, two, "")
	differs(t, "one too few", "Ling Zhang, Bo Kane."+at, two, "the entry leaves out Zhang")
	differs(t, "another first name", "Ling Zhang, Wei Zhang, Bo Kane."+at, two, "the record does not have the author Wei Zhang")
	differs(t, "said to be short", "Ling Zhang, Bo Kane, et al."+at, two, "")
	surnames := two
	surnames.Names = nil
	differs(t, "a record of surnames", "Ling Zhang, Bo Kane."+at, surnames, "")
	many := full()
	many.Authors = []string{"Zhang", "Zhang", "Zhang", "Zhang", "Kane"}
	many.Names = []string{"Ann Zhang", "Bea Zhang", "Cai Zhang", "Dan Zhang", "Bo Kane"}
	differs(t, "three too few is another way to list", "Ann Zhang, Bo Kane."+at, many, "")
}

func TestAnAuthorUnderAnotherName(t *testing.T) {
	const at = " " + coast + ". Ocean Letters, 2019."
	w := full()
	w.Authors, w.Names = []string{"Álvarez", "Dan", "García"}, []string{"Ana Álvarez", "Navon Dan", "Jenny García"}
	differs(t, "given name first, and initials", "A. Alvarez, D. Navon, and J. G. Garcia."+at, w, "")
	differs(t, "initials of the name cut short", "Alvarez A, Navon D, Valencia JG."+at, w, "")
	differs(t, "a middle name is not the surname", "Ana Alvarez, Else Navon Voss, Jenny Garcia."+at, w, "the entry leaves out Dan")
	w.Names = w.Names[:1]
	differs(t, "names not known", "A. Alvarez, D. Navon, and J. Garcia."+at, w, "the entry leaves out Dan")
	w.Names = []string{"Ana Álvarez", "Dan", "Jenny García"}
	differs(t, "one name only", "A. Alvarez, J. D, and J. Garcia."+at, w, "the entry leaves out Dan")
}

func TestAListCutAtSixNames(t *testing.T) {
	w := full()
	w.Authors = []string{"Alvarez", "Baker", "Castro", "Dunne", "Evans", "Fuchs", "Garcia", "Hale"}
	const at = ". " + coast + ". Ocean Letters, 2019."
	differs(t, "the first six", "A. Alvarez, B. Baker, C. Castro, D. Dunne, E. Evans, and F. Fuchs"+at, w, "")
	differs(t, "one of them otherwise", "A. Alvarez, B. Baker, C. Castro, D. Dunne, E. Ivanova, and F. Fuchs"+at, w, "")
	differs(t, "the first five", "A. Alvarez, B. Baker, C. Castro, D. Dunne, and E. Evans"+at, w, "the entry leaves out Fuchs, Garcia, Hale")
	differs(t, "six, not the first", "A. Alvarez, B. Baker, C. Castro, F. Fuchs, G. Garcia, and H. Hale"+at, w, "the entry leaves out Dunne, Evans")
}

func TestAnEntryNamingOtherPeopleIsReported(t *testing.T) {
	const at = " " + coast + ". Ocean Letters, 2019."
	other := full()
	differs(t, "nobody of the record's", "Q. Nobody."+at, other, "the entry names Nobody, the record Álvarez, de Rijke, Kane")
	script := other
	script.Authors = []string{"Альварес"}
	differs(t, "a record in another script", "Q. Nobody."+at, script, "")
	compound := other
	compound.Authors = []string{"Nobody Suarez"}
	if got := otherPeople(ref("Q. Nobody."+at), compound); got != "" {
		t.Errorf("one of two surnames: %q", got)
	}
	short := other
	short.Title = "Coastal Tides"
	differs(t, "a short title", "Q. Nobody. Coastal Tides. Ocean Letters, 2019.", short, "")
	if got := listOf(refs.Reference{Raw: "x", Title: "y"}); got != "" {
		t.Errorf("list %q", got)
	}
	if got := listOf(refs.Reference{Raw: "x"}); got != "" {
		t.Errorf("list %q", got)
	}
}

func TestAWorkIsFoundByTitleAndAuthor(t *testing.T) {
	works := []Work{{Title: "Tides"}, full()}
	for _, c := range []struct {
		name, title, author string
		want                bool
	}{
		{"other people", coast, "Nobody", true},
		{"no author read", coast, "", true},
		{"another title", coast + " Again", "", false},
		{"a short title without an author", "Tides", "", false},
	} {
		r := refs.Reference{Raw: c.author + ". " + c.title, Title: c.title, FirstAuthor: c.author}
		if got := Titled(r, works); (got != nil) != c.want {
			t.Errorf("%s: %+v", c.name, got)
		}
	}
}

func TestANearlyEqualTitleIsFound(t *testing.T) {
	long := full()
	long.Title = "Measuring the Coastal Tides of Two Northern Seas with Cheap Pressure Sensors"
	for _, c := range []struct {
		name, author, title string
		w                   Work
		want                bool
	}{
		{"one word", "Kane", "Measuring River Tides with Cheap Pressure Sensors", full(), true},
		{"the last word", "", "Measuring Coastal Tides with Cheap Pressure Gauges", full(), true},
		{"two words", "", "Measuring River Heights with Cheap Pressure Sensors", full(), true},
		{"three words", "", "Measuring River Heights by Cheap Pressure Sensors", full(), false},
		{"the same", "", coast, full(), false},
		{"cut short", "", "Measuring Coastal Tides with Cheap Pressure", full(), false},
		{"another author", "Nobody", "Measuring River Tides with Cheap Pressure Sensors", full(), false},
		{"another author, a long title", "Nobody", "Measuring the Coastal Tides of Two Southern Seas with Cheap Pressure Sensors", long, true},
		{"a short title", "", "Measuring River Tides with Sensors", Work{Title: "Measuring Coastal Tides with Sensors"}, false},
	} {
		if got := NearlyTitled(refs.Reference{Raw: c.author + ". " + c.title, Title: c.title, FirstAuthor: c.author}, []Work{c.w}); (got != nil) != c.want {
			t.Errorf("%s: %+v", c.name, got)
		}
	}
}

func TestTheYearsAWorkIsKnownBy(t *testing.T) {
	w := full()
	const by = "A. Alvarez, M. de Rijke, and B. Kane. " + coast + ". "
	w.Years = []int{2018, 2019}
	differs(t, "within", by+"Ocean Letters, 2018.", w, "")
	differs(t, "just outside", by+"Ocean Letters, 2020.", w, "the entry gives the year 2020, the record 2019")
	differs(t, "the preprint of it", by+"arXiv, 2016.", w, "")
	differs(t, "a later preprint", by+"arXiv, 2021.", w, "the entry gives the year 2021, the record 2019")
	id := ref(by + "arXiv:1601.00001, 2015.")
	if got := yearDifference(id, w); got != "the entry gives the year 2015, the record 2019" {
		t.Errorf("before its own id: %q", got)
	}
	id.Year = 2016
	if got := yearDifference(id, w); got != "" {
		t.Errorf("the year of its id: %q", got)
	}
	preprint := full()
	preprint.DOI, preprint.Venue = "10.48550/arxiv.1901.00001", ""
	differs(t, "a published version not known", by+"Ocean Letters, 2023.", preprint, "")
	preprint.Venue = "International Conference on Machine Learning"
	differs(t, "the conference's own record", by+"ICML, 2023.", preprint, "the entry gives the year 2023, the record 2019")
	for id, want := range map[string]int{"2302.08623": 2023, "astro-ph/0607043": 0, "2302": 0, "abcd.1": 0, "0001.1": 0} {
		if got := arxivYear(id); got != want {
			t.Errorf("arxivYear(%q) = %d", id, got)
		}
	}
}

func TestTheDOIOfThePublishedVersionIsGiven(t *testing.T) {
	r := refs.Reference{Year: 2023, Title: coast, Raw: coast}
	w := Work{Venue: "arXiv", ArXiv: "1901.00001", DOI: "10.1/tides", Year: 2019, Years: []int{2019, 2020}}
	if got := PublishedAt(r, w); got != "10.1/tides" {
		t.Errorf("%q", got)
	}
	known, settled, own := w, w, w
	known.Years, settled.Published, own.DOI = []int{2019, 2023}, true, ""
	elsewhere := w
	elsewhere.Venue = "Ocean Letters"
	for _, x := range []Work{known, settled, own, elsewhere} {
		if got := PublishedAt(r, x); got != "" {
			t.Errorf("%+v: %q", x, got)
		}
	}
	r.Year = 2018
	if got := PublishedAt(r, w); got != "" {
		t.Errorf("older than the preprint: %q", got)
	}
}

func TestAPreprintIsKnownByItsDOI(t *testing.T) {
	for doi, want := range map[string]bool{"10.48550/arXiv.1": true, "10.1101/2020.01.01.1": true, "10.2139/ssrn.1": true, "10.21203/rs.3.rs-1/v1": true, "10.20944/preprints1": true, "10.26434/chemrxiv-1": true, "10.36227/techrxiv.1": true, "10.31219/osf.io/1": true, "10.1101/gr.1": false, "10.1016/j.x": false} {
		if got := isPreprint(Work{DOI: doi}); got != want {
			t.Errorf("%s: %v", doi, got)
		}
	}
}

func TestWordsDroppedAndAdded(t *testing.T) {
	w := full()
	const by, at = "A. Alvarez, M. de Rijke, and B. Kane. ", ". Ocean Letters, 2019."
	const want = "the record's title is \"" + coast + "\""
	differs(t, "a word dropped", by+"Measuring Coastal Tides with Pressure Sensors"+at, w, want)
	differs(t, "a small word dropped", by+"Measuring Coastal Tides Cheap Pressure Sensors"+at, Work{Title: "Measuring Coastal Tides of Cheap Pressure Sensors", Authors: w.Authors, Year: 2019}, "")
	differs(t, "two words more", by+coast+" and Gauges"+at, w, want)
	differs(t, "a small word more", by+coast+" now"+at, w, "")
	differs(t, "four words more", by+coast+" and Gauges and Buoys"+at, w, "")
	in := w
	in.Venue = "Harbour Meeting"
	differs(t, "the venue read into it", by+coast+" Harbour Meeting"+at, in, "")
	differs(t, "a conference read into it", by+coast+" ICML Proceedings"+at, w, want)
}

func TestARegionalSpellingIsTheSameWord(t *testing.T) {
	for _, c := range []struct {
		a, b string
		want bool
	}{{"disks", "discs", true}, {"sized", "sised", true}, {"tides", "sides", false}, {"disks", "disc", false}, {"behaviors", "behavions", true}, {"behaviors", "behavoius", false}, {"kane", "dane", false}} {
		if got := respelt(c.a, c.b); got != c.want {
			t.Errorf("respelt(%q, %q) = %v", c.a, c.b, got)
		}
	}
}

func TestOneLetterOff(t *testing.T) {
	for _, c := range []struct {
		a, b string
		want bool
	}{
		{"fougeron", "fougerom", true}, {"fougeron", "fougeronn", true}, {"fougeronn", "fougeron", true}, {"fougeron", "ougeron", true},
		{"mueller", "muller", false}, {"fougeron", "fougeronnn", false}, {"kane", "cane", false}, {"baker", "maker", true}, {"fougeron", "fugerin", false},
	} {
		if got := oneOff(c.a, c.b); got != c.want {
			t.Errorf("oneOff(%q, %q) = %v", c.a, c.b, got)
		}
	}
}

func TestPagesOfARecordThatStartsAtOne(t *testing.T) {
	w := full()
	w.Venue, w.Volume, w.Page = "Ocean Letters", "24", "1-12"
	const by = "A. Alvarez, M. de Rijke, and B. Kane. " + coast + ". Ocean Letters, 24, "
	differs(t, "numbered on its own", by+"301-312, 2019.", w, "")
	differs(t, "another length", by+"301-340, 2019.", w, "the entry starts at page 301, the record at 1")
	w.Page = "1"
	differs(t, "no last page", by+"301-340, 2019.", w, "")
	w.Page = "144"
	differs(t, "a page like a year", by+"1996-2010, 2019.", w, "the entry starts at page 1996, the record at 144")
	differs(t, "the years of a project", by+"2018-2019, 2019.", w, "")
}

func TestARecordWithoutPagesInAnotherJournal(t *testing.T) {
	w := full()
	w.Venue, w.Volume = "Marine Reports", "24"
	const by = "A. Alvarez, M. de Rijke, and B. Kane. " + coast + ". "
	differs(t, "another journal", by+"Ocean Letters, 24(1), 3-9, 2019.", w, `the record's venue is "Marine Reports"`)
	differs(t, "another volume too", by+"Ocean Letters, 25(1), 3-9, 2019.", w, "")
}
