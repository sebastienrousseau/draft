// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package config

import "testing"

// Rules quote and write nothing, so they make digests only, also offline.
func TestTheRulesEngineMakesDigestsOnly(t *testing.T) {
	t.Setenv("DRAFT_NO_CONFIG", "1")
	t.Setenv("DRAFT_ENGINE", "")
	for name, c := range map[string]struct {
		flags Flags
		fails bool
	}{
		"alone":        {Flags{Engine: EngineRules}, false},
		"offline":      {Flags{Engine: EngineRules, Offline: true}, false},
		"to write":     {Flags{WriteEngine: EngineRules}, false},
		"an article":   {Flags{Engine: EngineRules, Skeleton: "article"}, true},
		"to pick only": {Flags{ExtractEngine: EngineRules}, true},
		"a review":     {Flags{Engine: EngineRules, Review: true}, true},
		"another":      {Flags{Engine: EngineOllama, Skeleton: "article"}, false},
	} {
		cfg := Load(c.flags)
		if err := cfg.RulesError(); (err != nil) != c.fails {
			t.Errorf("%s: %v", name, err)
		}
		if err := cfg.OfflineConflicts(); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
}
