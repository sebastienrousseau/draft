// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package refs

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type goldenEntry struct {
	DOI   string `json:"doi"`
	ArXiv string `json:"arxiv"`
	ISBN  string `json:"isbn"`
	URL   string `json:"url"`
	Year  int    `json:"year"`
	Title string `json:"title"`
}

type goldenList struct {
	ID      string        `json:"id"`
	Style   string        `json:"style"`
	Text    string        `json:"text"`
	Entries []goldenEntry `json:"entries"`
}

// TestGoldenFieldAccuracy checks reference extraction across 30
// generated reference lists in IEEE, ACM, APA, Nature and NeurIPS styles
// (TestPublishedListsAreRead reads real ones), requiring >= 0.95 accuracy on DOI, arXiv, year and title, plus ISBN and policy footnote URLs
// (plan item P1.19).
func TestGoldenFieldAccuracy(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("testdata", "golden", "corpus.json"))
	if err != nil {
		t.Fatal(err)
	}
	var corpus struct {
		Lists []goldenList `json:"lists"`
	}
	if err := json.Unmarshal(raw, &corpus); err != nil {
		t.Fatal(err)
	}
	if len(corpus.Lists) != 30 {
		t.Fatalf("golden corpus has %d lists, want 30", len(corpus.Lists))
	}

	var total, doiOK, arxivOK, yearOK, titleOK, isbnOK, urlOK int
	for _, list := range corpus.Lists {
		got := Parse(list.Text, list.ID)
		if len(got) != len(list.Entries) {
			t.Fatalf("%s (%s): parsed %d entries, want %d", list.ID, list.Style, len(got), len(list.Entries))
		}
		for i, want := range list.Entries {
			total++
			r := got[i]
			if r.DOI == want.DOI {
				doiOK++
			}
			if r.ArXiv == want.ArXiv {
				arxivOK++
			}
			if r.Year == want.Year {
				yearOK++
			}
			if strings.EqualFold(r.Title, want.Title) {
				titleOK++
			}
			if r.ISBN == want.ISBN {
				isbnOK++
			}
			if r.URL == want.URL {
				urlOK++
			}
		}
	}

	for name, okCount := range map[string]int{
		"DOI":   doiOK,
		"ArXiv": arxivOK,
		"Year":  yearOK,
		"Title": titleOK,
		"ISBN":  isbnOK,
		"URL":   urlOK,
	} {
		acc := float64(okCount) / float64(total)
		if acc < 0.95 {
			t.Errorf("golden %s accuracy = %.4f (%d/%d), want >= 0.95", name, acc, okCount, total)
		}
	}
}

func TestISBNChecksumsAndBoundaries(t *testing.T) {
	// Valid ISBN-10 with trailing 'X' and 'x', valid numeric ISBN-10, valid 978 and 979 ISBN-13.
	validCases := []struct {
		in   string
		want string
	}{
		{"Book. ISBN 0-8044-2957-X.", "0-8044-2957-X"},
		{"Book. ISBN: 0-8044-2957-x.", "0-8044-2957-x"},
		{"Book. ISBN-10 0-306-40615-2.", "0-306-40615-2"},
		{"Book. ISBN-13: 978-0-306-40615-7.", "978-0-306-40615-7"},
		{"Book. 979-8-4007-0201-3.", "979-8-4007-0201-3"},
		// Invalid first candidate skipped, second valid candidate returned.
		{"ISBN 0-306-40615-3 and ISBN 0-306-40615-2.", "0-306-40615-2"},
	}
	for _, tc := range validCases {
		if got := firstISBN(tc.in); got != tc.want {
			t.Errorf("firstISBN(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}

	invalid := []string{
		"ISBN 0-306-40615-3",     // bad ISBN-10 check digit
		"ISBN 0-8044-2957-9",     // bad ISBN-10 where X is required
		"ISBN 0-306-4061A-2",     // non-digit in body
		"ISBN 0-306-40615-Z",     // invalid check char
		"ISBN 978-0-306-40615-8", // bad ISBN-13 check digit
		"ISBN 977-0-306-40615-0", // ISSN 977 prefix is not ISBN-13
		"ISBN 978-0-306-4061A-7", // non-digit in ISBN-13
		"ISBN 12345-67890-1",     // length 11 (neither 10 nor 13)
		"Plain text with 2026 numbers",
	}
	for _, s := range invalid {
		if got := firstISBN(s); got != "" {
			t.Errorf("firstISBN(%q) = %q, want empty", s, got)
		}
	}
	if validISBN("123456789") || validISBN("978030640615/") || validISBN("030640615/") || validISBN("03064061/2") {
		t.Error("expected boundary characters outside '0'..'9' to fail asciiDigit")
	}
	if _, ok := asciiDigit('/'); ok {
		t.Error("'/' below '0' must fail")
	}
	if _, ok := asciiDigit(':'); ok {
		t.Error("':' above '9' must fail")
	}
	// Superscript digits 0..9 map cleanly, and non-URL trailing hyphens still fold with spaces.
	allSupers := "¹ A (2020) One.\n² B (2021) Two.\n³ C (2022) Three.\n⁴ D (2023) Four.\n⁵ E (2024) Five.\n⁶ F (2020) Six.\n⁷ G (2021) Seven.\n⁸ H (2022) Eight.\n⁹ I (2023) Nine.\n¹⁰ J (2024) Ten."
	if got := Parse(allSupers, "policy"); len(got) != 10 || got[9].Label != "10" {
		t.Errorf("superscripts parsed %d entries, last=%+v", len(got), got)
	}
	folded := fold([]string{"well-known-", "method in 2024", "http://example.com/policy-", "doc and text"})
	if !strings.Contains(folded, "well-known- method") || !strings.Contains(folded, "http://example.com/policy-doc and text") {
		t.Errorf("unexpected fold: %q", folded)
	}
}

// The year printed after an ISBN is not part of it (F138).
func TestAnISBNLeavesTheYearAfterIt(t *testing.T) {
	for _, tc := range []struct {
		entry, isbn string
		year        int
	}{
		{"[1] D. Knuth. The Art of Computer Programming. Addison-Wesley. ISBN 0-201-89685-0 1998.", "0-201-89685-0", 1998},
		{"[1] D. Knuth. The Art of Computer Programming. Addison-Wesley. ISBN 0-201-89685-0 - 1998.", "0-201-89685-0", 1998},
		{"[1] D. Knuth. The Art of Computer Programming. Addison-Wesley. ISBN 978-0-201-89685-5 1998.", "978-0-201-89685-5", 1998},
		{"[1] D. Knuth. The Art of Computer Programming. Addison-Wesley, 1998. ISBN 0 201 89685 0.", "0 201 89685 0", 1998},
		{"[1] D. Knuth. The Art of Computer Programming. Addison-Wesley, 1997. ISBN 978-0-201-89685-1.", "", 1997},
	} {
		got := Parse(tc.entry, "p")
		if len(got) != 1 || got[0].ISBN != tc.isbn || got[0].Year != tc.year {
			t.Errorf("%q: %+v, want ISBN %q and year %d", tc.entry, got, tc.isbn, tc.year)
		}
	}
}
