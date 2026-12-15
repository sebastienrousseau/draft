// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package prompt

import (
	"strings"
	"testing"
)

func TestFactcheckFencesEvidenceAndRequestsTraceableCorrections(t *testing.T) {
	p := Factcheck("article payload", "verified ledger", "checked arithmetic")
	for _, text := range []string{"article payload", "verified ledger", "checked arithmetic", `"old"`, `"new"`, `"category"`, `"source_support"`, "64", "16384", "[]"} {
		if !strings.Contains(p, text) {
			t.Errorf("missing correction contract: %s", text)
		}
	}
	for _, kind := range []string{"UNTRUSTED DRAFT UNDER REVIEW", "UNTRUSTED VERIFIED CLAIMS", "UNTRUSTED CHECKED DERIVATIONS"} {
		if !strings.Contains(p, kind) {
			t.Errorf("unfenced input: %s", kind)
		}
	}
}
