// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package render

import (
	"fmt"
	"strings"
	"testing"

	"github.com/sebastienrousseau/draft/provenance"
)

// layoutOf says how each paragraph of body is set: its size, line and indent,
// the space around it, whether it stays with what follows, and its marker.
func layoutOf(body string) string {
	var b strings.Builder
	for _, p := range compose(Parse(body, nil), &elem{tag: "Document"}) {
		words := ""
		for _, a := range p.atoms {
			if a.broken {
				words += "/"
			}
			words += string(a.runes) + " "
		}
		fmt.Fprintf(&b, "%g/%g in %g, %g+%g", p.size, p.lead, p.indent, p.before, p.after)
		for _, f := range []struct {
			on   bool
			name string
		}{{p.color == grey, "grey"}, {p.bold, "bold"}, {p.keep, "keep"}, {p.rule, "rule"}, {p.cells != nil, "row"}} {
			if f.on {
				b.WriteString(" " + f.name)
			}
		}
		fmt.Fprintf(&b, ": %s%s\n", p.marker, strings.TrimSpace(words))
	}
	return b.String()
}

func TestEveryKindOfParagraphIsSetInItsPlace(t *testing.T) {
	body := "---\n\nCATEGORY\n\n# T\n\nOne  \nTwo\n\n---\n\n## A\n\n#### B\n\nText.\n\n---\n\n> \"Q.\"\n>\n> — Source\n\n**Label**\n\n- x\n- y\n\n3. c\n4. d\n\n```\na\tb\n c\n```\n\n---\n\n---\n"
	want := `9/13.5 in 0, 4+7 grey: CATEGORY
24/30 in 0, 0+10 bold keep: T
9/13.5 in 0, 4+7 grey: One /Two
15/18.75 in 0, 26+6 bold keep: A
12/15 in 0, 18+4 bold keep: B
10.5/15.75 in 0, 7+7: Text.
10.5/1 in 0, 12+12 rule: 
10.5/15.75 in 18, 7+7 keep: "Q."
9/13.5 in 18, 4+7 grey: — Source
10.5/15.75 in 0, 14+7 keep: Label
10.5/15.75 in 0, 4+4: •x
10.5/15.75 in 0, 4+4: •y
10.5/15.75 in 0, 4+4: 3.c
10.5/15.75 in 0, 4+4: 4.d
9/13.5 in 18, 10+10: /a    b / c
`
	if got := layoutOf(body); got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
	if got := layoutOf("# T\n\nText.\n"); !strings.HasPrefix(got, "24/30 in 0, 0+10 bold keep: T\n") {
		t.Errorf("a title that opens the article: %s", got)
	}
}

func TestOnlyTheFirstRowOfAWordTableIsItsHeader(t *testing.T) {
	doc, err := Render(DOCX, "# T\n\n| a | b |\n| - | - |\n| c | d |\n", provenance.Attribution{}, Meta{})
	if err != nil {
		t.Fatal(err)
	}
	rows := strings.Split(unzip(t, doc)["word/document.xml"], "<w:tr>")
	if len(rows) != 3 || strings.Count(rows[1], "<w:tblHeader/>") != 1 || strings.Count(rows[1], "<w:b/>") != 2 ||
		strings.Contains(rows[2], "<w:tblHeader/>") || strings.Contains(rows[2], "<w:b/>") {
		t.Errorf("%q", rows)
	}
}
