// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package frontmatter

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestJekyllProfileIsByteIdentical(t *testing.T) {
	date := time.Date(2026, 7, 29, 0, 0, 0, 0, time.UTC)
	site := Site{BaseURL: "https://example.com", Name: "Ada"}
	body := "# Router-S Cuts Compute\n\n**Fast routing.**\n\nRouter-S used 5x fewer FLOPs.\n"
	def := GenerateWithOptions(body, Options{Date: date, Slug: "router-s", Site: &site, Engine: "claude"})
	explicit := GenerateWithOptions(body, Options{Date: date, Slug: "router-s", Site: &site, Engine: "claude", Profile: ProfileJekyllReport})
	if def != explicit {
		t.Fatalf("jekyll-report profile differs from default:\n%s\nvs\n%s", explicit, def)
	}
}

func TestHugoProfileFields(t *testing.T) {
	date := time.Date(2026, 7, 29, 10, 0, 0, 0, time.UTC)
	site := Site{BaseURL: "https://example.com", Name: "Ada", Email: "ada@example.com"}
	body := "# Router-S Cuts Compute\n\n**Fast routing.**\n\nRouter-S used 5x fewer FLOPs.\n"
	got := GenerateWithOptions(body, Options{Date: date, Slug: "router-s", Site: &site, Profile: ProfileHugo, Engine: "claude"})
	for _, want := range []string{
		`title: "Router-S Cuts Compute"`,
		`subtitle: "Fast routing."`,
		`date: "2026-07-29T10:00:00Z"`,
		`lastmod: "2026-07-29T10:00:00Z"`,
		`draft: false`,
		`slug: "router-s"`,
		`summary: `,
		`categories: [`,
		`tags: [`,
		`draft_engine: "claude"`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("Hugo profile missing %q:\n%s", want, got)
		}
	}
	// Existing override on rawField (e.g. tags) is preserved.
	kept := GenerateWithOptions(body, Options{Date: date, Profile: ProfileHugo, Existing: map[string]string{"tags": `["custom"]`}})
	if !strings.Contains(kept, `tags: ["custom"]`) {
		t.Errorf("Hugo profile dropped existing tags:\n%s", kept)
	}
}

func TestAstroGhostNoneAndValidation(t *testing.T) {
	date := time.Date(2026, 7, 29, 10, 0, 0, 0, time.UTC)
	site := Site{BaseURL: "https://example.com", CDN: "https://cdn.example.com", ShortName: "ex", Name: "Ada"}
	body := "# Router-S\n\n**Deck.**\n\nBody.\n"

	astro := GenerateWithOptions(body, Options{Date: date, Slug: "router-s", Site: &site, Profile: ProfileAstro})
	for _, want := range []string{`pubDate: "2026-07-29"`, `updatedDate: "2026-07-29"`, `heroImage: `} {
		if !strings.Contains(astro, want) {
			t.Errorf("Astro profile missing %q:\n%s", want, astro)
		}
	}

	ghost := GenerateWithOptions(body, Options{Date: date, Slug: "router-s", Site: &site, Profile: ProfileGhost})
	for _, want := range []string{`custom_excerpt: `, `published_at: "2026-07-29T10:00:00Z"`, `canonical_url: `} {
		if !strings.Contains(ghost, want) {
			t.Errorf("Ghost profile missing %q:\n%s", want, ghost)
		}
	}

	if none := GenerateWithOptions(body, Options{Profile: ProfileNone}); none != "" {
		t.Errorf("none profile = %q, want empty", none)
	}
	if got := yamlInlineList(nil); got != "[]" {
		t.Errorf("empty yamlInlineList = %q", got)
	}

	if err := ValidateProfile("hugo"); err != nil {
		t.Errorf("ValidateProfile(hugo) = %v", err)
	}
	if err := ValidateProfile("unknown"); err == nil {
		t.Error("expected unknown profile error")
	}

	// ProcessFileWithOptions with ProfileNone and invalid profile.
	dir := t.TempDir()
	src := filepath.Join(dir, "2026-07-29-router-s-body.md")
	_ = os.WriteFile(src, []byte(body), 0o644)
	if _, _, _, _, err := ProcessFileWithOptions(src, date, Options{Profile: "bogus"}); err == nil {
		t.Error("expected ProcessFileWithOptions bogus profile error")
	}
	_, fmPath, finalPath, _, err := ProcessFileWithOptions(src, date, Options{Profile: ProfileNone})
	if err != nil {
		t.Fatal(err)
	}
	finalBytes, _ := os.ReadFile(finalPath)
	fmBytes, _ := os.ReadFile(fmPath)
	if strings.HasPrefix(string(finalBytes), "---") || string(fmBytes) != "---\n---\n" {
		t.Errorf("none profile wrote unexpected final=%q fm=%q", finalBytes, fmBytes)
	}
}

// F123: multi-line YAML lists and block scalars in custom frontmatter fields
// survive parseFields and regeneration byte for byte.
func TestMultilineCustomFieldsRoundTrip(t *testing.T) {
	fm := `---
title: "Router-S"
nospace:skipped
topic_clusters:
  - "ai-governance"
  - "mcp-security"
editorial_note: |
  First paragraph.


  Second paragraph.
---`
	parsed := parseFields(fm)
	if len(parsed) != 3 {
		t.Errorf("read %d fields, want 3: %v", len(parsed), parsed)
	}
	got := GenerateWithOptions("# Router-S\n\nBody.\n", Options{
		Date:     time.Date(2026, 7, 29, 0, 0, 0, 0, time.UTC),
		Existing: parsed,
	})
	for _, want := range []string{
		"topic_clusters:\n  - \"ai-governance\"\n  - \"mcp-security\"",
		"editorial_note: |\n  First paragraph.\n\n\n  Second paragraph.",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("multi-line custom field lost:\n%s", got)
		}
	}
	if again := GenerateWithOptions("# Router-S\n\nBody.\n", Options{
		Date:     time.Date(2026, 7, 29, 0, 0, 0, 0, time.UTC),
		Existing: parseFields(got),
	}); again != got {
		t.Error("second regeneration altered multi-line custom fields")
	}
	// Existing block sequence on a standard field (e.g. tags in Hugo) writes cleanly via writeKeyVal.
	hugoList := GenerateWithOptions("# Router-S\n\nBody.\n", Options{
		Profile:  ProfileHugo,
		Existing: map[string]string{"tags": "\n  - \"one\"\n  - \"two\""},
	})
	if !strings.Contains(hugoList, "tags:\n  - \"one\"\n  - \"two\"\n") {
		t.Errorf("block sequence on standard field mangled:\n%s", hugoList)
	}
}

func TestRefreshCuratedRebuildsSummaryFieldsAndKeepsAuthor(t *testing.T) {
	dir := t.TempDir()
	now := time.Date(2026, 7, 29, 0, 0, 0, 0, time.UTC)
	bodyPath := filepath.Join(dir, "source", "2026-07-29-router-s-body.md")
	_ = os.MkdirAll(filepath.Dir(bodyPath), 0o755)
	_ = os.WriteFile(bodyPath, []byte("# Old Title\n\n**Old subtitle.**\n\nOld body.\n"), 0o644)
	_, fmPath, _, err := ProcessFile(bodyPath, now)
	if err != nil {
		t.Fatal(err)
	}
	// Curate author and edit body headline.
	fmRaw, _ := os.ReadFile(fmPath)
	_ = os.WriteFile(fmPath, []byte(strings.Replace(string(fmRaw), "# Front Matter (YAML)\n\n", "# Front Matter (YAML)\n\nauthor: \"Ada\"\n", 1)), 0o644)
	_ = os.WriteFile(bodyPath, []byte("# New Title\n\n**New subtitle.**\n\nUpdated body.\n"), 0o644)

	_, _, _, changes, err := ProcessFileWithOptions(bodyPath, now, Options{RefreshCurated: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(changes) == 0 {
		t.Fatal("expected refreshed field changes")
	}
	updatedFM, _ := os.ReadFile(fmPath)
	if !strings.Contains(string(updatedFM), `title: "New Title"`) || !strings.Contains(string(updatedFM), `author: "Ada"`) {
		t.Errorf("expected refreshed title and preserved author:\n%s", updatedFM)
	}
}

func TestRewriteDatesRewritesEveryDateField(t *testing.T) {
	oldDate := time.Date(2026, 7, 29, 12, 0, 0, 0, time.UTC)
	newDate := time.Date(2026, 8, 15, 0, 0, 0, 0, time.UTC)
	site := Site{BaseURL: "https://example.com", CDN: "https://cdn.example.com", ShortName: "ex", Name: "Ada"}
	body := "# Router-S\n\n**Fast.**\n\nBody.\n"

	for _, prof := range []string{ProfileJekyllReport, ProfileHugo, ProfileAstro, ProfileGhost} {
		fm := GenerateWithOptions(body, Options{Date: oldDate, Slug: "router-s", Site: &site, Profile: prof})
		rewritten := RewriteDates(fm, oldDate, newDate)
		if strings.Contains(rewritten, "2026-07-29") || strings.Contains(rewritten, "July 29, 2026") || strings.Contains(rewritten, "29 Jul 2026") {
			t.Errorf("profile %s retained old date after RewriteDates:\n%s", prof, rewritten)
		}
		if !strings.Contains(rewritten, "2026-08-15") && !strings.Contains(rewritten, "August 15, 2026") {
			t.Errorf("profile %s missing new date:\n%s", prof, rewritten)
		}
	}
}

// F137: a rewrite lost lists written at their key's indent, quoted and dotted
// keys, empty values and comments.
func TestEveryLayoutSurvivesARewrite(t *testing.T) {
	layouts := []string{
		"redirect_from:\n- /old/\n- /older/",
		"redirect_from:\n- /old/\n\n# moved in May\n- /older/",
		"redirect_from: [\n  /old/,\n]",
		"\"og:title\": \"Shared\"",
		"'it''s': yes",
		"og:title: Shared",
		"params.math: true",
		"reading time: 4",
		"cover:",
		"cover: \"\"",
		"# Checked by Ada.\n# Twice.\nweight: 3 # above the fold",
		"weight: 3\n# The end.",
		"nested:\n  a: 1\n\n  b:\n  - 2",
	}
	for _, profile := range []string{ProfileJekyllReport, ProfileHugo, ProfileAstro, ProfileGhost} {
		for _, layout := range layouts {
			dir := t.TempDir()
			src := filepath.Join(dir, "a-body.md")
			_ = os.WriteFile(src, []byte("---\n\"title\": 'Mine'\n"+layout+"\n---\n\n# T\n\nText.\n"), 0o644)
			_, fmPath, _, _, err := ProcessFileWithOptions(src, time.Unix(0, 0), Options{Profile: profile})
			if err != nil {
				t.Fatal(err)
			}
			once, _ := os.ReadFile(fmPath)
			if !strings.Contains(string(once), "\n"+layout+"\n") || strings.Count(string(once), "title: 'Mine'\n") != 1 {
				t.Errorf("%s: lost %q:\n%s", profile, layout, once)
			}
			if _, _, _, _, err := ProcessFileWithOptions(src, time.Unix(0, 0), Options{Profile: profile}); err != nil {
				t.Fatal(err)
			}
			if twice, _ := os.ReadFile(fmPath); string(twice) != string(once) {
				t.Errorf("%s: a second rewrite changed %q:\n%s", profile, layout, twice)
			}
		}
	}
}

// F137: the none profile emptied a curated file without a word.
func TestTheNoneProfileDeletesNoFields(t *testing.T) {
	dir := t.TempDir()
	src, fm := filepath.Join(dir, "a-body.md"), filepath.Join(dir, "a-frontmatter.yaml")
	const curated = "---\ntitle: Mine\n---\n"
	_ = os.WriteFile(src, []byte("# T\n\nText.\n"), 0o644)
	_ = os.WriteFile(fm, []byte(curated), 0o644)
	if _, _, _, _, err := ProcessFileWithOptions(src, time.Time{}, Options{Profile: ProfileNone}); err == nil || !strings.Contains(err.Error(), "1 frontmatter field") {
		t.Errorf("err = %v, want a refusal", err)
	}
	if got, _ := os.ReadFile(fm); string(got) != curated {
		t.Errorf("the curated file is now %q", got)
	}
}

// A refresh writes a curated field only from a body that has it, and leaves
// one the profile does not write.
func TestARefreshEmptiesNothing(t *testing.T) {
	got := GenerateWithOptions("# New\n\nText.\n", Options{Profile: ProfileHugo, RefreshCurated: true,
		Existing: map[string]string{"title": "Old", "subtitle": "Mine", "twitter_title": "Mine too"}})
	for _, want := range []string{"title: \"New\"\n", "subtitle: Mine\n", "twitter_title: Mine too\n"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q:\n%s", want, got)
		}
	}
}

// A block with no closing line ends its last value at the end of the text.
func TestAValueEndsWithTheText(t *testing.T) {
	if got := parseFields("---\ntitle: Mine\n\n# done\n"); len(got) != 1 || got["title"] != "Mine" {
		t.Errorf("fields = %v", got)
	}
}
