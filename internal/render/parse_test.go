// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package render

import (
	"fmt"
	"strings"
	"testing"

	"github.com/sebastienrousseau/draft/provenance"
)

// article is the shape every skeleton produces: title, thesis, the lead
// aside, the Executive Summary quote, sections and numbered references.
const article = `# The Result That Holds

**A single number tells the story.**

<!-- lead-start -->
<aside class="post-lead" aria-label="Article summary">
<p class="post-lead-tldr"><strong>TL;DR.</strong> A grounded look.</p>
<ul class="post-lead-takeaways">
  <li><strong>Score.</strong> 0.82 on the test set.</li>
</ul>
</aside>
<!-- lead-end -->

> **Executive Summary**
>
> - The system reached 0.82 on the test set.

## What the result shows

The system reached 0.82 on the test set [1]. It held *across* runs,
as ` + "`seed=3`" + ` shows.

3. First point.
4. Second point
   carried on.

### Detail

See <https://example.org/a> and [the paper](https://doi.org/10.1/x).

## References

1. Lu, Chen (2024). Title. *Venue*. <https://doi.org/10.1/x>
`

// dump flattens a model so a test can compare it as text.
func dump(a Article) string {
	var b strings.Builder
	fmt.Fprintf(&b, "title=%q\n", a.Title)
	dumpBlocks(&b, a.Blocks, "")
	return b.String()
}

func dumpBlocks(b *strings.Builder, blocks []Block, indent string) {
	for _, bl := range blocks {
		fmt.Fprintf(b, "%s%s", indent, bl.Kind)
		if bl.Level > 0 {
			fmt.Fprintf(b, "%d", bl.Level)
		}
		if bl.Ordered {
			fmt.Fprintf(b, " ordered from %d", bl.Start)
		}
		b.WriteString(":")
		for _, s := range bl.Spans {
			b.WriteString(" " + dumpSpan(s))
		}
		b.WriteString("\n")
		for _, it := range bl.Items {
			b.WriteString(indent + "  -")
			for _, s := range it {
				b.WriteString(" " + dumpSpan(s))
			}
			b.WriteString("\n")
		}
		for _, row := range bl.Rows {
			b.WriteString(indent + "  ")
			for _, c := range row {
				b.WriteString("|")
				for _, s := range c {
					b.WriteString(dumpSpan(s))
				}
			}
			b.WriteString("\n")
		}
		dumpBlocks(b, bl.Children, indent+"  ")
	}
}

func dumpSpan(s Span) string {
	out := fmt.Sprintf("%q", s.Text)
	if s.Style&Bold != 0 {
		out += "B"
	}
	if s.Style&Italic != 0 {
		out += "I"
	}
	if s.Style&Code != 0 {
		out += "C"
	}
	if s.Href != "" {
		out += "@" + s.Href
	}
	if s.Sentence >= 0 {
		out += fmt.Sprintf("#%d", s.Sentence)
	}
	return out
}

func TestParseReadsEveryConstructTheWriterProduces(t *testing.T) {
	want := `title="The Result That Holds"
paragraph: "A single number tells the story."B
lead:
  paragraph: "TL;DR."B " A grounded look."
  list:
    - "Score."B " 0.82 on the test set."
quote:
  paragraph: "Executive Summary"B
  list:
    - "The system reached 0.82 on the test set."
heading2: "What the result shows"
paragraph: "The system reached 0.82 on the test set [1]. It held " "across"I " runs," " " "as " "seed=3"C " shows."
list ordered from 3:
  - "First point."
  - "Second point" " " "carried on."
heading3: "Detail"
paragraph: "See " "https://example.org/a"@https://example.org/a " and " "the paper"@https://doi.org/10.1/x "."
heading2: "References"
list ordered from 1:
  - "Lu, Chen (2024). Title. " "Venue"I ". " "https://doi.org/10.1/x"@https://doi.org/10.1/x
`
	if got := dump(Parse(article, nil)); got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}

// Each sentence the attribution names is cut out of the spans around it, so
// a renderer can mark it with its claims without reading offsets itself.
func TestParseAttachesSentencesToTheTextTheyCover(t *testing.T) {
	body := "# T\n\nOne claim here. Then *more* text.\n"
	first := strings.Index(body, "One")
	second := strings.Index(body, "Then")
	sentences := []provenance.Sentence{
		{Index: 0, Start: first, End: first + len("One claim here."), Claims: []string{"c1"}},
		{Index: 1, Start: second, End: len(body) - 1},
	}
	a := Parse(body, sentences)
	got := dump(a)
	want := "title=\"T\"\nparagraph: \"One claim here.\"#0 \" \" \"Then \"#1 \"more\"I#1 \" text.\"#1\n"
	if got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
	if c := a.Claims(0); len(c) != 1 || c[0] != "c1" {
		t.Errorf("Claims(0) = %v", c)
	}
	if c := a.Claims(1); len(c) != 0 {
		t.Errorf("Claims(1) = %v, want none", c)
	}
}

func TestParseInlineEdges(t *testing.T) {
	for in, want := range map[string]string{
		`a \*b\* c`:            `"a " "*" "b" "*" " c"`,
		`**bold *both* end**`:  `"bold "B "both"BI " end"B`,
		`_under_ and __two__`:  `"under"I " and " "two"B`,
		`unclosed **bold`:      `"unclosed " "**" "bold"`,
		"`unclosed code":       `"` + "`" + `" "unclosed code"`,
		`[no close](x`:         `"[no close](x"`,
		`[text](javascript:x)`: `"text"`,
		`<b>tag</b> stays`:     `"<b>tag</b> stays"`,
		`<mailto:a@b.c>`:       `"mailto:a@b.c"@mailto:a@b.c`,
		`a*b*c`:                `"a" "b"I "c"`,
		`2 * 3 * 4`:            `"2 * 3 * 4"`,
		`snake_case_name`:      `"snake_case_name"`,
		`trailing\`:            `"trailing\\"`,
		`*a * b*`:              `"a * b"I`,
		`***a***`:              `"a"BI`,
		`___a___`:              `"a"BI`,
		// Not CommonMark's nesting (italic around bold a), but no word or
		// delimiter lost: three that three do not close read as two and one.
		`***a** b*`: `"*"B "a"B " b*"`,
		`*** a`:     `"**" "* a"`, // a run before a space opens nothing
	} {
		a := Parse("# T\n\n"+in+"\n", nil)
		var parts []string
		for _, s := range a.Blocks[0].Spans {
			parts = append(parts, dumpSpan(s))
		}
		if got := strings.Join(parts, " "); got != want {
			t.Errorf("%s:\n got %s\nwant %s", in, got, want)
		}
	}
}

// Writing never produces these, but a parser fed them must not lose text.
func TestParseKeepsTextOfConstructsItDoesNotModel(t *testing.T) {
	body := "# T\n\n```\ncode\n```\n\n| a | b |\n\n---\n\n<div>raw</div>\n"
	got := dump(Parse(body, nil))
	want := "title=\"T\"\ncode:\n  - \"code\"C\nparagraph: \"| a | b |\"\nrule:\nparagraph: \"<div>raw</div>\"\n"
	if got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}

// A lead aside is rebuilt from the tags it is allowed, so an attribute or
// element the validator let through never reaches an HTML renderer.
func TestParseLeadKeepsOnlyText(t *testing.T) {
	body := "# T\n\n<aside class=\"post-lead\" onclick=\"x()\">\n<p><em>Hi</em> <a href=\"javascript:x\">there</a> &amp; you</p>\n<img src=x>\n</aside>\n"
	got := dump(Parse(body, nil))
	want := "title=\"T\"\nlead:\n  paragraph: \"Hi\"I \" \" \"there\" \" & you\"\n"
	if got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}

// An escaped character inside a claimed sentence belongs to that sentence.
func TestParseAttachesAnEscapeToItsSentence(t *testing.T) {
	body := "# T\n\nPrice \\$5 here.\n"
	at := strings.Index(body, "Price")
	got := dump(Parse(body, []provenance.Sentence{{Index: 0, Start: at, End: len(body) - 1, Claims: []string{"c1"}}}))
	if want := "title=\"T\"\nparagraph: \"Price \"#0 \"$\"#0 \"5 here.\"#0\n"; got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}

// An aside or comment left open runs to the end, and its text is kept.
func TestParseUnclosedLead(t *testing.T) {
	got := dump(Parse("# T\n\n<aside>\n<p>Open</p>\n", nil))
	if want := "title=\"T\"\nlead:\n  paragraph: \"Open\"\n"; got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
	if got := dump(Parse("# T\n\n<!-- open\ntext\n", nil)); got != "title=\"T\"\n" {
		t.Errorf("an open comment hides the rest, as a browser would: %s", got)
	}
}

// The lead has no place in the body, so a sentence at offset 0 does not
// claim it.
func TestTheLeadBelongsToNoSentence(t *testing.T) {
	body := "Opening line.\n\n<aside>\n<p>Lead text.</p>\n</aside>\n"
	got := dump(Parse(body, []provenance.Sentence{{Index: 0, Start: 0, End: len("Opening line."), Claims: []string{"c1"}}}))
	if want := "title=\"\"\nparagraph: \"Opening line.\"#0\nlead:\n  paragraph: \"Lead text.\"\n"; got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}

func TestParseWithoutATitle(t *testing.T) {
	a := Parse("Just text.\n", nil)
	if a.Title != "" || len(a.Blocks) != 1 {
		t.Errorf("got %s", dump(a))
	}
}

// Many publishers' DOIs hold brackets: 10.1016/S0140-6736(24)00001-1.
func TestALinksAddressMayHoldBrackets(t *testing.T) {
	for text, want := range map[string]string{
		"[a](https://doi.org/10.1/S0(24)1) b": "https://doi.org/10.1/S0(24)1",
		"[a](https://e.org/x) (b)":            "https://e.org/x",
		"[a](https://e.org/x(y":               "",
	} {
		href := ""
		for _, s := range Parse("# T\n\n"+text+"\n", nil).Blocks[0].Spans {
			href += s.Href
		}
		if href != want {
			t.Errorf("%s leads to %q, want %q", text, href, want)
		}
	}
}
