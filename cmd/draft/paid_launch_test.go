// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"os"
	"strings"
	"testing"
)

// A paid edition takes on duties the free one does not have, from its first
// sale. This holds the checklist that says so to its parts, and keeps it
// where a reader of the security policy finds it.
func TestThePaidLaunchChecklistIsComplete(t *testing.T) {
	doc, err := os.ReadFile("../../docs/PAID-LAUNCH.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"## Support period", "## Records", "## Single point of contact", "## Reporting (Art. 14)", "## SBOM retention",
		"Art. 13(8)", "Art. 13(9)", "Art. 13(13)", "Art. 13(17)", "Art. 13(19)", "Art. 14(2)", "Art. 14(4)",
	} {
		if !strings.Contains(string(doc), want) {
			t.Errorf("docs/PAID-LAUNCH.md does not hold %q", want)
		}
	}
	policy, err := os.ReadFile("../../SECURITY.md")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(policy), "docs/PAID-LAUNCH.md") {
		t.Error("SECURITY.md does not link the checklist")
	}
}
