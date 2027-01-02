// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package render

import (
	"flag"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/sebastienrousseau/draft/provenance"
)

var update = flag.Bool("update", false, "record the pages drawn now as the ones wanted")

// placed is what a PDF says outside its pages about where something is on one.
var placed = regexp.MustCompile(`/Rect \[[^\]]*\]|/XYZ [^\]]*\]`)

// The recorded pages show that nothing moved and not that it was right: they
// were looked at, and passed veraPDF, when they were recorded. After a wanted
// change, look at the new pages and then run this test with -update.
func TestASamplePageIsDrawnWhereItWas(t *testing.T) {
	body := "# A title that is much too long for the foot of a page and is cut short there by three dots, as this one is\n\nOne.  \nTwo.\n\n## Text\n\nWater is H<sub>2</sub>O, an area 5 m<sup>2</sup>, and [a link](https://example.com/a \"T\") " +
		strings.Repeat("goes on for more than a line ", 6) + "to its end.\n\n> \"Quoted.\"\n>\n> — Source\n\n- first\n- second\n\n" +
		"| Name | Value | Note |\n| --- | ---: | --- |\n| a | 1 | " + strings.Repeat("long note ", 14) + "|\n| b | 22 | short |\n\n" +
		"```\ncode()\n  more\n```\n\n---\n\n" + strings.Repeat("A paragraph that fills the page with its words, line after line, until it ends. ", 60) + "\n"
	pdf, err := Render(PDF, body, provenance.Attribution{}, Meta{Site: "https://example.org/a/long/address"})
	if err != nil {
		t.Fatal(err)
	}
	got := strings.Join(contents(t, pdf), "\n--- page ---\n") + "\n--- places ---\n" + strings.Join(placed.FindAllString(string(pdf), -1), "\n") + "\n"
	file := filepath.Join("testdata", "sample-pages.golden")
	if *update {
		if err := os.WriteFile(file, []byte(got), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	g, w := strings.Split(got, "\n"), strings.Split(strings.ReplaceAll(string(want), "\r\n", "\n"), "\n")
	for i := range min(len(g), len(w)) {
		if g[i] != w[i] {
			t.Fatalf("line %d of the pages is %q, want %q", i+1, g[i], w[i])
		}
	}
	if len(g) != len(w) {
		t.Errorf("%d lines, want %d", len(g), len(w))
	}
}
