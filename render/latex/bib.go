// SPDX-FileCopyrightText: 2027 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package latex

import (
	"fmt"
	"strings"
	"unicode"

	"github.com/sebastienrousseau/draft/refs"
)

// BibKey derives a deterministic, ASCII BibTeX citation key for r.
func BibKey(r refs.Reference) string {
	if k := cleanKey(r.Key); k != "" {
		return k
	}
	lead := "ref"
	if s := cleanKey(r.FirstAuthor); s != "" {
		lead = s
	}
	suffix := cleanKey(r.ID)
	if r.Year > 0 {
		return fmt.Sprintf("%s%d%s", lead, r.Year, suffix)
	}
	return lead + suffix
}

// WriteBibTeX formats list as a deterministic references.bib document.
func WriteBibTeX(list []refs.Reference) string {
	var b strings.Builder
	for i, r := range list {
		if i > 0 {
			b.WriteByte('\n')
		}
		writeBibEntry(&b, r)
	}
	return b.String()
}

func writeBibEntry(b *strings.Builder, r refs.Reference) {
	kind := "misc"
	if r.DOI != "" {
		kind = "article"
	}
	fmt.Fprintf(b, "@%s{%s,\n", kind, BibKey(r))
	if r.Title != "" {
		fmt.Fprintf(b, "  title = {%s},\n", Escape(r.Title))
	}
	if r.FirstAuthor != "" {
		fmt.Fprintf(b, "  author = {%s},\n", Escape(r.FirstAuthor))
	}
	if r.Year > 0 {
		fmt.Fprintf(b, "  year = {%d},\n", r.Year)
	}
	if r.DOI != "" {
		fmt.Fprintf(b, "  doi = {%s},\n", Escape(r.DOI))
	}
	if r.ArXiv != "" {
		fmt.Fprintf(b, "  eprint = {%s},\n", Escape(r.ArXiv))
	}
	if r.ISBN != "" {
		fmt.Fprintf(b, "  isbn = {%s},\n", Escape(r.ISBN))
	}
	if r.URL != "" {
		fmt.Fprintf(b, "  url = {%s},\n", Escape(r.URL))
	}
	b.WriteString("}\n")
}

func cleanKey(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		if unicode.IsLetter(r) && r < 128 || unicode.IsDigit(r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}
