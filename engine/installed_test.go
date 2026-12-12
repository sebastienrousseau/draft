// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package engine

import (
	"strings"
	"testing"

	"github.com/sebastienrousseau/draft/config"
)

// A forced engine whose CLI is missing used to fall back to Ollama, so a
// run the user asked to come from Claude came from a local model instead.
func TestCheckInstalledRefusesAForcedMissingCLI(t *testing.T) {
	withAvailable(map[string]bool{}, func() {
		err := CheckInstalled(config.Config{Engine: "claude"})
		if err == nil {
			t.Fatal("CheckInstalled = nil for a forced engine that is not installed")
		}
		for _, want := range []string{"--engine / DRAFT_ENGINE", "claude", "not installed", "--doctor"} {
			if !strings.Contains(err.Error(), want) {
				t.Errorf("error %q lacks %q", err, want)
			}
		}
	})
}

func TestCheckInstalledNamesThePerKindSetting(t *testing.T) {
	withAvailable(map[string]bool{"claude": true}, func() {
		err := CheckInstalled(config.Config{Engine: "claude", WriteEngine: "codex"})
		if err == nil || !strings.Contains(err.Error(), "--write-engine / DRAFT_WRITE_ENGINE") {
			t.Errorf("CheckInstalled = %v, want the --write-engine setting named", err)
		}
	})
}

func TestCheckInstalledAcceptsWhatNeedsNoCLI(t *testing.T) {
	withAvailable(map[string]bool{"claude": true}, func() {
		for _, cfg := range []config.Config{
			{},
			{Engine: config.EngineAuto},
			// Ollama may be a remote host, and an API engine has no binary.
			{Engine: config.EngineOllama},
			{Engine: APIPrefix + "anthropic"},
			{Engine: "claude"},
			// An unknown name is Validate's to report, not this check's.
			{Engine: "claud"},
		} {
			if err := CheckInstalled(cfg); err != nil {
				t.Errorf("CheckInstalled(%+v) = %v, want nil", cfg, err)
			}
		}
	})
}

func TestNoFallbackKeepsOnlyTheFirstEngine(t *testing.T) {
	for _, tc := range []struct {
		cfg  config.Config
		want string
	}{
		{config.Config{Engine: "grok", NoFallback: true}, "grok"},
		{config.Config{Engine: config.EngineOllama, NoFallback: true}, "ollama"},
	} {
		got := names(Chain(tc.cfg))
		if len(got) != 1 || got[0] != tc.want {
			t.Errorf("Chain(%+v) = %v, want [%s]", tc.cfg, got, tc.want)
		}
	}
	withAvailable(map[string]bool{"claude": true, "codex": true}, func() {
		got := names(ChainFor(config.Config{Engine: config.EngineAuto, NoFallback: true}, KindExtract))
		if len(got) != 1 || got[0] != "claude" {
			t.Errorf("auto with no fallback = %v, want [claude]", got)
		}
	})
}
