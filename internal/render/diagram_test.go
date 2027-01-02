// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package render

import (
	"fmt"
	"strings"
	"testing"
)

const studyChart = `flowchart LR
S["Papers found"] --> D{"Duplicate?"}
D -->|yes| X[Left out]
D -->|no| A["Title and abstract read by two people who did not know the choice of the other"]
A --> X
A --> F["Full text read"]
F --> R[Included]
S --> R`

func chartOf(t *testing.T, chart string) (Article, *Flow) {
	t.Helper()
	a := Parse("# T\n\n```mermaid\n"+chart+"\n```\n", nil)
	if len(a.Blocks) != 1 || a.Blocks[0].Flow == nil {
		t.Fatalf("read as %+v", a.Blocks)
	}
	return a, a.Blocks[0].Flow
}

const textRoom = pageW - 2*marginX

func TestAFlowchartIsDrawnWithItsSteps(t *testing.T) {
	a, f := chartOf(t, studyChart)
	raw, err := writePDF(a, Meta{})
	if err != nil {
		t.Fatal(err)
	}
	streams := strings.Join(contents(t, raw), "")
	if n := strings.Count(streams, " re B\n"); n != len(f.Nodes) {
		t.Errorf("%d boxes for %d nodes", n, len(f.Nodes))
	}
	if n := strings.Count(streams, " l S\n"); n < len(f.Arrows) {
		t.Errorf("%d lines for %d arrows", n, len(f.Arrows))
	}
	if picture, list := strings.Index(streams, "/Figure <<"), strings.Index(streams, "/Lbl <<"); picture < 0 || list < picture {
		t.Errorf("picture at %d, its steps at %d", picture, list)
	}
	if !strings.Contains(string(raw), "/Alt "+textString(flowLabel)) {
		t.Error("the picture does not say where its steps are")
	}
}

// What a node is called may stand below the arrow that leads to it.
func TestAFlowchartNamesANodeAfterItsArrow(t *testing.T) {
	a, _ := chartOf(t, "graph TD\nA --> B\nB[Read twice]")
	if got := plain(a.Blocks[0].Items[0]); got != "A → Read twice" {
		t.Errorf("step = %q", got)
	}
}

// An arrow that runs through a box seems to lead to it.
func TestAnArrowPassesBesideEveryBox(t *testing.T) {
	_, f := chartOf(t, studyChart)
	d, err := f.draw(textRoom)
	if err != nil || d == nil {
		t.Fatalf("no drawing: %v", err)
	}
	for r, rank := range d.ranks {
		edge := 0.0
		for _, s := range rank {
			if s.x-s.width/2 < edge || s.x+s.width/2 > textRoom {
				t.Errorf("rank %d: %q from %.0f, after %.0f", r, plainAtoms(s.text), s.x-s.width/2, edge)
			}
			edge = s.x + s.width/2 + boxGap - 0.01
		}
		if r > 0 && d.tops[r] != d.tops[r-1]+d.heights[r-1]+rankGap {
			t.Errorf("rank %d starts at %.1f", r, d.tops[r])
		}
	}
	for i, way := range d.routes {
		for k, s := range way[1:] {
			if got := d.rankOf(s) - d.rankOf(way[k]); got != 1 {
				t.Errorf("arrow %d goes down %d ranks at once", i, got)
			}
		}
	}
	if len(d.ranks) != 5 || d.labels[0].y != d.tops[2]-rankGap/2 {
		t.Errorf("%d ranks, first label at %.1f", len(d.ranks), d.labels[0].y)
	}
}

func plainAtoms(lines [][]atom) string {
	var b strings.Builder
	for _, l := range lines {
		b.WriteString(para{atoms: l}.text())
	}
	return b.String()
}

func TestAFlowchartWithoutACleanDrawingKeepsItsSteps(t *testing.T) {
	var wide, tall, many strings.Builder
	for i := range 7 {
		fmt.Fprintf(&wide, "\nA --> B%d", i)
	}
	for i := range 14 {
		fmt.Fprintf(&tall, "\nN%d --> N%d", i, i+1)
	}
	for i := range flowNodes {
		fmt.Fprintf(&many, "\nM%d --> M%d", i%5, i+5)
	}
	long := strings.Repeat("a long reason ", 5)
	for name, chart := range map[string]string{
		"a circle":              "A --> B\nB --> A",
		"too wide":              wide.String(),
		"too tall":              tall.String(),
		"too many nodes":        many.String(),
		"labels that touch":     "A -->|" + long + "| B\nA -->|" + long + "| C",
		"a label past the edge": "A -->|" + long + long + "| B",
	} {
		a, f := chartOf(t, "graph TD\n"+chart)
		if d, err := f.draw(textRoom); err != nil || d != nil {
			t.Errorf("%s: drawn (%v)", name, err)
		}
		raw, err := writePDF(a, Meta{})
		if err != nil || strings.Contains(string(raw), "/S /Figure") {
			t.Errorf("%s: a picture, or %v", name, err)
		}
		if len(a.Blocks[0].Items) != len(f.Arrows) {
			t.Errorf("%s: %d steps of %d", name, len(a.Blocks[0].Items), len(f.Arrows))
		}
	}
}

func TestAFlowchartAtItsLimitsIsDrawn(t *testing.T) {
	var full strings.Builder
	for i := range flowNodes - 4 {
		fmt.Fprintf(&full, "\nM%d --> M%d", i, i+4)
	}
	_, f := chartOf(t, "graph TD"+full.String())
	if len(f.Nodes) != flowNodes {
		t.Fatalf("%d nodes", len(f.Nodes))
	}
	if d, err := f.draw(textRoom); err != nil || d == nil {
		t.Errorf("%d nodes: not drawn (%v)", flowNodes, err)
	}
}

func TestAFlowchartWithALetterNoFontHasFails(t *testing.T) {
	for _, chart := range []string{"A[\u4e00] --> B", "A -->|\u4e00| B"} {
		_, f := chartOf(t, "graph TD\n"+chart)
		if _, err := f.draw(textRoom); err == nil {
			t.Errorf("%s: drawn", chart)
		}
	}
}
