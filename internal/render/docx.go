// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package render

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"
)

// A DOCX is a zip of XML parts. This writes the fewest parts Word, LibreOffice
// and Pages open without repair: content types, the package and document
// relationships, styles, core properties and the document. Lists are written
// as indented paragraphs with their bullet or number as text, which every
// reader shows the same way, rather than through a numbering part.
//
// Each sentence that rests on claims is wrapped in one hidden bookmark per
// claim ("_" makes Word hide it), named for the claim and the sentence, so
// the claim IDs travel with the text into any editor that keeps bookmarks.

// zipTime is every part's modification time, so the same article gives the
// same bytes.
var zipTime = time.Date(1980, 1, 1, 0, 0, 0, 0, time.UTC)

const (
	wordNS = `xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"`
	relNS  = `xmlns="http://schemas.openxmlformats.org/package/2006/relationships"`
	relDoc = "http://schemas.openxmlformats.org/officeDocument/2006/relationships/"
)

const contentTypes = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"><Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/><Default Extension="xml" ContentType="application/xml"/><Override PartName="/word/document.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.document.main+xml"/><Override PartName="/word/styles.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.styles+xml"/><Override PartName="/docProps/core.xml" ContentType="application/vnd.openxmlformats-package.core-properties+xml"/></Types>`

const packageRels = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Relationships ` + relNS + `><Relationship Id="rId1" Type="` + relDoc + `officeDocument" Target="word/document.xml"/><Relationship Id="rId2" Type="http://schemas.openxmlformats.org/package/2006/relationships/metadata/core-properties" Target="docProps/core.xml"/></Relationships>`

// docxStyles names the built-in styles by their built-in IDs, so Word lists
// the headings in its navigation pane, plus Lead and Code for draft's own.
var docxStyles = func() string {
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` + "\n<w:styles " + wordNS + ">")
	b.WriteString(`<w:docDefaults><w:rPrDefault><w:rPr><w:rFonts w:ascii="Georgia" w:hAnsi="Georgia" w:cs="Georgia"/><w:sz w:val="22"/></w:rPr></w:rPrDefault><w:pPrDefault><w:pPr><w:spacing w:after="160" w:line="276" w:lineRule="auto"/></w:pPr></w:pPrDefault></w:docDefaults>`)
	b.WriteString(`<w:style w:type="paragraph" w:default="1" w:styleId="Normal"><w:name w:val="Normal"/></w:style>`)
	b.WriteString(`<w:style w:type="paragraph" w:styleId="Title"><w:name w:val="Title"/><w:basedOn w:val="Normal"/><w:pPr><w:outlineLvl w:val="0"/></w:pPr><w:rPr><w:b/><w:sz w:val="48"/></w:rPr></w:style>`)
	for level, size := range []int{36, 30, 26, 24, 22, 22} {
		fmt.Fprintf(&b, `<w:style w:type="paragraph" w:styleId="Heading%d"><w:name w:val="heading %d"/><w:basedOn w:val="Normal"/><w:pPr><w:keepNext/><w:spacing w:before="240"/><w:outlineLvl w:val="%d"/></w:pPr><w:rPr><w:b/><w:sz w:val="%d"/></w:rPr></w:style>`, level+1, level+1, level+1, size)
	}
	b.WriteString(`<w:style w:type="paragraph" w:styleId="Quote"><w:name w:val="Quote"/><w:basedOn w:val="Normal"/><w:pPr><w:pBdr><w:left w:val="single" w:sz="12" w:space="8" w:color="888888"/></w:pBdr><w:ind w:left="360"/></w:pPr></w:style>`)
	b.WriteString(`<w:style w:type="paragraph" w:customStyle="1" w:styleId="Lead"><w:name w:val="Lead"/><w:basedOn w:val="Quote"/></w:style>`)
	b.WriteString(`<w:style w:type="paragraph" w:customStyle="1" w:styleId="CellCenter"><w:name w:val="Cell Center"/><w:basedOn w:val="Normal"/><w:pPr><w:jc w:val="center"/></w:pPr></w:style>`)
	b.WriteString(`<w:style w:type="paragraph" w:customStyle="1" w:styleId="CellRight"><w:name w:val="Cell Right"/><w:basedOn w:val="Normal"/><w:pPr><w:jc w:val="right"/></w:pPr></w:style>`)
	b.WriteString(`<w:style w:type="character" w:customStyle="1" w:styleId="Code"><w:name w:val="Code"/><w:rPr><w:rFonts w:ascii="Courier New" w:hAnsi="Courier New" w:cs="Courier New"/></w:rPr></w:style>`)
	b.WriteString(`<w:style w:type="character" w:styleId="Hyperlink"><w:name w:val="Hyperlink"/><w:rPr><w:color w:val="0563C1"/><w:u w:val="single"/></w:rPr></w:style>`)
	b.WriteString("</w:styles>")
	return b.String()
}()

func writeDOCX(a Article, meta Meta) ([]byte, error) {
	d := &docxWriter{a: a, links: map[string]string{}}
	if err := d.document(); err != nil {
		return nil, err
	}
	var out bytes.Buffer
	z := zip.NewWriter(&out)
	for _, part := range []struct{ name, body string }{
		{"[Content_Types].xml", contentTypes},
		{"_rels/.rels", packageRels},
		{"docProps/core.xml", coreProps(a.name(), meta)},
		{"word/_rels/document.xml.rels", d.rels()},
		{"word/styles.xml", docxStyles},
		{"word/document.xml", d.body.String()},
	} {
		// The zip goes to memory, which never fails a write, and every
		// header is one of these fixed, valid names: there is no error
		// for CreateHeader, Write or Close to report.
		w, _ := z.CreateHeader(&zip.FileHeader{Name: part.name, Method: zip.Deflate, Modified: zipTime})
		_, _ = w.Write([]byte(part.body))
	}
	_ = z.Close()
	return out.Bytes(), nil
}

// coreProps are the properties Word lists for a file.
func coreProps(title string, m Meta) string {
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` + "\n" +
		`<cp:coreProperties xmlns:cp="http://schemas.openxmlformats.org/package/2006/metadata/core-properties" xmlns:dc="http://purl.org/dc/elements/1.1/" xmlns:dcterms="http://purl.org/dc/terms/" xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance">`)
	author := m.Author
	if author == "" {
		author = "draft"
	}
	for _, p := range [][2]string{
		{"dc:title", title}, {"dc:creator", author}, {"dc:description", m.Description},
		{"cp:keywords", strings.Join(m.Keywords, ", ")}, {"dc:language", m.Lang},
	} {
		if p[1] != "" {
			fmt.Fprintf(&b, "<%s>%s</%s>", p[0], xmlText(p[1]), p[0])
		}
	}
	if !m.Created.IsZero() {
		fmt.Fprintf(&b, `<dcterms:created xsi:type="dcterms:W3CDTF">%s</dcterms:created><dcterms:modified xsi:type="dcterms:W3CDTF">%s</dcterms:modified>`,
			m.Created.UTC().Format(time.RFC3339), m.Modified.UTC().Format(time.RFC3339))
	}
	return b.String() + "</cp:coreProperties>"
}

// docxWriter writes the document part and collects the links it needs
// relationships for.
type docxWriter struct {
	a        Article
	body     strings.Builder
	links    map[string]string // URL to relationship ID
	order    []string
	bookmark int
	err      error
}

func (d *docxWriter) document() error {
	d.body.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` + "\n<w:document " + wordNS + "><w:body>")
	if d.a.Title != "" {
		d.para("Title", "", []Span{{Text: d.a.Title, Sentence: -1}})
	}
	d.blocks(d.a.Blocks, "")
	d.body.WriteString(`<w:sectPr><w:pgSz w:w="11906" w:h="16838"/><w:pgMar w:top="1440" w:right="1440" w:bottom="1440" w:left="1440" w:header="708" w:footer="708" w:gutter="0"/></w:sectPr></w:body></w:document>`)
	return d.err
}

// blocks writes blocks with style as the paragraph style of the plain
// paragraphs among them: a quote's and the lead's take theirs.
func (d *docxWriter) blocks(blocks []Block, style string) {
	for _, bl := range blocks {
		switch bl.Kind {
		case Heading:
			d.para("Heading"+strconv.Itoa(bl.Level), "", bl.Spans)
		case List:
			d.list(bl, style)
		case Quote:
			d.blocks(bl.Children, "Quote")
		case Lead:
			d.blocks(bl.Children, "Lead")
		case Table:
			d.table(bl)
		case CodeBlock:
			for _, l := range bl.Items {
				d.para("", "", l)
			}
		case Rule:
			d.body.WriteString(`<w:p><w:pPr><w:pBdr><w:bottom w:val="single" w:sz="6" w:space="1" w:color="888888"/></w:pBdr></w:pPr></w:p>`)
		default:
			d.para(style, "", bl.Spans)
		}
	}
}

// cellStyle is the paragraph style for the side a column is set to.
var cellStyle = [...]string{Left: "", Center: "CellCenter", Right: "CellRight"}

// table writes a table whose header is marked as one, so that a screen
// reader names a cell's column and Word repeats it on every page.
func (d *docxWriter) table(bl Block) {
	d.body.WriteString(`<w:tbl><w:tblPr><w:tblW w:w="5000" w:type="pct"/><w:tblBorders><w:bottom w:val="single" w:sz="4" w:space="0" w:color="888888"/><w:insideH w:val="single" w:sz="4" w:space="0" w:color="888888"/></w:tblBorders><w:tblLook w:val="0020" w:firstRow="1"/></w:tblPr><w:tblGrid>`)
	d.body.WriteString(strings.Repeat("<w:gridCol/>", len(bl.Rows[0])) + "</w:tblGrid>")
	for i, row := range bl.Rows {
		d.body.WriteString("<w:tr><w:trPr><w:cantSplit/>")
		if i == 0 {
			d.body.WriteString("<w:tblHeader/>")
		}
		d.body.WriteString("</w:trPr>")
		for k, c := range row {
			if i == 0 {
				c = inBold(c)
			}
			d.body.WriteString("<w:tc>")
			d.para(cellStyle[bl.Sides[k]], "", c)
			d.body.WriteString("</w:tc>")
		}
		d.body.WriteString("</w:tr>")
	}
	d.body.WriteString("</w:tbl><w:p/>") // Word joins two tables with nothing between them
}

func inBold(spans []Span) []Span {
	out := slices.Clone(spans)
	for i := range out {
		out[i].Style |= Bold
	}
	return out
}

func (d *docxWriter) list(bl Block, style string) {
	for i, it := range bl.Items {
		marker := "•\t"
		if bl.Ordered {
			marker = strconv.Itoa(bl.Start+i) + ".\t"
		}
		d.para(style, marker, it)
	}
}

// para writes one paragraph. A list item has its marker, and a hanging
// indent so its lines align after it.
func (d *docxWriter) para(style, marker string, spans []Span) {
	d.body.WriteString("<w:p>")
	if style != "" || marker != "" {
		d.body.WriteString("<w:pPr>")
		if style != "" {
			d.body.WriteString(`<w:pStyle w:val="` + style + `"/>`)
		}
		if marker != "" {
			// The tab stop at the indent is what lines the text up after
			// the marker in readers that do not infer one from the hang.
			d.body.WriteString(`<w:tabs><w:tab w:val="left" w:pos="720"/></w:tabs><w:ind w:left="720" w:hanging="360"/>`)
		}
		d.body.WriteString("</w:pPr>")
	}
	if marker != "" {
		d.run(Span{Text: marker})
	}
	d.spans(spans)
	d.body.WriteString("</w:p>")
}

// spans writes the runs of a paragraph, bracketing each claimed sentence
// with its bookmarks.
func (d *docxWriter) spans(spans []Span) {
	var open []int
	cur := -1
	for _, s := range spans {
		if s.Sentence != cur {
			d.closeMarks(open)
			cur = s.Sentence
			open = d.openMarks(cur)
		}
		d.run(s)
	}
	d.closeMarks(open)
}

func (d *docxWriter) openMarks(sentence int) []int {
	var ids []int
	if sentence < 0 {
		return nil
	}
	for _, c := range d.a.Claims(sentence) {
		d.bookmark++
		fmt.Fprintf(&d.body, `<w:bookmarkStart w:id="%d" w:name="_%s_s%d"/>`, d.bookmark, xmlText(c), sentence)
		ids = append(ids, d.bookmark)
	}
	return ids
}

func (d *docxWriter) closeMarks(ids []int) {
	for _, id := range ids {
		fmt.Fprintf(&d.body, `<w:bookmarkEnd w:id="%d"/>`, id)
	}
}

func (d *docxWriter) run(s Span) {
	if s.Text == lineBreak {
		d.body.WriteString("<w:r><w:br/></w:r>")
		return
	}
	var props strings.Builder
	if s.Style&Code != 0 {
		props.WriteString(`<w:rStyle w:val="Code"/>`)
	} else if s.Href != "" {
		props.WriteString(`<w:rStyle w:val="Hyperlink"/>`)
	}
	if s.Style&Bold != 0 {
		props.WriteString("<w:b/>")
	}
	if s.Style&Italic != 0 {
		props.WriteString("<w:i/>")
	}
	props.WriteString(vertAlign(s.Style))
	r := "<w:r>"
	if props.Len() > 0 {
		r += "<w:rPr>" + props.String() + "</w:rPr>"
	}
	r += d.text(s.Text) + "</w:r>"
	if s.Href != "" {
		r = `<w:hyperlink r:id="` + d.link(s.Href) + `">` + r + "</w:hyperlink>"
	}
	d.body.WriteString(r)
}

// vertAlign is the property of lowered or raised text.
func vertAlign(s Style) string {
	switch {
	case s&Sub != 0:
		return `<w:vertAlign w:val="subscript"/>`
	case s&Sup != 0:
		return `<w:vertAlign w:val="superscript"/>`
	}
	return ""
}

// text writes s as runs' content, with a tab as Word's tab element.
func (d *docxWriter) text(s string) string {
	parts := strings.Split(s, "\t")
	for i, p := range parts {
		if err := xmlSafe(p); err != nil && d.err == nil {
			d.err = err
		}
		parts[i] = `<w:t xml:space="preserve">` + xmlText(p) + "</w:t>"
	}
	return strings.Join(parts, "<w:tab/>")
}

func (d *docxWriter) link(url string) string {
	if id, ok := d.links[url]; ok {
		return id
	}
	id := "rIdL" + strconv.Itoa(len(d.order)+1)
	d.links[url] = id
	d.order = append(d.order, url)
	return id
}

func (d *docxWriter) rels() string {
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` + "\n<Relationships " + relNS + ">")
	b.WriteString(`<Relationship Id="rIdS" Type="` + relDoc + `styles" Target="styles.xml"/>`)
	for _, url := range d.order {
		fmt.Fprintf(&b, `<Relationship Id="%s" Type="%shyperlink" Target="%s" TargetMode="External"/>`, d.links[url], relDoc, xmlText(url))
	}
	b.WriteString("</Relationships>")
	return b.String()
}

func xmlText(s string) string {
	var b strings.Builder
	_ = xml.EscapeText(&b, []byte(s))
	return b.String()
}

// xmlSafe refuses a character XML 1.0 cannot carry. EscapeText would write
// U+FFFD in its place, and a rendition must not change a word.
func xmlSafe(s string) error {
	for _, r := range s {
		if r < 0x20 && r != '\n' && r != '\r' && r != '\t' || r == 0xFFFE || r == 0xFFFF {
			return fmt.Errorf("render: the article holds %U, which a DOCX cannot carry", r)
		}
	}
	return nil
}
