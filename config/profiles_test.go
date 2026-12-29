// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package config

import (
	"strings"
	"testing"
)

func TestProfileForMemory(t *testing.T) {
	const gib = 1 << 30
	cases := []struct {
		total  uint64
		budget uint64
		want   string
		model  string
	}{
		{8 * gib, uint64(2700 << 20), ProfileTight, "qwen3.5:2b-q4_K_M"},
		{3 * gib, 0, ProfileTight, "qwen3.5:2b-q4_K_M"},
		{uint64(7.5 * float64(gib)), 0, Profile8GB, "qwen3.5:4b"},
		{8 * gib, 0, Profile8GB, "qwen3.5:4b"},
		{16 * gib, 0, Profile16GB, "qwen3.5:14b"},
		{32 * gib, 0, Profile32GB, "qwen3.5:32b"},
		{64 * gib, 0, Profile32GB, "qwen3.5:32b"},
	}
	for _, tc := range cases {
		got := ProfileForMemory(tc.total, tc.budget)
		if got.Name != tc.want || got.WriteModel != tc.model {
			t.Errorf("ProfileForMemory(%d, %d) = (%s, %s), want (%s, %s)",
				tc.total, tc.budget, got.Name, got.WriteModel, tc.want, tc.model)
		}
	}
	if p := ProfileForMemory(8*gib, 0); p.Digest == "" {
		t.Error("8gb profile must record its measured model digest")
	}
	if len(Profiles()) != 5 {
		t.Errorf("Profiles() len = %d, want 5", len(Profiles()))
	}
}

func TestResolveProfileModelFallsBackToInstalledFourB(t *testing.T) {
	if got, fb := ResolveProfileModel("qwen3.5:14b", "qwen3.5:4b", []string{"qwen3.5:4b"}); got != "qwen3.5:4b" || !fb {
		t.Errorf("got (%q, %v), want fallback to qwen3.5:4b", got, fb)
	}
	if got, fb := ResolveProfileModel("qwen3.5:14b", "qwen3.5:4b", []string{"qwen3.5:14b:latest", "qwen3.5:4b"}); got != "qwen3.5:14b" || fb {
		t.Errorf("got (%q, %v), want primary model when pulled", got, fb)
	}
	if got, fb := ResolveProfileModel("qwen3.5:14b", "qwen3.5:4b", []string{"llama3.2:3b"}); got != "qwen3.5:14b" || fb {
		t.Errorf("got (%q, %v), want primary model when fallback is absent too", got, fb)
	}
	if got, fb := ResolveProfileModel("qwen3.5:4b", "", []string{"qwen3.5:4b"}); got != "qwen3.5:4b" || fb {
		t.Errorf("got (%q, %v), want no fallback when none configured", got, fb)
	}
}

func TestLoadAppliesProfileAndHonoursExplicitOverrides(t *testing.T) {
	t.Setenv("DRAFT_NO_CONFIG", "1")
	t.Setenv("DRAFT_MODEL", "")
	t.Setenv("DRAFT_WRITE_MODEL", "")
	t.Setenv("DRAFT_EXTRACT_MODEL", "")
	t.Setenv("DRAFT_EDIT_MODEL", "")
	t.Setenv("DRAFT_NUM_CTX", "")
	t.Setenv("DRAFT_PROFILE", "")

	legacy := Load(Flags{Profile: "legacy"})
	if legacy.Profile != ProfileLegacy || legacy.OllamaModel != "gemma3:4b" || legacy.ContextLength != DefaultContextLen {
		t.Fatalf("legacy profile = %+v", legacy)
	}

	tight := Load(Flags{Profile: "tight"})
	if tight.OllamaModel != "qwen3.5:2b-q4_K_M" || tight.ContextLength != 4096 {
		t.Fatalf("tight profile = %+v", tight)
	}

	t.Setenv("DRAFT_MODEL", "custom:model")
	t.Setenv("DRAFT_NUM_CTX", "12288")
	overridden := Load(Flags{Profile: "8gb"})
	if overridden.OllamaModel != "custom:model" || overridden.ContextLength != 12288 {
		t.Fatalf("explicit env must win over profile: model=%s ctx=%d", overridden.OllamaModel, overridden.ContextLength)
	}

	bad := Load(Flags{Profile: "unknown-ram"})
	if bad.ProfileErr == nil || !strings.Contains(bad.ProfileErr.Error(), "unknown profile") {
		t.Fatalf("expected ProfileErr for unknown profile, got %v", bad.ProfileErr)
	}

	refCfg := Load(Flags{Refine: 3, Entailment: "local"})
	if refCfg.Refine != 3 || refCfg.Entailment != EntailmentLocal || refCfg.EntailmentErr != nil {
		t.Fatalf("refine/entailment = (%d, %q, %v)", refCfg.Refine, refCfg.Entailment, refCfg.EntailmentErr)
	}
	noneEnt := Load(Flags{Entailment: "none"})
	if noneEnt.Entailment != EntailmentNone {
		t.Errorf("Entailment(none) = %q", noneEnt.Entailment)
	}
	badEnt := Load(Flags{Entailment: "magic"})
	if badEnt.EntailmentErr == nil {
		t.Error("expected EntailmentErr on unknown mode")
	}
}
