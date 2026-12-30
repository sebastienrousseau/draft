// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package resolve

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/sebastienrousseau/draft/refs"
)

// atKDD is Crossref's answer: n papers of KDD, then extra.
func atKDD(n int, extra string) string {
	paper := `{"title":["Unrelated Findings"],"container-title":["Proceedings of the 29th ACM SIGKDD Conference on Knowledge Discovery and Data Mining"]}`
	items := strings.TrimSuffix(strings.Repeat(paper+",", n), ",")
	return `{"message":{"items":[` + items + extra + `]}}`
}

func cited(authors, title, after string, year int) refs.Reference {
	return refs.Reference{Title: title, FirstAuthor: strings.Fields(strings.Split(authors, ",")[0])[1], Year: year, Raw: authors + ". " + title + ". " + after}
}

const lakeTitle = "Tracking Lake Levels with Sparse Sensors"

func TestAConferenceThatLacksThePaper(t *testing.T) {
	kdd := cited("Ida Kane, Leo Moss", lakeTitle, "KDD. 2023", 2023)
	for _, c := range []struct {
		name, answer string
		ref          refs.Reference
		want         bool
	}{
		{"its papers, none with the title", atKDD(10, ""), kdd, true},
		{"too few of its papers", atKDD(9, ""), kdd, false},
		{"its paper", atKDD(10, `,{"title":["`+lakeTitle+`"]}`), kdd, false},
		{"not JSON", "<html>", kdd, false},
		{"no year", atKDD(10, ""), cited("Ida Kane, Leo Moss", lakeTitle, "KDD", 0), false},
		{"a conference Crossref does not have", atKDD(10, ""), cited("Ida Kane, Leo Moss", lakeTitle, "ICLR. 2023", 2023), false},
		{"a workshop", atKDD(10, ""), cited("Ida Kane, Leo Moss", lakeTitle, "KDD Workshops. 2023", 2023), false},
		{"beside a conference", atKDD(10, ""), cited("Ida Kane, Leo Moss", lakeTitle, "MiLeTS@KDD. 2023", 2023), false},
		{"two conferences", atKDD(10, ""), cited("Ida Kane, Leo Moss", lakeTitle, "KDD and WWW. 2023", 2023), false},
		{"no title", atKDD(10, ""), refs.Reference{Raw: "KDD. 2023", Year: 2023}, false},
	} {
		x := &Crossref{Fetcher: &Fetcher{Attempts: 1, Client: &http.Client{Transport: always(c.answer)}}}
		got, err := x.MissingFrom(context.Background(), c.ref)
		if (got != nil) != c.want || (err != nil) != (c.answer == "<html>") {
			t.Errorf("%s: %+v, %v", c.name, got, err)
		}
		if got != nil && (!got.Conference || got.Journal != "KDD" || got.Year != 2023 || got.Works != 10) {
			t.Errorf("%s: %+v", c.name, got)
		}
	}
	x := &Crossref{Fetcher: &Fetcher{Attempts: 1, Client: &http.Client{Transport: &recording{}}}}
	if got, err := x.MissingFrom(context.Background(), kdd); got != nil || err == nil {
		t.Errorf("Crossref out of reach: %+v, %v", got, err)
	}
}

func TestAPaperFoundOnlyOnArXivIsUnplaced(t *testing.T) {
	kdd := cited("Ida Kane, Leo Moss", lakeTitle, "KDD. 2023", 2023)
	for _, c := range []struct {
		name string
		ref  refs.Reference
		w    Work
		want bool
	}{
		{"only on arXiv", kdd, Work{Title: lakeTitle, Venue: "arXiv"}, true},
		{"published", kdd, Work{Title: lakeTitle, Venue: "Journal of Lakes"}, false},
		{"another paper", kdd, Work{Title: "Rivers", Venue: "Journal of Lakes"}, true},
		{"no conference named", cited("Ida Kane, Leo Moss", lakeTitle, "2023", 2023), Work{Title: lakeTitle, Venue: "arXiv"}, false},
	} {
		if got := Unplaced(c.ref, []Work{c.w}); got != c.want {
			t.Errorf("%s: %v", c.name, got)
		}
	}
}

func TestTheSamePeopleAreTheSameAuthorsInOrder(t *testing.T) {
	const three, two = "Ida Kane, Leo Moss, Una Reid", "Ida Kane, Leo Moss"
	paper := func(title string, year int, venue string, people ...string) Work {
		w := Work{Title: title, Year: year, Venue: venue, Names: people}
		for _, p := range people {
			w.Authors = append(w.Authors, strings.Fields(p)[1])
		}
		return w
	}
	const iclr = "International Conference on Learning Representations"
	other, near := "Pruning by Example", "Tracking Rivers with Cheap Sensors"
	for _, c := range []struct {
		name    string
		authors string
		w       Work
		want    bool
	}{
		{"three authors", three, paper(other, 2023, iclr, "Ida Kane", "Leo Moss", "Una Reid"), true},
		{"in another order", three, paper(other, 2023, iclr, "Leo Moss", "Ida Kane", "Una Reid"), false},
		{"one more author", three, paper(other, 2023, iclr, "Ida Kane", "Leo Moss", "Una Reid", "Bo Lund"), false},
		{"another year", three, paper(other, 2022, iclr, "Ida Kane", "Leo Moss", "Una Reid"), false},
		{"another conference", three, paper(other, 2023, "KDD", "Ida Kane", "Leo Moss", "Una Reid"), false},
		{"two authors, another subject", two, paper(other, 2023, iclr, "Ida Kane", "Leo Moss"), false},
		{"two authors, one subject", two, paper(near, 2023, iclr, "Ida Kane", "Leo Moss"), true},
		{"one author", "Ida Kane", paper(near, 2023, iclr, "Ida Kane"), false},
	} {
		if got := SamePeople(cited(c.authors, lakeTitle, "ICLR. 2023", 2023), []Work{c.w}) != nil; got != c.want {
			t.Errorf("%s: found %v, want %v", c.name, got, c.want)
		}
	}
	bare := paper(other, 2023, iclr, "Ida Kane", "Leo Moss", "Una Reid")
	bare.Names = nil
	if SamePeople(cited(three, lakeTitle, "ICLR. 2023", 2023), []Work{bare}) != nil {
		t.Error("a record without full names was compared by them")
	}
}

func TestVersionIsTheOneTheEntryNames(t *testing.T) {
	early := Work{Title: "Tracking Lake Levels", Authors: []string{"Kane"}, Venue: "arXiv", Year: 2019}
	full := Work{Title: lakeTitle, Authors: []string{"Kane"}, Venue: "Machine Lakes", Volume: "110", Page: "2419-2468", Year: 2021}
	ref := cited("Ida Kane, Leo Moss", lakeTitle, "ACL. 2019. 110. 2419-2468", 2019)
	if got := Version(ref, []Work{early, full}); got == nil || got.Venue != full.Venue {
		t.Errorf("%+v, want the journal's record", got)
	}
	theirs := full
	theirs.Authors = []string{"Moss"}
	if got := Version(ref, []Work{early, theirs}); got != nil {
		t.Errorf("another author's work: %+v", got)
	}
	apart := full
	apart.Title = "Rivers of the North"
	if got := Version(ref, []Work{apart}); got != nil {
		t.Errorf("another title: %+v", got)
	}
}

func TestATitleRewordedInItsOwnPlace(t *testing.T) {
	w := Work{Title: "Non-Local Graph Networks", Authors: []string{"Kane"}, Venue: "Pattern Studies", Volume: "44", Page: "10270-10276"}
	for title, want := range map[string]bool{
		"Graph Networks with Non-Local Interactions": true,
		"Non-Local Graph Networks: Interactions":     false, // a subtitle
		"Graph Networks, Non-Local":                  false, // no word of its own
		"":                                           false,
		"Annals: Non-Local Graph Networks":           false, // read too much into
	} {
		ref := refs.Reference{Title: title, FirstAuthor: "Kane", Year: 2022, Raw: "Ida Kane. " + title + ". Pattern Studies. 2022. 44. 10270-10276"}
		if got := reworded(ref, w); got != want {
			t.Errorf("%q: %v, want %v", title, got, want)
		}
	}
	entry := refs.Reference{Title: "Graph Networks with Non-Local Interactions", FirstAuthor: "Kane", Year: 2022, Raw: "Ida Kane. Graph Networks with Non-Local Interactions. Pattern Studies. 2022. 44. 10270-10276"}
	if got := strings.Join(Differences(entry, w), "; "); !strings.Contains(got, w.Title) {
		t.Errorf("Differences: %q, want the record's title", got)
	}
	away := w
	away.Page = "7-9"
	if reworded(cited("Ida Kane", "Graph Networks with Non-Local Interactions", "44. 10270-10276", 2022), away) {
		t.Error("a paper on another page was compared")
	}
}

func TestACityForAConferenceHeldOnline(t *testing.T) {
	w := aRecord()
	w.Place = "Online"
	if got := strings.Join(Differences(anEntry(itsAuthors, "Tokyo, Japan"), w), "; "); !strings.Contains(got, "the record has online") {
		t.Errorf("a city: %q", got)
	}
	for _, same := range []string{"Online", "Online and Punta Cana, Dominican Republic"} {
		if got := Differences(anEntry(itsAuthors, same), w); len(got) > 0 {
			t.Errorf("%s: %q", same, got)
		}
	}
	w.Place = "Online and Punta Cana, Dominican Republic"
	if got := strings.Join(Differences(anEntry(itsAuthors, "Singapore"), w), "; "); !strings.Contains(got, "places it in Singapore") {
		t.Errorf("a city by one name: %q", got)
	}
}

func TestNamesWithHonorificsAndTeXAccents(t *testing.T) {
	if got := listedNames("Dr. Ida Kane, Prof. Leo Moss. "); strings.Join(got, "|") != "Ida Kane|Leo Moss" {
		t.Errorf("names %q", got)
	}
	if got := strings.Join(words(`Costa-juss\`+"`"+`a M\"{u}ller`), " "); got != "costa jussa muller" {
		t.Errorf("words %q", got)
	}
}
