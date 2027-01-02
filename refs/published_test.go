// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package refs

import (
	"encoding/json"
	"os"
	"strconv"
	"strings"
	"testing"
	"unicode"
)

type publishedEntry struct {
	Title, Author, DOI, ArXiv string
	Year                      int
}

// letters is s in lower case without punctuation and accents: the markup and
// the page's text often disagree on both.
func letters(s string) string {
	return strings.Map(func(c rune) rune {
		if c = unicode.ToLower(c); c >= 'a' && c <= 'z' || unicode.IsDigit(c) {
			return c
		}
		return -1
	}, unaccented.Replace(s))
}

var unaccented = strings.NewReplacer("á", "a", "à", "a", "ä", "a", "â", "a", "ã", "a", "å", "a", "æ", "ae", "ç", "c", "č", "c", "ć", "c",
	"é", "e", "è", "e", "ë", "e", "ê", "e", "í", "i", "ì", "i", "ï", "i", "î", "i", "ı", "i", "ł", "l", "ñ", "n", "ń", "n",
	"ó", "o", "ò", "o", "ö", "o", "ô", "o", "õ", "o", "ø", "o", "ř", "r", "š", "s", "ś", "s", "ş", "s", "ß", "ss",
	"ú", "u", "ù", "u", "ü", "u", "û", "u", "ý", "y", "ž", "z", "ź", "z", "ﬁ", "fi", "ﬂ", "fl", "Ö", "o", "Ü", "u", "Ø", "o", "Ł", "l", "Š", "s", "É", "e")

// readAs is the entry of got that holds the most of want in its text, or the
// empty one: an entry that was lost counts against every field. raws is each
// entry's letters.
func readAs(got []Reference, raws []string, want publishedEntry) Reference {
	title := letters(want.Title)
	title = title[:min(60, len(title))]
	parts := map[string]int{title: 4, letters(want.DOI): 4, letters(want.Author): 1, strconv.Itoa(want.Year): 1}
	var best Reference
	most := 1 // a year and nothing else is any entry
	for i, r := range got {
		raw, n := raws[i], 0
		for part, worth := range parts {
			if part != "" && part != "0" && strings.Contains(raw, part) {
				n += worth
			}
		}
		if n > most {
			best, most = r, n
		}
	}
	return best
}

// TestPublishedListsAreRead reads the reference lists of 50 published papers
// in five styles, as pdftotext gives them, and compares each field with the
// publisher's own markup (plan item P1.19). draft's rules were fixed on these
// lists, so this holds what was reached and does not measure other papers.
func TestPublishedListsAreRead(t *testing.T) {
	raw, err := os.ReadFile("testdata/published/corpus.json")
	if err != nil {
		t.Fatal(err)
	}
	var corpus struct {
		Lists []struct {
			ID, Licence, URL, Text string
			Entries                []publishedEntry
		}
	}
	if err := json.Unmarshal(raw, &corpus); err != nil {
		t.Fatal(err)
	}
	if len(corpus.Lists) != 50 {
		t.Fatalf("%d lists, want 50", len(corpus.Lists))
	}
	right, all := map[string]int{}, map[string]int{}
	count := func(field, got, want string, same func(a, b string) bool) {
		if want == "" || want == "0" {
			return
		}
		all[field]++
		if same(letters(got), letters(want)) {
			right[field]++
		}
	}
	equal := func(a, b string) bool { return a == b }
	// "van der Berg" and "Berg" are one surname.
	surname := func(a, b string) bool { return a != "" && (strings.HasSuffix(a, b) || strings.HasSuffix(b, a)) }
	for _, l := range corpus.Lists {
		if l.Licence != "CC BY 4.0" || l.URL == "" {
			t.Errorf("%s: licence %q, address %q", l.ID, l.Licence, l.URL)
		}
		got := Parse(l.Text, l.ID)
		raws := make([]string, len(got))
		for i, r := range got {
			raws[i] = letters(r.Raw)
		}
		for _, want := range l.Entries {
			r := readAs(got, raws, want)
			count("title", r.Title, want.Title, equal)
			count("year", strconv.Itoa(r.Year), strconv.Itoa(want.Year), equal)
			count("DOI", r.DOI, want.DOI, equal)
			count("arXiv", strings.SplitN(r.ArXiv, "v", 2)[0], want.ArXiv, equal)
			count("author", r.FirstAuthor, want.Author, surname)
		}
	}
	for field, floor := range map[string]float64{"title": 0.95, "year": 0.95, "DOI": 0.95, "arXiv": 0.95, "author": 0.95} {
		rate := float64(right[field]) / float64(all[field])
		t.Logf("%s %d/%d = %.1f%%", field, right[field], all[field], 100*rate)
		if rate < floor {
			t.Errorf("%s: %.1f%% read right, want at least %.0f%%", field, 100*rate, 100*floor)
		}
	}
}
