// SPDX-FileCopyrightText: 2027 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package figure

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/sebastienrousseau/draft/claims"
)

// Licence classifies whether a source's figures may be copied into an article
// set or only linked back to the original (plan item P2.18).
type Licence string

// Reuse licence classifications for source figures.
const (
	LicenceOpen       Licence = "open"
	LicenceRestricted Licence = "restricted"
	LicenceUnknown    Licence = "unknown"
)

var (
	openLicencePat       = regexp.MustCompile(`(?i)\b(?:cc[- ]?by(?:[- ]?(?:sa|nc|nd))?|cc0|creative commons attribution|public domain|arxiv\.org/licenses/(?:nonexclusive-distrib|cc))\b`)
	restrictedLicencePat = regexp.MustCompile(`(?i)\ball rights reserved\b`)
)

// DetectLicence inspects sourceText for an explicit open reuse licence.
func DetectLicence(sourceText string) Licence {
	if openLicencePat.MatchString(sourceText) {
		return LicenceOpen
	}
	if restrictedLicencePat.MatchString(sourceText) {
		return LicenceRestricted
	}
	return LicenceUnknown
}

// SourceFigure describes one cropped figure and caption extracted from a source.
type SourceFigure struct {
	Index     int
	Caption   string
	ImagePath string
	SourceURL string
}

// KeptFigure records the verified caption claim and whether the image file was
// copied under an open licence or linked only.
type KeptFigure struct {
	Index        int
	CaptionClaim claims.Record
	CopiedPath   string
	LinkOnly     bool
	Licence      Licence
}

// KeepSourceFigure verifies fig.Caption verbatim against sectionText as a
// KindCaption claim and copies fig.ImagePath into outDir/figures/ only when
// sourceText declares an open reuse licence.
func KeepSourceFigure(fig SourceFigure, sectionText, sourceText, outDir string) (KeptFigure, error) {
	rec := claims.Record{
		Claim:       strings.TrimSpace(fig.Caption),
		SourceQuote: strings.TrimSpace(fig.Caption),
		Kind:        claims.KindCaption,
	}
	if ok, reason := claims.Verify(rec, sectionText); !ok {
		return KeptFigure{}, fmt.Errorf("figure: caption did not verify verbatim: %s", reason)
	}
	lic := DetectLicence(sourceText)
	kept := KeptFigure{
		Index:        fig.Index,
		CaptionClaim: rec,
		LinkOnly:     true,
		Licence:      lic,
	}
	if lic != LicenceOpen || fig.ImagePath == "" {
		return kept, nil
	}
	raw, err := os.ReadFile(fig.ImagePath)
	if err != nil {
		return KeptFigure{}, fmt.Errorf("figure: reading %s: %w", fig.ImagePath, err)
	}
	sum := sha256.Sum256(raw)
	ext := filepath.Ext(fig.ImagePath)
	if ext == "" {
		ext = ".png"
	}
	figDir := filepath.Join(outDir, "figures")
	if err := os.MkdirAll(figDir, 0o750); err != nil {
		return KeptFigure{}, fmt.Errorf("figure: creating figures dir: %w", err)
	}
	name := fmt.Sprintf("%s-fig%d%s", hex.EncodeToString(sum[:])[:8], fig.Index, strings.ToLower(ext))
	dst := filepath.Join(figDir, name)
	if err := os.WriteFile(dst, raw, 0o600); err != nil {
		return KeptFigure{}, fmt.Errorf("figure: writing %s: %w", dst, err)
	}
	kept.CopiedPath = dst
	kept.LinkOnly = false
	return kept, nil
}
