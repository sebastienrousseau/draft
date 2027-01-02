// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package render

import (
	"fmt"
	"strings"

	"github.com/sebastienrousseau/draft/internal/qr"
)

// qrSize is the side of a printed code without its margin: 25 mm, which a
// telephone reads from the distance a page is held at.
const qrSize = 71.0

// qrGap is the room above a code, beside its own margin.
const qrGap = 14.0

// address closes the article with where to go from paper: a QR code and,
// beside it, the same address in letters. It is the document the article was
// made from, or else the publisher's site; with neither there is no code.
func (l *layout) address(doc *elem, meta Meta) {
	says, uri := "Read the original document", meta.Original
	if uri == "" {
		says, uri = "More from the publisher", meta.Site
	}
	code, err := qr.Encode(uri)
	if uri == "" || err != nil {
		return // an address too long for a code is one nobody would scan
	}
	module := qrSize / float64(len(code))
	margin := module * qr.Margin
	c := &composer{}
	c.text(doc, []Span{{Text: says, Style: Bold, Sentence: -1}}, qrSize+2*margin)
	c.text(doc, []Span{{Text: uri, Href: safeURL(uri), Sentence: -1}}, qrSize+2*margin)
	for i := range c.paras {
		c.setNote(i)
	}
	rows, err := setRows(c.paras)
	if err != nil {
		return // it has a character the fonts lack, which is no reason to lose the PDF
	}
	l.makeRoom(qrGap + max(qrSize+2*margin, heightOf(rows)))
	top := l.y - margin
	if !l.fresh {
		top -= qrGap
	}
	l.figure(doc, code, top, "QR code that opens "+uri)
	l.y, l.fresh = top, true
	for _, r := range rows {
		l.row(r)
	}
	l.y = min(l.y, top-qrSize-margin)
}

// figure draws code below top at the left margin, as a picture described by
// alt. Dark modules that touch in a row are one rectangle, so that no hairline
// shows between them.
func (l *layout) figure(doc *elem, code qr.Code, top float64, alt string) {
	e, side := doc.child("Figure"), qrSize/float64(len(code))
	e.alt = alt
	e.attr = fmt.Sprintf("<< /O /Layout /Placement /Block /BBox [%s %s %s %s] >>", number(marginX), number(top-qrSize), number(marginX+qrSize), number(top))
	var b strings.Builder
	fmt.Fprintf(&b, "q %.5f 0 0 %.5f %s %s cm\n", side, -side, number(marginX), number(top))
	for y, row := range code {
		for x := 0; x < len(row); x++ {
			from := x
			for x < len(row) && row[x] {
				x++
			}
			if x > from {
				fmt.Fprintf(&b, "%d %d %d 1 re\n", from, y, x-from)
			}
		}
	}
	l.draw(e, "/RGB cs "+ink+" scn\n"+b.String()+"f\nQ\n")
}
