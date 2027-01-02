// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package render

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"strings"
)

// Flow is a flowchart: what each node says, and the arrows between them.
//
// A PDF draws it from top to bottom, each node one rank under the last of
// those that lead to it, and says its steps as a list below. The list is
// what a screen reader reads out, so a chart that has no clean drawing (it
// goes in a circle, or is too wide for the page) is not drawn, and nothing
// of it is lost.
type Flow struct {
	Nodes  []string
	Arrows []Arrow
}

// Arrow leads from one node to another, by their places in Nodes.
type Arrow struct {
	From, To int
	Label    string
}

const (
	flowNodes  = 40    // more than these are not read on one page
	boxWidest  = 150.0 // of a node
	boxLeast   = 70.0  // narrower than this, words are cut
	boxPad     = 8.0   // around a node's text
	boxGap     = 16.0  // between two nodes side by side
	rankGap    = 38.0  // between two ranks, where the arrows are
	passWidth  = 6.0   // the room an arrow takes to pass a rank
	flowSize   = 8.5
	flowLead   = flowSize * 1.35
	arrowHead  = 5.0
	flowLabel  = "Flowchart. The list after it has its steps."
	flowShade  = "0.965 0.965 0.973"
	labelPaper = "1 1 1"
)

// spot is a place in a rank: a node, or the point where an arrow to a lower
// rank passes this one. x is its middle, from the drawing's left side.
type spot struct {
	node     int // -1 where an arrow passes
	x, width float64
	above    []*spot // where its arrows come from
	text     [][]atom
}

// drawing is a laid out flowchart.
type drawing struct {
	ranks   [][]*spot
	tops    []float64 // of each rank, from the top of the drawing
	heights []float64
	routes  [][]*spot // for each arrow, the spots it goes by
	labels  []label
	height  float64
}

// label is what an arrow says, in the middle of its first part.
type label struct {
	words []atom
	x, y  float64
}

// ranks is how many arrows lead to each node on the longest way, or false
// when the arrows go in a circle.
func (f *Flow) ranks() ([]int, bool) {
	rank, waits := make([]int, len(f.Nodes)), make([]int, len(f.Nodes))
	for _, a := range f.Arrows {
		waits[a.To]++
	}
	done := 0
	for done < len(waits) {
		next := slices.Index(waits, 0)
		if next < 0 {
			return nil, false
		}
		waits[next] = -1
		done++
		for _, a := range f.Arrows {
			if a.From == next {
				rank[a.To] = max(rank[a.To], rank[next]+1)
				waits[a.To]--
			}
		}
	}
	return rank, true
}

// draw lays f out in room, or returns nil where it has no clean drawing.
func (f *Flow) draw(room float64) (*drawing, error) {
	if len(f.Nodes) > flowNodes {
		return nil, nil
	}
	rank, ok := f.ranks()
	if !ok {
		return nil, nil
	}
	d := f.route(rank)
	width := d.boxWidth(room)
	if width < boxLeast {
		return nil, nil
	}
	if err := d.setBoxes(f, width); err != nil {
		return nil, err
	}
	d.spread(room)
	if err := d.setLabels(f); err != nil {
		return nil, err
	}
	if d.height > pageRoom || d.labelsClash(room) {
		return nil, nil
	}
	return d, nil
}

// route puts every node in its rank and leads each arrow through the ranks
// between its ends.
func (f *Flow) route(rank []int) *drawing {
	d := &drawing{ranks: make([][]*spot, slices.Max(rank)+1)}
	add := func(r, node int) *spot {
		s := &spot{node: node, width: passWidth}
		d.ranks[r] = append(d.ranks[r], s)
		return s
	}
	nodes := make([]*spot, len(f.Nodes))
	for i := range f.Nodes {
		nodes[i] = add(rank[i], i)
	}
	for _, a := range f.Arrows {
		way := []*spot{nodes[a.From]}
		for r := rank[a.From] + 1; r < rank[a.To]; r++ {
			way = append(way, add(r, -1))
		}
		way = append(way, nodes[a.To])
		for i, s := range way[1:] {
			s.above = append(s.above, way[i])
		}
		d.routes = append(d.routes, way)
	}
	return d
}

// boxWidth is the width every node gets: the widest that lets each rank fit.
func (d *drawing) boxWidth(room float64) float64 {
	width := boxWidest
	for _, rank := range d.ranks {
		nodes := 0
		for _, s := range rank {
			if s.node >= 0 {
				nodes++
			}
		}
		passing := float64(len(rank)-nodes) * passWidth
		width = min(width, (room-passing-boxGap*float64(len(rank)-1))/float64(nodes))
	}
	return width
}

// setBoxes sets each node's text and with it the height of its rank.
func (d *drawing) setBoxes(f *Flow, width float64) error {
	for _, rank := range d.ranks {
		lines := 1
		for _, s := range rank {
			if s.node < 0 {
				continue
			}
			words, err := chartWords(f.Nodes[s.node])
			if err != nil {
				return err
			}
			s.width, s.text = width, wrap(words, width-2*boxPad)
			lines = max(lines, len(s.text))
		}
		height := float64(lines)*flowLead + 2*boxPad
		d.tops = append(d.tops, d.height)
		d.heights = append(d.heights, height)
		d.height += height + rankGap
	}
	d.height -= rankGap
	return nil
}

func chartWords(text string) ([]atom, error) {
	words := atoms([]Span{{Text: text, Sentence: -1}}, &elem{})
	for i := range words {
		if err := shape(&words[i], flowSize, false); err != nil {
			return nil, err
		}
	}
	return words, nil
}

// spread sets each rank in the middle of room, its spots in the order of
// what leads to them, so that few arrows cross.
func (d *drawing) spread(room float64) {
	for _, rank := range d.ranks {
		slices.SortStableFunc(rank, func(a, b *spot) int { return cmp.Compare(a.from(), b.from()) })
		x := room + boxGap
		for _, s := range rank {
			x -= s.width + boxGap
		}
		x /= 2
		for _, s := range rank {
			s.x = x + s.width/2
			x += s.width + boxGap
		}
	}
}

// from is the middle of the spots that lead to s.
func (s *spot) from() float64 {
	sum := 0.0
	for _, a := range s.above {
		sum += a.x
	}
	return sum / float64(max(1, len(s.above)))
}

func (d *drawing) setLabels(f *Flow) error {
	for i, a := range f.Arrows {
		words, err := chartWords(a.Label)
		if err != nil {
			return err
		}
		if len(words) == 0 {
			continue
		}
		way := d.routes[i]
		rank := d.rankOf(way[1])
		d.labels = append(d.labels, label{words: words, x: (way[0].x + way[1].x) / 2, y: d.tops[rank] - rankGap/2})
	}
	return nil
}

func (d *drawing) rankOf(s *spot) int {
	return slices.IndexFunc(d.ranks, func(r []*spot) bool { return slices.Contains(r, s) })
}

// labelsClash reports a label that covers another or leaves the page.
func (d *drawing) labelsClash(room float64) bool {
	for i, a := range d.labels {
		half := a.half()
		if a.x-half < 0 || a.x+half > room {
			return true
		}
		for _, b := range d.labels[:i] {
			if a.y == b.y && math.Abs(a.x-b.x) < half+b.half() {
				return true
			}
		}
	}
	return false
}

// half is half the width a label takes, with the paper around it.
func (a label) half() float64 { return lineWidth(a.words)/2 + 3 }

// flowchart draws p's chart above the line, as one picture whose text is
// the list that follows it.
func (l *layout) flowchart(p *para) {
	d, left, top := p.drawing, marginX+p.indent, l.y+p.lead
	p.elem.alt = flowLabel
	p.elem.attr = fmt.Sprintf("<< /O /Layout /Placement /Block /BBox [%s %s %s %s] >>", number(left), number(l.y), number(pageW-marginX), number(top))
	var b strings.Builder
	fmt.Fprintf(&b, "/RGB CS %s SCN /RGB cs %s scn 0.8 w\n", grey, grey)
	for _, way := range d.routes {
		d.arrow(&b, way, left, top)
	}
	for r, rank := range d.ranks {
		for _, s := range rank {
			if s.node >= 0 {
				l.box(&b, s, left, top-d.tops[r], d.heights[r])
			}
		}
	}
	for _, a := range d.labels {
		half := a.half()
		fmt.Fprintf(&b, "/RGB cs %s scn %s %s %s %s re f\n", labelPaper, number(left+a.x-half), number(top-a.y-flowLead/2), number(2*half), number(flowLead))
		l.chartText(&b, a.words, left+a.x, top-a.y-flowSize*0.35)
	}
	l.draw(p.elem, "q\n"+b.String()+"Q\n")
}

// arrow draws one arrow along the spots of way, down to the top of the last.
func (d *drawing) arrow(b *strings.Builder, way []*spot, left, top float64) {
	rank := d.rankOf(way[0])
	from := point{left + way[0].x, top - d.tops[rank] - d.heights[rank]}
	fmt.Fprintf(b, "%s m", from)
	for _, s := range way[1:] {
		rank++
		to := point{left + s.x, top - d.tops[rank]}
		if s.node >= 0 {
			endArrow(b, from, to)
			return
		}
		from = point{to.x, to.y - d.heights[rank]}
		fmt.Fprintf(b, " %s l %s l", to, from)
	}
}

// point is a place on the page.
type point struct{ x, y float64 }

func (p point) String() string { return number(p.x) + " " + number(p.y) }

// endArrow draws the last part of an arrow and its head.
func endArrow(b *strings.Builder, from, to point) {
	long := math.Hypot(to.x-from.x, to.y-from.y)
	dx, dy := (to.x-from.x)/long*arrowHead, (to.y-from.y)/long*arrowHead
	neck := point{to.x - dx, to.y - dy}
	fmt.Fprintf(b, " %s l S\n%s m %s l %s l f\n", neck, to, point{neck.x - dy/2, neck.y + dx/2}, point{neck.x + dy/2, neck.y - dx/2})
}

// box draws a node with its text in the middle.
func (l *layout) box(b *strings.Builder, s *spot, left, top, height float64) {
	fmt.Fprintf(b, "/RGB cs %s scn %s %s %s %s re B\n", flowShade, number(left+s.x-s.width/2), number(top-height), number(s.width), number(height))
	y := top - (height-float64(len(s.text))*flowLead)/2 - flowSize
	for i, words := range s.text {
		l.chartText(b, words, left+s.x, y-float64(i)*flowLead)
	}
}

// chartText writes words with their middle at x.
func (l *layout) chartText(b *strings.Builder, words []atom, x, y float64) {
	fmt.Fprintf(b, "BT /RGB cs %s scn\n%sET\n", ink, l.words(words, x-lineWidth(words)/2, y, flowSize))
}
