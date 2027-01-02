// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package validate

import (
	"strings"
	"testing"
)

func TestACopiedPromptSentenceIsFound(t *testing.T) {
	const told = "## RULES\n- Write only the finished text and nothing else at all, please. Add nothing.\n"
	const copied = "Write only the finished text and nothing else at all, please."
	for name, c := range map[string]struct{ md, told, want string }{
		"copied":               {"## A\n\nProse here. " + copied, told, copied},
		"in other capitals":    {"WRITE only the *finished* text and nothing else at all please.", told, "WRITE only the  finished  text and nothing else at all please."},
		"too short to tell":    {"Add nothing.", told, ""},
		"eight words are told": {"Only the finished text and nothing else at.", told, "Only the finished text and nothing else at."},
		"seven words are not":  {"The finished text and nothing else at.", told, ""},
		"no part of a word":    {"Nly the finished text and nothing else at all.", told, ""},
		"its own words":        {"Rail carried more freight than road in every year studied.", told, ""},
		"nothing to compare":   {copied, "", ""},
	} {
		if got := CopiedSentence(c.md, c.told); got != c.want {
			t.Errorf("%s: %q, want %q", name, got, c.want)
		}
	}
}

func TestDropRepeatedSentences(t *testing.T) {
	const a = "Rail carried more freight than road in every year."
	const b = "Canals carried the coal that the northern mills burned."
	const c = "Ports on the eastern coast handled most of the grain."
	const cited = "Rail carried more freight [r0123456789] than road in every year."
	const all = a + " " + b + " " + c
	const first = "# T\n\n" + all + "\n\n## A\n\n" + all
	for name, tc := range map[string]struct {
		in, want string
		n        int
	}{
		"told again among new text": {"One. " + all + " Two.\n", "One. Two.\n", 3},
		"cited differently":         {"One. " + cited + " " + b + "\n\nNew. " + c, "One.\n\nNew.", 3},
		"two are a recall":          {"One. " + a + " " + b + " Two.", "One. " + a + " " + b + " Two.", 0},
		"one leant on is kept":      {"One. " + a + " " + a + " " + b + " " + c + " This shows it.", "One. " + c + " This shows it.", 3},
		"a paragraph of repeats":    {"One.\n\n" + a + " " + c + "\n\n" + b + "\n\nTwo.", "One.\n\nTwo.", 3},
		"one leant on by the next":  {"One. " + all + "\n\n" + all + "\n\nThis shows it.", "One.\n\n" + all + "\n\nThis shows it.", 3},
		"one paragraph, all told":   {"One.\n\n" + a + " " + c + "\n\nTwo.", "One.\n\nTwo.", 2},
		"one sentence is a recall":  {"One.\n\n" + a + "\n\nTwo.", "One.\n\n" + a + "\n\nTwo.", 0},
		"its last sentence stays":   {"One. " + all + " Two.\n\nThis shows it.", "One. Two.\n\nThis shows it.", 3},
		"the last paragraph":        {"One.\n\n" + all, "One.\n\n", 3},
		"short ones may recur":      {"It held. It held. It held. It held. One.", "It held. It held. It held. It held. One.", 0},
		"a list is left":            {"- " + all + " One.", "- " + all + " One.", 0},
	} {
		if got, n := DropRepeatedSentences(first + "\n\n## B\n\n" + tc.in); got != first+"\n\n## B\n\n"+tc.want || n != tc.n {
			t.Errorf("%s: removed %d, want %d:\n%s", name, n, tc.n, got)
		}
	}
	// The opening sums the sections up, and may use their words.
	if got, n := DropRepeatedSentences(first); got != first || n != 0 {
		t.Errorf("the opening counted: removed %d", n)
	}
	if got, n := DropRepeatedSentences(all + " " + all); got != all+" "+all || n != 0 {
		t.Errorf("no sections: removed %d", n)
	}
}

// Every passage is headed, so the rule that reported the section passes it.
func TestHeadingGapsAreWhatTheRuleReports(t *testing.T) {
	para := func(n int) string { return strings.TrimSpace(strings.Repeat("word ", n)) }
	const limit = 100
	for name, c := range map[string]struct {
		md   string
		gaps int
	}{
		"within the limit":        {"# T\n\n## A\n\n" + para(60) + "\n\n" + para(40), 0},
		"one word over":           {"# T\n\n## A\n\n" + para(60) + "\n\n" + para(41), 1},
		"three passages":          {"## A\n\n" + strings.Repeat(para(50)+"\n\n", 5), 2},
		"one long section of two": {"## A\n\n" + para(90) + "\n\n## B\n\n" + para(60) + "\n\n" + para(60) + "\n\n## C\n\n" + para(10), 1},
		"under a subheading":      {"## A\n\n" + para(5) + "\n\n### B\n\n" + para(60) + "\n\n" + para(60), 1},
		"the opening is not one":  {"# T\n\n" + para(60) + "\n\n" + para(60) + "\n\n## A\n\n" + para(5), 0},
	} {
		gaps := HeadingGaps(c.md, limit)
		if len(gaps) != c.gaps {
			t.Errorf("%s: %d gaps, want %d", name, len(gaps), c.gaps)
			continue
		}
		md := c.md
		for i := len(gaps) - 1; i >= 0; i-- {
			g := gaps[i]
			if !strings.HasPrefix(md[g.At:], g.Text) || strings.HasPrefix(g.Text, "#") {
				t.Errorf("%s: gap %d is not the text at its offset", name, i)
			}
			md = md[:g.At] + "### H\n\n" + md[g.At:]
		}
		if errs := headingGapErrors(md, limit); len(errs) > 0 {
			t.Errorf("%s: %v", name, errs)
		}
	}
}

func TestHeadingGapsLeaveWhatTheyCannotHead(t *testing.T) {
	long := strings.TrimSpace(strings.Repeat("word ", 120))
	list := "- " + strings.TrimSpace(strings.Repeat("word ", 60))
	for name, md := range map[string]string{
		"one paragraph":              "## A\n\n" + long,
		"a list after its paragraph": "## A\n\n" + strings.Repeat("word ", 60) + "\n\n" + list,
	} {
		if gaps := HeadingGaps(md, 100); len(gaps) != 0 {
			t.Errorf("%s: %+v", name, gaps)
		}
	}
	if gaps := HeadingGaps("## A\n\n"+long+"\n\n"+long, 0); gaps != nil {
		t.Errorf("no limit: %+v", gaps)
	}
}

func TestAHeadingGapEndsWhereTheNextStarts(t *testing.T) {
	a, b, c := strings.TrimSpace(strings.Repeat("a ", 60)), strings.TrimSpace(strings.Repeat("b ", 60)), strings.TrimSpace(strings.Repeat("c ", 60))
	gaps := HeadingGaps("## A\n\n"+a+"\n\n"+b+"\n\n"+c+"\n\n## Next\n\nText.", 100)
	if len(gaps) != 2 || gaps[0].Text != b || gaps[1].Text != c {
		t.Errorf("gaps = %+v", gaps)
	}
}

func TestDropEmptyHeadings(t *testing.T) {
	for in, want := range map[string]string{
		"# T\n\n## A\n\nText.\n\n### B\n\n## C\n\nText.\n": "# T\n\n## A\n\nText.\n\n## C\n\nText.\n",
		"# T\n\n## A\n\nText.\n\n### B":                    "# T\n\n## A\n\nText.\n\n",
		"# T\n\n## A\n\n### B\n\n### C\n\nText.":           "# T\n\n## A\n\n### C\n\nText.",
		"# T\n\n## A\n\n### B\n\n## C\n\nText.":            "# T\n\n## C\n\nText.",
		"# T\n\n## A\n\n### B\n\nText.":                    "# T\n\n## A\n\n### B\n\nText.",
		"# T\n\nText.\n#hashtag":                           "# T\n\nText.\n#hashtag",
	} {
		got, n := DropEmptyHeadings(in)
		if got != want || (n > 0) != (in != want) {
			t.Errorf("%q: removed %d, left %q", in, n, got)
		}
	}
}

func TestDropRepeatedHeadings(t *testing.T) {
	for in, want := range map[string]string{
		"## A\n\n### Why it holds\n\nOne.\n\n### Why It Holds\n\nTwo.": "## A\n\n### Why it holds\n\nOne.\n\nTwo.",
		"## A\n\n### Why\n\nOne.\n\n#### Why\nTwo.":                    "## A\n\n### Why\n\nOne.\n\nTwo.",
		"## A\n\nOne.\n\n### A\n\nTwo.\n\n### A":                       "## A\n\nOne.\n\nTwo.\n\n",
		"## A\n\n### Why\n\nOne.\n\n## B\n\n### Why\n\nTwo.":           "## A\n\n### Why\n\nOne.\n\n## B\n\n### Why\n\nTwo.",
		"## A\n\nOne.\n\n## A\n\nTwo.":                                 "## A\n\nOne.\n\n## A\n\nTwo.",
	} {
		got, n := DropRepeatedHeadings(in)
		if got != want || (n > 0) != (in != want) {
			t.Errorf("%q: removed %d, left %q", in, n, got)
		}
	}
}

func TestASentenceToldThreeTimesIsReported(t *testing.T) {
	const told = "Rail carried more freight than road in every year."
	const leant = told + " This held for a decade."
	for name, c := range map[string]struct {
		md   string
		want bool
	}{
		"three times":             {"# T\n\nLead.\n\n## A\n\n" + leant + "\n\nNew. " + leant + "\n\n## B\n\n" + leant, true},
		"a section by itself":     {"## A\n\n" + leant + " " + leant + " " + leant, true},
		"twice is a recall":       {"## A\n\n" + leant + "\n\n" + leant, false},
		"the opening sums it up":  {"# T\n\n" + leant + "\n\n## A\n\n" + leant + "\n\n" + leant, false},
		"seven words are few":     {"## A\n\n" + strings.Repeat("Rail carried more freight than road did. ", 3), false},
		"eight words are not":     {"## A\n\n" + strings.Repeat("Rail carried more freight than road ever did. ", 3), true},
		"a table row is no prose": {"## A\n\n" + strings.Repeat("| "+told+" |\n\n", 3), false},
		"no section":              {leant + "\n\n" + leant + "\n\n" + leant, false},
	} {
		got := RetoldSentence(c.md)
		if (got != "") != c.want {
			t.Errorf("%s: %q", name, got)
		}
		if in := strings.Contains(strings.Join(Errors(c.md), "\n"), "is stated three times"); in != c.want {
			t.Errorf("%s: reported %v", name, in)
		}
	}
}

func TestALongTitleLosesItsSubtitle(t *testing.T) {
	const long = "# Mythos 5 Shatters Cryptographic Assumptions: The Limits of Automated Breaks"
	for name, c := range map[string]struct {
		md, want string
		limit    int
	}{
		"over the limit":             {long + "\n\nLead.", "# Mythos 5 Shatters Cryptographic Assumptions\n\nLead.", 70},
		"at the limit":               {long, long, 75},
		"no limit":                   {long, long, 0},
		"no subtitle":                {"# One two three four five six", "# One two three four five six", 10},
		"the rest is still too long": {"# One two three: four", "# One two three: four", 12},
		"too little is left":         {"# On rails: a survey of freight", "# On rails: a survey of freight", 20},
		"three words are a title":    {"# On fast rails: a survey", "# On fast rails", 20},
		"bold":                       {"# **On fast rails: a survey**", "# **On fast rails: a survey**", 20},
		"no title":                   {"Text: one two three four five", "Text: one two three four five", 5},
	} {
		got, cut := DropSubtitle(c.md, c.limit)
		if got != c.want || cut != (c.md != c.want) {
			t.Errorf("%s: %q, %v", name, got, cut)
		}
	}
}

func TestAnEmptySummaryIsReported(t *testing.T) {
	const lead = `<p class="post-lead-tldr"><strong>TL;DR.</strong>`
	for md, want := range map[string]bool{
		lead + "</p>":                   true,
		lead + " </p>":                  true,
		lead + " Rail beat road.</p>":   false,
		"<p>TL;DR. Rail beat road.</p>": false,
	} {
		if got := strings.Contains(strings.Join(Errors(md), "\n"), "TL;DR is empty"); got != want {
			t.Errorf("%q: reported %v", md, got)
		}
	}
}

func TestASummaryClosedTwiceIsReported(t *testing.T) {
	const open, end = `<aside class="post-lead">`, "</aside>"
	for md, want := range map[string]bool{
		open + "TL;DR" + end + "takeaways" + end: true,
		open + "TL;DR, takeaways" + end:          false,
		"no aside":                               false,
	} {
		if got := strings.Contains(strings.Join(Errors(md), "\n"), "closed twice"); got != want {
			t.Errorf("%q: reported %v", md, got)
		}
	}
}
