// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package resolve

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/sebastienrousseau/draft/refs"
)

// site serves pages by address and keeps what it was asked for.
type site struct {
	pages map[string]string
	asked []string
}

func (s *site) RoundTrip(r *http.Request) (*http.Response, error) {
	u := r.URL.String()
	s.asked = append(s.asked, u)
	body, ok := s.pages[u]
	status := http.StatusOK
	if !ok {
		status = http.StatusNotFound
	}
	return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(body)), Request: r}, nil
}

// listed is n papers as item prints one, then those of more.
func listed(item string, n int, more ...string) string {
	var b strings.Builder
	for i := range n {
		fmt.Fprintf(&b, item+"\n", fmt.Sprintf("Unrelated Findings Number %d", i))
	}
	for _, m := range more {
		fmt.Fprintf(&b, item+"\n", m)
	}
	return b.String()
}

const (
	neuripsLine = `<a title="paper title" href="/x-Abstract.html">%s</a>`
	pmlrLine    = `<p class="title">%s</p>`
	iclrLine    = `<a href="/virtual/2020/poster/12">%s</a>`
	jmlrLine    = `<dt>%s</dt>`
	volumeList  = `<li><a href="v119"><b>Volume 119</b></a> Proceedings of ICML 2020</li>
<li><a href="v48"><b>Volume 48</b></a> ICML 2016 Proceedings</li>
<li><a href="v184"><b>Volume 184</b></a> Proceedings of ICML 2022 Workshop on Health</li>`
)

func contentsOf(pages map[string]string) (*Contents, *site) {
	s := &site{pages: pages}
	return &Contents{Fetcher: &Fetcher{Attempts: 1, Client: &http.Client{Transport: s}}, Year: 2026}, s
}

func lake(after string, year int) refs.Reference {
	return cited("Ida Kane, Leo Moss", lakeTitle, after, year)
}

func TestAVenuesOwnListOfItsPapers(t *testing.T) {
	pages := map[string]string{
		neuripsPapers + "2020":                     listed(neuripsLine, 249, lakeTitle),
		neuripsPapers + "2021":                     listed(neuripsLine, 250),
		neuripsData:                                listed(neuripsLine, 3, lakeTitle),
		neuripsPapers + "2022":                     listed(neuripsLine, 250),
		neuripsPapers + "2023":                     listed(neuripsLine, 249),
		pmlrVolumes:                                volumeList,
		pmlrVolumes + "v119/":                      listed(pmlrLine, 260, "Tracking  Lake Levels with &#83;parse Sensors"),
		pmlrVolumes + "v48/":                       listed(pmlrLine, 260),
		"https://iclr.cc/virtual/2020/papers.html": listed(iclrLine, 260),
		"https://iclr.cc/virtual/2018/papers.html": listed(iclrLine, 260),
		"https://jmlr.org/papers/v23/":             listed(jmlrLine, 80),
		"https://jmlr.org/papers/v22/":             listed(jmlrLine, 79),
		"https://jmlr.org/papers/v11/":             listed(jmlrLine, 90),
		"https://jmlr.org/papers/v26/":             listed(jmlrLine, 90),
		"https://jmlr.org/papers/v27/":             listed(jmlrLine, 90),
		"https://jmlr.org/papers/v10/":             listed(jmlrLine, 90),
		neuripsPapers + "2024":                     listed(neuripsLine, 250, "Tracking Lake Levels with Many Cameras"),
	}
	for _, c := range []struct {
		name  string
		ref   refs.Reference
		known bool
		want  string
	}{
		{"on the list", lake("NeurIPS. 2020", 2020), true, ""},
		{"in its volume", lake("NeurIPS. 2020. 33. 1-9", 2020), true, ""},
		{"in another volume", lake("NeurIPS. 2020. 41. 1-9", 2020), true, "NeurIPS 2020 volume 33 of 2020, 0 papers, conference, " + neuripsPapers + "2020"},
		{"in the other list of 2021", lake("NeurIPS. 2021", 2021), true, ""},
		{"not on it", lake("NeurIPS. 2022", 2022), true, "NeurIPS 2022 volume 0 of 0, 250 papers, conference, " + neuripsPapers + "2022"},
		{"only a near title on it", lake("NeurIPS. 2024", 2024), true, "NeurIPS 2024 volume 0 of 0, 251 papers, conference, " + neuripsPapers + "2024"},
		{"an unfinished list", lake("NeurIPS. 2023", 2023), false, ""},
		{"ICML, by volume", lake("ICML. 2020. 119. 1-9", 2020), true, ""},
		{"ICML, another volume", lake("ICML. 2020. 137. 1-9", 2020), true, "ICML 2020 volume 119 of 2020, 0 papers, conference, " + pmlrVolumes + "v119/"},
		{"ICML, the older heading", lake("ICML. 2016", 2016), true, "ICML 2016 volume 0 of 0, 260 papers, conference, " + pmlrVolumes + "v48/"},
		{"ICML, only a workshop listed", lake("ICML. 2022", 2022), false, ""},
		{"ICLR", lake("ICLR. 2020. 7. 1-9", 2020), true, "ICLR 2020 volume 0 of 0, 260 papers, conference, https://iclr.cc/virtual/2020/papers.html"},
		{"the first ICLR listed", lake("ICLR. 2018", 2018), true, "ICLR 2018 volume 0 of 0, 260 papers, conference, https://iclr.cc/virtual/2018/papers.html"},
		{"ICLR before its lists", lake("ICLR. 2017", 2017), false, ""},
		{"JMLR", lake("Journal of Machine Learning Research. 2022", 2022), true, "JMLR 2022 volume 0 of 0, 80 papers, https://jmlr.org/papers/v23/"},
		{"JMLR, too short a list", lake("J. Mach. Learn. Res. 2021", 2021), false, ""},
		{"JMLR's workshop series", lake("JMLR Workshop and Conference Proceedings. 2022", 2022), false, ""},
		{"the first year", lake("JMLR. 2010", 2010), true, "JMLR 2010 volume 0 of 0, 90 papers, https://jmlr.org/papers/v11/"},
		{"before it", lake("JMLR. 2009", 2009), false, ""},
		{"last year", lake("JMLR. 2025", 2025), true, "JMLR 2025 volume 0 of 0, 90 papers, https://jmlr.org/papers/v26/"},
		{"this year, still growing", lake("JMLR. 2026", 2026), false, ""},
		{"a venue without a list", lake("KDD. 2022", 2022), false, ""},
		{"no title read", refs.Reference{Raw: "Ida Kane. NeurIPS. 2022", Year: 2022}, false, ""},
	} {
		contents, _ := contentsOf(pages)
		h, known, err := contents.MissingFrom(context.Background(), c.ref)
		got := ""
		if h != nil {
			kind := ""
			if h.Conference {
				kind = "conference, "
			}
			got = fmt.Sprintf("%s %d volume %d of %d, %d papers, %s%s", h.Journal, h.Year, h.Volume, h.VolumeYear, h.Works, kind, h.Page)
		}
		if got != c.want || known != c.known || err != nil {
			t.Errorf("%s: %q, known %v, %v; want %q, %v", c.name, got, known, err, c.want, c.known)
		}
	}
}

func TestAVenuesPageIsAskedForOnce(t *testing.T) {
	contents, s := contentsOf(map[string]string{neuripsPapers + "2022": listed(neuripsLine, 250)})
	for range 3 {
		if h, _, err := contents.MissingFrom(context.Background(), lake("NeurIPS. 2022", 2022)); h == nil || err != nil {
			t.Fatal(h, err)
		}
	}
	if len(s.asked) != 1 {
		t.Errorf("asked %q", s.asked)
	}
}

func TestAVenuesPageThatCannotBeReadSaysNothing(t *testing.T) {
	for _, after := range []string{"NeurIPS. 2022", "ICML. 2022"} {
		contents := &Contents{Fetcher: &Fetcher{Attempts: 1, Client: &http.Client{Transport: &recording{}}}, Year: 2026}
		if h, known, err := contents.MissingFrom(context.Background(), lake(after, 2022)); h != nil || known || err == nil {
			t.Errorf("%s: %+v, %v, %v", after, h, known, err)
		}
	}
}

func TestATitleOnAList(t *testing.T) {
	ref := refs.Reference{Title: "Lake Levels", Raw: "Ida Kane. Lake Levels. Tracking the Shore of Rivers. 2020"}
	for title, want := range map[string]bool{
		"Lake Levels":                   true,  // short, and the same
		"Lake Rivers Levels":            false, // three words, all in the entry
		"Tracking the Shore of Rivers":  true,  // the entry's title badly read
		"Tracking the Shore of Oceans":  false,
		"Lake Levels of Tracking Shore": true,
	} {
		if got := listedAs(ref, title); got != want {
			t.Errorf("%q: %v", title, got)
		}
	}
}

func TestANearTitleBothWays(t *testing.T) {
	ref := lake("KDD. 2023", 2023)
	for title, lacks := range map[string]bool{
		"Lake Levels":                       true, // in the entry, which has much more
		"Tracking Lake Levels with Cameras": false,
	} {
		x := &Crossref{Fetcher: &Fetcher{Attempts: 1, Client: &http.Client{Transport: always(atKDD(10, `,{"title":["`+title+`"]}`))}}}
		got, err := x.MissingFrom(context.Background(), ref)
		if (got != nil) != lacks || err != nil {
			t.Errorf("%q: %+v, %v", title, got, err)
		}
	}
}

func TestNotOnArXiv(t *testing.T) {
	works := []Work{{Title: "Lake Levels", Venue: "arXiv"}, {Title: lakeTitle, Venue: "Lake Research"}, {Title: "Sensing Rivers", Venue: "arXiv"}}
	at := func(title, after string) refs.Reference { return cited("Ida Kane, Leo Moss", title, after, 2023) }
	doi := at(lakeTitle, "arXiv. 2023")
	doi.DOI = "10.1/x"
	id := at(lakeTitle, "arXiv. 2023")
	id.ArXiv = "2301.00001"
	for name, c := range map[string]struct {
		ref   refs.Reference
		works []Work
		want  bool
	}{
		"arXiv lacks it":       {at(lakeTitle, "arXiv. 2023"), works, true},
		"arXiv has it":         {at(lakeTitle, "arXiv. 2023"), []Work{{Title: lakeTitle, Venue: "arXiv"}}, false},
		"arXiv has a near one": {at(lakeTitle, "arXiv. 2023"), []Work{{Title: "Tracking Lake Levels with Cameras", Venue: "arXiv"}}, false},
		"three words of five":  {at("Tracking Lake Levels From Space", "arXiv. 2023"), []Work{{Title: "Tracking Lake Levels With Cameras", Venue: "arXiv"}}, false},
		"it names a journal":   {at(lakeTitle, "Lake Research. 2023"), works, false},
		"a decimal":            {at("Tracking Lake 3.0 Levels", "arXiv. 2023"), works, false},
		"an accent":            {at("Tracking Poincar\u00e9 Lake Levels", "arXiv. 2023"), works, false},
		"a possessive":         {at("Tracking the Lake\u2019s Levels", "arXiv. 2023"), works, true},
		"too short to search":  {at("Tracking Lakes", "arXiv. 2023"), works, false},
		"a DOI":                {doi, works, false},
		"an arXiv id":          {id, works, false},
	} {
		if got := NotOnArXiv(c.ref, c.works); got != c.want {
			t.Errorf("%s: %v", name, got)
		}
	}
}

func TestApostrophesInAnArXivSearch(t *testing.T) {
	for _, title := range []string{"The Lake's Slow Tides", "The Lake\u2019s Slow Tides"} {
		if got := titleQuery(refs.Reference{Title: title}); got != `ti:"the lakes slow tides"` {
			t.Errorf("%s: %s", title, got)
		}
	}
}

func TestAPluralInTheTitleAnIdentifierNames(t *testing.T) {
	w := Work{Title: "Shapes of Fusion Lakes", ArXiv: "2112.05049v1"}
	for title, want := range map[string]bool{
		"Shapes of Fusions Lakes":      true,
		"Shapes of Fusion Lake":        true,
		"Shape of Fusions Lakes":       false, // two words
		"Shapes of Fusion Lakes":       false,
		"Shapes of Fusion Seas":        false, // reworded, not the plural
		"Shapes of Fusion":             false,
		"Shapes of Fusion Lakes Today": false,
	} {
		if got := otherNumbered(refs.Reference{Title: title, ArXiv: "2112.05049"}, w); got != want {
			t.Errorf("%q: %v", title, got)
		}
		if otherNumbered(refs.Reference{Title: title}, w) {
			t.Errorf("%q: reported without the identifier", title)
		}
	}
	ref := refs.Reference{Title: "Shapes of Fusions Lakes", Raw: "Shapes of Fusions Lakes", ArXiv: "2112.05049"}
	if got := Differences(ref, w); len(got) != 1 {
		t.Errorf("differences %q", got)
	}
}

func TestANearTitleByNearlyTheSamePeople(t *testing.T) {
	five, six := "Scalable Quantum Processor Noise Analysis", "Copying Lakes Using Magnetic Dipolar Colloids"
	for _, c := range []struct {
		name string
		ref  refs.Reference
		w    Work
		want bool
	}{
		{"five words, the same lead", cited("Ida Kane", five, "2021", 2021), Work{Title: "Scalable Quantum Processor Noise Characterization", Authors: []string{"Kane", "Moss"}}, true},
		{"five words, a coauthor", cited("Ida Kane", five, "2021", 2021), Work{Title: "Scalable Quantum Processor Noise Characterization", Authors: []string{"Moss", "Kane"}}, false},
		{"five words, two changed", cited("Ida Kane", five, "2021", 2021), Work{Title: "Scalable Quantum Processor Lake Characterization", Authors: []string{"Kane"}}, false},
		{"four words", cited("Ida Kane", "Quantum Processor Noise Analysis", "2021", 2021), Work{Title: "Quantum Processor Noise Characterization", Authors: []string{"Kane"}}, false},
		{"a name that begins alike", cited("Ida Dempsey", six, "2015", 2015), Work{Title: "Copying Lakes with Magnetic Dipolar Colloids", Authors: []string{"Dempster"}, Year: 2015}, true},
		{"in another year", cited("Ida Dempsey", six, "2015", 2015), Work{Title: "Copying Lakes with Magnetic Dipolar Colloids", Authors: []string{"Dempster"}, Year: 2014}, false},
		{"four letters alike", cited("Ida Dempsey", six, "2015", 2015), Work{Title: "Copying Lakes with Magnetic Dipolar Colloids", Authors: []string{"Dempton"}, Year: 2015}, false},
		{"a short name", cited("Ida Demps", six, "2015", 2015), Work{Title: "Copying Lakes with Magnetic Dipolar Colloids", Authors: []string{"Dempster"}, Year: 2015}, false},
		{"a short recorded name", cited("Ida Dempsey", six, "2015", 2015), Work{Title: "Copying Lakes with Magnetic Dipolar Colloids", Authors: []string{"Demps"}, Year: 2015}, false},
		{"no recorded name", cited("Ida Dempsey", six, "2015", 2015), Work{Title: "Copying Lakes with Magnetic Dipolar Colloids", Year: 2015}, false},
	} {
		if got := NearlyTitled(c.ref, []Work{c.w}) != nil; got != c.want {
			t.Errorf("%s: %v", c.name, got)
		}
	}
	if leadAlike(refs.Reference{Year: 2015}, Work{Authors: []string{"Dempster"}, Year: 2015}) {
		t.Error("an entry without an author was matched")
	}
}
