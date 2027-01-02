// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package render

import (
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/sebastienrousseau/draft/provenance"
)

// Format names a rendition. Its value is the file extension.
type Format string

// The formats Render writes.
const (
	HTML Format = "html"
	DOCX Format = "docx"
	PDF  Format = "pdf"
)

// Formats lists every format, in the order --help names them.
func Formats() []Format { return []Format{HTML, DOCX, PDF} }

// Meta is what a rendition says about the article beyond its body.
type Meta struct {
	// Lang is the article's language tag, as the frontmatter records it.
	// Empty leaves it unstated.
	Lang string
	// Version is the release of draft that writes the file.
	Version string
	// Author is who publishes the article, AuthorTitle what they are, and
	// Site their address. draft publishes as nobody unless told.
	Author, AuthorTitle, Site string
	// Description and Keywords say what the article is about.
	Description string
	Keywords    []string
	// Copyright is the notice, and CopyrightURL where its terms are.
	Copyright, CopyrightURL string
	// Created is when the article was, and Modified when this file was.
	Created, Modified time.Time
	// ArticleID is a hash of the article, which names the document.
	ArticleID string
	// Original is the permanent address of the document the article was made
	// from, when there is one such document and its address is known.
	Original string
	// Custom are further properties, for the manifest's facts. A name is
	// letters and digits.
	Custom []Property

	files []attachment // what a PDF carries
}

// Property is one custom property of a document.
type Property struct{ Name, Value string }

var writers = map[Format]func(Article, Meta) ([]byte, error){
	HTML: writeHTML,
	DOCX: writeDOCX,
	PDF:  writePDF,
}

// Render writes body, the article the attribution was computed over, as f.
// The same inputs give the same bytes.
func Render(f Format, body string, att provenance.Attribution, meta Meta) ([]byte, error) {
	w, ok := writers[f]
	if !ok {
		return nil, fmt.Errorf("render: unknown format %q", f)
	}
	if !utf8.ValidString(body) {
		return nil, fmt.Errorf("render: the article is not valid UTF-8")
	}
	meta.files = attachments(body, meta.Original, att)
	return w(Parse(body, att.Sentences), meta)
}

// ParseFormats reads a comma-separated list of formats, each once, in the
// order given. Empty means none.
func ParseFormats(s string) ([]Format, error) {
	if strings.TrimSpace(s) == "" {
		return nil, nil
	}
	var out []Format
	seen := map[Format]bool{}
	for _, part := range strings.Split(s, ",") {
		f := Format(strings.TrimSpace(part))
		if _, ok := writers[f]; !ok {
			return nil, fmt.Errorf("unknown format %q (want html, docx or pdf)", f)
		}
		if !seen[f] {
			seen[f] = true
			out = append(out, f)
		}
	}
	return out, nil
}
