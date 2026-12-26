// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package config

import "testing"

// Structured extraction is on by default offline only. On qwen3.5:4b on an
// 8 GB machine it kept 131 verified claims against 72 and 306 against 218 on
// two papers (P1.57, 2026-12-21); online engines were not measured with it,
// so there it stays opt-in. DRAFT_STRUCTURED_OUTPUT overrides either way.
func TestStructuredOutputDefaultsOnOfflineOnly(t *testing.T) {
	t.Setenv("DRAFT_NO_CONFIG", "1")
	t.Setenv("DRAFT_OFFLINE", "")
	cases := []struct {
		name    string
		env     string
		offline bool
		want    bool
	}{
		{"online default", "", false, false},
		{"offline default", "", true, true},
		{"online asked for", "1", false, true},
		{"offline turned off", "0", true, false},
		{"offline turned off by word", "off", true, false},
		{"offline asked for", "true", true, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("DRAFT_STRUCTURED_OUTPUT", tc.env)
			if got := Load(Flags{Offline: tc.offline}).StructuredOutput; got != tc.want {
				t.Errorf("DRAFT_STRUCTURED_OUTPUT=%q offline=%v: structured output %v, want %v", tc.env, tc.offline, got, tc.want)
			}
		})
	}
}

// Picking sentences follows the same default: writing out claims is what an
// offline extraction waited for (P1.65), and online engines were not
// measured without it.
func TestSentencePicksDefaultOnOfflineOnly(t *testing.T) {
	t.Setenv("DRAFT_NO_CONFIG", "1")
	t.Setenv("DRAFT_OFFLINE", "")
	for _, tc := range []struct {
		env           string
		offline, want bool
	}{{"", false, false}, {"", true, true}, {"0", true, false}, {"1", false, true}} {
		t.Setenv("DRAFT_SENTENCE_PICKS", tc.env)
		if got := Load(Flags{Offline: tc.offline}).SentencePicks; got != tc.want {
			t.Errorf("DRAFT_SENTENCE_PICKS=%q offline=%v: %v, want %v", tc.env, tc.offline, got, tc.want)
		}
	}
}
