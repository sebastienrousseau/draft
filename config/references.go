// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package config

import (
	"os"
	"strings"
)

// ReferenceConfig is how a run treats the references its sources cite.
type ReferenceConfig struct {
	// Resolve asks Crossref and arXiv whether each reference a verified
	// claim cites names a real work. It sends those entries, and nothing
	// else, over the network, so it is off unless asked for.
	Resolve bool
	// AllowUnchecked lets the writer cite a reference that could not be
	// checked (no lookup ran, or a source could not be asked). One that was
	// looked up and not found, or matched two works, is never citable.
	AllowUnchecked bool
	// BibPath is a BibTeX file the user vouches for, which resolves the
	// references it describes without the network.
	BibPath string
	// CrossrefMailto is the contact address Crossref asks polite clients to
	// send. It is sent only when the user sets DRAFT_CROSSREF_MAILTO.
	CrossrefMailto string
}

func loadReferences(warn func(string, ...any), flags Flags, home string) ReferenceConfig {
	rc := ReferenceConfig{
		Resolve:        flags.ResolveRefs || envBool("DRAFT_RESOLVE_REFS"),
		AllowUnchecked: flags.AllowUncheckedRefs,
		CrossrefMailto: strings.TrimSpace(os.Getenv("DRAFT_CROSSREF_MAILTO")),
	}
	if p := strings.TrimSpace(flags.Bib); p != "" {
		rc.BibPath = expandHome(p, home)
		if _, err := os.Stat(rc.BibPath); err != nil {
			warn("--bib %s: %v; references are resolved without it", p, err)
			rc.BibPath = ""
		}
	}
	return rc
}
