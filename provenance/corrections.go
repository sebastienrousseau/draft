// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package provenance

import (
	"encoding/hex"
	"strings"
	"unicode"
)

// A correction log accounts for a change to the article. Unlike an original
// source, it must travel with the set; its absence cannot verify as unchecked.
func (r *CheckReport) checkCorrectionLog(resolve func(string) (string, bool)) {
	ref := r.Grounding.CorrectionLog
	if ref == nil {
		return
	}
	check := &SourceCheck{Path: ref.Path}
	r.CorrectionLog = check
	if !validCorrectionReference(*ref) {
		r.Problems = append(r.Problems, "invalid correction-log reference")
		return
	}
	if resolve != nil {
		got, found := resolve(ref.Path)
		check.Found = found
		check.Matches = found && got == ref.SHA256
	}
	if !check.Found || !check.Matches {
		r.Problems = append(r.Problems, "correction log is missing or its digest has changed")
	}
}

func validCorrectionReference(ref Source) bool {
	if len(ref.SHA256) != 64 || ref.URL != "" || !correctionFileName(ref.Path) {
		return false
	}
	_, err := hex.DecodeString(ref.SHA256)
	return err == nil
}

func correctionFileName(name string) bool {
	return name != "" && name != "." && name != ".." && len(name) <= 255 &&
		strings.TrimSpace(name) == name && !strings.ContainsAny(name, "/\\:\x00") &&
		strings.IndexFunc(name, unicode.IsControl) < 0
}
