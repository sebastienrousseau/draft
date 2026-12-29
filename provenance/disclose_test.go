// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package provenance

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestDisclosureProfilesAreFresh(t *testing.T) {
	now := time.Now().UTC()
	for _, name := range VenueNames() {
		prof, err := LoadVenueProfile(name)
		if err != nil {
			t.Fatalf("LoadVenueProfile(%q): %v", name, err)
		}
		if prof.Venue != name || prof.PolicyURL == "" || prof.Heading == "" || prof.Guidance == "" {
			t.Errorf("incomplete profile %q: %+v", name, prof)
		}
		if err := ProfileFreshAt(prof, now); err != nil {
			t.Errorf("ProfileFreshAt(%q): %v", name, err)
		}
	}

	// Boundary checks on ProfileFreshAt and LoadVenueProfile.
	if _, err := LoadVenueProfile("unknown-venue"); err == nil {
		t.Error("expected error for unknown venue")
	}
	ref := time.Date(2026, 12, 29, 0, 0, 0, 0, time.UTC)
	if err := ProfileFreshAt(VenueProfile{Venue: "iclr", Checked: "bad-date"}, ref); err == nil {
		t.Error("expected invalid date error")
	}
	// Exactly 180 days is fresh; 181 days is stale; exact -24h is fresh; >24h in the future is rejected.
	exact180 := ref.Add(-ProfileMaxAge).Format("2006-01-02")
	if err := ProfileFreshAt(VenueProfile{Venue: "iclr", Checked: exact180}, ref); err != nil {
		t.Errorf("expected 180-day profile to be fresh: %v", err)
	}
	stale := ref.Add(-ProfileMaxAge - 24*time.Hour).Format("2006-01-02")
	if err := ProfileFreshAt(VenueProfile{Venue: "iclr", Checked: stale}, ref); err == nil {
		t.Error("expected stale profile error")
	}
	exactFuture := ref.Add(24 * time.Hour).Format("2006-01-02")
	if err := ProfileFreshAt(VenueProfile{Venue: "iclr", Checked: exactFuture}, ref); err != nil {
		t.Errorf("expected +24h timezone slack to pass: %v", err)
	}
	future := ref.Add(48 * time.Hour).Format("2006-01-02")
	if err := ProfileFreshAt(VenueProfile{Venue: "iclr", Checked: future}, ref); err == nil {
		t.Error("expected future profile error")
	}
}

func TestDiscloseNamesEveryModelUsed(t *testing.T) {
	body := "Routing cuts tail latency by 42% [1].\n"
	att := AttributeCited(body, nil)
	m := NewManifest(ManifestInput{
		Title:       "Routing Latency",
		Body:        body,
		Version:     "0.0.64",
		Engine:      "claude-acp",
		Model:       "claude-opus-4-6",
		ExtractedBy: []string{"ollama/qwen3.5:4b"},
		Reader:      "olmocr",
		ReaderModel: "allenai/olmOCR-2-7B-1025",
		Offline:     true,
		When:        time.Date(2026, 12, 29, 10, 0, 0, 0, time.UTC),
		Attribution: &att,
		References: []CitedReference{
			{ID: "r1", Title: "Routing", Status: "resolved", Resolver: "crossref"},
			{ID: "r2", Title: "Unchecked Note", Status: "unchecked"},
		},
		Refinement: []RefineRound{{Round: 1, Proposed: 1, Applied: 1, Accepted: true, Engine: "copilot", Model: "gpt-x"}},
	})
	raw, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	attested, _, err := AttestAs(raw, body, "Ada Lovelace", "editor", time.Date(2026, 12, 29, 11, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	attested, _, err = AttestAs(attested, body, "Grace Hopper", "legal", time.Date(2026, 12, 29, 11, 30, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	rep := CheckArticle(body, attested, nil, nil)

	wantSubstrings := []string{
		"draft 0.0.64",
		"claude-acp",
		"claude-opus-4-6",
		"olmocr",
		"allenai/olmOCR-2-7B-1025",
		"claim extraction via ollama/qwen3.5:4b",
		"refinement via copilot/gpt-x (1 recorded round(s))",
		"enforced offline mode",
		"1 of 2 cited reference(s) resolved",
		"via crossref",
		"1 unchecked",
		"Ada Lovelace (editor)",
		"Grace Hopper (legal)",
		"human_validated",
	}

	for _, venue := range VenueNames() {
		prof, _ := LoadVenueProfile(venue)
		text, err := Disclose(venue, attested, rep)
		if err != nil {
			t.Fatalf("Disclose(%q): %v", venue, err)
		}
		for _, want := range wantSubstrings {
			if !strings.Contains(text, want) {
				t.Errorf("venue %s missing %q in:\n%s", venue, want, text)
			}
		}
		if !strings.Contains(text, prof.PolicyURL) || !strings.Contains(text, prof.Checked) {
			t.Errorf("venue %s missing policy URL or checked date in:\n%s", venue, text)
		}
	}
}

func TestDiscloseEdgeBranches(t *testing.T) {
	// Unknown venue and damaged manifest.
	if _, err := Disclose("nope", nil, CheckReport{}); err == nil {
		t.Error("expected unknown venue error")
	}
	if _, err := Disclose("iclr", []byte("{}"), CheckReport{Problems: []string{"broken"}}); err == nil {
		t.Error("expected damaged manifest error")
	}

	// Minimal manifest: no generator, no engine/model/reader, no references, no review, edited review mismatch.
	minReport := CheckReport{}
	out, err := Disclose("journal", []byte("not-json"), minReport)
	if err != nil {
		t.Fatalf("minimal Disclose: %v", err)
	}
	for _, want := range []string{"claim extraction (engine and model not recorded", "model unspecified", "no external cited references", "no human review attestation", "unrecorded"} {
		if !strings.Contains(out, want) {
			t.Errorf("minimal output missing %q:\n%s", want, out)
		}
	}

	// Reader without vision model + reader model without reader name + non-matching review.
	r2 := CheckReport{
		Grounding:     Grounding{Reader: "pdftotext"},
		Oversight:     OversightPromptGuided,
		Review:        &Review{Reviewer: "Bob", When: "2026-12-29T00:00:00Z"},
		ReviewMatches: false,
	}
	out2, err := Disclose("acl", []byte(`{"assertions":[{"label":"other","data":{}}]}`), r2)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out2, "source reading via pdftotext") || !strings.Contains(out2, "recorded on an earlier revision") {
		t.Errorf("unexpected out2:\n%s", out2)
	}
	r3 := CheckReport{Grounding: Grounding{ReaderModel: "olmocr-7b"}}
	out3, err := Disclose("iclr", []byte(`{}`), r3)
	if err != nil || !strings.Contains(out3, "unspecified-reader (vision model olmocr-7b)") {
		t.Errorf("unexpected out3 (%v):\n%s", err, out3)
	}
}
