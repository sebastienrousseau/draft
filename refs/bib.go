// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package refs

import (
	"regexp"
	"strings"

	"github.com/sebastienrousseau/draft/refs/bibtex"
)

// FromBibTeX reads BibTeX entries as references. Raw is the entry written
// out as a plain citation ("Author. Title. Venue, Year."), so it names the
// entry the way a reference list would and its ID is stable however the
// file is formatted.
func FromBibTeX(entries []bibtex.Entry, source string) []Reference {
	out := make([]Reference, 0, len(entries))
	for _, e := range entries {
		f := func(name string) string { return plainTeX(e.Fields[name]) }
		ref := Reference{
			Key: e.Key, Source: source,
			Title:       f("title"),
			FirstAuthor: bibFirstAuthor(f("author")),
			Year:        atoi(firstMatch(anyYear, f("year"), 1)),
			DOI:         strings.TrimPrefix(strings.TrimPrefix(f("doi"), "https://doi.org/"), "http://dx.doi.org/"),
			URL:         f("url"),
			Abstract:    f("abstract"),
			File:        bibFile(e.Fields["file"]),
		}
		if strings.EqualFold(f("archiveprefix"), "arxiv") || strings.EqualFold(f("eprinttype"), "arxiv") {
			ref.ArXiv = f("eprint")
		}
		ref.Raw = bibRaw(f("author"), ref.Title, firstNonEmpty(f("journal"), f("booktitle"), f("publisher"), f("howpublished")), f("year"))
		ref.ID = EntryID(ref.Raw)
		out = append(out, ref)
	}
	return out
}

// bibFile is the first file a BibTeX file field names. Zotero and JabRef
// write "Description:path:type", files separated by ";", with a colon in
// the path escaped as "\:" ("C\:\\papers\\x.pdf"); a field without that
// shape is a plain path.
func bibFile(field string) string {
	first, _, _ := strings.Cut(strings.TrimSpace(field), ";")
	parts := strings.Split(strings.ReplaceAll(first, `\:`, "\x00"), ":")
	path := parts[0]
	if len(parts) == 3 {
		path = parts[1]
	}
	return strings.TrimSpace(strings.ReplaceAll(strings.ReplaceAll(path, "\x00", ":"), `\\`, `\`))
}

// texCommand is a command that wraps its argument for display only.
var texCommand = regexp.MustCompile(`\\(?:emph|textit|textbf|textsc|mbox|url)\{`)

// plainTeX removes the braces and display commands BibTeX values carry.
func plainTeX(s string) string {
	s = texCommand.ReplaceAllString(s, "")
	s = strings.NewReplacer("{", "", "}", "", "~", " ", `\&`, "&", `\%`, "%", `\_`, "_").Replace(s)
	return strings.Join(strings.Fields(s), " ")
}

// bibFirstAuthor is the surname of the first name in a BibTeX author
// field: "He, D. and Lee, C." or "Dan He and Chen Lee".
func bibFirstAuthor(authors string) string {
	first, _, _ := strings.Cut(authors, " and ")
	if last, _, ok := strings.Cut(first, ","); ok {
		return strings.TrimSpace(last)
	}
	words := nameWords(first)
	if len(words) == 0 {
		return ""
	}
	return words[len(words)-1]
}

func bibRaw(authors, title, venue, year string) string {
	var parts []string
	for _, p := range []string{strings.ReplaceAll(authors, " and ", ", "), title, venue} {
		if p != "" {
			parts = append(parts, strings.TrimRight(p, "."))
		}
	}
	raw := strings.Join(parts, ". ")
	if year != "" {
		raw += ", " + year
	}
	return raw + "."
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}
