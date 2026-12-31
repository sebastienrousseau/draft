// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package render

import (
	"fmt"
	"strings"
)

// A screen reader does not see a page: it reads the structure tree, which
// says what each piece of text is (a heading, a list item, a link) and in
// which order it is read. Every text the layout draws is marked content with
// a number on its page, and belongs to one element here; what is only
// decoration is marked as an artifact and is not read (PDF/UA-2, ISO
// 14289-2).

// elem is one element of the structure tree.
type elem struct {
	tag      string
	attr     string // its attribute dictionary, or empty
	alt      string // what a picture shows, in words
	parent   *elem
	kids     []kid
	attached bool
	id       int // its object number, once written
}

// kid is a child of an element: another element, a piece of marked content
// on a page, or a link's annotation.
type kid struct {
	elem  *elem
	annot *annot
	page  int
	mcid  int
}

// newTags are the elements that came with PDF 2.0; the others are in the
// namespace of PDF 1.7, which is the default one.
var newTags = map[string]bool{"Document": true, "Aside": true, "Em": true, "Strong": true}

// child is a new element under e. It joins the tree when its first content
// is drawn, so children stand in reading order and no element is empty.
func (e *elem) child(tag string) *elem { return &elem{tag: tag, parent: e} }

func (e *elem) attach() {
	if e.attached || e.parent == nil {
		return
	}
	e.attached = true
	e.parent.attach()
	e.parent.kids = append(e.parent.kids, kid{elem: e})
}

// styled is the element for text of s's look inside e: e itself for plain
// text, else a link, strong, emphasis or code element, nested in that order.
func (e *elem) styled(s Span) *elem {
	for _, t := range []struct {
		on  bool
		tag string
	}{{s.Href != "", "Link"}, {s.Style&Bold != 0, "Strong"}, {s.Style&Italic != 0, "Em"}, {s.Style&Code != 0, "Code"}} {
		if t.on {
			e = e.child(t.tag)
		}
	}
	if s.Style&(Sub|Sup) != 0 {
		e = e.child("Span")
		e.attr = textPosition(s.Style)
	}
	return e
}

// textPosition tells a reader that text is an index or a power.
func textPosition(s Style) string {
	if s&Sup != 0 {
		return "<< /O /Layout /TextPosition /Sup >>"
	}
	return "<< /O /Layout /TextPosition /Sub >>"
}

// link is the link element that e is or lies in; its caller knows there is
// one.
func (e *elem) link() *elem {
	for e.tag != "Link" {
		e = e.parent
	}
	return e
}

// listNumbering tells a reader whether to announce numbers or bullets.
func listNumbering(ordered bool) string {
	if ordered {
		return "<< /O /List /ListNumbering /Decimal >>"
	}
	return "<< /O /List /ListNumbering /Disc >>"
}

// writeStructure writes the tree under root and the parent tree, which leads
// from a page's marked content and from a link back to its element.
func (f *pdfFile) writeStructure(doc *elem, l *layout, treeID int) {
	ns := f.add("<< /Type /Namespace /NS (http://iso.org/pdf2/ssn) >>")
	f.number(doc)
	f.writeElem(doc, treeID, ns, l)
	var nums strings.Builder
	for i, p := range l.pages {
		fmt.Fprintf(&nums, " %d [", i)
		for _, e := range p.marks {
			fmt.Fprintf(&nums, " %d 0 R", e.id)
		}
		nums.WriteString(" ]")
	}
	for i, a := range l.annots {
		fmt.Fprintf(&nums, " %d %d 0 R", len(l.pages)+i, a.elem.id)
	}
	parents := f.add("<< /Nums [" + nums.String() + " ] >>")
	f.set(treeID, fmt.Sprintf("<< /Type /StructTreeRoot /K [%d 0 R] /Namespaces [%d 0 R] /ParentTree %d 0 R /ParentTreeNextKey %d >>",
		doc.id, ns, parents, len(l.pages)+len(l.annots)))
}

// number gives e and all below it their object numbers.
func (f *pdfFile) number(e *elem) {
	e.id = f.alloc()
	for _, k := range e.kids {
		if k.elem != nil {
			f.number(k.elem)
		}
	}
}

func (f *pdfFile) writeElem(e *elem, parent, ns int, l *layout) {
	var b strings.Builder
	fmt.Fprintf(&b, "<< /Type /StructElem /S /%s /P %d 0 R", e.tag, parent)
	if newTags[e.tag] {
		fmt.Fprintf(&b, " /NS %d 0 R", ns)
	}
	if e.attr != "" {
		b.WriteString(" /A " + e.attr)
	}
	if e.alt != "" {
		b.WriteString(" /Alt " + textString(e.alt))
	}
	b.WriteString(" /K [")
	for _, k := range e.kids {
		switch {
		case k.elem != nil:
			f.writeElem(k.elem, e.id, ns, l)
			fmt.Fprintf(&b, " %d 0 R", k.elem.id)
		case k.annot != nil:
			fmt.Fprintf(&b, " << /Type /OBJR /Obj %d 0 R /Pg %d 0 R >>", k.annot.id, l.pages[k.annot.page].id)
		default:
			fmt.Fprintf(&b, " << /Type /MCR /Pg %d 0 R /MCID %d >>", l.pages[k.page].id, k.mcid)
		}
	}
	f.set(e.id, b.String()+" ] >>")
}
