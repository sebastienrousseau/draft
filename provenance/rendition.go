// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package provenance

import (
	"crypto/sha256"
	"encoding/hex"
	"path/filepath"
	"regexp"
)

// Rendition is a file draft wrote from the article in another format
// (--format). The article's digest binds the Markdown; a rendition is
// bound by its own, so a PDF or DOCX that left the day folder can still be
// checked against the manifest (ADR 0024).
type Rendition struct {
	Format string `json:"format"`
	// Path is the file's name, which --verify matches the file it is
	// given against; the file sits in the set's final folder.
	Path   string `json:"path"`
	SHA256 string `json:"sha256"`
}

// RenditionCheck is the outcome of checking a rendition against the
// manifest's record of it.
type RenditionCheck struct {
	Path   string
	Format string
	// Recorded is false when the manifest names no rendition by this
	// name: it may look like draft's, but draft did not write it.
	Recorded bool
	Matches  bool
}

var publicationDate = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}-`)

// Names reports whether r is the record of the file called name. An article
// moved to another publishing day takes the new date into its files' names
// while the manifest keeps the first one, so the date does not count: the
// digest is what binds the file.
func (r Rendition) Names(name string) bool {
	return publicationDate.ReplaceAllString(r.Path, "") == publicationDate.ReplaceAllString(name, "")
}

// CheckRendition checks data, read from path, against the rendition of the
// same name the manifest records. One the manifest does not record fails.
func (r *CheckReport) CheckRendition(path string, data []byte) {
	name := filepath.Base(path)
	sum := sha256.Sum256(data)
	got := hex.EncodeToString(sum[:])
	for _, rec := range r.Grounding.Renditions {
		if rec.Names(name) {
			r.Rendition = &RenditionCheck{Path: name, Format: rec.Format, Recorded: true, Matches: rec.SHA256 == got}
			return
		}
	}
	r.Rendition = &RenditionCheck{Path: name}
}
