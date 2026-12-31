// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package render

import (
	"encoding/xml"
	"io"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/sebastienrousseau/draft/config"
	"github.com/sebastienrousseau/draft/frontmatter"
	"github.com/sebastienrousseau/draft/provenance"
)

func fullMeta() Meta {
	return Meta{
		Lang: "en-GB", Version: "0.0.64", Author: "Ada & Co", AuthorTitle: "Editor", Site: "https://example.org",
		Description: "What it says", Keywords: []string{"one", "two"}, Copyright: "© 2026 Ada", CopyrightURL: "https://example.org/terms",
		Created: time.Date(2026, 12, 30, 9, 0, 0, 0, time.UTC), Modified: time.Date(2026, 12, 31, 10, 0, 0, 0, time.UTC),
		ArticleID: "abc", Custom: []Property{{"Model", "m:4b"}, {"Disclosure", ""}},
	}
}

// packetOf is the XMP packet of a PDF, which has to be well-formed XML.
func packetOf(t *testing.T, m Meta) string {
	t.Helper()
	pdf, err := Render(PDF, "# T\n\ntext\n", provenance.Attribution{}, m)
	if err != nil {
		t.Fatal(err)
	}
	x := regexp.MustCompile(`(?s)<\?xpacket begin.*<\?xpacket end="r"\?>`).Find(pdf)
	d := xml.NewDecoder(strings.NewReader(string(x)))
	for {
		if _, err := d.Token(); err == io.EOF {
			return string(x)
		} else if err != nil {
			t.Fatalf("%v in\n%s", err, x)
		}
	}
}

func TestAPDFHoldsEveryPropertyAViewerLists(t *testing.T) {
	x := packetOf(t, fullMeta())
	for _, want := range []string{
		`<dc:title><rdf:Alt><rdf:li xml:lang="x-default">T</rdf:li></rdf:Alt></dc:title>`,
		"<dc:creator><rdf:Seq><rdf:li>Ada &amp; Co</rdf:li></rdf:Seq></dc:creator>",
		"<dc:subject><rdf:Bag><rdf:li>one</rdf:li><rdf:li>two</rdf:li></rdf:Bag></dc:subject>",
		`>What it says</rdf:li></rdf:Alt></dc:description>`, "<dc:language><rdf:Bag><rdf:li>en-GB<", "<dc:format>application/pdf<",
		"<dc:publisher>", ">Text</rdf:li>", ">© 2026 Ada</rdf:li></rdf:Alt></dc:rights>",
		"<xmpRights:Marked>True<", "<xmpRights:WebStatement>https://example.org/terms<", "<xmpRights:Owner>",
		"<xmp:CreateDate>2026-12-30T09:00:00Z<", "<xmp:ModifyDate>2026-12-31T10:00:00Z<", "<xmp:MetadataDate>2026-12-31T10:00:00Z<",
		"<xmp:CreatorTool>draft 0.0.64<", "<pdf:Producer>draft 0.0.64<", "<pdf:Keywords>one, two<", "<pdf:PDFVersion>2.0<", "<pdf:Trapped>False<",
		"<photoshop:AuthorsPosition>Editor<", "<photoshop:CaptionWriter>draft<", "<photoshop:Headline>T<", "<photoshop:Credit>", "<photoshop:DateCreated>2026-12-30",
		"<Iptc4xmpCore:CiUrlWork>https://example.org<", "<pdfx:Model>m:4b<",
		"<pdfaid:part>4<", "<pdfaid:rev>2020<", "<pdfuaid:part>2<", "<pdfuaid:rev>2024<", "wtpdf#accessibility1.0<",
	} {
		if !strings.Contains(x, want) {
			t.Errorf("missing %s in\n%s", want, x)
		}
	}
	if strings.Contains(x, "Disclosure") {
		t.Error("an empty property was written")
	}
}

// Nothing is said of an article that nobody said: no owner, no rights and no
// dates.
func TestAPDFInventsNoProperty(t *testing.T) {
	x := packetOf(t, Meta{})
	for _, name := range []string{"creator", "description", "subject", "language", "rights", "Marked", "Date", "Keywords", "AuthorsPosition", "CaptionWriter", "Credit", "ContactInfo"} {
		if regexp.MustCompile(`<\w+:\w*` + name).MatchString(x) {
			t.Errorf("%s was written:\n%s", name, x)
		}
	}
	if !strings.Contains(x, "<pdf:Producer>draft<") {
		t.Error("no producer")
	}
}

// The document's name comes from the article, and the file's from all it says.
func TestAFileIsAnInstanceOfItsArticle(t *testing.T) {
	ids := func(m Meta) (string, string) {
		x := regexp.MustCompile(`ID>(uuid:[0-9a-f]{8}-[0-9a-f]{4}-8[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12})<`).FindAllStringSubmatch(packetOf(t, m), -1)
		if len(x) != 2 {
			t.Fatalf("%d names", len(x))
		}
		return x[0][1], x[1][1]
	}
	a := fullMeta()
	doc, file := ids(a)
	a.Modified = a.Modified.Add(time.Hour)
	again, other := ids(a)
	a.ArticleID = "another"
	second, _ := ids(a)
	if doc != again || file == other || second == doc {
		t.Errorf("%s and %s, then %s and %s, then %s", doc, file, again, other, second)
	}
}

func TestAPDFOpensReadyToReadAndPrint(t *testing.T) {
	for body, mode := range map[string]string{"# T\n\n## A\n": "/UseOutlines", "# T\n\ntext\n": "/UseNone"} {
		pdf := string(renderPDF(t, body, provenance.Attribution{}))
		for _, want := range []string{
			"/PageMode " + mode + " ", "/PageLayout /OneColumn", "/OpenAction << /Type /Action /S /GoTo /D [4 0 R /XYZ 0 841.89 null]",
			"/DisplayDocTitle true", "/HideMenubar false", "/HideToolbar false", "/HideWindowUI false", "/FitWindow false", "/CenterWindow false",
			"/Direction /L2R", "/PrintScaling /None", "/Duplex /DuplexFlipLongEdge", "/PickTrayByPDFSize true", "/MarkInfo << /Marked true >>",
		} {
			if !strings.Contains(pdf, want) {
				t.Errorf("%q: missing %s", body, want)
			}
		}
	}
}

func TestTheOtherFormatsNameTheirAuthorToo(t *testing.T) {
	body := "# T\n\ntext\n"
	page, err := Render(HTML, body, provenance.Attribution{}, fullMeta())
	if err != nil || !strings.Contains(string(page), "<meta name=\"author\" content=\"Ada &amp; Co\">\n<meta name=\"description\" content=\"What it says\">\n<meta name=\"keywords\" content=\"one, two\">\n") {
		t.Errorf("%v\n%s", err, page)
	}
	doc, err := Render(DOCX, body, provenance.Attribution{}, fullMeta())
	if err != nil {
		t.Fatal(err)
	}
	props := unzip(t, doc)["docProps/core.xml"]
	for _, want := range []string{"<dc:creator>Ada &amp; Co<", "<dc:description>What it says<", "<cp:keywords>one, two<", ">2026-12-30T09:00:00Z</dcterms:created>", ">2026-12-31T10:00:00Z</dcterms:modified>"} {
		if !strings.Contains(props, want) {
			t.Errorf("missing %s in %s", want, props)
		}
	}
}

func TestWhatAFileSaysComesFromTheArticleAndItsPublisher(t *testing.T) {
	made := time.Date(2026, 12, 30, 9, 0, 0, 0, time.UTC)
	cfg := config.Config{Version: "0.0.64", Site: frontmatter.Site{Name: "Ada", AuthorTitle: "Editor", BaseURL: "https://example.org", CopyrightFrom: 2024, Disclosure: "None"}}
	body := "# Heat pumps in winter\n\n**Pumps save power.**\n\nThe pumps ran all winter.\n"
	m := MetaOf(cfg, "", body, "ollama", "m:4b", made, made.Add(time.Hour))
	if m.Lang != "en-GB" || m.Version != "0.0.64" || m.Author != "Ada" || m.AuthorTitle != "Editor" || m.Site != "https://example.org" ||
		m.Description != "Pumps save power." || len(m.Keywords) < 3 || strings.Contains(strings.Join(m.Keywords, "|"), " ") ||
		m.Copyright != "© Copyright 2024 - 2026 - Ada. All rights reserved." || m.CopyrightURL != "https://example.org" ||
		!m.Created.Equal(made) || !m.Modified.Equal(made.Add(time.Hour)) || len(m.ArticleID) != 64 {
		t.Errorf("%+v", m)
	}
	for i, want := range []Property{{"ArticleSHA256", m.ArticleID}, {"Engine", "ollama"}, {"Model", "m:4b"}, {"Category", frontmatter.ExtractMetadata(body).Category}, {"Disclosure", "None"}} {
		if m.Custom[i] != want {
			t.Errorf("%v, want %v", m.Custom[i], want)
		}
	}
	cfg.Site.CopyrightURL = "https://example.org/terms"
	if got := MetaOf(cfg, "", body, "", "", made, made).CopyrightURL; got != "https://example.org/terms" {
		t.Errorf("terms at %q", got)
	}
}
