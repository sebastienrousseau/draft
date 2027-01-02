// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package resolve

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/sebastienrousseau/draft/refs"
)

const invented = "Kane, B. (2016) 'Rethinking coastal tides through adaptive governance', The Ocean and Coast Letters, 12(1), pp. 106-489."

func journal(title string, years string) string {
	return fmt.Sprintf(`{"title":%q,"ISSN":["1111-2222","3333-4444"],"breakdowns":{"dois-by-issued-year":[%s]}}`, title, years)
}

const heldYears = "[2017,30],[2016,20],[2015,1]"

func journals(items ...string) string {
	return `{"message":{"items":[` + strings.Join(items, ",") + `]}}`
}

func titled(titles ...string) string {
	for i, t := range titles {
		titles[i] = fmt.Sprintf(`{"title":[%q]}`, t)
	}
	return journals(titles...)
}

// crossrefWith answers the two journal routes, and keeps what was asked.
func crossrefWith(t *testing.T, list, works string) (*Crossref, *[]string) {
	t.Helper()
	var asked []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked = append(asked, r.URL.Path+"?"+r.URL.Query().Encode())
		answer := list
		if strings.HasSuffix(r.URL.Path, "/works") {
			// The answer to a search without a title follows a line break.
			if parts := strings.Split(works, "\n"); len(parts) == 2 && r.URL.Query().Get("query.bibliographic") == "" {
				answer = parts[1]
			} else {
				answer = parts[0]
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

func TestMissingFromAJournalCrossrefHolds(t *testing.T) {
	c, asked := crossrefWith(t, journals(journal("Ocean Letters", heldYears), journal("Ocean & Coast Letters", heldYears)), titled("Salt marsh recovery after storms"))
	got, err := c.MissingFrom(context.Background(), ref(invented))
	if err != nil || got == nil || *got != (Holding{Journal: "Ocean & Coast Letters", Year: 2016, Works: 20}) {
		t.Fatalf("holding %+v, %v", got, err)
	}
	want := []string{
		"/journals?query=The+Ocean+and+Coast+Letters&rows=5",
		"/journals/1111-2222/works?filter=from-pub-date%3A2015%2Cuntil-pub-date%3A2017&query.bibliographic=Rethinking+coastal+tides+through+adaptive+governance&rows=5",
	}
	if strings.Join(*asked, "\n") != strings.Join(want, "\n") {
		t.Errorf("asked %q", *asked)
	}
}

// Every answer short of evidence leaves the entry as it was.
func TestMissingFromSaysNothingWithoutEvidence(t *testing.T) {
	const name = "Ocean and Coast Letters"
	other := titled("Salt marsh recovery after storms")
	noISSN := `{"title":"Ocean and Coast Letters","breakdowns":{"dois-by-issued-year":[` + heldYears + `]}}`
	for _, c := range []struct{ name, list, works string }{
		{"no such journal", journals(journal("Ocean Letters", heldYears)), other},
		{"two journals of the name, one not held", journals(journal(name, heldYears), namesake(name, "5555-6666", "[2016,2]")), other},
		{"four journals of the name", journals(journal(name, heldYears), namesake(name, "5555-6666", heldYears), namesake(name, "6666-7777", heldYears), namesake(name, "7777-8888", heldYears)), other},
		{"no ISSN to ask by", journals(noISSN), other},
		{"few works that year", journals(journal(name, "[2017,30],[2016,19],[2015,30]")), other},
		{"none the year before", journals(journal(name, "[2017,30],[2016,30]")), other},
		{"none the year after", journals(journal(name, "[2016,30],[2015,30]")), other},
		{"a title like it", journals(journal(name, heldYears)), titled("Salt marsh recovery", "Rethinking coastal tides")},
		{"three words of five in the entry", journals(journal(name, heldYears)), titled("Rethinking coastal tides, sands, dunes")},
		{"no works at all", journals(journal(name, heldYears)), titled()},
	} {
		x, _ := crossrefWith(t, c.list, c.works)
		if got, err := x.MissingFrom(context.Background(), ref(invented)); got != nil || err != nil {
			t.Errorf("%s: %+v, %v", c.name, got, err)
		}
	}
}

// namesake is another journal of a name, under one ISSN.
func namesake(name, issn, years string) string {
	return fmt.Sprintf(`{"title":%q,"ISSN":[%q],"breakdowns":{"dois-by-issued-year":[%s]}}`, name, issn, years)
}

// An entry is in none of up to three journals of one name when each lacks it.
func TestMissingFromEveryJournalOfTheName(t *testing.T) {
	const name = "Ocean and Coast Letters"
	list := journals(journal(name, heldYears), namesake(name, "5555-6666", heldYears), namesake(name, "6666-7777", heldYears))
	x, asked := crossrefWith(t, list, titled("Salt marsh recovery after storms"))
	if got, err := x.MissingFrom(context.Background(), ref(invented)); err != nil || got == nil || got.Works != 20 {
		t.Errorf("%+v, %v", got, err)
	}
	if len(*asked) != 4 {
		t.Errorf("asked %q", *asked)
	}
}

// Crossref lists some journals twice, and answers a search that matches no
// word with nothing: neither hides that the journal lacks the entry.
func TestMissingFromReadsCrossrefsHabits(t *testing.T) {
	const name = "Ocean & Coast Letters"
	again := strings.Replace(journal(name, heldYears), `"1111-2222",`, "", 1)
	for _, c := range []struct{ name, list, works string }{
		{"listed twice", journals(journal(name, heldYears), again), titled("Salt marsh recovery")},
		{"no word in common", journals(journal(name, heldYears)), titled() + "\n" + titled("Salt marsh recovery")},
	} {
		x, asked := crossrefWith(t, c.list, c.works)
		entry := ref(strings.Replace(invented, "Ocean and Coast", "Ocean & Coast", 1))
		if got, err := x.MissingFrom(context.Background(), entry); got == nil || err != nil {
			t.Errorf("%s: %+v, %v", c.name, got, err)
		}
		if (*asked)[0] != "/journals?query=The+Ocean+Coast+Letters&rows=5" {
			t.Errorf("%s: asked %q", c.name, (*asked)[0])
		}
	}
}

func TestMissingFromReportsAFailedAnswer(t *testing.T) {
	good := journals(journal("Ocean and Coast Letters", heldYears))
	for _, c := range [][2]string{{"", ""}, {"not json", ""}, {good, ""}, {good, "not json"}, {good, titled() + "\nnot json"}} {
		x, _ := crossrefWith(t, c[0], c[1])
		if got, err := x.MissingFrom(context.Background(), ref(invented)); got != nil || err == nil {
			t.Errorf("%q: %+v, %v", c, got, err)
		}
	}
}

func TestMissingFromAsksOnlyForAJournalAndAYear(t *testing.T) {
	c, asked := crossrefWith(t, "", "")
	undated, untitled := ref(invented), ref(invented)
	undated.Year, untitled.Title = 0, ""
	for _, e := range []refs.Reference{undated, untitled, ref("B. Kane. Coastal Tides Explained. Harbour Press, 2016."), ref("Kane, B. (2016). Coastal tides explained. PhD thesis, University of Oslo.")} {
		if got, err := c.MissingFrom(context.Background(), e); got != nil || err != nil {
			t.Errorf("%s: %+v, %v", e.Raw, got, err)
		}
	}
	if len(*asked) != 0 {
		t.Errorf("asked %q", *asked)
	}
}

func TestTheContactAddressGoesWithJournalQuestions(t *testing.T) {
	c := &Crossref{Mailto: "lab@example.org"}
	if got := c.address("/journals", map[string][]string{}); got != CrossrefAPI+"/journals?mailto=lab%40example.org" {
		t.Errorf("address %q", got)
	}
}

func TestTheJournalIsReadFromAnEntry(t *testing.T) {
	for entry, want := range map[string]string{
		"Kane, B. (2016). Rethinking coastal tides. Ocean Letters, 24(1), 211-514.":                        "Ocean Letters",
		"Kane B, Voss E. Rethinking coastal tides. Ocean Letters. 1999;8(2):112-534.":                      "Ocean Letters",
		"Kane, Bo, et al. \"Rethinking coastal tides.\" Ocean Letters, vol. 44, no. 2, 2008, pp. 192-518.": "Ocean Letters",
		"kane, b. (2016). rethinking coastal tides. ocean letters, 24(1), 211-514.":                        "ocean letters",
		"Kane, B. (2016). Rethinking coastal tides. Harbour Press.":                                        "",
	} {
		if got := journalOf(ref(entry)); got != want {
			t.Errorf("journalOf(%q) = %q, want %q", entry, got, want)
		}
	}
}
