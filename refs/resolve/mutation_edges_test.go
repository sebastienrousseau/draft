// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package resolve

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/sebastienrousseau/draft/refs"
)

func TestMatchingAtTheTitleAndYearBoundaries(t *testing.T) {
	title := "one two three four five six seven eight nine ten eleven twelve thirteen fourteen fifteen sixteen seventeen eighteen nineteen twenty"
	partial := strings.Join(strings.Fields(title)[:17], " ")
	work := Work{Title: title, DOI: "10.1/example", Year: 2025, Authors: []string{"Smith"}}
	for _, year := range []int{2024, 2025, 2026} {
		ref := refs.Reference{Raw: partial, FirstAuthor: "Smith", Year: year}
		if !Match(ref, work) {
			t.Errorf("85%% title and year %d rejected", year)
		}
	}
	if !Match(refs.Reference{Raw: partial, DOI: work.DOI}, work) {
		t.Error("85% title with identifier rejected")
	}
	if Match(refs.Reference{Raw: partial, FirstAuthor: "Smith", Year: 2023}, work) {
		t.Error("two-year mismatch accepted")
	}
	if got := titleShare(title, strings.Join(strings.Fields(title)[:16], " ")); got != 0.8 {
		t.Errorf("partial title share = %v", got)
	}
	if got := titleShare("abcdefghijklmnop", "prefixabcdefghijklmnopsuffix"); got != 1 {
		t.Errorf("16-byte squashed title = %v", got)
	}
	if got := titleShare("abcdefghijklmno", "prefixabcdefghijklmnosuffix"); got != 0 {
		t.Errorf("15-byte partial word matched = %v", got)
	}
	for _, ref := range []refs.Reference{{}, {FirstAuthor: "Smith"}} {
		if firstAuthorMatches(ref, Work{Authors: []string{""}}) {
			t.Errorf("empty author matched: %+v", ref)
		}
	}
	if firstPage("-12") != "-12" {
		t.Error("leading hyphen was treated as a page range")
	}
}

func TestClosenessAtItsBoundaries(t *testing.T) {
	twenty := "one two three four five six seven eight nine ten eleven twelve thirteen fourteen fifteen sixteen seventeen eighteen nineteen twenty"
	seventeen := strings.Join(strings.Fields(twenty)[:17], " ")
	pair := []string{"Smith", "Kane"}
	for _, c := range []struct {
		name, raw string
		work      Work
		want      bool
	}{
		{"a 16-letter title", "Smith abcdefgh ijklmnop", Work{Title: "abcdefgh ijklmnop", Authors: pair}, true},
		{"a 15-letter title", "Smith abcdefgh ijklmno", Work{Title: "abcdefgh ijklmno", Authors: pair}, false},
		{"85% of the title, one author of two", "Smith " + seventeen, Work{Title: twenty, Authors: pair}, true},
		{"60% of the title, both authors, a year apart", "Smith Kane coastal tides pressure", Work{Title: "coastal tides pressure sensors measured", Authors: pair, Year: 2020}, true},
		{"60% of the title, both authors, two years apart", "Smith Kane coastal tides pressure", Work{Title: "coastal tides pressure sensors measured", Authors: pair, Year: 2021}, false},
		{"60% of the title, the only author", "Smith coastal tides pressure", Work{Title: "coastal tides pressure sensors measured", Authors: pair[:1], Year: 2019}, false},
	} {
		if got := isClose(refs.Reference{Raw: c.raw, Year: 2019}, c.work); got != c.want {
			t.Errorf("%s: close = %v", c.name, got)
		}
	}
	same := []Work{{Title: "abcdefgh ijklmnop", Authors: pair, DOI: "10.1/first"}, {Title: "abcdefgh ijklmnop", Authors: pair, DOI: "10.1/second"}}
	if got := Closest(refs.Reference{Raw: "Smith abcdefgh ijklmnop"}, same); got != &same[0] {
		t.Errorf("of two records as close, the later was taken: %+v", got)
	}
	if laterVersion(refs.Reference{Year: 2020}, Work{ArXiv: "2001.00001", Year: 2020}) {
		t.Error("a preprint of the entry's own year was taken for an earlier version")
	}
	if !names([]string{"by", "kane"}, []string{"kane"}) {
		t.Error("a name that ends the entry was not found")
	}
}

func TestSourceRecordsAtEmptyAndExactBoundaries(t *testing.T) {
	if clip("four", 4) != "four" {
		t.Error("exact-length query changed")
	}
	var item crossrefItem
	item.Issued.DateParts = [][]int{{}}
	if got := item.work(); got.Year != 0 {
		t.Fatalf("empty date = %+v", got)
	}
	works, err := arxivWorks([]byte(`<feed><entry><id>https://arxiv.org/abs/1234.5678</id><published>2025</published><author><name> </name></author></entry></feed>`))
	if err != nil || len(works) != 1 || works[0].Year != 2025 || len(works[0].Authors) != 0 {
		t.Fatalf("arxiv boundaries = %+v,%v", works, err)
	}
	for _, input := range []string{"0", "9", "19", "2025"} {
		if atoiPrefix(input) != map[string]int{"0": 0, "9": 9, "19": 19, "2025": 2025}[input] {
			t.Errorf("decimal prefix %q", input)
		}
	}
}

func TestFetcherUsesExactlyItsRetryBudget(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()
	waits := 0
	f := fetcher(nil)
	f.sleep = func(context.Context, time.Duration) error { waits++; return nil }
	if _, err := f.Get(context.Background(), srv.URL); err == nil {
		t.Fatal("server error accepted")
	}
	if hits.Load() != 3 || waits != 2 {
		t.Fatalf("hits=%d waits=%d, want 3 and 2", hits.Load(), waits)
	}
}

func TestRetryHeaderAndResponsePolicy(t *testing.T) {
	if retryAfter("0") != 0 {
		t.Error("zero retry header changed")
	}
	if backoff(0, time.Nanosecond) != time.Nanosecond {
		t.Error("small requested delay ignored")
	}
	for _, status := range []int{499, 500} {
		req, _ := http.NewRequest(http.MethodGet, "https://example.org", nil)
		resp := &http.Response{StatusCode: status, Status: fmt.Sprint(status), Request: req, Header: http.Header{}}
		_, retry, err := readResponse(resp, 100)
		if err == nil || retry.allowed != (status == 500) {
			t.Fatalf("status %d retry=%+v error=%v", status, retry, err)
		}
	}
}

func TestClipPreservesAnUntruncatedQuery(t *testing.T) {
	input := string([]byte{'a', 0x80})
	if got := clip(input, len(input)); got != input {
		t.Errorf("untruncated query changed: %q", got)
	}
}

func TestInvertedTextOrdersDuplicatePositionsConsistently(t *testing.T) {
	for range 20 {
		if got := invertedText(map[string][]int{"b": {0}, "a": {0}, "c": {1}}); got != "a b c" {
			t.Fatalf("duplicate positions = %q", got)
		}
	}
}
