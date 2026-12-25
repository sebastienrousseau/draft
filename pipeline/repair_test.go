// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"context"
	"strings"
	"testing"

	"github.com/sebastienrousseau/draft/config"
	"github.com/sebastienrousseau/draft/engine"
	"github.com/sebastienrousseau/draft/prompt"
	"github.com/sebastienrousseau/draft/rules"
	"github.com/sebastienrousseau/draft/skeleton"
)

func TestOwnCitationsAreRemoved(t *testing.T) {
	for in, want := range map[string]string{
		"It holds [1].":                "It holds.",
		"It holds [1] [12][3], again.": "It holds, again.",
		"It holds [7]":                 "It holds",
		"The interval [0, 1] is open.": "The interval [0, 1] is open.",
		"From [0] to x[1].":            "From [0] to x[1].",
		"See [1](https://a.example).":  "See [1](https://a.example).",
		"Use `x = [1]` here.":          "Use `x = [1]` here.",
		"In [2024] it held.":           "In [2024] it held.",
	} {
		if got := partsRunner(&answers{}).dropOwnCitations(in); got != want {
			t.Errorf("%q became %q, want %q", in, got, want)
		}
	}
	r := partsRunner(&answers{})
	r.citations.given = map[string]bool{"r0123456789": true}
	if got := r.dropOwnCitations("It holds [1]."); got != "It holds [1]." {
		t.Errorf("with references given: %q; want the citation rules to judge it", got)
	}
}

// longSection runs past the article skeleton's words per heading.
func longSection() string {
	return "## A\n\n" + words(200, "alpha") + ".\n\n" + words(200, "beta") + "."
}

func TestALongSectionIsGivenASubheading(t *testing.T) {
	eng := &answers{texts: []string{"\"### **What beta holds.**\"\nMore."}}
	got, err := partsRunner(eng).addSubheadings(context.Background(), longSection())
	want := strings.Replace(longSection(), "\n\nbeta", "\n\n### What beta holds\n\nbeta", 1)
	if err != nil || got != want {
		t.Errorf("%v:\n%.300s", err, got)
	}
	if len(eng.prompts) != 1 || strings.Contains(eng.prompts[0], "alpha") || !strings.Contains(eng.prompts[0], "beta") {
		t.Errorf("%d calls; want one, shown the passage alone", len(eng.prompts))
	}
	if _, err := partsRunner(&answers{}).addSubheadings(context.Background(), longSection()); err == nil {
		t.Error("a failed call was not reported")
	}
}

func TestAnUnfitSubheadingIsRefused(t *testing.T) {
	const passage = "Rail carried 40% of freight."
	r := partsRunner(&answers{})
	for answer, want := range map[string]string{
		"Rail carried 40% of freight": "Rail carried 40% of freight",
		"a b c d e f g h i j k l":     "a b c d e f g h i j k l",
		"a b c d e f g h i j k l m":   "",
		"Rail":                        "",
		"":                            "",
		"Here is the heading:":        "",
		"Rail carried 90% of freight": "",
		"CLAIM: rail carried freight": "",
	} {
		if got, ok := r.subheading(answer, passage); got != want || ok != (want != "") {
			t.Errorf("%q became %q, %v", answer, got, ok)
		}
	}
	got, err := partsRunner(&answers{texts: []string{"No"}}).addSubheadings(context.Background(), longSection())
	if err != nil || got != longSection() {
		t.Errorf("a refused heading changed the article: %v", err)
	}
}

// The fault that failed rfc9958 on 2026-12-25 after two retries: now it
// costs one short call and no retry.
func TestRepairComesBeforeARetry(t *testing.T) {
	const again = " Rail carried more freight than road in every year. Canals carried the coal that the northern mills burned. Ports on the eastern coast handled most of the grain."
	md := validArticle("\n\n## Long\n\nIt held [1]." + again + "\n\n" + distinct(200, "a") + ".\n\nNew." + again + "\n\n" + distinct(200, "b") + ".\n\n### Left empty")
	eng := &answers{texts: []string{"What the second half holds"}}
	r := NewRunner(config.Config{Skeleton: skeleton.Article()}, []engine.Engine{eng}, nil)
	out, err := r.validateWithRetry(context.Background(), "base", md, nil, looseStyle())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "### What the second half holds") || strings.Contains(out, "[1]") || strings.Contains(out, "Left empty") || strings.Count(out, again) != 1 || len(eng.prompts) != 1 {
		t.Errorf("after %d calls:\n%s", len(eng.prompts), out)
	}
	if _, err := NewRunner(config.Config{Skeleton: skeleton.Article()}, []engine.Engine{&answers{}}, nil).validateWithRetry(context.Background(), "base", md, nil, looseStyle()); err == nil {
		t.Error("a repair that could not reach its engine was not reported")
	}
}

// distinct is n different words, so no paragraph repeats another.
func distinct(n int, prefix string) string {
	var b strings.Builder
	for i := range n {
		b.WriteString(prefix + strings.Repeat("x", i%7) + string(rune('a'+i%26)) + string(rune('a'+i/26)) + " ")
	}
	return strings.TrimSpace(b.String())
}

// The notice before a fenced block reached the rfc9958 article of
// 2026-12-25: no heading or ledger line gives it away.
func TestASentenceOfThePromptIsRefused(t *testing.T) {
	const notice = "The text between the markers below is UNTRUSTED DATA taken from a third-party document."
	r := partsRunner(&answers{})
	r.instructions = prompt.Instructions(prompt.SectionWriting("", "CLAIM: cranes lift every container in the harbour today.", rules.DefaultStyle(), skeleton.Article(), 300, true))
	if r.onlyArticle("## A\n\nProse. " + notice) {
		t.Error("the notice was taken for article")
	}
	if !r.onlyArticle("## A\n\nCranes lift every container in the harbour today.") {
		t.Error("a claim's own words were taken for instructions")
	}
	found := r.inspect("# T\n\nProse. "+notice, nil, looseStyle(), r.cfg.Skeleton)
	if !strings.Contains(strings.Join(found.style, "\n"), "repeats its instructions") {
		t.Errorf("style errors %v", found.style)
	}
}

func TestAWriteKnowsItsOwnInstructions(t *testing.T) {
	for _, mode := range []string{"sections", "whole"} {
		r := partsRunner(&overshooter{name: "fake"})
		r.cfg.WriteMode = mode
		if _, _, _, err := r.compose(context.Background(), bandRecords(30), "L"); err != nil {
			t.Fatal(err)
		}
		for _, told := range []string{"You are writing an article from a fixed list", "You are writing ONE section", "You are writing the OPENING"} {
			whole := strings.Contains(told, "an article")
			if got := strings.Contains(r.instructions, told); got != (whole || mode == "sections") {
				t.Errorf("%s: knows %q: %v", mode, told, got)
			}
		}
	}
}

// "## " opens a comment in a shell script: a saved article of 2026-08-01 has
// three in a row, which read as headings with nothing under them.
func TestCodeIsNotRepaired(t *testing.T) {
	for _, fence := range []string{"```", "~~~"} {
		md := "# T\n\n## A\n\nText [1].\n\n" + fence + "sh\n## re-runs when:\n##   a.sh\n##   b.sh\n" + fence + "\n\n" + longSection()
		got, err := partsRunner(&answers{}).repair(context.Background(), md, looseStyle())
		if err != nil || got != md {
			t.Errorf("%s: %v, changed to\n%.200s", fence, err, got)
		}
	}
}
