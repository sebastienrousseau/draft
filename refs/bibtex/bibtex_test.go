// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package bibtex

import (
	"strings"
	"testing"
)

const sample = `% a comment line
@string{neurips = "Advances in Neural Information Processing Systems"}
@comment{ ignored { nested } }
@preamble{ "\newcommand{\noop}[1]{}" }

@inproceedings{zheng2023judging,
  author    = {Zheng, Lianmin and Chiang, Wei-Lin},
  title     = {Judging {LLM}-as-a-Judge with {MT-Bench}},
  booktitle = neurips # " 36",
  year      = 2023,
  eprint    = "2306.05685",
  archivePrefix = {arXiv},
}

@article(he2021,
  title = "Digitalization of {"}cross-border{"} payments",
  journal = {China Economic Journal}, year = {2021}, doi = {10.1080/17538963.2020.1870278}
)
Email me at someone@example.org; that "@" is not an entry.
`

func TestParseReadsEntriesFieldsAndAbbreviations(t *testing.T) {
	got, err := Parse(sample)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("%d entries: %+v", len(got), got)
	}
	z := got[0]
	if z.Type != "inproceedings" || z.Key != "zheng2023judging" {
		t.Errorf("entry = %q %q", z.Type, z.Key)
	}
	want := map[string]string{
		"author":        "Zheng, Lianmin and Chiang, Wei-Lin",
		"title":         "Judging {LLM}-as-a-Judge with {MT-Bench}",
		"booktitle":     "Advances in Neural Information Processing Systems 36",
		"year":          "2023",
		"eprint":        "2306.05685",
		"archiveprefix": "arXiv",
	}
	for k, v := range want {
		if z.Fields[k] != v {
			t.Errorf("%s = %q, want %q", k, z.Fields[k], v)
		}
	}
	if h := got[1]; h.Key != "he2021" || h.Fields["title"] != `Digitalization of {"}cross-border{"} payments` || h.Fields["doi"] != "10.1080/17538963.2020.1870278" {
		t.Errorf("paren entry = %+v", h)
	}
}

func TestParseNamesWhereAnEntryBreaks(t *testing.T) {
	for _, src := range []string{
		"@article{a,\n title = {never closed",
		"@article{a, title = \"never closed",
		"@article{a, title {no equals}}",
		"@article{a, title = ",
		"@article{a, title = {x}",
		"@comment{never closed",
		"@string{x {y}}",
		"@string{x = {never closed",
	} {
		if _, err := Parse(src); err == nil || !strings.Contains(err.Error(), "bibtex: line") {
			t.Errorf("Parse(%q) error = %v", src, err)
		}
	}
}

func TestParseKeepsTheEntriesBeforeAnError(t *testing.T) {
	got, err := Parse("@misc{a, title={A}}\n@misc{b, title={B")
	if err == nil || len(got) != 1 || got[0].Key != "a" {
		t.Errorf("got %+v, %v", got, err)
	}
}

func FuzzParse(f *testing.F) {
	f.Add(sample)
	f.Fuzz(func(t *testing.T, src string) {
		entries, _ := Parse(src)
		for _, e := range entries {
			if e.Fields == nil {
				t.Fatalf("entry %q has no field map", e.Key)
			}
		}
	})
}

func TestParseReadsParenthesisedAbbreviationsAndBlocks(t *testing.T) {
	got, err := Parse(`@string(venue = "ICML") @comment(skip (this)) @misc{a, booktitle = venue, note = 12}`)
	if err != nil || len(got) != 1 || got[0].Fields["booktitle"] != "ICML" || got[0].Fields["note"] != "12" {
		t.Errorf("got %+v, %v", got, err)
	}
	if _, err := Parse(`@comment(never closed`); err == nil {
		t.Error("an unclosed parenthesised block parsed")
	}
}
