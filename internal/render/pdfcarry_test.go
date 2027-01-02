// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package render

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"regexp"
	"strings"
	"testing"

	"github.com/sebastienrousseau/draft/provenance"
)

// carriedIn returns the files a PDF carries, by name, unpacked.
func carriedIn(t *testing.T, pdf []byte) map[string]string {
	t.Helper()
	out := map[string]string{}
	for _, m := range regexp.MustCompile(`/Type /Filespec /F \(([^)]*)\).*?/EF << /F (\d+) 0 R`).FindAllStringSubmatch(string(pdf), -1) {
		out[m[1]] = inflated(t, object(t, pdf, m[2]))
	}
	return out
}

func TestAPDFCarriesItsArticleAndNoWordOfItsSource(t *testing.T) {
	const body = "# T\n\nSales rose 3%. An aside.\n"
	const secret = "the unpublished quotation"
	sum := sha256.Sum256([]byte(body))
	hash := hex.EncodeToString(sum[:])
	att := provenance.Attribution{ArticleSHA256: hash, Attributed: 1, Unattributed: 1,
		Claims: []provenance.Claim{{ID: "c0123456789", Claim: secret, Quote: secret}},
		Sentences: []provenance.Sentence{
			{Index: 0, Text: "Sales rose 3%.", Start: 5, End: 19, Claims: []string{"c0123456789"}, Evidence: "number", Sources: []string{secret + ".pdf"}},
			{Index: 1, Text: "An aside.", Start: 20, End: 29}}}
	pdf, err := Render(PDF, body, att, fullMeta())
	if err != nil {
		t.Fatal(err)
	}
	files := carriedIn(t, pdf)
	if len(files) != 2 || files["article.md"] != body {
		t.Fatalf("%q", files)
	}
	var got carried
	if err := json.Unmarshal([]byte(files["provenance.json"]), &got); err != nil {
		t.Fatal(err)
	}
	if got.ArticleSHA256 != hash || got.Attributed != 1 || len(got.Sentences) != 2 || got.Sentences[0].Claims[0] != "c0123456789" || got.Sentences[0].End != 19 {
		t.Errorf("%+v", got)
	}
	if strings.Contains(files["provenance.json"], "unpublished") {
		t.Errorf("the source's words are in the PDF:\n%s", files["provenance.json"])
	}
	for _, want := range []string{"/AF [ ", "/AFRelationship /Source", "/AFRelationship /Data", "/Subtype /text#2Fmarkdown", "/ModDate (D:20261231100000Z)", "<pdfaid:conformance>F<"} {
		if !strings.Contains(string(pdf), want) {
			t.Errorf("no %s", want)
		}
	}
}

func TestTheCodeLeadsToTheOriginalAndElseToThePublisher(t *testing.T) {
	const original, site = "https://arxiv.org/abs/2608.08809", "https://example.org"
	for name, c := range map[string]struct {
		meta Meta
		uri  string
	}{
		"both":     {Meta{Original: original, Site: site}, original},
		"site":     {Meta{Site: site}, site},
		"neither":  {Meta{}, ""},
		"no glyph": {Meta{Original: "https://例.example.org"}, ""},
		"too long": {Meta{Original: "https://example.org/" + strings.Repeat("a", 200)}, ""},
	} {
		pdf, err := Render(PDF, "# T\n\ntext\n", provenance.Attribution{}, c.meta)
		if err != nil {
			t.Fatal(err)
		}
		figures, links := strings.Count(string(pdf), "/S /Figure"), strings.Count(string(pdf), "/URI (")
		if c.uri == "" {
			if figures+links != 0 {
				t.Errorf("%s: %d codes, %d links", name, figures, links)
			}
			continue
		}
		if figures != 1 || links != 1 || !strings.Contains(string(pdf), "/URI ("+c.uri+")") || !strings.Contains(string(pdf), "/Alt "+textString("QR code that opens "+c.uri)) {
			t.Errorf("%s: no code to %s", name, c.uri)
		}
	}
}

// A code is never cut by the foot of the page, wherever the text ends.
func TestACodeStaysOnOnePageAboveItsFoot(t *testing.T) {
	box := regexp.MustCompile(`/BBox \[(\S+) (\S+) (\S+) (\S+)\]`)
	pages := map[int]bool{}
	for lines := range 45 {
		pdf, err := Render(PDF, "# T\n\n"+strings.Repeat("line  \n", lines)+"end\n", provenance.Attribution{}, Meta{Site: "https://example.org"})
		if err != nil {
			t.Fatal(err)
		}
		at := box.FindStringSubmatch(string(pdf))
		if foot, err := json.Number(at[2]).Float64(); err != nil || foot < marginBottom {
			t.Errorf("after %d lines the code ends at %s", lines, at[2])
		}
		pages[len(contents(t, pdf))] = true
	}
	if !pages[1] || !pages[2] {
		t.Errorf("pages = %v, want some on one page and some on two", pages)
	}
}
