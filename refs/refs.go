// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

// Package refs reads a source's reference list into records a citation can
// point at, and the citation markers in a quote into the records they name.
//
// Every field is read from the entry's own text by a fixed rule, never by a
// model, and every field is a stretch of that text: a DOI, an arXiv id, a
// year, a title and a first author are found in Raw or not at all. That is
// the quote gate's principle applied to references. Whether a reference
// exists is a separate question, answered by a resolver (refs/resolve).
package refs

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
)

// Reference is one entry of a source's reference list.
type Reference struct {
	// ID is "r" and the first ten hex digits of the SHA-256 of the
	// normalised entry, so the same entry is named the same way in every
	// run and anyone holding the entry can recompute it.
	ID string `json:"id"`
	// Raw is the entry as the list gives it, line breaks folded to spaces.
	Raw string `json:"raw"`
	// Source names the file the list came from.
	Source string `json:"source"`
	// Label is the entry's marker without its brackets: "12" for "[12]"
	// or "12.", "AJMV98" for "[AJMV98]", "" in an author-year list.
	Label string `json:"label,omitempty"`
	// Key is the BibTeX or \bibitem key, when the list comes from LaTeX.
	Key string `json:"key,omitempty"`
	// FirstAuthor is the first author's surname, or the first words of a
	// corporate author.
	FirstAuthor string `json:"first_author,omitempty"`
	Title       string `json:"title,omitempty"`
	// Year is the year of publication, 0 when none is found.
	Year int `json:"year,omitempty"`
	// YearLetter tells one author's works of a year apart: "a" in
	// "2025a". Empty when the list gives none.
	YearLetter string `json:"year_letter,omitempty"`
	DOI        string `json:"doi,omitempty"`
	ArXiv      string `json:"arxiv,omitempty"`
	ISBN       string `json:"isbn,omitempty"`
	URL        string `json:"url,omitempty"`
	// Abstract and File come from a BibTeX entry's abstract and file
	// fields: what the user's own library holds of the work. They are not
	// part of the entry's identity, and are not stored.
	Abstract string `json:"-"`
	File     string `json:"-"`
}

// EntryID names a reference entry by its text.
func EntryID(raw string) string {
	sum := sha256.Sum256([]byte(normalise(raw)))
	return "r" + hex.EncodeToString(sum[:])[:10]
}

// normalise folds case and whitespace, so a line break or a double space in
// one copy of an entry does not change its ID.
func normalise(s string) string {
	return strings.ToLower(strings.Join(strings.Fields(s), " "))
}

// Parse reads a reference list into references, in list order. It reads
// numbered lists ("[12]", "12."), labelled lists ("[AJMV98]"), author-year
// lists, Markdown bullet lists and \bibitem lists. An entry that carries no
// year and no identifier is still returned: a resolver may find it by its
// title, and leaving it out would hide it from the run summary.
func Parse(list, source string) []Reference {
	entries := splitEntries(list)
	out := make([]Reference, 0, len(entries))
	for _, e := range entries {
		if e.text == "" {
			continue // a label whose text the PDF's columns put elsewhere
		}
		ref := fields(e.text)
		ref.ID, ref.Raw, ref.Source, ref.Label, ref.Key = EntryID(e.text), e.text, source, e.label, e.key
		out = append(out, ref)
	}
	return out
}
