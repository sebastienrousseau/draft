// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package provenance

import (
	"strings"
	"testing"
)

// Data files are recorded with their own media types, so a reader of the
// manifest can tell a table from prose.
func TestFormatOfDataFiles(t *testing.T) {
	for path, want := range map[string]string{
		"results.CSV": "text/csv",
		"runs.tsv":    "text/tab-separated-values",
		"scores.json": "application/json",
		"notes.rtf":   "",
	} {
		if got := formatOf(path); got != want {
			t.Errorf("formatOf(%q) = %q, want %q", path, got, want)
		}
	}
}

// encoding/json matches struct fields without regard to case but map keys
// exactly, so a manifest whose key is "Assertions" reads as a manifest yet
// has no "assertions" to rewrite. Attest refuses it rather than writing a
// second, lower-case list beside the first.
func TestAttestRefusesAssertionsUnderAnotherCase(t *testing.T) {
	m := strings.Replace(string(testManifest(t, "x\n")), `"assertions"`, `"Assertions"`, 1)
	if _, _, err := ParseManifest([]byte(m)); err != nil {
		t.Fatalf("premise broken: the manifest should parse, got %v", err)
	}
	if _, _, err := Attest([]byte(m), "x\n", "Ada", reviewTime); err == nil || !strings.Contains(err.Error(), "malformed assertions") {
		t.Errorf("err = %v", err)
	}
}

// An article nobody has reviewed has no review on either side, and a
// credential over it still vouches for it.
func TestUnboundAcceptsAnAssertionAbsentFromBothSides(t *testing.T) {
	manifest := testManifest(t, "x\n")
	signed := assertionsOf(t, manifest)
	if _, ok := signed[ReviewLabel]; ok {
		t.Fatal("premise broken: the manifest carries a review")
	}
	if why := Unbound(manifest, signed); why != "" {
		t.Errorf("Unbound = %q", why)
	}
}
