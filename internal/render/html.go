// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package render

import (
	"fmt"
	"html"
	"strings"
)

// htmlStyle is the rendition's whole stylesheet: a readable column, and no
// colour, script or font a reader's browser would have to fetch.
const htmlStyle = `body{margin:0 auto;max-width:42rem;padding:2rem 1rem;font:1.05rem/1.6 Georgia,serif}` +
	`aside,blockquote{margin:1.5rem 0;padding:.25rem 1rem;border-left:3px solid #888}code{font-size:.9em}` +
	`table{border-collapse:collapse;width:100%;font-size:.95rem}th,td{text-align:left;vertical-align:top;padding:.4rem .75rem .4rem 0;border-bottom:1px solid #888}pre{overflow-x:auto}`

// writeHTML writes a standalone page. Every sentence that rests on claims is
// a span whose data-claim lists their IDs, so a reader or a tool can trace
// it to the ledger.
func writeHTML(a Article, meta Meta) ([]byte, error) {
	var b strings.Builder
	b.WriteString("<!DOCTYPE html>\n<html")
	if meta.Lang != "" {
		fmt.Fprintf(&b, ` lang="%s"`, html.EscapeString(meta.Lang))
	}
	b.WriteString(">\n<head>\n<meta charset=\"utf-8\">\n<meta name=\"viewport\" content=\"width=device-width, initial-scale=1\">\n<meta name=\"generator\" content=\"draft\">\n")
	for _, m := range [][2]string{{"author", meta.Author}, {"description", meta.Description}, {"keywords", strings.Join(meta.Keywords, ", ")}} {
		if m[1] != "" {
			fmt.Fprintf(&b, "<meta name=\"%s\" content=\"%s\">\n", m[0], html.EscapeString(m[1]))
		}
	}
	fmt.Fprintf(&b, "<title>%s</title>\n<style>%s</style>\n</head>\n<body>\n<article>\n", html.EscapeString(a.name()), htmlStyle)
	if a.Title != "" {
		fmt.Fprintf(&b, "<h1>%s</h1>\n", html.EscapeString(a.Title))
	}
	h := htmlWriter{b: &b, a: a}
	h.blocks(a.Blocks)
	b.WriteString("</article>\n</body>\n</html>\n")
	return []byte(b.String()), nil
}

type htmlWriter struct {
	b *strings.Builder
	a Article
}

func (h htmlWriter) blocks(blocks []Block) {
	for _, bl := range blocks {
		h.block(bl)
	}
}

func (h htmlWriter) block(bl Block) {
	switch bl.Kind {
	case Heading:
		fmt.Fprintf(h.b, "<h%d>", bl.Level)
		h.spans(bl.Spans)
		fmt.Fprintf(h.b, "</h%d>\n", bl.Level)
	case List:
		h.list(bl)
	case Quote:
		h.wrap("<blockquote>", "</blockquote>\n", bl.Children)
	case Lead:
		h.wrap(`<aside class="post-lead">`, "</aside>\n", bl.Children)
	case Table:
		h.table(bl)
	case CodeBlock:
		h.b.WriteString("<pre>")
		for _, l := range bl.Items {
			h.spans(l)
			h.b.WriteString("\n")
		}
		h.b.WriteString("</pre>\n")
	case Rule:
		h.b.WriteString("<hr>\n")
	default:
		h.b.WriteString("<p>")
		h.spans(bl.Spans)
		h.b.WriteString("</p>\n")
	}
}

func (h htmlWriter) wrap(open, end string, children []Block) {
	h.b.WriteString(open)
	h.blocks(children)
	h.b.WriteString(end)
}

// htmlSide is a cell's attribute for the side its column is set to.
var htmlSide = [...]string{Left: "", Center: ` style="text-align:center"`, Right: ` style="text-align:right"`}

func (h htmlWriter) table(bl Block) {
	h.b.WriteString("<table>\n<thead>\n")
	for i, row := range bl.Rows {
		open, end := "<td", "</td>"
		if i == 0 {
			open, end = `<th scope="col"`, "</th>"
		}
		h.b.WriteString("<tr>")
		for k, c := range row {
			h.b.WriteString(open + htmlSide[bl.Sides[k]] + ">")
			h.spans(c)
			h.b.WriteString(end)
		}
		h.b.WriteString("</tr>\n")
		if i == 0 {
			h.b.WriteString("</thead>\n<tbody>\n")
		}
	}
	h.b.WriteString("</tbody>\n</table>\n")
}

func (h htmlWriter) list(bl Block) {
	tag := "ul"
	if bl.Ordered {
		tag = "ol"
	}
	h.b.WriteString("<" + tag)
	if bl.Ordered && bl.Start != 1 {
		fmt.Fprintf(h.b, ` start="%d"`, bl.Start)
	}
	h.b.WriteString(">\n")
	for _, it := range bl.Items {
		h.b.WriteString("<li>")
		h.spans(it)
		h.b.WriteString("</li>\n")
	}
	h.b.WriteString("</" + tag + ">\n")
}

// spans writes a run of spans, opening a claim span where a claimed
// sentence starts and closing it where it ends.
func (h htmlWriter) spans(spans []Span) {
	open := -1
	for _, s := range spans {
		if s.Sentence != open {
			h.closeClaim(open)
			open = h.openClaim(s.Sentence)
		}
		h.span(s)
	}
	h.closeClaim(open)
}

// openClaim opens the span for sentence i when it rests on claims, and
// returns the sentence whose span is open, or -1.
func (h htmlWriter) openClaim(i int) int {
	ids := h.a.Claims(i)
	if i < 0 || len(ids) == 0 {
		return -1
	}
	fmt.Fprintf(h.b, `<span data-claim="%s" data-sentence="%d">`, html.EscapeString(strings.Join(ids, " ")), i)
	return i
}

func (h htmlWriter) closeClaim(open int) {
	if open >= 0 {
		h.b.WriteString("</span>")
	}
}

func (h htmlWriter) span(s Span) {
	if s.Text == lineBreak {
		h.b.WriteString("<br>\n")
		return
	}
	var end []string
	for _, t := range []struct {
		on   bool
		open string
	}{{s.Href != "", `a href="` + html.EscapeString(s.Href) + `"`}, {s.Style&Bold != 0, "strong"}, {s.Style&Italic != 0, "em"}, {s.Style&Code != 0, "code"}, {s.Style&Sub != 0, "sub"}, {s.Style&Sup != 0, "sup"}} {
		if t.on {
			h.b.WriteString("<" + t.open + ">")
			end = append([]string{"</" + strings.Fields(t.open)[0] + ">"}, end...)
		}
	}
	h.b.WriteString(html.EscapeString(s.Text))
	h.b.WriteString(strings.Join(end, ""))
}
