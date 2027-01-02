// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package render

import (
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/sebastienrousseau/draft/provenance"
)

// A finished digest printed "| Claim / Figure | Attributed Source |" with
// its pipes in every format (2505.20535, 2026-12-31).
func TestATableIsReadAsRowsOfCells(t *testing.T) {
	for body, want := range map[string]string{
		"| A | B |\n| :--- | ---: |\n| 1 | *2* |\n\nx":  "table:\n  |\"A\"|\"B\"\n  |\"1\"|\"2\"I\nparagraph: \"x\"\n",
		"A | B\n--|--\n1 | 2":                           "table:\n  |\"A\"|\"B\"\n  |\"1\"|\"2\"\n",
		"| A | B |\n|---|---|\n|| 2 |\n| 1 |\n":         "table:\n  |\"A\"|\"B\"\n  ||\"2\"\n  |\"1\"|\n",
		"| A |\n|---|\n| 1 | 2 |\nafter\n":              "table:\n  |\"A\"|\n  |\"1\"|\"2\"\nparagraph: \"after\"\n",
		"| A |\n|---|\n| 1 \\| 2 |\n":                   "table:\n  |\"A\"\n  |\"1 \"\"|\"\" 2\"\n",
		"| A | B |\nno dashes\n":                        "paragraph: \"| A | B |\" \" \" \"no dashes\"\n",
		"A line\n---\n":                                 "paragraph: \"A line\"\nrule:\n",
		"> | A | B |\n> |---|---|\n> | 1 | 2 |\n":       "quote:\n  table:\n    |\"A\"|\"B\"\n    |\"1\"|\"2\"\n",
		"| A | B |\n|---|---|\n":                        "table:\n  |\"A\"|\"B\"\n",
		"text\n```\n| a | b |\n|---|---|\n```\n| c | d": "paragraph: \"text\"\ncode:\n  - \"| a | b |\"C\n  - \"|---|---|\"C\nparagraph: \"| c | d\"\n",
	} {
		_, got, _ := strings.Cut(dump(Parse(body, nil)), "\n")
		if got != want {
			t.Errorf("%q\n got %q\nwant %q", body, got, want)
		}
	}
}

func TestAClaimInATableKeepsItsPlace(t *testing.T) {
	body := "| Claim |\n|---|\n| Sales rose 3%. |\n"
	at := strings.Index(body, "Sales")
	a := provenance.Attribution{Sentences: []provenance.Sentence{{Index: 2, Start: at, End: at + 14, Claims: []string{"c0123456789"}}}}
	for f, want := range map[Format]string{HTML: `<td><span data-claim="c0123456789" data-sentence="2">Sales rose 3%.</span></td>`, PDF: "(c0123456789_s2) << /D ["} {
		out, err := Render(f, body, a, Meta{})
		if err != nil || !strings.Contains(string(out), want) {
			t.Errorf("%s has no %q, %v", f, want, err)
		}
	}
}

func TestTablesAndCodeAreSetInEveryFormat(t *testing.T) {
	body := "# T\n\n| A | B |\n|---|---|\n| 1 | <2> |\n\n```go\nif a < b {\n\treturn\n}\n```\n"
	out, err := Render(HTML, body, provenance.Attribution{}, Meta{})
	want := "<table>\n<thead>\n<tr><th scope=\"col\">A</th><th scope=\"col\">B</th></tr>\n</thead>\n<tbody>\n<tr><td>1</td><td>&lt;2&gt;</td></tr>\n</tbody>\n</table>\n" +
		"<pre><code>if a &lt; b {</code>\n<code>\treturn</code>\n<code>}</code>\n</pre>\n"
	if err != nil || !strings.Contains(string(out), want) {
		t.Errorf("HTML: %v\n%s", err, out)
	}
	doc := docxText(t, body)
	for part, n := range map[string]int{"<w:tbl>": 1, "<w:tr>": 2, "<w:tblHeader/>": 1, "<w:tc>": 4, "<w:b/>": 2, "<w:gridCol/>": 2, "&lt;2&gt;": 1, "return": 1} {
		if got := strings.Count(doc, part); got != n {
			t.Errorf("DOCX has %d %s, want %d", got, part, n)
		}
	}
	page := strings.Join(pagesOf(t, body), "")
	if !strings.Contains(page, "if a < b {\n") || !strings.Contains(page, "     return\n") || strings.Contains(page, "|") {
		t.Errorf("PDF:\n%s", page)
	}
}

// A flowchart is read as its arrows, and any other drawing as it was written.
func TestAFlowchartIsReadAsSteps(t *testing.T) {
	for chart, want := range map[string]string{
		"flowchart LR\n    A[\"One: a\"] --> B[\"Two\"]\n    B -->|if so| C{Three}\n    B --> A;": "One: a → Two|Two → Three (if so)|Two → One: a",
		"graph TD\n%% note\nclassDef x fill:#fff\n\nA(One) -.-> B ==> C[Two<br/>three]":           "One → B|B → Two three",
		"flowchart LR\nsubgraph S\nA[One]\nA --- B\nend":                                          "One → B",
		"sequenceDiagram\nA->>B: hi":                                                              "",
		"flowchart LR\nA[One] ~~~ B":                                                              "",
		"flowchart LR\nA --> ":                                                                    "",
		"flowchart LR\nA[One]":                                                                    "",
		"":                                                                                        "",
	} {
		b := Parse("```mermaid\n"+chart+"\n```\n", nil).Blocks[0]
		var lines []string
		for _, it := range b.Items {
			lines = append(lines, plain(it))
		}
		got := strings.Join(lines, "|")
		if want == "" && (b.Kind != CodeBlock || strings.Join(lines, "\n") != chart) {
			t.Errorf("%q became %s: %q", chart, b.Kind, got)
		}
		if want != "" && (b.Kind != List || got != want) {
			t.Errorf("%q\n got %q\nwant %q", chart, got, want)
		}
	}
}

func TestAFenceEndsAtItsOwnLength(t *testing.T) {
	body := "````\n```\na\n````\nafter\n"
	if got, want := dump(Parse(body, nil)), "title=\"\"\ncode:\n  - \"```\"C\n  - \"a\"C\nparagraph: \"after\"\n"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestColumnsShareTheWidthOfThePage(t *testing.T) {
	for _, c := range []struct{ least, most, want []float64 }{
		{[]float64{10, 20}, []float64{10, 20}, []float64{45, 55}},
		{[]float64{10, 10}, []float64{10, 90}, []float64{10, 90}},
		{[]float64{10, 10}, []float64{50, 90}, []float64{10 + 80*40.0/120, 10 + 80*80.0/120}},
		{[]float64{80, 80}, []float64{90, 90}, []float64{50, 50}},
	} {
		got := shares(c.least, c.most, 100)
		if !slices.EqualFunc(got, c.want, func(a, b float64) bool { return math.Abs(a-b) < 1e-9 }) {
			t.Errorf("%v to %v share %v, want %v", c.least, c.most, got, c.want)
		}
	}
}

// Cells stay in their columns, and a row is as high as its highest cell.
func TestACellStaysInItsColumn(t *testing.T) {
	a := Parse("| A | B |\n|---|---|\n| "+strings.Repeat("many words ", 30)+" | "+strings.Repeat("some ", 40)+" |\n", nil)
	rows, err := setRows(compose(a, &elem{tag: "Document"}))
	if err != nil || len(rows) != 2 {
		t.Fatalf("%d rows, %v", len(rows), err)
	}
	cells := rows[1].para.cells
	if end := cells[0].x + cells[0].width + cellGap; math.Abs(end-cells[1].x) > 0.01 || math.Abs(cells[1].x+cells[1].width-(pageW-2*marginX)) > 0.01 {
		t.Errorf("columns at %.1f and %.1f", cells[0].x, cells[1].x)
	}
	high := 0
	for _, c := range cells {
		high = max(high, len(c.lines))
		for _, l := range c.lines {
			if lineWidth(l) > c.width+0.01 {
				t.Errorf("a line of %.1f in a column of %.1f", lineWidth(l), c.width)
			}
		}
	}
	if want := float64(high)*rows[1].para.line + 2*cellPad; high < 3 || rows[1].para.lead != want {
		t.Errorf("a row of %d lines is %.1f high, want %.1f", high, rows[1].para.lead, want)
	}
	if _, err := Render(PDF, "| A |\n|---|\n| \u0378 |\n", provenance.Attribution{}, Meta{}); err == nil {
		t.Error("a table with a character the fonts lack was written")
	}
}

// A table stays with its header, and one longer than a page goes over it.
func TestATableKeepsToItsPage(t *testing.T) {
	table := "| Head | B |\n|---|---|\n" + strings.Repeat("| Row | 2 |\n", 6)
	for lines := 20; lines < 50; lines += 3 {
		for _, page := range pagesOf(t, "# T\n\n"+strings.Repeat("line  \n", lines)+"end\n\n"+table) {
			if n := strings.Count(page, "Head") + strings.Count(page, "Row"); n != 0 && n != 7 {
				t.Fatalf("after %d lines the table is divided:\n%s", lines, page)
			}
		}
	}
	long := strings.Join(pagesOf(t, "| Head |\n|---|\n"+strings.Repeat("| Row |\n", 90)), "")
	if n := strings.Count(long, "Row"); n != 90 {
		t.Errorf("%d rows of 90", n)
	}
}

func TestALinksTitleIsNotInItsAddress(t *testing.T) {
	for text, want := range map[string]string{
		`[a](https://e.org/x "A title, 2026")`: "https://e.org/x",
		`[a](<https://e.org/y>)`:               "https://e.org/y",
	} {
		if got := Parse(text, nil).Blocks[0].Spans[0].Href; got != want {
			t.Errorf("%s leads to %q, want %q", text, got, want)
		}
	}
}

// A label is set apart from the list above it and stays with its own.
func TestALabelIsSetWithItsList(t *testing.T) {
	paras := compose(Parse("- a\n\n**Label**\n\n- b\n\n**Bold** text.\n\n- c\n\n**Last**\n", nil), &elem{tag: "Document"})
	var kept []bool
	for _, p := range paras {
		kept = append(kept, p.keep)
	}
	if want := []bool{false, true, false, false, false, false}; !slices.Equal(kept, want) || paras[1].before <= paras[3].before {
		t.Errorf("kept %v, want %v", kept, want)
	}
}
