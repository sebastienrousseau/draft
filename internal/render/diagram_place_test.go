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

// The tests here read a chart back from the page and compare it with what a
// person looks for: an arrow that touches both of its boxes, and words in the
// middle of theirs. All sizes are in points.

var (
	figure   = regexp.MustCompile(`-?\d+(?:\.\d+)?`)
	boxDrawn = regexp.MustCompile(`(?m)^/RGB cs ` + regexp.QuoteMeta(flowShade) + ` scn (.*) re B$`)
	paperSet = regexp.MustCompile(`(?m)^/RGB cs ` + regexp.QuoteMeta(labelPaper) + ` scn (.*) re f$`)
	wayDrawn = regexp.MustCompile(`(?m)^(.* m .*) l S\n(.*) l f$`)
	textSet  = regexp.MustCompile(`1 0 0 1 (\S+ \S+) Tm`)
	bounds   = regexp.MustCompile(`/BBox \[([^\]]*)\]`)
)

func figures(t *testing.T, text string) []float64 {
	t.Helper()
	var out []float64
	for _, f := range figure.FindAllString(text, -1) {
		x, err := strconv.ParseFloat(f, 64)
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, x)
	}
	return out
}

// near allows for the two decimals a PDF is written with.
func near(a, b float64) bool { return math.Abs(a-b) < 0.03 }

// place is a rectangle on the page, from its lower left corner.
type place struct{ x, y, w, h float64 }

func (p place) middle() float64 { return p.x + p.w/2 }

// picture is a chart as it stands on the page.
type picture struct {
	drawing *drawing
	boxes   map[int]place // by node
	stream  string
	raw     string
}

func pictureOf(t *testing.T, chart string) picture {
	t.Helper()
	a, f := chartOf(t, chart)
	d, err := f.draw(textRoom)
	if err != nil || d == nil {
		t.Fatalf("no drawing: %v", err)
	}
	raw, err := writePDF(a, Meta{})
	if err != nil {
		t.Fatal(err)
	}
	p := picture{drawing: d, boxes: map[int]place{}, stream: strings.Join(contents(t, raw), ""), raw: string(raw)}
	drawn := boxDrawn.FindAllStringSubmatch(p.stream, -1)
	for _, rank := range d.ranks {
		for _, s := range rank {
			if s.node >= 0 {
				v := figures(t, drawn[len(p.boxes)][1])
				p.boxes[s.node] = place{v[0], v[1], v[2], v[3]}
			}
		}
	}
	return p
}

func TestAnArrowTouchesTheBoxesItJoins(t *testing.T) {
	_, f := chartOf(t, studyChart)
	p := pictureOf(t, studyChart)
	ways := wayDrawn.FindAllStringSubmatch(p.stream, -1)
	if len(ways) != len(f.Arrows) {
		t.Fatalf("%d arrows, want %d", len(ways), len(f.Arrows))
	}
	for i, a := range f.Arrows {
		line, head := figures(t, ways[i][1]), figures(t, ways[i][2])
		from, to, n := p.boxes[a.From], p.boxes[a.To], len(line)
		if !near(line[0], from.middle()) || !near(line[1], from.y) {
			t.Errorf("arrow %d leaves %v at %v", i, from, line[:2])
		}
		if !near(head[0], to.middle()) || !near(head[1], to.y+to.h) {
			t.Errorf("arrow %d reaches %v at %v", i, to, head[:2])
		}
		for k := 2; k < n-2; k += 4 {
			if line[k] != line[k+2] || line[k+1]-line[k+3] < flowLead+2*boxPad-0.03 {
				t.Errorf("arrow %d passes a rank from %v to %v", i, line[k:k+2], line[k+2:k+4])
			}
		}
		last := point{line[n-4], line[n-3]}
		neck := point{line[n-2], line[n-1]}
		tip := point{head[0], head[1]}
		if whole, short := apart(last, tip), apart(last, neck); !near(whole-short, arrowHead) || !near(apart(neck, tip), arrowHead) {
			t.Errorf("arrow %d: its line ends %.2f before the tip", i, whole-short)
		}
		one, other := point{head[2], head[3]}, point{head[4], head[5]}
		if !near(apart(one, neck), arrowHead/2) || !near(apart(other, neck), arrowHead/2) || !near(apart(one, tip), apart(other, tip)) || !near(apart(one, other), arrowHead) {
			t.Errorf("arrow %d has a crooked head: %v %v %v", i, tip, one, other)
		}
	}
}

func apart(a, b point) float64 { return math.Hypot(a.x-b.x, a.y-b.y) }

// A head drawn by hand: 5 back along a line of slope 4 in 3.
func TestAnArrowsHeadPointsAlongItsLine(t *testing.T) {
	var b strings.Builder
	endArrow(&b, point{0, 100}, point{30, 60})
	if got, want := b.String(), " 27 64 l S\n30 60 m 29 65.5 l 25 62.5 l f\n"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestTheWordsOfAFlowchartStandInTheMiddle(t *testing.T) {
	p := pictureOf(t, studyChart)
	at := textSet.FindAllStringSubmatch(p.stream[strings.Index(p.stream, "/Figure <<"):], -1)
	next := func(words []atom) (middle, base float64) {
		v := figures(t, at[0][1])
		at = at[1:]
		return v[0] + lineWidth(words)/2, v[1]
	}
	for _, rank := range p.drawing.ranks {
		for _, s := range rank {
			box := p.boxes[s.node]
			for i, words := range s.text {
				middle, base := next(words)
				// The first line stands as far under the top as the last over the foot.
				top := box.y + box.h - (box.h-float64(len(s.text))*flowLead)/2
				if !near(middle, box.middle()) || !near(base, top-flowSize-float64(i)*flowLead) {
					t.Errorf("%q, line %d, stands at %.2f, %.2f in %v", plainAtoms(s.text), i, middle, base, box)
				}
				if lineWidth(words) > box.w-2*boxPad {
					t.Errorf("%q leaves its box", plainAtoms(s.text))
				}
			}
		}
	}
	papers := paperSet.FindAllStringSubmatch(p.stream, -1)
	// A label stands in the middle of its arrow's first leg.
	for i, way := range wayDrawn.FindAllStringSubmatch(p.stream, -1)[1:3] {
		line, v := figures(t, way[1]), figures(t, papers[i][1])
		end := line[2:4]
		if len(line) == 4 {
			end = figures(t, way[2])[:2]
		}
		paper, across, up := place{v[0], v[1], v[2], v[3]}, (line[0]+end[0])/2, (line[1]+end[1])/2
		words := p.drawing.labels[i].words
		middle, base := next(words)
		if !near(paper.middle(), across) || !near(paper.y+paper.h/2, up) || !near(paper.w, lineWidth(words)+6) || !near(paper.h, flowLead) {
			t.Errorf("label %d has its paper at %v, want its middle at %.2f, %.2f", i, paper, across, up)
		}
		if !near(middle, across) || !near(base, up-flowSize*0.35) {
			t.Errorf("label %d stands at %.2f, %.2f on %v", i, middle, base, paper)
		}
	}
}

// A viewer finds the picture by the frame it gives.
func TestAFlowchartsFrameHoldsItsBoxes(t *testing.T) {
	p := pictureOf(t, studyChart)
	v := figures(t, bounds.FindStringSubmatch(p.raw)[1])
	low, high := math.Inf(1), 0.0
	for _, b := range p.boxes {
		low, high = min(low, b.y), max(high, b.y+b.h)
	}
	if !near(v[0], marginX) || !near(v[1], low) || !near(v[2], pageW-marginX) || !near(v[3], high) {
		t.Errorf("frame %v, boxes from %.2f to %.2f", v, low, high)
	}
}

// Boxes are as wide as the fullest rank allows, with an arrow that passes it.
func TestAFullRankFillsThePage(t *testing.T) {
	p := pictureOf(t, "graph TD\nA --> B1\nA --> B2\nA --> B3\nB1 --> C\nA --> C")
	var left, right float64 = pageW, 0
	for _, s := range p.drawing.ranks[1] {
		left, right = min(left, s.x-s.width/2), max(right, s.x+s.width/2)
	}
	if want := (textRoom - 3*boxGap - passWidth) / 3; !near(p.boxes[1].w, want) || !near(left, 0) || !near(right, textRoom) {
		t.Errorf("boxes of %.2f, want %.2f, from %.2f to %.2f", p.boxes[1].w, want, left, right)
	}
	if small := pictureOf(t, "graph TD\nA --> B"); small.boxes[0].w != boxWidest || !near(small.boxes[0].middle(), pageW/2) || !near(small.boxes[0].h, flowLead+2*boxPad) {
		t.Errorf("a small chart's box is %v", small.boxes[0])
	}
}

// Chart roots share the first rank: the first node takes a place like any other.
func TestTheFirstNodeCountsInItsRank(t *testing.T) {
	p := pictureOf(t, "graph TD\nA --> Z\nB --> Z\nC --> Z\nD --> Z")
	if want := (textRoom - 3*boxGap) / 4; !near(p.boxes[0].w, want) {
		t.Errorf("four boxes of %.2f, want %.2f", p.boxes[0].w, want)
	}
}

// Two labels may stand side by side, and as wide as the page, but no closer.
func TestLabelsMayComeCloseButNotTouch(t *testing.T) {
	words, err := chartWords("yes")
	if err != nil {
		t.Fatal(err)
	}
	wide := lineWidth(words) + 6
	at := func(x, y float64) label { return label{words: words, x: x, y: y} }
	for name, c := range map[string]struct {
		labels []label
		clash  bool
	}{
		"at the left edge":    {[]label{at(wide/2+0.01, 9)}, false},
		"over the left edge":  {[]label{at(wide/2-0.01, 9)}, true},
		"at the right edge":   {[]label{at(100-wide/2-0.01, 9)}, false},
		"over the right edge": {[]label{at(100-wide/2+0.01, 9)}, true},
		"side by side":        {[]label{at(20, 9), at(20+wide+0.01, 9)}, false},
		"too close":           {[]label{at(20, 9), at(20+wide-0.01, 9)}, true},
		"too close, reversed": {[]label{at(20+wide-0.01, 9), at(20, 9)}, true},
		"one under the other": {[]label{at(20, 9), at(20, 60)}, false},
	} {
		if got := (&drawing{labels: c.labels}).labelsClash(100); got != c.clash {
			t.Errorf("%s: clash = %v", name, got)
		}
	}
}

// The first node named may be the one an arrow ends at.
func TestAnArrowMayEndAtTheFirstNode(t *testing.T) {
	p := pictureOf(t, "graph TD\nA --> B\nC --> A")
	ways := wayDrawn.FindAllStringSubmatch(p.stream, -1)
	if len(ways) != 2 {
		t.Fatalf("%d arrows drawn, want 2", len(ways))
	}
	if head := figures(t, ways[1][2]); !near(head[0], p.boxes[0].middle()) || !near(head[1], p.boxes[0].y+p.boxes[0].h) {
		t.Errorf("the arrow reaches %v, not %v", head[:2], p.boxes[0])
	}
}

// D follows A and B and E follows C, so D stands to the left of E: what
// counts is the middle of the nodes above and not how many there are.
func TestANodeStandsUnderTheMiddleOfItsParents(t *testing.T) {
	p := pictureOf(t, "graph TD\nA --> E\nB --> D\nC --> D\nA --> D\nF --> G\nF --> E")
	_, f := chartOf(t, "graph TD\nA --> E\nB --> D\nC --> D\nA --> D\nF --> G\nF --> E")
	at := map[string]float64{}
	for i, name := range f.Nodes {
		at[name] = p.boxes[i].middle()
	}
	if at["D"] >= at["G"] {
		t.Errorf("D, under %.0f, %.0f and %.0f, stands at %.0f, right of G at %.0f under %.0f", at["A"], at["B"], at["C"], at["D"], at["G"], at["F"])
	}
}

// A quote is set in from the margin, and so is what stands in it.
func TestAChartAndATableInAQuoteAreSetIn(t *testing.T) {
	chart := "> ```mermaid\n> graph TD\n> A --> B1\n> A --> B2\n> A --> B3\n> A --> B4\n> ```\n"
	streams := strings.Join(contents(t, renderPDF(t, chart, provenance.Attribution{})), "")
	left, right := pageW, 0.0
	for _, m := range boxDrawn.FindAllStringSubmatch(streams, -1) {
		v := figures(t, m[1])
		left, right = min(left, v[0]), max(right, v[0]+v[2])
	}
	if !near(left, marginX+indentStep) || !near(right, pageW-marginX) {
		t.Errorf("the chart goes from %.2f to %.2f", left, right)
	}
	const table = "| A | B |\n| --- | --- |\n| c | d |\n"
	first := func(body string) float64 {
		streams := strings.Join(contents(t, renderPDF(t, body, provenance.Attribution{})), "")
		return figures(t, textSet.FindStringSubmatch(streams)[1])[0]
	}
	if plain, quoted := first(table), first("> "+strings.ReplaceAll(strings.TrimSpace(table), "\n", "\n> ")+"\n"); !near(quoted-plain, indentStep) {
		t.Errorf("a quoted table stands %.2f further in, want %.2f", quoted-plain, indentStep)
	}
}

// The words of a step are made up from the chart, so no sentence owns them.
func TestAStepOfAFlowchartHasNoSource(t *testing.T) {
	_, f := chartOf(t, "graph TD\nA --> B")
	attribution := []provenance.Sentence{{Start: 0, End: 9}}
	for _, spans := range f.steps() {
		for _, s := range attach(spans, attribution) {
			if s.Sentence != -1 {
				t.Errorf("%q is said to come from sentence %d", s.Text, s.Sentence)
			}
		}
	}
}
