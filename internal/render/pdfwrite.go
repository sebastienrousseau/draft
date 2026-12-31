// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package render

import (
	"bytes"
	"compress/zlib"
	"fmt"
	"sort"
	"strings"
	"unicode/utf16"
)

// Objects are numbered in a fixed order, so the cross-reference table can
// be written in one pass: 1 the catalogue, 2 the page tree, 3 the document
// information, then five for each face the article uses (fontObjs), then
// for each page its page object and content stream, then the link
// annotations.
const fontObjs = 5

type pdfFile struct {
	b    bytes.Buffer
	offs []int
}

func (f *pdfFile) object(body string) {
	f.offs = append(f.offs, f.b.Len())
	fmt.Fprintf(&f.b, "%d 0 obj\n%s\nendobj\n", len(f.offs), body)
}

func (l *layout) document(meta Meta) ([]byte, error) {
	if len(l.pages) == 0 {
		l.newPage()
	}
	var used []int
	for face := range faceCount {
		if len(l.used[face]) > 0 {
			used = append(used, face)
		}
	}
	firstPage := 4 + fontObjs*len(used)
	pageObj := func(i int) int { return firstPage + 2*i }
	annotObj := firstPage + 2*len(l.pages)
	f := &pdfFile{}
	f.b.WriteString("%PDF-1.4\n%\xe2\xe3\xcf\xd3\n")
	f.object(l.catalog(meta, pageObj))
	kids := make([]string, len(l.pages))
	for i := range l.pages {
		kids[i] = fmt.Sprintf("%d 0 R", pageObj(i))
	}
	f.object(fmt.Sprintf("<< /Type /Pages /Kids [%s] /Count %d >>", strings.Join(kids, " "), len(l.pages)))
	f.object("<< /Producer (draft) /Title " + textString(l.a.name()) + " >>")
	var fonts []string
	for k, face := range used {
		first := 4 + fontObjs*k
		fonts = append(fonts, fmt.Sprintf("/F%d %d 0 R", face+1, first))
		l.writeFont(f, face, first)
	}
	for i := range l.pages {
		f.object(l.page(i, pageObj(i)+1, annotObj, fonts))
		f.stream("", deflate(l.pages[i].String()))
	}
	for _, a := range l.annots {
		f.object(fmt.Sprintf("<< /Type /Annot /Subtype /Link /Rect [%s %s %s %s] /Border [0 0 0] /A << /Type /Action /S /URI /URI %s >> >>",
			number(a.x0), number(a.y0), number(a.x1), number(a.y1), literal(a.uri)))
	}
	xref := f.b.Len()
	fmt.Fprintf(&f.b, "xref\n0 %d\n0000000000 65535 f \n", len(f.offs)+1)
	for _, o := range f.offs {
		fmt.Fprintf(&f.b, "%010d 00000 n \n", o)
	}
	fmt.Fprintf(&f.b, "trailer\n<< /Size %d /Root 1 0 R /Info 3 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(f.offs)+1, xref)
	return f.b.Bytes(), nil
}

func (f *pdfFile) stream(dict, data string) {
	f.object(fmt.Sprintf("<< /Length %d /Filter /FlateDecode%s >>\nstream\n%s\nendstream", len(data), dict, data))
}

// catalog is the document catalogue, with the claim destinations in name
// order so the same article gives the same bytes.
func (l *layout) catalog(meta Meta, pageObj func(int) int) string {
	sort.SliceStable(l.dests, func(i, j int) bool { return l.dests[i].name < l.dests[j].name })
	var d strings.Builder
	for _, x := range l.dests {
		fmt.Fprintf(&d, " /%s [%d 0 R /XYZ %s %s null]", x.name, pageObj(x.page), number(x.x), number(x.y))
	}
	cat := "<< /Type /Catalog /Pages 2 0 R /Dests <<" + d.String() + " >>"
	if meta.Lang != "" {
		cat += " /Lang " + textString(meta.Lang)
	}
	return cat + " >>"
}

func (l *layout) page(i, content, firstAnnot int, fonts []string) string {
	var refs []string
	for k, a := range l.annots {
		if a.page == i {
			refs = append(refs, fmt.Sprintf("%d 0 R", firstAnnot+k))
		}
	}
	s := fmt.Sprintf("<< /Type /Page /Parent 2 0 R /MediaBox [0 0 %s %s] /Resources << /Font << %s >> >> /Contents %d 0 R",
		number(pageW), number(pageH), strings.Join(fonts, " "), content)
	if len(refs) > 0 {
		s += " /Annots [" + strings.Join(refs, " ") + "]"
	}
	return s + " >>"
}

// deflate compresses a content stream. zlib writing to memory has no error
// to report: bytes.Buffer never fails a write.
func deflate(s string) string {
	var b bytes.Buffer
	w := zlib.NewWriter(&b)
	_, _ = w.Write([]byte(s))
	_ = w.Close()
	return b.String()
}

// textString writes s as a PDF text string in UTF-16, which holds any
// character, for the title and language the reader's viewer shows.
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
	return "(" + pdfEscape([]byte(s)) + ")"
}
