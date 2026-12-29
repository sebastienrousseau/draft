// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package validate

import (
	"testing"

	"github.com/sebastienrousseau/draft/claims"
)

func TestActionPolarity(t *testing.T) {
	recs := []claims.Record{
		{
			Claim:       "Operators must avoid static bearer tokens across remote production servers.",
			SourceQuote: "Operators must avoid static bearer tokens across remote production servers.",
		},
		{
			Claim:       "RSA-2048 signatures remain vulnerable to fault injection on embedded cards.",
			SourceQuote: "RSA-2048 signatures remain vulnerable to fault injection on embedded cards.",
		},
		{
			Claim:       "Remote telemetry endpoints remained unauthenticated across the surveyed fleet.",
			SourceQuote: "Remote telemetry endpoints remained unauthenticated across the surveyed fleet.",
		},
		{
			Claim:       "Modern gateways adopt mutual TLS across remote fleet routers.",
			SourceQuote: "Modern gateways adopt mutual TLS across remote fleet routers.",
		},
		{
			Claim:       "Staging nodes do not avoid ephemeral certificates.",
			SourceQuote: "Staging nodes do not avoid ephemeral certificates.",
		},
	}

	bad := []string{
		"Operators adopt static bearer tokens across remote production servers.",
		"Modern gateways reject mutual TLS across remote fleet routers.",
		"RSA-2048 signatures remain invulnerable to fault injection on embedded cards.",
		"Remote telemetry endpoints remained authenticated across the surveyed fleet.",
	}
	for _, s := range bad {
		if errs := actionPolarity(s, recs); !containsSubstring(errs, "inverts claim polarity") {
			t.Errorf("expected polarity error for %q, got %v", s, errs)
		}
	}

	good := []string{
		"Operators avoid static bearer tokens across remote production servers. Background metrics held steady.",
		"Operators do not embrace static bearer tokens across remote production servers.",
		"Operators embrace rotating keys while avoiding static bearer tokens.",
		"Unrelated prose with zero polarity cues.",
	}
	for _, s := range good {
		if errs := actionPolarity(s, recs); len(errs) != 0 {
			t.Errorf("unexpected polarity error for %q: %v", s, errs)
		}
	}
	if errs := actionPolarity("Operators adopt tokens.", nil); errs != nil {
		t.Errorf("expected nil with empty records, got %v", errs)
	}
	// When another claim genuinely supports the positive pole, no error is raised.
	both := append(recs, claims.Record{
		Claim:       "Legacy teams still adopt static bearer tokens on remote production servers.",
		SourceQuote: "Legacy teams still adopt static bearer tokens on remote production servers.",
	})
	if errs := actionPolarity("Legacy teams adopt static bearer tokens on remote production servers.", both); len(errs) != 0 {
		t.Errorf("unexpected error when supporting claim exists: %v", errs)
	}
}
