// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package render

import (
	"bytes"
	"compress/zlib"
	"crypto/sha256"
	"fmt"
	"sort"
	"strings"
	"unicode/utf16"
)

// pdfFile is the objects of a PDF by number, from 1. An object can be given
// its number before its content is known, since pages, structure and links
// all name one another.
type pdfFile struct {
	objects []string
}

func (f *pdfFile) alloc() int {
	f.objects = append(f.objects, "")
	return len(f.objects)
}

func (f *pdfFile) set(id int, body string) { f.objects[id-1] = body }

func (f *pdfFile) add(body string) int {
	id := f.alloc()
	f.set(id, body)
	return id
}

func (f *pdfFile) stream(dict, data string) int {
	return f.add(fmt.Sprintf("<< /Length %d%s >>\nstream\n%s\nendstream", len(data), dict, data))
}

// packed adds a compressed stream.
func (f *pdfFile) packed(dict, data string) int {
	return f.stream(" /Filter /FlateDecode"+dict, deflate(data))
}

// bytes is the whole file. Its identifier comes from its content, so the
// same article gives the same bytes.
func (f *pdfFile) bytes(root int) []byte {
	var b bytes.Buffer
	b.WriteString("%PDF-2.0\n%\xe2\xe3\xcf\xd3\n")
	offs := make([]int, len(f.objects))
	for i, o := range f.objects {
		offs[i] = b.Len()
		fmt.Fprintf(&b, "%d 0 obj\n%s\nendobj\n", i+1, o)
	}
	id := sha256.Sum256(b.Bytes())
	xref := b.Len()
	fmt.Fprintf(&b, "xref\n0 %d\n0000000000 65535 f \n", len(offs)+1)
	for _, o := range offs {
		fmt.Fprintf(&b, "%010d 00000 n \n", o)
	}
	fmt.Fprintf(&b, "trailer\n<< /Size %d /Root %d 0 R /ID [<%X> <%X>] >>\nstartxref\n%d\n%%%%EOF\n", len(offs)+1, root, id[:16], id[:16], xref)
	return b.Bytes()
}

// document writes the layout as a file.
func (l *layout) document(doc *elem, meta Meta) []byte {
	f := &pdfFile{}
	root, pages, tree := f.alloc(), f.alloc(), f.alloc()
	for _, p := range l.pages {
		p.id = f.alloc()
	}
	for _, a := range l.annots {
		a.id = f.alloc()
	}
	l.writePages(f, pages)
	l.writeLinks(f)
	f.writeStructure(doc, l, tree)
	producer := strings.TrimSpace("draft " + meta.Version)
	cat := fmt.Sprintf("<< /Type /Catalog /Pages %d 0 R /StructTreeRoot %d 0 R /MarkInfo << /Marked true >> /Metadata %d 0 R",
		pages, tree, f.stream(" /Type /Metadata /Subtype /XML", metadata(l.a.name(), producer, meta))) + l.openingView(doc)
	if meta.Lang != "" {
		cat += " /Lang " + textString(meta.Lang)
	}
	names, files := f.attach(meta.files, meta.Modified)
	if len(l.dests) > 0 {
		names += fmt.Sprintf(" /Dests %d 0 R", l.writeDests(f))
	}
	cat += " /AF [" + files + " ] /Names <<" + names + " >>"
	if len(l.bookmarks) > 0 {
		cat += fmt.Sprintf(" /Outlines %d 0 R", l.writeOutline(f))
	}
	f.set(root, cat+" >>")
	return f.bytes(root)
}

// openingView is how the file opens and prints: at the top of its first page,
// as large as its reader has set their viewer to, pages below one another, the bookmarks beside them where there is
// more than the title to go to, the article's title in the title bar and every
// menu in its place; and on paper of the page's size, unscaled, on both sides,
// bound at the left.
func (l *layout) openingView(doc *elem) string {
	mode := "/UseNone"
	if len(l.bookmarks) > 1 {
		mode = "/UseOutlines"
	}
	return fmt.Sprintf(" /PageMode %s /PageLayout /OneColumn /OpenAction << /Type /Action /S /GoTo /D [%d 0 R /XYZ 0 %s null] /SD [%d 0 R /XYZ 0 %s null] >>"+
		" /ViewerPreferences << /DisplayDocTitle true /HideMenubar false /HideToolbar false /HideWindowUI false /FitWindow false /CenterWindow false"+
		" /NonFullScreenPageMode %s /Direction /L2R /PrintScaling /None /Duplex /DuplexFlipLongEdge /PickTrayByPDFSize true >>",
		mode, l.pages[0].id, number(pageH), doc.id, number(pageH), mode)
}

// colours is the page's colour space: red, green and blue as sRGB defines
// them, so a colour does not depend on the screen or the printer.
const colours = "[/CalRGB << /WhitePoint [0.9505 1 1.089] /Gamma [2.2 2.2 2.2]" +
	" /Matrix [0.4124 0.2126 0.0193 0.3576 0.7152 0.1192 0.1805 0.0722 0.9505] >>]"

func (l *layout) writePages(f *pdfFile, tree int) {
	var fonts, kids strings.Builder
	for face := range faceCount {
		if len(l.drawn[face]) > 0 {
			fmt.Fprintf(&fonts, " /F%d %d 0 R", face+1, l.writeFont(f, face))
		}
	}
	resources := f.add("<< /Font <<" + fonts.String() + " >> /ColorSpace << /RGB " + colours + " >> >>")
	for i, p := range l.pages {
		fmt.Fprintf(&kids, " %d 0 R", p.id)
		content := f.packed("", p.b.String())
		s := fmt.Sprintf("<< /Type /Page /Parent %d 0 R /MediaBox [0 0 %s %s] /Resources %d 0 R /Contents %d 0 R /StructParents %d /Tabs /S",
			tree, number(pageW), number(pageH), resources, content, i)
		var links strings.Builder
		for _, a := range l.annots {
			if a.page == i {
				fmt.Fprintf(&links, " %d 0 R", a.id)
			}
		}
		if links.Len() > 0 {
			s += " /Annots [" + links.String() + " ]"
		}
		f.set(p.id, s+" >>")
	}
	f.set(tree, fmt.Sprintf("<< /Type /Pages /Kids [%s ] /Count %d >>", kids.String(), len(l.pages)))
}

// writeLinks writes the link annotations: printed (F 4), described by their
// words, and tied to their elements.
func (l *layout) writeLinks(f *pdfFile) {
	for i, a := range l.annots {
		f.set(a.id, fmt.Sprintf("<< /Type /Annot /Subtype /Link /F 4 /Rect [%s %s %s %s] /Border [0 0 0] /Contents %s /StructParent %d /A << /Type /Action /S /URI /URI %s >> >>",
			number(a.x0), number(a.y0), number(a.x1), number(a.y1), textString(a.text), len(l.pages)+i, literal(a.uri)))
	}
}

// target is where d leads, as a place on a page and as an element: a screen
// reader goes to the element.
func (l *layout) target(d dest) string {
	at := fmt.Sprintf("/XYZ %s %s null]", number(d.x), number(d.y))
	return fmt.Sprintf("/D [%d 0 R %s /SD [%d 0 R %s", l.pages[d.page].id, at, d.elem.id, at)
}

// writeDests writes the claim destinations, in name order as a name tree
// must be.
func (l *layout) writeDests(f *pdfFile) int {
	sort.Slice(l.dests, func(i, j int) bool { return l.dests[i].name < l.dests[j].name })
	var names strings.Builder
	for _, d := range l.dests {
		fmt.Fprintf(&names, " (%s) << %s >>", d.name, l.target(d))
	}
	return f.add("<< /Names [" + names.String() + " ] >>")
}

// writeOutline writes the headings as bookmarks, each under the nearest one
// above it with a lower level.
func (l *layout) writeOutline(f *pdfFile) int {
	root := f.alloc()
	ids := make([]int, len(l.bookmarks))
	for i := range ids {
		ids[i] = f.alloc()
	}
	kids := map[int][]int{} // by the parent's place, -1 for the outline itself
	for i := range l.bookmarks {
		p := l.above(i)
		kids[p] = append(kids[p], i)
	}
	for parent, group := range kids {
		up := root
		if parent >= 0 {
			up = ids[parent]
		}
		for k, i := range group {
			s := fmt.Sprintf("<< /Title %s /Parent %d 0 R /A << /Type /Action /S /GoTo %s >>", textString(l.bookmarks[i].title), up, l.target(l.bookmarks[i].at))
			if k > 0 {
				s += fmt.Sprintf(" /Prev %d 0 R", ids[group[k-1]])
			}
			if k+1 < len(group) {
				s += fmt.Sprintf(" /Next %d 0 R", ids[group[k+1]])
			}
			f.set(ids[i], s+ends(kids, i, ids)+" >>")
		}
	}
	f.set(root, "<< /Type /Outlines"+ends(kids, -1, ids)+" >>")
	return root
}

// above is the bookmark i belongs under, or -1.
func (l *layout) above(i int) int {
	p := i - 1
	for p >= 0 && l.bookmarks[p].level >= l.bookmarks[i].level {
		p--
	}
	return p
}

// ends names the first and last bookmark under i and counts all of them, so
// that they are shown.
func ends(kids map[int][]int, i int, ids []int) string {
	group := kids[i]
	if len(group) == 0 {
		return ""
	}
	return fmt.Sprintf(" /First %d 0 R /Last %d 0 R /Count %d", ids[group[0]], ids[group[len(group)-1]], under(kids, i))
}

func under(kids map[int][]int, i int) int {
	n := len(kids[i])
	for _, k := range kids[i] {
		n += under(kids, k)
	}
	return n
}

// deflate compresses a stream. zlib writing to memory has no error to
// report: bytes.Buffer never fails a write.
func deflate(s string) string {
	var b bytes.Buffer
	w := zlib.NewWriter(&b)
	_, _ = w.Write([]byte(s))
	_ = w.Close()
	return b.String()
}

// textString writes s as a PDF text string in UTF-16, which holds any
// character, for what a viewer shows or reads out.
func textString(s string) string {
	var b strings.Builder
	b.WriteString("<FEFF")
	for _, u := range utf16.Encode([]rune(s)) {
		fmt.Fprintf(&b, "%04X", u)
	}
	return b.String() + ">"
}

// literal writes an ASCII string, such as a URI, as a PDF literal string.
func literal(s string) string {
	return "(" + strings.NewReplacer(`\`, `\\`, `(`, `\(`, `)`, `\)`).Replace(s) + ")"
}
