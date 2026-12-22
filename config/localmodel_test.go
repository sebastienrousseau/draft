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
