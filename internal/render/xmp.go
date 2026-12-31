// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package render

import (
	"crypto/sha256"
	"fmt"
	"strings"
	"time"
)

// The XMP packet holds everything a viewer lists under a document's
// properties. PDF/A-4 allows no other place for it: a file of that standard
// has no document information dictionary (ISO 19005-4, 6.1.3).
//
// A field nobody gave is left out, never filled with a guess. So are the
// schemas that would claim something untrue of an article: PDF/X, PDF/VT and
// PDF/E, whose rules it is not written to, and the camera data of a picture.

// xmpSpaces are the schemas the packet uses.
var xmpSpaces = [][2]string{
	{"dc", "http://purl.org/dc/elements/1.1/"},
	{"xmp", "http://ns.adobe.com/xap/1.0/"},
	{"xmpRights", "http://ns.adobe.com/xap/1.0/rights/"},
	{"xmpMM", "http://ns.adobe.com/xap/1.0/mm/"},
	{"pdf", "http://ns.adobe.com/pdf/1.3/"},
	{"pdfx", "http://ns.adobe.com/pdfx/1.3/"},
	{"pdfaid", "http://www.aiim.org/pdfa/ns/id/"},
	{"pdfuaid", "http://www.aiim.org/pdfua/ns/id/"},
	{"pdfd", "http://pdfa.org/declarations/"},
	{"photoshop", "http://ns.adobe.com/photoshop/1.0/"},
	{"Iptc4xmpCore", "http://iptc.org/std/Iptc4xmpCore/1.0/xmlns/"},
}

// xmpWriter collects the properties that have a value.
type xmpWriter struct{ b strings.Builder }

func (x *xmpWriter) text(name, value string) {
	if value != "" {
		fmt.Fprintf(&x.b, "<%s>%s</%s>\n", name, xmlText(value), name)
	}
}

func (x *xmpWriter) date(name string, t time.Time) {
	if !t.IsZero() {
		x.text(name, t.Format(time.RFC3339))
	}
}

// list writes a list of one of XMP's kinds: Seq, Bag, or Alt for a text in
// the document's language.
func (x *xmpWriter) list(name, kind string, values ...string) {
	attr := ""
	if kind == "Alt" {
		attr = ` xml:lang="x-default"`
	}
	items := ""
	for _, v := range values {
		if v != "" {
			items += "<rdf:li" + attr + ">" + xmlText(v) + "</rdf:li>"
		}
	}
	if items != "" {
		fmt.Fprintf(&x.b, "<%s><rdf:%s>%s</rdf:%s></%s>\n", name, kind, items, kind, name)
	}
}

// metadata is the packet for an article called title.
func metadata(title, producer string, m Meta) string {
	x := &xmpWriter{}
	x.describe(title, m)
	x.rights(m)
	x.text("dc:format", "application/pdf")
	x.date("xmp:CreateDate", m.Created)
	x.date("xmp:ModifyDate", m.Modified)
	x.date("xmp:MetadataDate", m.Modified)
	x.text("xmp:CreatorTool", producer)
	x.text("pdf:Producer", producer)
	x.text("pdf:PDFVersion", "2.0")
	x.text("pdf:Trapped", "False")
	x.text("pdfaid:part", "4")
	x.text("pdfaid:rev", "2020")
	x.text("pdfaid:conformance", "F") // it carries files
	x.text("pdfuaid:part", "2")
	x.text("pdfuaid:rev", "2024")
	x.b.WriteString(`<pdfd:declarations><rdf:Bag><rdf:li rdf:parseType="Resource"><pdfd:conformsTo>http://pdfa.org/declarations/wtpdf#accessibility1.0</pdfd:conformsTo></rdf:li></rdf:Bag></pdfd:declarations>` + "\n")
	for _, p := range m.Custom {
		x.text("pdfx:"+p.Name, p.Value)
	}
	// The article's own hash names the document, so a PDF written again
	// from it is an instance of the same one.
	x.text("xmpMM:DocumentID", uuid(m.ArticleID))
	x.text("xmpMM:InstanceID", uuid(x.b.String()))
	return packet(x.b.String())
}

// describe writes what the article is and who it is by, for a viewer and, in
// the IPTC fields, for a picture or news desk.
func (x *xmpWriter) describe(title string, m Meta) {
	x.list("dc:title", "Alt", title)
	x.list("dc:creator", "Seq", m.Author)
	x.list("dc:publisher", "Bag", m.Author)
	x.list("dc:description", "Alt", m.Description)
	x.list("dc:subject", "Bag", m.Keywords...)
	x.list("dc:language", "Bag", m.Lang)
	x.list("dc:type", "Bag", "Text")
	x.text("pdf:Keywords", strings.Join(m.Keywords, ", "))
	x.text("photoshop:AuthorsPosition", m.AuthorTitle)
	x.text("photoshop:Headline", title)
	x.text("photoshop:Credit", m.Author)
	x.date("photoshop:DateCreated", m.Created)
	if m.Description != "" {
		x.text("photoshop:CaptionWriter", "draft")
	}
	if m.Site != "" {
		x.b.WriteString("<Iptc4xmpCore:CreatorContactInfo rdf:parseType=\"Resource\">")
		x.text("Iptc4xmpCore:CiUrlWork", m.Site)
		x.b.WriteString("</Iptc4xmpCore:CreatorContactInfo>\n")
	}
}

// rights says the article is copyrighted only when a publisher claims it.
// Without one, viewers show the status as unknown.
func (x *xmpWriter) rights(m Meta) {
	if m.Copyright == "" {
		return
	}
	x.text("xmpRights:Marked", "True")
	x.list("dc:rights", "Alt", m.Copyright)
	x.list("xmpRights:Owner", "Bag", m.Author)
	x.text("xmpRights:WebStatement", m.CopyrightURL)
}

func packet(properties string) string {
	var b strings.Builder
	b.WriteString("<?xpacket begin=\"\ufeff\" id=\"W5M0MpCehiHzreSzNTczkc9d\"?>\n" +
		`<x:xmpmeta xmlns:x="adobe:ns:meta/"><rdf:RDF xmlns:rdf="http://www.w3.org/1999/02/22-rdf-syntax-ns#">` + "\n<rdf:Description rdf:about=\"\"")
	for _, s := range xmpSpaces {
		fmt.Fprintf(&b, " xmlns:%s=%q", s[0], s[1])
	}
	b.WriteString(">\n" + properties + "</rdf:Description></rdf:RDF></x:xmpmeta>\n<?xpacket end=\"r\"?>")
	return b.String()
}

// uuid is a name made from s: a version 8 UUID, which RFC 9562 keeps for
// those that are not random or dated.
func uuid(s string) string {
	h := sha256.Sum256([]byte(s))
	h[6], h[8] = h[6]&0x0F|0x80, h[8]&0x3F|0x80
	return fmt.Sprintf("uuid:%x-%x-%x-%x-%x", h[:4], h[4:6], h[6:8], h[8:10], h[10:16])
}
