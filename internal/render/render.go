// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package render

import (
	"fmt"
	"strings"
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
}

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
