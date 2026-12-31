// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package render

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"

	"github.com/sebastienrousseau/draft/provenance"
)

func unzip(t *testing.T, b []byte) map[string]string {
	t.Helper()
	z, err := zip.NewReader(bytes.NewReader(b), int64(len(b)))
	if err != nil {
		t.Fatal(err)
	}
	parts := map[string]string{}
	for _, f := range z.File {
		r, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		data, _ := io.ReadAll(r)
		parts[f.Name] = string(data)
		// Every part must be well-formed, or Word offers to repair the file.
		d := xml.NewDecoder(bytes.NewReader(data))
		for {
			if _, err := d.Token(); err != nil {
				if !errors.Is(err, io.EOF) {
					t.Fatalf("%s is not well-formed: %v", f.Name, err)
				}
				break
			}
		}
	}
	return parts
}

var (
	wParaPat = regexp.MustCompile(`<w:p>.*?</w:p>`)
	wTextPat = regexp.MustCompile(`<w:t xml:space="preserve">([^<]*)</w:t>|<w:tab/>`)
)

// docxParagraphs is the text of each paragraph, as a reader shows it.
func docxParagraphs(doc string) []string {
	var out []string
	for _, p := range wParaPat.FindAllString(doc, -1) {
		var b strings.Builder
		for _, m := range wTextPat.FindAllStringSubmatch(p, -1) {
			if m[0] == "<w:tab/>" {
				b.WriteString("\t")
			}
			b.WriteString(m[1])
		}
		out = append(out, b.String())
	}
	return out
}

func TestDocxBookmarksCarryClaimIDs(t *testing.T) {
	body, att := attributed()
	out, err := Render(DOCX, body, att, Meta{Lang: "en-GB"})
	if err != nil {
		t.Fatal(err)
	}
	parts := unzip(t, out)
	doc := parts["word/document.xml"]
	want := `<w:bookmarkStart w:id="1" w:name="_c0123456789_s4"/><w:bookmarkStart w:id="2" w:name="_cabcdefabcd_s4"/><w:r><w:t xml:space="preserve">The system reached 0.82 on the test set [1].</w:t></w:r><w:bookmarkEnd w:id="1"/><w:bookmarkEnd w:id="2"/>`
	if !strings.Contains(doc, want) {
		t.Errorf("bookmarks do not bracket the claimed sentence:\n%s", doc)
	}
	got := strings.Join(docxParagraphs(doc), "\n")
	wantText := strings.Join([]string{
		"The Result That Holds", "A single number tells the story.", "TL;DR. A grounded look.", "•\tScore. 0.82 on the test set.",
		"Executive Summary", "•\tThe system reached 0.82 on the test set.", "What the result shows",
		"The system reached 0.82 on the test set [1]. It held across runs, as seed=3 shows.",
		"3.\tFirst point.", "4.\tSecond point carried on.", "Detail",
		"See https://example.org/a and the paper.", "References",
		"1.\tLu, Chen (2024). Title. Venue. https://doi.org/10.1/x",
	}, "\n")
	if got != wantText {
		t.Errorf("text:\n%s\nwant\n%s", got, wantText)
	}
	for part, needle := range map[string]string{
		"word/_rels/document.xml.rels": `Target="https://doi.org/10.1/x" TargetMode="External"`,
		"docProps/core.xml":            "<dc:title>The Result That Holds</dc:title><dc:creator>draft</dc:creator><dc:language>en-GB</dc:language>",
		"word/styles.xml":              `w:styleId="Heading3"`,
	} {
		if !strings.Contains(parts[part], needle) {
			t.Errorf("%s lacks %q", part, needle)
		}
	}
	if n := strings.Count(parts["word/_rels/document.xml.rels"], "doi.org/10.1/x"); n != 1 {
		t.Errorf("a URL linked twice should share one relationship, got %d", n)
	}
	if !strings.Contains(doc, `<w:pStyle w:val="Lead"/>`) || !strings.Contains(doc, `<w:pStyle w:val="Quote"/>`) || !strings.Contains(doc, `<w:rStyle w:val="Code"/>`) {
		t.Error("lead, quote or code style missing")
	}
}

func TestDocxRefusesACharacterXMLCannotCarry(t *testing.T) {
	_, err := Render(DOCX, "# T\n\nbell \a here\n", provenance.Attribution{}, Meta{})
	if err == nil || !strings.Contains(err.Error(), "U+0007") {
		t.Errorf("got %v", err)
	}
}

func TestDocxWritesTabsAndRules(t *testing.T) {
	out, err := Render(DOCX, "a\tb\n\n---\n", provenance.Attribution{}, Meta{})
	if err != nil {
		t.Fatal(err)
	}
	doc := unzip(t, out)["word/document.xml"]
	if !strings.Contains(doc, `a</w:t><w:tab/><w:t xml:space="preserve">b`) || !strings.Contains(doc, `<w:bottom w:val="single"`) {
		t.Errorf("got %s", doc)
	}
}

// macOS ships a DOCX reader, textutil, which draft's own DOCX input uses:
// a rendition it reads back to the same words is one draft check can read.
func TestDocxReadsBackThroughTextutil(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("textutil is macOS only")
	}
	if _, err := exec.LookPath("textutil"); err != nil {
		t.Skip("textutil not found")
	}
	body, att := attributed()
	out, err := Render(DOCX, body, att, Meta{})
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "a.docx")
	if err := os.WriteFile(path, out, 0o600); err != nil {
		t.Fatal(err)
	}
	text, err := exec.Command("textutil", "-convert", "txt", "-stdout", path).Output()
	if err != nil {
		t.Fatalf("textutil could not read the rendition: %v", err)
	}
	if got, want := alnum(string(text)), alnum(strings.Join(docxParagraphs(unzip(t, out)["word/document.xml"]), "")); got != want {
		t.Errorf("textutil read\n%q\nwant\n%q", got, want)
	}
}
