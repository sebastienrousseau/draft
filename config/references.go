// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package config

import (
	"os"
	"strings"
)

// ReferenceConfig is how a run treats the references its sources cite.
type ReferenceConfig struct {
	// Resolve asks arXiv, Crossref and OpenAlex (and Semantic Scholar, with
	// a key) whether each reference a verified claim cites names a real
	// work. It sends those entries, and nothing else, over the network, so
	// it is off unless asked for.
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
	// ZoteroDir is a Zotero data folder (the one holding zotero.sqlite)
	// whose library resolves references, and whose stored PDFs the support
	// check reads, without the network.
	ZoteroDir string
	// SemanticScholarKey is the user's Semantic Scholar API key. With it,
	// --resolve-refs asks Semantic Scholar too; it is sent in a header to
	// that API only, and never logged.
	SemanticScholarKey string
	// OpenAlexKey is the user's OpenAlex API key, which raises the day's
	// allowance of questions. It is sent in a header to that API only, and
	// never logged.
	OpenAlexKey string
	// Discover is how many of the works the verified claims cite to read as
	// sources of their own (--discover), most cited first; 0 reads none.
	Discover int
	// CheckSupport asks, for each citation the article makes, whether the
	// cited work's text says what the citing claim says, and removes a
	// citation its full text does not support.
	CheckSupport bool
}

func loadReferences(warn func(string, ...any), flags Flags, home string) ReferenceConfig {
	rc := ReferenceConfig{
		Resolve:        flags.ResolveRefs || envBool("DRAFT_RESOLVE_REFS"),
		AllowUnchecked: flags.AllowUncheckedRefs,
		CrossrefMailto: strings.TrimSpace(os.Getenv("DRAFT_CROSSREF_MAILTO")),
		CheckSupport:   flags.CheckCitations || envBool("DRAFT_CHECK_CITATIONS"),
		Discover:       max(flags.Discover, 0),

		SemanticScholarKey: strings.TrimSpace(os.Getenv("SEMANTIC_SCHOLAR_API_KEY")),
		OpenAlexKey:        strings.TrimSpace(os.Getenv("OPENALEX_API_KEY")),
	}
	rc.ZoteroDir = existingDir(warn, "--zotero", firstSet(flags.Zotero, os.Getenv("DRAFT_ZOTERO")), home)
	if p := strings.TrimSpace(flags.Bib); p != "" {
		rc.BibPath = expandHome(p, home)
		if _, err := os.Stat(rc.BibPath); err != nil {
			warn("--bib %s: %v; references are resolved without it", p, err)
			rc.BibPath = ""
		}
	}
	warnNothingToRead(warn, rc)
	return rc
}

// warnNothingToRead warns when an option reads cited works and the run has
// no way to read any.
func warnNothingToRead(warn func(string, ...any), rc ReferenceConfig) {
	if rc.Resolve || rc.BibPath != "" || rc.ZoteroDir != "" {
		return
	}
	if rc.CheckSupport {
		warn("--check-citations reads cited works through --resolve-refs, --bib or --zotero; with none, every citation stays unchecked")
	}
	if rc.Discover > 0 {
		warn("--discover reads cited works through --resolve-refs, --bib or --zotero; with none, nothing is discovered")
	}
}

// existingDir is p, expanded, when it names a folder; else "" and a warning.
func existingDir(warn func(string, ...any), flag, p, home string) string {
	if p = strings.TrimSpace(p); p == "" {
		return ""
	}
	dir := expandHome(p, home)
	if info, err := os.Stat(dir); err != nil || !info.IsDir() {
		warn("%s %s: not a folder; references are resolved without it", flag, p)
		return ""
	}
	return dir
}

func firstSet(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}
