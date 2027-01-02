// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package render

// A page ends where a reader would turn it: never between a heading and its
// text, a quotation and its source, or a short section's lines, and never
// with one line of a paragraph alone.

// row is one line of a paragraph, ready to draw.
type row struct {
	para   *para
	atoms  []atom
	marker atom    // the list marker, on the first line
	hang   float64 // how far the text is moved in to clear the marker
	before float64 // the space above it
	first  bool
	keep   bool // the page does not end after it
}

func (r row) height() float64 { return r.before + r.para.lead }

const pageRoom = pageH - marginTop - marginBottom

// setRows gives every paragraph its glyphs and breaks it into lines.
func setRows(paras []para) ([]row, error) {
	var rows []row
	after := 0.0
	for i := range paras {
		p := &paras[i]
		if err := setColumns(paras[i : i+p.rows]); err != nil {
			return nil, err
		}
		lines, err := p.lines()
		if err != nil {
			return nil, err
		}
		if len(lines) == 0 {
			continue
		}
		lines[0].before = max(after, p.before)
		after = p.after
		rows = append(rows, lines...)
	}
	keepSections(rows)
	return rows, nil
}

// lines shapes p and wraps it. A paragraph of up to three lines stays whole;
// a longer one leaves two lines together at each end.
func (p *para) lines() ([]row, error) {
	if p.cells != nil {
		return p.tableRow(), nil
	}
	if p.flow != nil {
		return p.chartRow()
	}
	if p.rule {
		return []row{{para: p, first: true}}, nil
	}
	for i := range p.atoms {
		if err := shape(&p.atoms[i], p.size, p.bold); err != nil {
			return nil, err
		}
	}
	marker, hang := p.markerAtom()
	var out []row
	for _, l := range wrap(p.atoms, pageW-2*marginX-p.indent-hang) {
		out = append(out, row{para: p, atoms: l, marker: marker, hang: hang})
	}
	if len(out) > 0 {
		p.keepLines(out)
	}
	return out, nil
}

// chartRow is p's drawing as one row, or none where it has no clean one.
func (p *para) chartRow() (rows []row, err error) {
	p.drawing, err = p.flow.draw(pageW - 2*marginX - p.indent)
	if p.drawing == nil {
		return nil, err
	}
	p.lead = p.drawing.height
	return []row{{para: p, first: true, keep: true}}, nil
}

// keepLines marks the lines of p that the page does not end after.
func (p *para) keepLines(lines []row) {
	last := len(lines) - 1
	lines[0].first = true
	for i := range lines[:last] {
		lines[i].keep = last < 3 || i == 0 || i == last-1
	}
	lines[last].keep = p.keep
}

// markerAtom is the list marker, shaped, and the room it takes.
func (p *para) markerAtom() (atom, float64) {
	if p.marker == "" {
		return atom{}, 0
	}
	m := atom{runes: []rune(p.marker)}
	_ = shape(&m, p.size, false) // a bullet or digits, which the face has
	return m, max(indentStep*0.8, m.width()+m.spaceW)
}

// keepSections keeps a section that takes no more than a third of a page on
// one page: its heading and all its lines up to the next heading.
func keepSections(rows []row) {
	for len(rows) > 0 {
		n := 1
		for n < len(rows) && !rows[n].opensSection() {
			n++
		}
		if section := rows[:n]; rows[0].opensSection() && heightOf(section) <= pageRoom/3 {
			for i := range section[:n-1] {
				section[i].keep = true
			}
		}
		rows = rows[n:]
	}
}

func (r row) opensSection() bool { return r.first && r.para.level > 0 }

func heightOf(rows []row) (sum float64) {
	for _, r := range rows {
		sum += r.height()
	}
	return sum
}

// place draws rows from the top of the page, each with the ones it is kept
// with, and starts a page where they do not fit. What is taller than a page
// ends it anywhere.
func (l *layout) place(rows []row) {
	for len(rows) > 0 {
		n := 1
		for rows[n-1].keep && n < len(rows) {
			n++
		}
		l.makeRoom(heightOf(rows[:n]))
		for _, r := range rows[:n] {
			l.makeRoom(r.height())
			l.row(r)
		}
		rows = rows[n:]
	}
}

func (l *layout) makeRoom(height float64) {
	if !l.fits(height) {
		l.newPage()
	}
}

// fits reports whether height more points fit on the page. On a fresh page
// everything does, since a new one would not be any longer.
func (l *layout) fits(height float64) bool {
	return l.fresh || l.y-height >= marginBottom
}
