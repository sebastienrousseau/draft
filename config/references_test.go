// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Resolution sends reference entries over the network, so it is off until
// asked for, by flag or by DRAFT_RESOLVE_REFS=1; the contact address is
// sent only when the user sets one.
func TestReferenceResolutionIsOptIn(t *testing.T) {
	t.Setenv("DRAFT_NO_CONFIG", "1")
	t.Setenv("DRAFT_RESOLVE_REFS", "")
	t.Setenv("DRAFT_CROSSREF_MAILTO", "")
	if rc := Load(Flags{}).References; rc.Resolve || rc.AllowUnchecked || rc.CrossrefMailto != "" || rc.BibPath != "" {
		t.Errorf("defaults = %+v", rc)
	}
	if rc := Load(Flags{ResolveRefs: true, AllowUncheckedRefs: true}).References; !rc.Resolve || !rc.AllowUnchecked {
		t.Errorf("flags = %+v", rc)
	}
	t.Setenv("DRAFT_RESOLVE_REFS", "1")
	t.Setenv("DRAFT_CROSSREF_MAILTO", " lab@example.org ")
	if rc := Load(Flags{}).References; !rc.Resolve || rc.CrossrefMailto != "lab@example.org" {
		t.Errorf("environment = %+v", rc)
	}
}

func TestBibFlagNeedsAFileThatExists(t *testing.T) {
	t.Setenv("DRAFT_NO_CONFIG", "1")
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home) // the home directory on Windows
	bib := filepath.Join(home, "refs.bib")
	if err := os.WriteFile(bib, []byte("@misc{a, title={A}}"), 0o600); err != nil {
		t.Fatal(err)
	}
	if c := Load(Flags{Bib: "~/refs.bib"}); c.References.BibPath != bib {
		t.Errorf("BibPath = %q, want %q", c.References.BibPath, bib)
	}
	c := Load(Flags{Bib: filepath.Join(home, "missing.bib")})
	if c.References.BibPath != "" || !strings.Contains(strings.Join(c.Warnings, "\n"), "--bib") {
		t.Errorf("BibPath %q, warnings %q", c.References.BibPath, c.Warnings)
	}
}

func TestSupportCheckAndLibrariesAreOptIn(t *testing.T) {
	t.Setenv("DRAFT_NO_CONFIG", "1")
	for _, k := range []string{"DRAFT_CHECK_CITATIONS", "DRAFT_ZOTERO", "SEMANTIC_SCHOLAR_API_KEY", "OPENALEX_API_KEY", "DRAFT_RESOLVE_REFS"} {
		t.Setenv(k, "")
	}
	c := Load(Flags{})
	if rc := c.References; rc.CheckSupport || rc.ZoteroDir != "" || rc.SemanticScholarKey != "" || rc.OpenAlexKey != "" {
		t.Errorf("defaults = %+v", rc)
	}
	c = Load(Flags{CheckCitations: true})
	if !c.References.CheckSupport || !strings.Contains(strings.Join(c.Warnings, "\n"), "every citation stays unchecked") {
		t.Errorf("a check with nothing to read: %+v %q", c.References, c.Warnings)
	}
	c = Load(Flags{CheckCitations: true, ResolveRefs: true})
	if strings.Contains(strings.Join(c.Warnings, "\n"), "stays unchecked") {
		t.Errorf("warned with --resolve-refs: %q", c.Warnings)
	}
	bib := filepath.Join(t.TempDir(), "refs.bib")
	if err := os.WriteFile(bib, []byte("@misc{a, title={A}}"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, f := range []Flags{{CheckCitations: true, Bib: bib}, {CheckCitations: true, Zotero: t.TempDir()}} {
		if c := Load(f); strings.Contains(strings.Join(c.Warnings, "\n"), "stays unchecked") {
			t.Errorf("warned with %+v: %q", f, c.Warnings)
		}
	}
	if c := Load(Flags{Discover: 3}); c.References.Discover != 3 || !strings.Contains(strings.Join(c.Warnings, "\n"), "nothing is discovered") {
		t.Errorf("discovery with nothing to read: %+v %q", c.References, c.Warnings)
	}
	if c := Load(Flags{Discover: -2, ResolveRefs: true}); c.References.Discover != 0 || strings.Contains(strings.Join(c.Warnings, "\n"), "discovered") {
		t.Errorf("a negative --discover: %+v %q", c.References, c.Warnings)
	}
	t.Setenv("DRAFT_CHECK_CITATIONS", "1")
	t.Setenv("SEMANTIC_SCHOLAR_API_KEY", " key ")
	t.Setenv("OPENALEX_API_KEY", " open ")
	if rc := Load(Flags{}).References; !rc.CheckSupport || rc.SemanticScholarKey != "key" || rc.OpenAlexKey != "open" {
		t.Errorf("environment = %+v", rc)
	}
}

func TestZoteroNeedsAFolder(t *testing.T) {
	t.Setenv("DRAFT_NO_CONFIG", "1")
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	lib := filepath.Join(home, "Zotero")
	if err := os.Mkdir(lib, 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("DRAFT_ZOTERO", "")
	if c := Load(Flags{Zotero: "~/Zotero"}); c.References.ZoteroDir != lib {
		t.Errorf("ZoteroDir = %q, want %q", c.References.ZoteroDir, lib)
	}
	t.Setenv("DRAFT_ZOTERO", lib)
	if c := Load(Flags{}); c.References.ZoteroDir != lib {
		t.Errorf("from the environment: %q", c.References.ZoteroDir)
	}
	file := filepath.Join(home, "file")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{file, filepath.Join(home, "missing")} {
		c := Load(Flags{Zotero: p})
		if c.References.ZoteroDir != "" || !strings.Contains(strings.Join(c.Warnings, "\n"), "--zotero") {
			t.Errorf("%s: ZoteroDir %q, warnings %q", p, c.References.ZoteroDir, c.Warnings)
		}
	}
	if firstSet(" ", "") != "" {
		t.Error("firstSet")
	}
}
