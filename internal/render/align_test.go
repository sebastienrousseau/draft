// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package render

import (
	"math"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/sebastienrousseau/draft/provenance"
)

const alignedTable = "| A | B | C | D |\n| :--- | ---: | :---: | --- |\n| a | 2 | c | d | e |\n"

// A column of figures set to the right stood at the left in every format.
func TestATableKeepsItsAlignment(t *testing.T) {
	page, err := Render(HTML, alignedTable, provenance.Attribution{}, Meta{})
	if err != nil {
		t.Fatal(err)
	}
	for text, parts := range map[string][]string{
		string(page): {
			`<th scope="col">A</th><th scope="col" style="text-align:right">B</th><th scope="col" style="text-align:center">C</th><th scope="col">D</th>`,
			`<td>a</td><td style="text-align:right">2</td><td style="text-align:center">c</td><td>d</td><td>e</td>`,
		},
		docxText(t, alignedTable): {`<w:tc><w:p><w:pPr><w:pStyle w:val="CellRight"/></w:pPr>`, `<w:tc><w:p><w:pPr><w:pStyle w:val="CellCenter"/></w:pPr>`, `<w:tc><w:p><w:r>`},
	} {
		for _, part := range parts {
			if !strings.Contains(text, part) {
				t.Errorf("no %s in\n%s", part, text)
			}
		}
	}
}

// Of two figures in a column, the short one starts later by the difference of
// their widths when set to the right, by half of it when centred.
func TestAPDFSetsAColumnToItsSide(t *testing.T) {
	left, centre, right := stepIn(t, "---"), stepIn(t, ":---:"), stepIn(t, "---:")
	if left != 0 || right < 5 || math.Abs(right-2*centre) > 0.02 {
		t.Errorf("the short figure starts %v, %v and %v later", left, centre, right)
	}
}

var startsAt = regexp.MustCompile(`1 0 0 1 (\S+) \S+ Tm`)

// stepIn is how much further right "1" starts than the "111" above it, in a
// column with rule under its header.
func stepIn(t *testing.T, rule string) float64 {
	t.Helper()
	pdf := renderPDF(t, "| Figure |\n| "+rule+" |\n| 111 |\n| 1 |\n", provenance.Attribution{})
	var at []float64
	for _, m := range startsAt.FindAllStringSubmatch(contents(t, pdf)[0], 3) {
		x, err := strconv.ParseFloat(m[1], 64)
		if err != nil {
			t.Fatal(err)
		}
		at = append(at, x)
	}
	if len(at) != 3 {
		t.Fatalf("%d pieces of text", len(at))
	}
	return at[2] - at[1]
}
