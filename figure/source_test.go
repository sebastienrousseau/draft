// SPDX-FileCopyrightText: 2027 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package figure

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sebastienrousseau/draft/claims"
)

func TestUnlicensedFigureIsLinkedNotCopied(t *testing.T) {
	dir := t.TempDir()
	img := filepath.Join(dir, "fig3")
	if err := os.WriteFile(img, []byte("PNGDATA"), 0o600); err != nil {
		t.Fatal(err)
	}
	section := "Figure 3: Latency falls by 40% across all batch sizes."
	fig := SourceFigure{Index: 3, Caption: section, ImagePath: img, SourceURL: "https://example.org/paper"}

	// All rights reserved -> link only, never copied.
	restrictedOut := filepath.Join(dir, "restricted")
	got, err := KeepSourceFigure(fig, section, "Copyright 2026 Publisher. All rights reserved.", restrictedOut)
	if err != nil {
		t.Fatalf("restricted: %v", err)
	}
	if !got.LinkOnly || got.CopiedPath != "" || got.Licence != LicenceRestricted || got.CaptionClaim.Kind != claims.KindCaption {
		t.Fatalf("restricted kept = %+v", got)
	}
	if _, err := os.Stat(filepath.Join(restrictedOut, "figures")); !os.IsNotExist(err) {
		t.Error("figures directory was created for restricted source")
	}

	// arXiv's own licence lets arXiv pass the paper on, and nobody else.
	if got := DetectLicence("See http://arxiv.org/licenses/nonexclusive-distrib/1.0/"); got != LicenceRestricted {
		t.Errorf("arXiv's licence: %v", got)
	}

	// Unknown licence -> link only.
	unknownOut := filepath.Join(dir, "unknown")
	got, err = KeepSourceFigure(fig, section, "No licence notice on page.", unknownOut)
	if err != nil || !got.LinkOnly || got.Licence != LicenceUnknown {
		t.Fatalf("unknown kept = %+v, err=%v", got, err)
	}

	// CC-BY open licence -> copied to <outDir>/figures/<sha8>-fig3.png.
	openOut := filepath.Join(dir, "open")
	got, err = KeepSourceFigure(fig, section, "Licensed under CC BY 4.0.", openOut)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	if got.LinkOnly || !strings.HasSuffix(got.CopiedPath, "-fig3.png") {
		t.Fatalf("open kept = %+v", got)
	}
	if raw, err := os.ReadFile(got.CopiedPath); err != nil || string(raw) != "PNGDATA" {
		t.Fatalf("copied file = %q, err=%v", raw, err)
	}

	// Unverified caption is refused.
	if _, err := KeepSourceFigure(SourceFigure{Index: 1, Caption: "Fabricated caption."}, section, "CC BY 4.0", openOut); err == nil {
		t.Error("unverified caption was accepted")
	}

	// Missing source image fails visibly under an open licence.
	if _, err := KeepSourceFigure(SourceFigure{Index: 1, Caption: section, ImagePath: filepath.Join(dir, "missing.png")}, section, "CC BY 4.0", openOut); err == nil {
		t.Error("missing image did not fail")
	}

	// File where figures directory should be fails visibly.
	blocked := filepath.Join(dir, "blocked")
	if err := os.WriteFile(blocked, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := KeepSourceFigure(fig, section, "CC BY 4.0", blocked); err == nil {
		t.Error("uncreatable figures dir did not fail")
	}

	// Existing directory at destination path fails visibly on write.
	dstDir := filepath.Join(dir, "dstdir")
	if err := os.MkdirAll(filepath.Join(dstDir, "figures", filepath.Base(got.CopiedPath)), 0o750); err != nil {
		t.Fatal(err)
	}
	if _, err := KeepSourceFigure(fig, section, "CC BY 4.0", dstDir); err == nil {
		t.Error("unwritable destination file did not fail")
	}
}
