// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package resolve

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/sebastienrousseau/draft/refs"
)

func TestNamesakesInAnotherOrder(t *testing.T) {
	w := Work{Title: lakeTitle, Authors: []string{"Lai", "Nguyen", "Nguyen"}, Names: []string{"Viet Lai", "Tuan Ngo Nguyen", "Thien Huu Nguyen"}, Year: 2020}
	for authors, want := range map[string]bool{
		"Viet Lai, Tuan Ngo Nguyen, Thien Huu Nguyen": false,
		"Viet Lai, Thien Huu Nguyen, Tuan Ngo Nguyen": true,
		"V. Lai, T. H. Nguyen, T. N. Nguyen":          false, // initials do not tell them apart
	} {
		if got := reordered(cited(authors, lakeTitle, "2020", 2020), w); (got != nil) != want {
			t.Errorf("%s: %q", authors, got)
		}
	}
}

func TestAShortTitleInItsOwnPlaceHasOtherAuthors(t *testing.T) {
	w := Work{Title: "Equal Models", Authors: []string{"Beck"}, Year: 2021, Volume: "35", Page: "6202-6209", Venue: "Pattern Studies"}
	at := cited("Ida Kane", "Equal Models", "Pattern Studies. 2021. 35. 6202-6209", 2021)
	if Titled(at, []Work{w}) == nil {
		t.Error("the same title, volume and page: not found")
	}
	if Titled(cited("Ida Kane", "Equal Models", "Pattern Studies. 2021", 2021), []Work{w}) != nil {
		t.Error("a short title alone was taken for the same work")
	}
	if Titled(cited("Ida Kane", "Even Models", "Pattern Studies. 2021. 35. 6202-6209", 2021), []Work{w}) != nil {
		t.Error("another title was taken for the same work")
	}
}

func TestNatureAndScienceAloneAreNoOtherVenue(t *testing.T) {
	w := Work{Title: lakeTitle, Authors: []string{"Kane"}, Year: 2022, Venue: "2022 Joint Meeting on Sensors"}
	for after, want := range map[string]bool{"Science. 2022": true, "Nature. 2022": true, "Nature Sensors. 2022": false} {
		if got := len(placeDifferences(cited("Ida Kane", lakeTitle, after, 2022), w)) > 0; got != want {
			t.Errorf("%s: %v", after, got)
		}
	}
	page := refs.Reference{Title: lakeTitle, Raw: "[" + lakeTitle + " - Nature](https://www.nature.com/articles/s1)"}
	if got := placeDifferences(page, w); len(got) > 0 {
		t.Errorf("the site a page is on was taken for its journal: %q", got)
	}
	w.Venue = "arXiv"
	if got := placeDifferences(cited("Ida Kane", lakeTitle, "Science. 2022", 2022), w); len(got) > 0 {
		t.Errorf("a preprint of it: %q", got)
	}
}

func TestAnAccentAfterItsLetter(t *testing.T) {
	if got := strings.Join(words("Zaı\u0308ane"), " "); got != "zaiane" {
		t.Errorf("%q", got)
	}
}

func TestAnImpossibleArchiveIsNotAsked(t *testing.T) {
	for id, ask := range map[string]bool{"quantum-grav/0912345": false, "hep-th/9711200": true, "math.AG/0309094": true, "2201.00001": true} {
		asked := &recording{}
		a := &ArXiv{Fetcher: &Fetcher{Attempts: 1, Client: &http.Client{Transport: asked}}}
		_, _, err := a.Find(context.Background(), refs.Reference{ArXiv: id})
		if (asked.url != "") != ask || (err != nil) != ask {
			t.Errorf("%s: asked %q, %v", id, asked.url, err)
		}
	}
}

// inTurn gives its answers one after the other and keeps the searches.
type inTurn struct {
	answers []string
	asked   []string
}

func (a *inTurn) RoundTrip(r *http.Request) (*http.Response, error) {
	a.asked = append(a.asked, r.URL.Query().Get("search_query"))
	body := a.answers[min(len(a.asked), len(a.answers))-1]
	return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body)), Request: r}, nil
}

func TestArXivIsAskedForTheTitleFirst(t *testing.T) {
	const none, one = `<feed></feed>`, `<feed><entry><id>http://arxiv.org/abs/2201.00001v1</id><title>A</title></entry></feed>`
	kane := cited("Ida Kane, Leo Moss", lakeTitle, "2022", 2022)
	bare := refs.Reference{Title: lakeTitle, Raw: lakeTitle}
	for _, c := range []struct {
		name    string
		answers []string
		ref     refs.Reference
		asked   int
		found   int
		failed  bool
	}{
		{"the title is there", []string{one}, kane, 1, 1, false},
		{"it is not", []string{none, one}, kane, 2, 1, false},
		{"no author to go by", []string{none, one}, bare, 1, 0, false},
		{"an answer that cannot be read", []string{"{"}, kane, 1, 0, true},
	} {
		rt := &inTurn{answers: c.answers}
		a := &ArXivSearch{ArXiv{Fetcher: &Fetcher{Attempts: 1, Client: &http.Client{Transport: rt}}}}
		works, _, err := a.Find(context.Background(), c.ref)
		if len(rt.asked) != c.asked || len(works) != c.found || (err != nil) != c.failed {
			t.Errorf("%s: asked %q, %d found, %v", c.name, rt.asked, len(works), err)
		}
		if strings.Contains(rt.asked[0], "au:") {
			t.Errorf("%s: asked for authors first: %q", c.name, rt.asked[0])
		}
	}
}

func TestAnArXivEntryWithoutAnIDIsPassedOver(t *testing.T) {
	works, err := arxivWorks([]byte(`<feed><entry><title>A</title></entry><entry><id>x</id></entry></feed>`))
	if err != nil || len(works) != 0 {
		t.Errorf("%+v, %v", works, err)
	}
}

func TestNamesakesWithShortGivenNames(t *testing.T) {
	w := Work{Title: lakeTitle, Authors: []string{"Lai", "Nguyen", "Nguyen"}, Names: []string{"Viet Lai", "An Nguyen", "Ai Nguyen"}, Year: 2020}
	if reordered(cited("Viet Lai, Ai Nguyen, An Nguyen", lakeTitle, "2020", 2020), w) == nil {
		t.Error("two namesakes who changed places were not seen")
	}
}
