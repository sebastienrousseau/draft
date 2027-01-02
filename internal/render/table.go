// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package render

import (
	"regexp"
	"slices"
	"strings"
)

// Tables, code and diagrams. All three were printed as the characters of
// their Markdown until 0.0.64, pipes and backticks included.

var (
	tableRule = regexp.MustCompile(`^[ \t]*\|?[ \t]*:?-+:?[ \t]*(?:\|[ \t]*:?-+:?[ \t]*)*\|?[ \t]*$`)
	fence     = regexp.MustCompile("^ {0,3}(```+)[ \t]*([^` \t]*)[^`]*$")
)

// startsTable reports a header row with the row of dashes under it.
func startsTable(lines []line) bool {
	return len(lines) > 1 && strings.Contains(lines[0].text, "|") && strings.Contains(lines[1].text, "|") && tableRule.MatchString(lines[1].text)
}

// parseTable reads a table: its header, and each line with a pipe in it
// after the dashes. Every row gets as many cells as the longest has.
func parseTable(lines []line) (Block, int) {
	b := Block{Kind: Table, Rows: [][][]Span{cells(lines[0])}}
	n := 2
	for ; n < len(lines) && strings.Contains(lines[n].text, "|"); n++ {
		b.Rows = append(b.Rows, cells(lines[n]))
	}
	columns := 0
	b.Sides = sides(lines[1].text)
	for _, r := range b.Rows {
		columns = max(columns, len(r))
	}
	for i := range b.Rows {
		b.Rows[i] = append(b.Rows[i], make([][]Span, columns-len(b.Rows[i]))...)
	}
	b.Sides = append(b.Sides, make([]Side, max(0, columns-len(b.Sides)))...)
	return b, n
}

// sides reads the row of dashes: "---:" sets a column to the right, ":---:"
// in the middle.
func sides(rule string) []Side {
	var out []Side
	for _, c := range strings.Split(strings.Trim(rule, " \t|"), "|") {
		c = strings.TrimSpace(c)
		switch {
		case !strings.HasSuffix(c, ":"):
			out = append(out, Left)
		case strings.HasPrefix(c, ":"):
			out = append(out, Center)
		default:
			out = append(out, Right)
		}
	}
	return out
}

// cells splits a row at its pipes, except one that is escaped.
func cells(l line) [][]Span {
	text := strings.TrimRight(l.text, " \t")
	from := afterPipe(text)
	var out [][]Span
	for i := from; i < len(text); i++ {
		if text[i] == '|' && (i == 0 || text[i-1] != '\\') {
			out = append(out, cellText(l, from, i))
			from = i + 1
		}
	}
	if strings.TrimSpace(text[from:]) != "" { // no pipe closes the row
		out = append(out, cellText(l, from, len(text)))
	}
	return out
}

// afterPipe is where the first cell begins: after the pipe that opens the
// row, if one does.
func afterPipe(text string) int {
	if lead := strings.TrimLeft(text, " \t"); strings.HasPrefix(lead, "|") {
		return len(text) - len(lead) + 1
	}
	return 0
}

func cellText(l line, from, to int) []Span {
	return joinLines([]line{{l.text[from:to], l.off + from}})
}

// parseFence reads the lines between two fences as code, or as the steps of
// a flowchart, which a reader can follow without its drawing.
func parseFence(lines []line) (Block, int) {
	m := fence.FindStringSubmatch(lines[0].text)
	n := 1
	for n < len(lines) && !closesFence(lines[n].text, m[1]) {
		n++
	}
	inside := lines[1:n]
	n = min(n+1, len(lines))
	if m[2] == "mermaid" {
		if f := parseFlow(inside); f != nil && len(f.Arrows) > 0 {
			return Block{Kind: List, Items: f.steps(), Flow: f}, n
		}
	}
	b := Block{Kind: CodeBlock}
	for _, l := range inside {
		b.Items = append(b.Items, []Span{{Text: l.text, Style: Code, start: l.off, verbatim: true}})
	}
	return b, n
}

func closesFence(s, open string) bool {
	t := strings.TrimSpace(s)
	return strings.HasPrefix(t, open) && strings.Trim(t, "`") == ""
}

var (
	flowHead  = regexp.MustCompile(`^(?:flowchart|graph)\b`)
	flowStyle = regexp.MustCompile(`^(?:%%|classDef |class |style |linkStyle |direction |subgraph\b|end$)`)
	flowNode  = regexp.MustCompile(`^([\p{L}\p{N}_]+)[ \t]*(?:[\[({]+[ \t]*(?:"([^"]*)"|([^"\])}]*))[ \t]*[\])}]+)?[ \t]*`)
	flowArrow = regexp.MustCompile(`^(?:-->|---|-\.->|==>)[ \t]*(?:\|"?([^|"]*)"?\|[ \t]*)?`)
)

// parseFlow reads a flowchart, or returns nil when a line of it is of
// another kind.
func parseFlow(lines []line) *Flow {
	names := map[string]string{}
	var ids []string
	var steps [][3]string
	for i, l := range lines {
		t := strings.TrimRight(strings.TrimSpace(l.text), "; \t")
		if i == 0 && !flowHead.MatchString(t) {
			return nil
		}
		if i == 0 || t == "" || flowStyle.MatchString(t) {
			continue
		}
		found, ok := flowLine(t, names)
		if !ok {
			return nil
		}
		steps = append(steps, found...)
	}
	f := &Flow{}
	place := func(id string) int {
		if !slices.Contains(ids, id) {
			ids = append(ids, id)
			f.Nodes = append(f.Nodes, names[id])
		}
		return slices.Index(ids, id)
	}
	for _, s := range steps {
		f.Arrows = append(f.Arrows, Arrow{From: place(s[0]), To: place(s[2]), Label: s[1]})
	}
	return f
}

// steps is f as one line for each of its arrows, "from → to", in the
// chart's order.
func (f *Flow) steps() (out [][]Span) {
	for _, a := range f.Arrows {
		text := f.Nodes[a.From] + " → " + f.Nodes[a.To]
		if a.Label != "" {
			text += " (" + a.Label + ")"
		}
		out = append(out, []Span{{Text: text, start: -1}})
	}
	return out
}

// flowLine reads "A[one] -->|why| B[two] --> C": the arrows as from, label
// and to, and into names what each node says.
func flowLine(t string, names map[string]string) (steps [][3]string, ok bool) {
	from, label := "", ""
	for {
		node := flowNode.FindStringSubmatch(t)
		if node == nil {
			return nil, false
		}
		if says := strings.TrimSpace(node[2] + node[3]); says != "" {
			names[node[1]] = strings.ReplaceAll(says, "<br/>", " ")
		} else if names[node[1]] == "" {
			names[node[1]] = node[1]
		}
		if from != "" {
			steps = append(steps, [3]string{from, label, node[1]})
		}
		t = t[len(node[0]):]
		if t == "" {
			return steps, true
		}
		arrow := flowArrow.FindStringSubmatch(t)
		if arrow == nil {
			return nil, false
		}
		from, label, t = node[1], strings.TrimSpace(arrow[1]), t[len(arrow[0]):]
	}
}
