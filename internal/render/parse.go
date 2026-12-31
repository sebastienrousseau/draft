// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package render

import (
	"regexp"
	"strconv"
	"strings"
)

// line is one line of the body without its newline, and where it starts.
// A quote's lines are its children's lines with the marker cut off, so
// offsets stay offsets into the body however deep the nesting.
type line struct {
	text string
	off  int
}

func splitLines(s string, base int) []line {
	var out []line
	for _, l := range strings.SplitAfter(s, "\n") {
		if l != "" {
			out = append(out, line{strings.TrimSuffix(l, "\n"), base})
		}
		base += len(l)
	}
	return out
}

var (
	headingPat = regexp.MustCompile(`^(#{1,6})[ \t]+`)
	listPat    = regexp.MustCompile(`^ {0,3}([-*+]|\d{1,9}[.)])[ \t]+`)
	rulePat    = regexp.MustCompile(`^ {0,3}([-*_])([ \t]*([-*_])){2,}[ \t]*$`)
)

// parseBlocks reads lines into blocks. Each reader takes the lines it
// recognises and returns how many it used.
func parseBlocks(lines []line) []Block {
	var out []Block
	for i := 0; i < len(lines); {
		t := strings.TrimSpace(lines[i].text)
		switch {
		case t == "":
			i++
		case strings.HasPrefix(t, "<!--"):
			i += skipComment(lines[i:])
		case strings.HasPrefix(t, "<aside"):
			n := closingLine(lines[i:], "</aside>")
			out = append(out, parseLead(lines[i:i+n]))
			i += n
		default:
			b, n := parseOne(lines[i:])
			out = append(out, b)
			i += n
		}
	}
	return out
}

// parseOne reads the block that starts at lines[0], which is not blank.
func parseOne(lines []line) (Block, int) {
	l := lines[0]
	if m := headingPat.FindStringSubmatchIndex(l.text); m != nil {
		text := strings.TrimRight(l.text[m[1]:], " \t#")
		return Block{Kind: Heading, Level: m[3] - m[2], Spans: inline(text, l.off+m[1])}, 1
	}
	if rulePat.MatchString(l.text) {
		return Block{Kind: Rule}, 1
	}
	if strings.HasPrefix(strings.TrimLeft(l.text, " "), ">") {
		return parseQuote(lines)
	}
	if listPat.MatchString(l.text) {
		return parseList(lines)
	}
	if fence.MatchString(l.text) {
		return parseFence(lines)
	}
	if startsTable(lines) {
		return parseTable(lines)
	}
	n := 1
	for n < len(lines) && continues(lines[n].text) {
		n++
	}
	return Block{Kind: Paragraph, Spans: joinLines(lines[:n])}, n
}

// continues reports whether a line carries on the paragraph above it.
func continues(s string) bool {
	t := strings.TrimSpace(s)
	return t != "" && !strings.HasPrefix(t, ">") && !strings.HasPrefix(t, "<!--") &&
		!strings.HasPrefix(t, "<aside") && !headingPat.MatchString(s) &&
		!listPat.MatchString(s) && !rulePat.MatchString(s) && !fence.MatchString(s)
}

// lineBreak is the text of the span between two lines that Markdown keeps
// apart; no other span holds a newline.
const lineBreak = "\n"

// joinLines reads the inline text of lines, with a space where each line
// break was, as a browser would show it, or a line break where the line
// above ends in two spaces.
func joinLines(lines []line) []Span {
	var out []Span
	for i, l := range lines {
		if i > 0 {
			between := " "
			if strings.HasSuffix(lines[i-1].text, "  ") {
				between = lineBreak
			}
			out = append(out, Span{Text: between, start: l.off - 1})
		}
		lead := len(l.text) - len(strings.TrimLeft(l.text, " \t"))
		out = append(out, inline(strings.TrimRight(l.text[lead:], " \t"), l.off+lead)...)
	}
	return out
}

// parseQuote reads consecutive quoted lines, without their markers, as the
// quote's own blocks.
func parseQuote(lines []line) (Block, int) {
	var inner []line
	n := 0
	for ; n < len(lines); n++ {
		t := strings.TrimLeft(lines[n].text, " ")
		if !strings.HasPrefix(t, ">") {
			break
		}
		cut := len(lines[n].text) - len(t) + 1
		if strings.HasPrefix(t, "> ") {
			cut++
		}
		inner = append(inner, line{lines[n].text[cut:], lines[n].off + cut})
	}
	return Block{Kind: Quote, Children: parseBlocks(inner)}, n
}

// parseList reads list items: a marker line and the indented lines that
// carry it on. A blank line ends the list unless another item follows, and
// so does a marker of the other kind, a number after bullets or the reverse.
func parseList(lines []line) (Block, int) {
	b := Block{Kind: List, Ordered: numbers(lines[0].text)}
	if b.Ordered {
		b.Start, _ = strconv.Atoi(strings.TrimRight(strings.TrimSpace(listPat.FindString(lines[0].text)), ".)"))
	}
	more := func(s string) bool { return listPat.MatchString(s) && numbers(s) == b.Ordered }
	n := 0
	for n < len(lines) {
		if more(lines[n].text) {
			var item []Span
			item, n = listItem(lines, n)
			b.Items = append(b.Items, item)
			continue
		}
		if strings.TrimSpace(lines[n].text) != "" || n+1 == len(lines) || !more(lines[n+1].text) {
			break
		}
		n++
	}
	return b, n
}

// numbers reports whether the marker of an item is a number.
func numbers(item string) bool {
	return !strings.ContainsAny(strings.TrimSpace(item)[:1], "-*+")
}

// listItem reads the item whose marker is on lines[n], with the indented
// lines that carry it on, and returns where the next line starts.
func listItem(lines []line, n int) ([]Span, int) {
	m := listPat.FindStringIndex(lines[n].text)
	item := []line{{lines[n].text[m[1]:], lines[n].off + m[1]}}
	for n++; n < len(lines) && carriesOn(lines[n].text); n++ {
		item = append(item, lines[n])
	}
	return joinLines(item), n
}

// carriesOn reports whether a line continues the list item above it.
func carriesOn(s string) bool {
	return strings.HasPrefix(s, " ") && strings.TrimSpace(s) != "" && !listPat.MatchString(s)
}

// skipComment is how many lines an HTML comment takes.
func skipComment(lines []line) int {
	return closingLine(lines, "-->")
}

// closingLine is how many lines it takes to reach one holding end, or all
// of them when none does.
func closingLine(lines []line, end string) int {
	for i, l := range lines {
		if strings.Contains(l.text, end) {
			return i + 1
		}
	}
	return len(lines)
}
