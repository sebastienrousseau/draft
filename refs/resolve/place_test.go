// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package resolve

import (
	"strings"
	"testing"
)

const tidesBy = "A. Alvarez, M. de Rijke, and B. Kane. Measuring Coastal Tides with Cheap Pressure Sensors. "

// placed is one entry against the tides record put in a venue.
type placed struct{ name, entry, venue, volume, page, want string }

func checkPlaced(t *testing.T, cases []placed) {
	t.Helper()
	for _, c := range cases {
		w := tides
		w.Venue, w.Volume, w.Page = c.venue, c.volume, c.page
		if got := strings.Join(Differences(entry(c.entry), w), "; "); got != c.want {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
}

func TestAnotherConferenceIsReported(t *testing.T) {
	const emnlp = "Proceedings of the 2019 Conference on Empirical Methods in Natural Language Processing"
	const other = `the record's venue is "` + emnlp + `"`
	checkPlaced(t, []placed{
		{"same, shortened", tidesBy + "EMNLP. 2019. 292-305", emnlp, "", "292-305", ""},
		{"another", tidesBy + "ICLR. 2019. 292-305", emnlp, "", "292-305", other},
		{"a journal in its place", tidesBy + "Science. 2019. 292-305", emnlp, "", "292-305", other},
		{"another journal in its place", tidesBy + "Nature, 2019.", emnlp, "", "292-305", other},
		{"a journal whose name only starts so", tidesBy + "Nature Communications. 2019. 11-15", emnlp, "", "292-305", ""},
		{"another, no pages", tidesBy + "ICLR. 2019", emnlp, "", "292-305", other},
		{"journal record, same page", tidesBy + "ICLR. 2019. 292-305", "Ocean Letters", "", "292-305", `the record's venue is "Ocean Letters"`},
		{"journal version of a conference paper", tidesBy + "ICLR. 2019. 1-9", "Ocean Letters", "4", "292-305", ""},
		{"conference in the title", strings.Replace(tidesBy, "Sensors", "Sensors at ICLR", 1) + "Ocean Letters, 2019.", emnlp, "", "292", ""},
		{"preprint record", tidesBy + "ICLR. 2019. 292-305", "arXiv", "", "", ""},
		{"a workshop at the conference", tidesBy + "TideNLP@EMNLP. 2019. 292-305", "Proceedings of the Fourth TideNLP Workshop", "", "292-305", ""},
		{"no venue in the record", tidesBy + "ICLR. 2019. 292-305", "", "7", "8", ""},
	})
}

func TestAnotherVolumeOrPage(t *testing.T) {
	const ol = "Ocean Letters"
	checkPlaced(t, []placed{
		{"right", tidesBy + "Ocean Letters, 36(2), 133-141, 2019.", ol, "36", "133-141", ""},
		{"volume", tidesBy + "Ocean Letters, vol. 31, pp. 133-141, 2019.", ol, "36", "133-141", "the entry gives the volume 31, the record 36"},
		{"volume and page", tidesBy + "Ocean Letters, 31(2), 173-181, 2019.", ol, "36", "133-141", "the entry gives the volume 31, the record 36; the entry starts at page 173, the record at 133"},
		{"bare volume", tidesBy + "Ocean Letters. 2019. 31. 133-141", ol, "36", "133-141", "the entry gives the volume 31, the record 36"},
		{"another journal", tidesBy + "Harbour Review, 31(2), 173-181, 2019.", ol, "36", "133-141", ""},
		{"another journal, same DOI", tidesBy + "Harbour Review, 31(2), 133-141, 2019. doi:10.1/tides", ol, "36", "133-141", ""},
		{"same registered DOI", tidesBy + "Ocean Lett. 31(2), 133-141, 2019. https://doi.org/10.1000/tides", ol, "36", "133-141", ""},
		{"record numbers the article from 1", tidesBy + "Ocean Letters, 36(2), 133-141, 2019.", ol, "36", "1-9", ""},
		{"article number", tidesBy + "Ocean Letters, 36(2), 133-141, 2019.", ol, "36", "e122", ""},
		{"a year is no volume", tidesBy + "Ocean Letters, 2019(2), 2018-2019.", ol, "36", "133", ""},
		{"a year before the volume and pages", tidesBy + "Ocean Letters, 2019(4), 31(2), 2018-2019, 173-181.", ol, "36", "133-141", "the entry gives the volume 31, the record 36; the entry starts at page 173, the record at 133"},
		{"a venue seventeen words of twenty alike", tidesBy + "a b c d e f g h i j k l m n o p q, 31(2), 2019.", "a b c d e f g h i j k l m n o p q one two three", "36", "133", "the entry gives the volume 31, the record 36"},
		{"a part of a conference", tidesBy + "Ocean Letters (Volume 1: Long Papers). 2019. 133-141", ol, "36", "133-141", ""},
		{"none given", tidesBy + "Ocean Letters, 2019.", ol, "36", "133-141", ""},
	})
}

func TestTheSameDOIComparesVolumes(t *testing.T) {
	w := tides
	w.DOI, w.Venue, w.Volume, w.Page = "10.1000/tides", "Ocean Letters", "36", "133-141"
	got := Differences(entry(tidesBy+"Ocn. Lett. 31(2), 133-141, 2019. https://doi.org/10.1000/tides"), w)
	if len(got) != 1 || got[0] != "the entry gives the volume 31, the record 36" {
		t.Errorf("an entry with the record's DOI and another volume: %q", got)
	}
}

func TestAnAddedAuthorIsReported(t *testing.T) {
	const title = " Measuring Coastal Tides with Cheap Pressure Sensors. Ocean Letters, 2019."
	for _, c := range []struct{ name, authors, want string }{
		{"right", "Ana Alvarez, Maarten de Rijke, Bo Kane.", ""},
		{"one more", "Ana Alvarez, Maarten de Rijke, Bo Kane, Elena Voss.", "the record does not have the author Elena Voss"},
		{"one more with an initial", "Ana Alvarez, Maarten de Rijke, Bo Kane, K. Voss.", "the record does not have the author K. Voss"},
		{"two more", "Ana Alvarez, Lu Zhao, Maarten de Rijke, Bo Kane, Elena Voss.", "the record does not have the author Lu Zhao or Elena Voss"},
		{"three more", "Ana Alvarez, Lu Zhao, Maarten de Rijke, Bo Kane, Elena Voss, Ed Hale.", ""},
		{"spelt another way", "Ana Alvarez, Maarten de Rijke, Bo Kane, Ana Alvares.", ""},
		{"surnames only", "Alvarez, de Rijke, Kane, Voss.", ""},
	} {
		if got := strings.Join(Differences(entry(c.authors+title), tides), "; "); got != c.want {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
	pair := tides
	pair.Authors = []string{"Alvarez", "Kane"}
	if got := Differences(entry("Ana Alvarez, Bo Kane, Elena Voss."+title), pair); len(got) != 1 {
		t.Errorf("a third author on a record of two: %q", got)
	}
	long := tides
	long.Title = "one two three four five six seven eight nine ten eleven twelve thirteen fourteen fifteen sixteen seventeen and some more"
	if got := Differences(entry("Ana Alvarez, Maarten de Rijke, Bo Kane, Elena Voss. "+strings.TrimSuffix(long.Title, " and some more")+". Ocean Letters, 2019."), long); len(got) != 1 {
		t.Errorf("a title seventeen words of twenty alike: %q", got)
	}
	alone := tides
	alone.Authors = []string{"Alvarez"}
	if got := Differences(entry("Ana Alvarez, Elena Voss."+title), alone); got != nil {
		t.Errorf("a record with one author may be cut short: %q", got)
	}
}

func TestAMisreadTitleEndsNoAuthorList(t *testing.T) {
	ref := entry("Alvarez A, de Rijke M, Kane B. Measuring Coastal Tides with Cheap and Small Pressure Sensors. Ocean Letters. 2019;36(2):133-141.")
	ref.Title = "Ocean Letters"
	w := tides
	w.Title = "Measuring Coastal Tides with Cheap and Small Pressure Sensors"
	if got := Differences(ref, w); got != nil {
		t.Errorf("part of the title was read as an author: %q", got)
	}
}

func TestNamesAreReadFromAList(t *testing.T) {
	for _, c := range []struct{ list, want string }{
		{"Alvarez, A., de Rijke, M., & Voss, E.", "Alvarez|de Rijke|Voss"},
		{"Ana Alvarez and Elena Voss et al.", "Ana Alvarez|Elena Voss"},
		{"Waheed, Shahida", ""},
	} {
		if got := strings.Join(listedNames(c.list), "|"); got != c.want {
			t.Errorf("listedNames(%q) = %q, want %q", c.list, got, c.want)
		}
	}
}

// OpenAlex gives a conference paper its preprint's DOI beside the conference's
// own first page.
func TestAConferenceRecordWithAPreprintDOI(t *testing.T) {
	w := tides
	w.DOI, w.Venue, w.Volume, w.Page = "10.48550/arxiv.1910.06378", "International Conference on Machine Learning", "119", "5132"
	for _, c := range []struct{ name, text, volume, want string }{
		{"another page", "ICML. 2019. 8096-8111", "119", "the entry starts at page 8096, the record at 5132"},
		{"another volume", "ICML, vol. 149, 2019", "119", "the entry gives the volume 149, the record 119"},
		{"right", "ICML. 2019. 5132-5143", "119", ""},
		{"series volume", "ICML, vol. 97, 2019, 5132-5143", "1", ""},
		{"the preprint", "arXiv preprint arXiv:1910.06378, 2019", "119", ""},
		{"another conference", "NeurIPS. 2019. 8096-8111", "119", `the record's venue is "International Conference on Machine Learning"`},
	} {
		w.Volume = c.volume
		if got := strings.Join(Differences(entry(tidesBy+c.text), w), "; "); got != c.want {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
}

func TestAPreprintsRecordSaysNothingOfTheVenue(t *testing.T) {
	w := tides
	w.DOI, w.Venue, w.Page = "10.48550/arxiv.1910.06378", "arXiv", "5132"
	if got := Differences(entry(tidesBy+"NeurIPS. 2019. 8096-8111"), w); got != nil {
		t.Errorf("%q", got)
	}
}
