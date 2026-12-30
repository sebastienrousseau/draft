// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package config

import (
	"strings"
	"testing"
)

func TestOfflineFromFlagOrEnvironment(t *testing.T) {
	t.Setenv("DRAFT_ENGINE", "")
	t.Setenv("DRAFT_OFFLINE", "")
	if Load(Flags{}).Offline {
		t.Error("offline with neither the flag nor DRAFT_OFFLINE")
	}
	if !Load(Flags{Offline: true}).Offline {
		t.Error("--offline did not set Offline")
	}
	t.Setenv("DRAFT_OFFLINE", "1")
	if !Load(Flags{}).Offline {
		t.Error("DRAFT_OFFLINE=1 did not set Offline")
	}
}

// auto would pick a session provider when one is installed, which sends
// the prompt off the machine; offline, it means Ollama.
func TestOfflineTurnsAutoIntoOllama(t *testing.T) {
	c := Config{Offline: true, Engine: EngineAuto, ExtractEngine: EngineAuto, WriteEngine: "", EditEngine: EngineAuto}
	c.applyOffline()
	if c.Engine != EngineOllama || c.ExtractEngine != EngineOllama || c.WriteEngine != "" || c.EditEngine != EngineOllama {
		t.Errorf("engines = %q %q %q %q", c.Engine, c.ExtractEngine, c.WriteEngine, c.EditEngine)
	}
	online := Config{Engine: EngineAuto}
	online.applyOffline()
	if online.Engine != EngineAuto {
		t.Errorf("online engine = %q, want auto", online.Engine)
	}
}

// Every article qwen3.5:4b wrote offline held a false statement (2026-12-25
// and 26), so offline the default shape is the one that quotes its source. A
// shape the user names anywhere wins, and online runs keep the article.
func TestOfflineDefaultsToTheDigest(t *testing.T) {
	t.Setenv("DRAFT_NO_CONFIG", "1")
	t.Setenv("DRAFT_OFFLINE", "")
	for _, tc := range []struct {
		flags     Flags
		env, want string
	}{
		{Flags{}, "", "article"},
		{Flags{Offline: true}, "", "digest"},
		{Flags{Offline: true, Skeleton: "article"}, "", "article"},
		{Flags{Offline: true, Review: true}, "", "article"},
		{Flags{Offline: true}, "brief", "brief"},
	} {
		t.Setenv("DRAFT_SKELETON", tc.env)
		if c := Load(tc.flags); c.SkeletonErr != nil || c.Skeleton.Name != tc.want {
			t.Errorf("%+v, DRAFT_SKELETON=%q: %q, %v, want %q", tc.flags, tc.env, c.Skeleton.Name, c.SkeletonErr, tc.want)
		}
	}
	t.Setenv("DRAFT_SKELETON", "")
	t.Setenv("DRAFT_OFFLINE", "1")
	if c := Load(Flags{}); c.Skeleton.Name != "digest" {
		t.Errorf("DRAFT_OFFLINE=1: %q, want digest", c.Skeleton.Name)
	}
}

func offline() Config {
	return Config{Offline: true, Engine: EngineOllama, OllamaHost: OllamaHost, OCR: OCR{URL: OllamaHost + "/v1"}, LocalURL: LocalURL}
}

func TestOfflineRefusesAnOnlineEngine(t *testing.T) {
	if err := offline().OfflineConflicts(); err != nil {
		t.Fatalf("a local configuration conflicts: %v", err)
	}
	// llama-server, mlx_lm.server or oMLX on this machine is as local as Ollama.
	local := offline()
	local.Engine, local.WriteEngine = EngineLocal, EngineLocal
	if err := local.OfflineConflicts(); err != nil {
		t.Fatalf("api:local conflicts with offline: %v", err)
	}
	online := offline()
	online.Offline, online.Engine = false, "claude"
	if err := online.OfflineConflicts(); err != nil {
		t.Fatalf("an online run conflicts: %v", err)
	}
	for _, tc := range []struct {
		name string
		edit func(*Config)
		want string
	}{
		{"engine", func(c *Config) { c.Engine = "claude" }, "--engine / DRAFT_ENGINE is claude"},
		{"extract", func(c *Config) { c.ExtractEngine = "api:anthropic" }, "--extract-engine / DRAFT_EXTRACT_ENGINE is api:anthropic"},
		{"write", func(c *Config) { c.WriteEngine = "codex" }, "--write-engine / DRAFT_WRITE_ENGINE is codex"},
		{"edit", func(c *Config) { c.EditEngine = "gemini" }, "DRAFT_EDIT_ENGINE is gemini"},
		{"ollama host", func(c *Config) { c.OllamaHost = "http://10.0.0.5:11434" }, "OLLAMA_HOST http://10.0.0.5:11434 is not loopback"},
		{"ocr", func(c *Config) { c.OCR.URL = "https://ocr.example.com/v1" }, "DRAFT_OCR_URL https://ocr.example.com/v1 is not loopback"},
		{"local server", func(c *Config) { c.Engine, c.LocalURL = EngineLocal, "http://10.0.0.5:8080/v1" }, "DRAFT_LOCAL_URL http://10.0.0.5:8080/v1 is not loopback"},
		{"unparseable", func(c *Config) { c.OCR.URL = "http://[::1" }, "DRAFT_OCR_URL http://[::1 is not loopback"},
		{"resolve", func(c *Config) { c.References.Resolve = true }, "--resolve-refs looks references up over the network"},
	} {
		c := offline()
		tc.edit(&c)
		err := c.OfflineConflicts()
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: err = %v, want %q", tc.name, err, tc.want)
		}
	}
	// Every conflict is named at once, so the user fixes them in one go.
	c := offline()
	c.Engine, c.References.Resolve = "claude", true
	if err := c.OfflineConflicts(); err == nil || strings.Count(err.Error(), "\n") != 1 {
		t.Errorf("two conflicts gave %q", err)
	}
}
