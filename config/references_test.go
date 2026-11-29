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
