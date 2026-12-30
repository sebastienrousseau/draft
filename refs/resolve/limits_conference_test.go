// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package resolve

import (
	"context"
	"net/http"
	"strconv"
	"strings"
	"testing"

	"github.com/sebastienrousseau/draft/refs"
)

// titles are two of n words that have share of them in common, the first being
// an entry's and the second a record's.
func titles(n, common int) (string, string) {
	ours, theirs := make([]string, n), make([]string, n)
	for i := range n {
		ours[i] = "subject" + strconv.Itoa(i)
		theirs[i] = ours[i]
		if i >= common {
			theirs[i] = "matter" + strconv.Itoa(i)
		}
	}
	return strings.Join(ours, " "), strings.Join(theirs, " ")
}

// A record whose title is exactly as near as the limits ask counts as near.
func TestTitlesAtTheLimit(t *testing.T) {
	// Twelve words of twenty are minCloseShare and seventeen MinTitleShare.
	if float64(12)/20 != minCloseShare || float64(17)/20 != MinTitleShare {
		t.Fatal("twenty words do not reach the limits exactly")
	}
	ours, theirs := titles(20, 12)
	x := &Crossref{Fetcher: &Fetcher{Attempts: 1, Client: &http.Client{Transport: always(atKDD(10, `,{"title":["`+theirs+`"]}`))}}}
	if got, err := x.MissingFrom(context.Background(), cited("Ida Kane, Leo Moss", ours, "KDD. 2023", 2023)); got != nil || err != nil {
		t.Errorf("a near title was taken for none: %+v, %v", got, err)
	}

	ours, theirs = titles(20, 17)
	entry := cited("Ida Kane, Leo Moss", ours, "KDD. 2023", 2023)
	if Unplaced(entry, []Work{{Title: theirs, Venue: "Journal of Lakes"}}) {
		t.Error("a paper published elsewhere was not seen")
	}
	if Version(entry, []Work{{Title: theirs, Authors: []string{"Kane"}, Venue: "KDD"}}) == nil {
		t.Error("the conference's record was not seen")
	}
}

func TestASubjectIsTwoLongWords(t *testing.T) {
	for _, c := range []struct {
		a, b string
		want bool
	}{
		{"Tracking Rivers", "Rivers for Tracking", true},
		{"Tracking Rivers", "Tracking Lakes", false},
		{"Tides Lakes", "Lakes Tides", false}, // five letters each
	} {
		if got := sharedSubject(c.a, c.b); got != c.want {
			t.Errorf("%q and %q: %v", c.a, c.b, got)
		}
	}
}

func TestARewordedTitleHasALongWordOfItsOwn(t *testing.T) {
	w := Work{Title: "Non-Local Graph Networks", Authors: []string{"Kane"}, Volume: "44", Page: "10270-10276"}
	for title, want := range map[string]bool{
		"Graph Networks and Lakes, Non-Local":  false, // five letters
		"Graph Networks and Rivers, Non-Local": true,
	} {
		ref := refs.Reference{Title: title, Raw: "Ida Kane. " + title + ". Pattern Studies. 2022. 44. 10270-10276"}
		if got := reworded(ref, w); got != want {
			t.Errorf("%q: %v, want %v", title, got, want)
		}
	}
}
