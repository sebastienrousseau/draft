// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pdf

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// fakeDoclingJSON is fakeDocling that also writes the given JSON document,
// as the real CLI does when asked for --to json.
func fakeDoclingJSON(t *testing.T, md, doc string) string {
	t.Helper()
	calls := fakeDocling(t, md)
	if err := os.WriteFile(filepath.Join(filepath.Dir(calls), "doc.json"), []byte(doc), 0o600); err != nil {
		t.Fatal(err)
	}
	return calls
}

func readTestdata(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// The recorded Docling output for three-pages.pdf: one sentence on each of
// pages 1 and 2, and one that starts on page 3 and runs onto page 4. Its
// Markdown carries no page breaks; its JSON says where each item sits.
func TestDoclingSectionsKnowTheirPages(t *testing.T) {
	calls := fakeDoclingJSON(t, readTestdata(t, "three-pages.docling.md"), readTestdata(t, "three-pages.docling.json"))
	text, err := ExtractWith(context.Background(), "three-pages.pdf", ReaderDocling)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(strings.Join(doclingCalls(t, calls), "\n"), "--to json") {
		t.Error("docling was not asked for its JSON document")
	}
	pages := strings.Split(text, "\f")
	if len(pages) != 3 {
		t.Fatalf("want three pages (the fourth starts mid-sentence), got %d: %q", len(pages), text)
	}
	for i, want := range []string{"first page", "second page", "random seeds"} {
		if !strings.Contains(pages[i], want) {
			t.Errorf("page %d = %q, want it to hold %q", i+1, pages[i], want)
		}
	}
	doc := SplitDocument("three-pages.pdf", text)
	if len(doc.Sections) == 0 || doc.Sections[0].FirstPage != 1 {
		t.Fatalf("sections = %+v, want the first to start on page 1", doc.Sections)
	}
}

func TestMarkdownIsSplitAtItsPages(t *testing.T) {
	md := "# The Title Line\n\nAlpha text here.\n\nBeta text here.\n\n| a | b |\n\nGamma longer snake\\_case text."
	cases := []struct {
		name   string
		starts []pageStart
		want   string
	}{
		{"no starts", nil, md},
		{"one break", []pageStart{{1, "Alpha text here."}, {2, "Beta text here."}},
			"# The Title Line\n\nAlpha text here.\n\n\fBeta text here.\n\n| a | b |\n\nGamma longer snake\\_case text."},
		{"a skipped page keeps the numbering absolute", []pageStart{{1, "The Title Line"}, {3, "Beta text here."}},
			"# The Title Line\n\nAlpha text here.\n\n\f\fBeta text here.\n\n| a | b |\n\nGamma longer snake\\_case text."},
		{"a heading breaks before its marker", []pageStart{{2, "The Title Line"}},
			"\f# The Title Line\n\nAlpha text here.\n\nBeta text here.\n\n| a | b |\n\nGamma longer snake\\_case text."},
		{"escaped text is matched up to the escape", []pageStart{{2, "Gamma longer snake_case text."}},
			"# The Title Line\n\nAlpha text here.\n\nBeta text here.\n\n| a | b |\n\n\fGamma longer snake\\_case text."},
		{"text not found adds no break", []pageStart{{2, "Not in the Markdown."}}, md},
		{"a probe too short to trust adds no break", []pageStart{{2, "_a"}}, md},
		{"an earlier page is ignored", []pageStart{{2, "Beta text here."}, {1, "Gamma longer snake"}},
			"# The Title Line\n\nAlpha text here.\n\n\fBeta text here.\n\n| a | b |\n\nGamma longer snake\\_case text."},
		{"a later item is searched after the last break", []pageStart{{2, "Beta text here."}, {3, "Alpha text here."}},
			"# The Title Line\n\nAlpha text here.\n\n\fBeta text here.\n\n| a | b |\n\nGamma longer snake\\_case text."},
	}
	for _, c := range cases {
		if got := paginateMarkdown(md, c.starts); got != c.want {
			t.Errorf("%s:\n got %q\nwant %q", c.name, got, c.want)
		}
	}
}

func TestDoclingPageStartsFollowReadingOrder(t *testing.T) {
	doc := `{
	  "body": {"children": [{"$ref": "#/groups/0"}, {"$ref": "#/tables/0"}, {"$ref": "#/texts/2"}, {"$ref": "#/nowhere/9"}, {"$ref": "#/texts/7"}]},
	  "groups": [{"children": [{"$ref": "#/texts/1"}, {"$ref": "#/texts/0"}, {"$ref": "#/groups/0"}]}],
	  "texts": [
	    {"text": "zero", "prov": [{"page_no": 1}]},
	    {"text": "one", "prov": [{"page_no": 1}], "children": [{"$ref": "#/texts/1"}]},
	    {"text": "two", "prov": [{"page_no": 3}, {"page_no": 4}]},
	    {"text": "caption", "prov": [{"page_no": 2}]}
	  ],
	  "tables": [{"children": [{"$ref": "#/texts/3"}], "prov": [{"page_no": 2}]}]
	}`
	starts, err := doclingPageStarts([]byte(doc))
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, s := range starts {
		got = append(got, s.text)
	}
	// A group's children in order, an item met twice (here through a cycle)
	// walked once, a table's caption under it, an unknown or out-of-range
	// reference skipped.
	if want := "one zero caption two"; strings.Join(got, " ") != want {
		t.Errorf("reading order = %q, want %q", strings.Join(got, " "), want)
	}
	if starts[3].page != 3 {
		t.Errorf("an item spanning pages 3 and 4 starts on %d, want 3", starts[3].page)
	}
	if _, err := doclingPageStarts([]byte("{")); err == nil {
		t.Error("malformed JSON was accepted")
	}
}

// Pages are worth having, not worth failing for: a Docling that writes no
// JSON, or JSON that does not parse, still yields its Markdown.
func TestDoclingWithoutUsableJSONGivesUnpagedText(t *testing.T) {
	for name, doc := range map[string]string{"no JSON": "", "bad JSON": "{"} {
		var err error
		if doc == "" {
			fakeDocling(t, "Body text with a value of 0.82.")
		} else {
			fakeDoclingJSON(t, "Body text with a value of 0.82.", doc)
		}
		text, err := ExtractWith(context.Background(), "paper.pdf", ReaderDocling)
		if err != nil || text != "Body text with a value of 0.82." {
			t.Errorf("%s: got %q, %v", name, text, err)
		}
	}
}

// Pagination only ever inserts form feeds: the text itself is untouched.
func FuzzPaginateMarkdown(f *testing.F) {
	f.Add("# Title\n\nAlpha text.\n\nBeta text.", "Beta text.", 2, "Alpha text.", 3)
	f.Fuzz(func(t *testing.T, md, a string, pa int, b string, pb int) {
		md = strings.ReplaceAll(md, "\f", "")
		pa, pb = pa%50, pb%50
		out := paginateMarkdown(md, []pageStart{{pa, a}, {pb, b}})
		if strings.ReplaceAll(out, "\f", "") != md {
			t.Fatalf("text changed: %q -> %q", md, out)
		}
		if n := strings.Count(out, "\f"); n > max(pa, pb, 1)-1 {
			t.Fatalf("%d form feeds for pages up to %d", n, max(pa, pb))
		}
	})
}

// Docling's Markdown leaves out running headers and footers, which repeat
// on every page, often as the title. A header found at the title would put
// every later break there; furniture is never sought.
func TestDoclingPageStartsSkipFurniture(t *testing.T) {
	doc := `{
	  "body": {"children": [{"$ref": "#/texts/0"}, {"$ref": "#/texts/1"}, {"$ref": "#/texts/2"}, {"$ref": "#/texts/3"}, {"$ref": "#/texts/4"}]},
	  "texts": [
	    {"label": "section_header", "text": "A Gateway Architecture", "prov": [{"page_no": 1}]},
	    {"label": "text", "text": "Body of the first page.", "prov": [{"page_no": 1}]},
	    {"label": "page_header", "text": "A Gateway Architecture", "prov": [{"page_no": 2}]},
	    {"label": "text", "text": "Body of the second page.", "prov": [{"page_no": 2}]},
	    {"label": "page_footer", "text": "Page 2 of 9", "prov": [{"page_no": 2}]}
	  ]
	}`
	starts, err := doclingPageStarts([]byte(doc))
	if err != nil {
		t.Fatal(err)
	}
	md := "## A Gateway Architecture\n\nBody of the first page.\n\nBody of the second page."
	want := "## A Gateway Architecture\n\nBody of the first page.\n\n\fBody of the second page."
	if got := paginateMarkdown(md, starts); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

// A figure's own text, a diagram's labels, is not in the Markdown, which
// shows the figure as nothing; only its caption is. And a label too short to
// be told apart ("Gateway") would match wherever the word next occurs.
func TestDoclingPageStartsSkipFigureText(t *testing.T) {
	doc := `{
	  "body": {"children": [{"$ref": "#/texts/0"}, {"$ref": "#/pictures/0"}, {"$ref": "#/texts/3"}]},
	  "texts": [
	    {"label": "text", "text": "Body of the first page.", "prov": [{"page_no": 1}]},
	    {"label": "text", "text": "Gateway label", "prov": [{"page_no": 2}]},
	    {"label": "caption", "text": "Figure 1: The gateway.", "prov": [{"page_no": 2}]},
	    {"label": "text", "text": "Body of the second page.", "prov": [{"page_no": 2}]}
	  ],
	  "pictures": [{"label": "picture", "children": [{"$ref": "#/texts/1"}, {"$ref": "#/texts/2"}], "prov": [{"page_no": 2}]}]
	}`
	starts, err := doclingPageStarts([]byte(doc))
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, s := range starts {
		got = append(got, s.text)
	}
	if want := "Body of the first page.|Figure 1: The gateway.|Body of the second page."; strings.Join(got, "|") != want {
		t.Errorf("starts = %q, want %q", strings.Join(got, "|"), want)
	}
	md := "Body of the first page. The Gateway label is mentioned here.\n\nFigure 1: The gateway.\n\nBody of the second page."
	if got := paginateMarkdown(md, []pageStart{{2, "Gateway"}, {2, "Figure 1: The gateway."}}); got != "Body of the first page. The Gateway label is mentioned here.\n\n\fFigure 1: The gateway.\n\nBody of the second page." {
		t.Errorf("a short probe moved the break: %q", got)
	}
}
