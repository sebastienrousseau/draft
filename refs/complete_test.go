// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package refs

import "testing"

func TestCompleteKeepsOnlyWhatTheEntrySays(t *testing.T) {
	ref := Reference{Raw: "OpenAI, Codex,  a coding agent, released 2025. URL: https://openai.com/codex/."}
	got := Complete(ref, "OpenAI", "Codex, a coding agent", " 2025 ")
	if got.Title != "Codex, a coding agent" || got.FirstAuthor != "OpenAI" || got.Year != 2025 {
		t.Errorf("completed %+v", got)
	}
	invented := Complete(ref, "Altman", "Codex: an agent for code", "2024")
	if invented.Title != "" || invented.FirstAuthor != "" || invented.Year != 0 {
		t.Errorf("an invented field was kept: %+v", invented)
	}
	if short := Complete(ref, "", "Codex", "x"); short.Title != "" || short.Year != 0 {
		t.Errorf("a short title or a non-year was kept: %+v", short)
	}
	if blank := Complete(ref, "", "", ""); blank.FirstAuthor != "" {
		t.Errorf("an empty author was kept: %+v", blank)
	}
}

func TestCompleteNeverReplacesAField(t *testing.T) {
	ref := Reference{Raw: "Lu, C. (2024). The AI scientist. Codex, a coding agent, 2025.", Title: "The AI scientist", FirstAuthor: "Lu", Year: 2024}
	if got := Complete(ref, "Codex", "Codex, a coding agent", "2025"); got != ref {
		t.Errorf("replaced: %+v", got)
	}
	if Incomplete(ref) {
		t.Error("a full entry is incomplete")
	}
	for _, r := range []Reference{{FirstAuthor: "a", Year: 1}, {Title: "a", Year: 1}, {Title: "a", FirstAuthor: "a"}} {
		if !Incomplete(r) {
			t.Errorf("%+v is complete", r)
		}
	}
}
