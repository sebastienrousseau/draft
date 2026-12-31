// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package render

import (
	"regexp"
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"
)

// alnum is the letters and digits of s, in order.
func alnum(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return r
		}
		return -1
	}, s)
}

func modelText(a Article) string {
	var b strings.Builder
	b.WriteString(a.Title)
	var walk func([]Block)
	walk = func(blocks []Block) {
		for _, bl := range blocks {
			b.WriteString(plain(bl.Spans))
			for _, it := range bl.Items {
				b.WriteString(plain(it))
			}
			for _, row := range bl.Rows {
				for _, c := range row {
					b.WriteString(plain(c))
				}
			}
			walk(bl.Children)
		}
	}
	walk(a.Blocks)
	return b.String()
}

// listNumber matches what could be an ordered item's number, which the
// model keeps as the list's Start rather than as text; input with one is
// left to the table tests. So is a fence, whose language is not text.
var listNumber = regexp.MustCompile(`\d[.)]`)

// The model drops markup, never words. Outside links (whose destination
// moves to Href), the lead and comments (which are rebuilt or skipped),
// every letter and digit of the Markdown is in the model, in order, and
// the model never invents one.
func FuzzParseKeepsEveryWord(f *testing.F) {
	for _, seed := range []string{article, "# T\n\n**a *b* c** `d` _e_ \\* f\n", "> - x\n>\n> 1. y\n", "* * *\n- a\n\n- b\n  c\n", "``a``b`", "#\n", "| a | *b* |\n|--|--|\n| c \\| d ||\n| e | f | g |\n"} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, body string) {
		if !utf8.ValidString(body) {
			return // renderers refuse it before parsing (Render)
		}
		a := Parse(body, nil)
		if strings.ContainsAny(body, "[<") || strings.Contains(body, "```") || listNumber.MatchString(body) {
			return
		}
		got, want := alnum(modelText(a)), alnum(body)
		if got != want {
			t.Errorf("letters changed:\n got %q\nwant %q", got, want)
		}
	})
}
