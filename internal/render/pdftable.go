// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package render

import "slices"

// cell is one cell of a table's row.
type cell struct {
	atoms    []atom
	lines    [][]atom
	elem     *elem
	x, width float64
	bold     bool
	side     Side
}

// start is how far into the cell a line begins.
func (c *cell) start(line []atom) float64 {
	return (c.width - lineWidth(line)) * float64(c.side) / 2
}

const (
	cellGap = 14.0 // between two columns
	cellPad = 5.0  // above and below a row's text
)

// table adds a table, a paragraph for each row. Its columns are named by the
// header, which a screen reader says with each cell.
func (c *composer) table(in *elem, bl Block, indent float64) {
	t := in.child("Table")
	head, body := t.child("THead"), t.child("TBody")
	var rows []para
	for i, r := range bl.Rows {
		group, tag, attr := body, "TD", ""
		if i == 0 {
			group, tag, attr = head, "TH", "<< /O /Table /Scope /Column >>"
		}
		tr := group.child("TR")
		p := para{size: noteSize, lead: noteSize * 1.4, color: ink, indent: indent, elem: tr, keep: i+1 < len(bl.Rows)}
		for k, spans := range r {
			e := tr.child(tag)
			e.attr = attr
			p.cells = append(p.cells, &cell{atoms: atoms(spans, e), elem: e, bold: i == 0, side: bl.Sides[k]})
		}
		rows = append(rows, p)
	}
	rows[0].before, rows[0].rows, rows[len(rows)-1].after = 8, len(rows), 14
	c.paras = append(c.paras, rows...)
}

// setColumns shapes the cells of a table and gives each column its width:
// that of its longest word, and of what is left a share by how much more its
// longest cell would take. Other paragraphs come without rows.
func setColumns(rows []para) error {
	if len(rows) == 0 {
		return nil
	}
	least := make([]float64, len(rows[0].cells))
	most := make([]float64, len(least))
	for _, p := range rows {
		for i, c := range p.cells {
			for k := range c.atoms {
				if err := shape(&c.atoms[k], p.size, c.bold); err != nil {
					return err
				}
				least[i] = max(least[i], c.atoms[k].width())
			}
			most[i] = max(most[i], lineWidth(c.atoms))
		}
	}
	room := pageW - 2*marginX - rows[0].indent - cellGap*float64(len(least)-1)
	x := 0.0
	widths := shares(least, most, room)
	for i, w := range widths {
		for _, p := range rows {
			p.cells[i].x, p.cells[i].width = x, w
		}
		x += w + cellGap
	}
	return nil
}

// shares divides room among columns that need at least and would like most.
// Where not even the least fits, each gets an equal part and words are cut.
func shares(least, most []float64, room float64) []float64 {
	needed, wanted := total(least), total(most)
	if needed > room {
		least, most, needed, wanted = make([]float64, len(least)), nil, 0, 0
	}
	spare := (room - needed) / float64(len(least))
	out := slices.Clone(least)
	for i := range out {
		if wanted > needed {
			spare = (room - needed) * (most[i] - out[i]) / (wanted - needed)
		}
		out[i] += spare
	}
	return out
}

func total(widths []float64) (sum float64) {
	for _, w := range widths {
		sum += w
	}
	return sum
}

// tableRow is p as one row, as high as its highest cell.
func (p *para) tableRow() []row {
	lines := 1
	for _, c := range p.cells {
		c.lines = wrap(c.atoms, c.width)
		lines = max(lines, len(c.lines))
	}
	p.line = p.lead
	p.lead = p.line*float64(lines) + 2*cellPad
	return []row{{para: p, first: true, keep: p.keep}}
}

// tableRow draws a row above its line. An empty cell is in the structure
// too: without it the cells after it would be under the wrong header.
func (l *layout) tableRow(p *para) {
	foot := l.y
	for _, c := range p.cells {
		c.elem.attach()
		set := *p
		set.elem = c.elem
		for i, words := range c.lines {
			l.y = foot + p.lead - cellPad - p.line*float64(i+1) + p.size*0.3
			l.line(words, &set, marginX+p.indent+c.x+c.start(words))
		}
	}
	l.y = foot
	l.artifact("/Type /Layout", strokeLine(marginX+p.indent, foot, pageW-marginX, hairline))
}
