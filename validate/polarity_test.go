// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package validate

import (
	"strings"
	"testing"

	"github.com/sebastienrousseau/draft/claims"
)

func TestAStanceTurnedRoundIsRefused(t *testing.T) {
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

// As for comparisons: a sentence about something else than the claim, or said
// of someone else, may be true and is not refused.
func TestActionPolarityComparesOnlyTheSameThing(t *testing.T) {
	const avoid = "Operators must avoid static bearer tokens across remote production servers."
	for _, tc := range []struct{ claim, article string }{
		{avoid, "The authors recommend replacing static bearer tokens on remote production servers."},
		{avoid, "The authors recommend short-lived tokens for remote production servers."},
		{avoid, "Many vendors adopt static bearer tokens across remote production servers."},
		{avoid, "Operators adopt static bearer tokens in the test laboratory."},
		{avoid, "The recommended setting removes static bearer tokens from remote production servers."},
		{avoid, "Operators adopted a rule against static bearer tokens on remote production servers."},
		{"Remote telemetry endpoints were unauthenticated.", "After the patch, remote telemetry endpoints were authenticated."},
		{"Remote telemetry endpoints were unauthenticated.", "Local telemetry endpoints were authenticated."},
		{"Remote telemetry endpoints were unauthenticated.", "Authenticated remote telemetry endpoints were rare."},
		{"RSA-2048 signatures are vulnerable to fault injection.", "RSA-2048 signatures are invulnerable to timing attacks."},
		{"The baseline model was rejected by the reviewers.", "The adopted baseline model came from the reviewers."},
		{"Static tokens should be avoided.", "Early vendors adopted static tokens."},
		{"Early vendors rejected static tokens. Early vendors adopted static tokens later.", "Early vendors adopted static tokens."},
		{avoid, "Operators adopt."},
		{"The error was lower than the baseline's on both sets.", "The error was better than the baseline's on both sets."},
		{"With 4 workers, throughput was higher than with 16.", "With 32 workers, throughput was lower than with 16."},
		{avoid, "Operators must not adopt static bearer tokens across remote production servers."},
		{"Teams that avoid static tokens ship if audited. Teams that adopt static tokens ship if audited.", "Teams that adopt static tokens ship if audited."},
	} {
		if errs := actionPolarity(tc.article, []claims.Record{{Claim: tc.claim, SourceQuote: tc.claim}}); len(errs) != 0 {
			t.Errorf("refused a sentence that may be true: %q against %q: %v", tc.article, tc.claim, errs)
		}
	}
	for _, tc := range []struct{ claim, article string }{
		// F95, as it was found in an article.
		{"Protocols must avoid the finite-field and elliptic-curve discrete logarithm problems.", "In practice, we must embrace the finite-field and elliptic-curve discrete logarithm problems."},
		{avoid, "The paper recommends static bearer tokens across production servers."},
		{"Static tokens should be avoided.", "Static tokens are widely adopted."},
		{"Remote telemetry endpoints were unauthenticated.", "Remote telemetry endpoints were authenticated."},
		{"The session keys remain vulnerable to replay.", "The session keys are invulnerable."},
		// The claim itself, with one word turned round.
		{"Offering the fallback at once does not avoid the collapse.", "Offering the fallback at once does not adopt the collapse."},
		{"The patched gateway recovered 2.1 to 3.9 times faster than stock.", "The patched gateway recovered 2.1 to 3.9 times slower than stock."},
		{"The small model did better than the large one.", "The small model did worse than the large one."},
		{"With 4 workers, throughput was higher than with 16 workers.", "With 4 workers, throughput was lower than with 16 workers."},
		{"Instructions arrive over an authenticated channel, not in the clear.", "Instructions arrive over an unauthenticated channel, not in the clear."},
	} {
		if errs := actionPolarity(tc.article, []claims.Record{{Claim: tc.claim, SourceQuote: tc.claim}}); len(errs) != 1 {
			t.Errorf("missed an inversion: %q against %q: %v", tc.article, tc.claim, errs)
		}
	}
}

// The two limits of the word-for-word check, at and just past each.
func TestAShortSentenceIsNotComparedWordForWord(t *testing.T) {
	recs := func(claim string) []claims.Record { return []claims.Record{{Claim: claim, SourceQuote: claim}} }
	if errs := actionPolarity("Latency was higher there overall.", recs("Latency was lower there overall.")); len(errs) != 1 {
		t.Errorf("five words are enough to know a sentence by: %v", errs)
	}
	if errs := actionPolarity("Latency was higher there.", recs("Latency was lower there.")); len(errs) != 0 {
		t.Errorf("four words are not: %v", errs)
	}

	g := polarityGroups[3]
	const said = "Latency was higher on all edge nodes"
	claim := "Latency was  lower on all edge nodes" // as long as said
	for _, tc := range []struct {
		claim, said string
		frames      int
	}{
		{claim + strings.Repeat("!", maxFrameGap), said, 1},
		{claim + strings.Repeat("!", maxFrameGap+1), said, 0},
		{claim, said + strings.Repeat("!", maxFrameGap), 1},
		{claim, said + strings.Repeat("!", maxFrameGap+1), 0},
	} {
		if got := len(g.claimed([]string{tc.claim}, []string{tc.said}).frames[false]); got != tc.frames {
			t.Errorf("claim of %d bytes against a sentence of %d: %d frames, want %d", len(tc.claim), len(tc.said), got, tc.frames)
		}
	}
}
