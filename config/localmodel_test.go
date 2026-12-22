// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package config

import "testing"

// The local default is the model P1.55 measured best on an 8 GB machine:
// qwen3.5:4b extracted every paper, where gemma3:4b failed one of two with
// "token repeat limit reached" and found fewer claims on the other
// (2026-12-22). All three stages share it, so no second weight set loads.
func TestLocalStagesDefaultToTheMeasuredModel(t *testing.T) {
	t.Setenv("DRAFT_NO_CONFIG", "1")
	for _, name := range []string{"DRAFT_MODEL", "DRAFT_WRITE_MODEL", "DRAFT_EXTRACT_MODEL", "DRAFT_EDIT_MODEL"} {
		t.Setenv(name, "")
	}
	c := Load(Flags{})
	for stage, got := range map[string]string{"write": c.OllamaModel, "extract": c.ExtractModel, "edit": c.EditModel} {
		if got != "qwen3.5:4b" {
			t.Errorf("%s model defaults to %q, want qwen3.5:4b", stage, got)
		}
	}
}

// api:local defaults to llama-server's and mlx_lm.server's address and to
// whichever model the server loaded; a trailing slash is dropped so the
// engine's /chat/completions joins cleanly.
func TestLocalServerSettings(t *testing.T) {
	t.Setenv("DRAFT_NO_CONFIG", "1")
	t.Setenv("DRAFT_LOCAL_URL", "")
	t.Setenv("DRAFT_LOCAL_MODEL", "")
	if c := Load(Flags{}); c.LocalURL != LocalURL || c.LocalModel != "" {
		t.Errorf("defaults %q %q", c.LocalURL, c.LocalModel)
	}
	t.Setenv("DRAFT_LOCAL_URL", "http://127.0.0.1:8000")
	t.Setenv("DRAFT_LOCAL_MODEL", "mlx-community/Qwen3.5-4B-4bit")
	if c := Load(Flags{}); c.LocalURL != "http://127.0.0.1:8000/v1" || c.LocalModel != "mlx-community/Qwen3.5-4B-4bit" {
		t.Errorf("set %q %q", c.LocalURL, c.LocalModel)
	}
}

func TestLocalBaseEndsInV1Once(t *testing.T) {
	for in, want := range map[string]string{
		"http://127.0.0.1:8000":     "http://127.0.0.1:8000/v1",
		"http://127.0.0.1:8000/":    "http://127.0.0.1:8000/v1",
		"http://127.0.0.1:8080/v1":  "http://127.0.0.1:8080/v1",
		" http://[::1]:8080/v1/ ":   "http://[::1]:8080/v1",
		"http://localhost:8000/api": "http://localhost:8000/api/v1",
	} {
		if got := localBase(in); got != want {
			t.Errorf("localBase(%q) = %q, want %q", in, got, want)
		}
	}
}

// api:local sends source text only to this machine.
func TestIsLoopbackURLAcceptsOnlyThisMachine(t *testing.T) {
	for addr, want := range map[string]bool{
		"http://localhost:8000/v1":        true,
		"http://127.0.0.1:8080/v1":        true,
		"http://[::1]:8080/v1":            true,
		"http://192.0.2.1:8080/v1":        false,
		"http://example.com/v1":           false,
		"http://localhost.example.com/v1": false,
		"http://127.0.0.1.example.com/v1": false,
		"http://[::1":                     false,
	} {
		if got := IsLoopbackURL(addr); got != want {
			t.Errorf("IsLoopbackURL(%q) = %v, want %v", addr, got, want)
		}
	}
}
