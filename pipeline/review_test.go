// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/sebastienrousseau/draft/engine"
	"github.com/sebastienrousseau/draft/frontmatter"
	"github.com/sebastienrousseau/draft/validate"
)

func writeDraft(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "draft.md")
	if err := os.WriteFile(path, []byte(validArticle(".")), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestReviewSplitsAndReattachesFrontmatter(t *testing.T) {
	cfg := testConfig(t)
	cfg.Site = frontmatter.Site{BaseURL: "https://example.org"}
	dir := t.TempDir()
	draft := filepath.Join(dir, "2026-01-15-reviewed-final.md")
	fmYAML := frontmatter.Generate(validArticle("."), time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC))
	doc := frontmatter.Combine(fmYAML, validArticle("."))
	if err := os.WriteFile(draft, []byte(doc), 0o644); err != nil {
		t.Fatal(err)
	}

	eng := &fakeEngine{name: "fake"}
	done, errText, _ := drain(t, cfg, []engine.Engine{eng}, Job{Sources: []string{writeSource(t)}, ReviewPath: draft})
	if errText != "" {
		t.Fatalf("review should succeed: %s", errText)
	}

	// The model must see the article body, never the YAML block.
	if strings.Contains(eng.lastEditPrompt, "seo_title:") {
		t.Error("frontmatter leaked into the review prompt")
	}
	// The draft keeps its frontmatter and body after the review.
	data, err := os.ReadFile(draft)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(data), "---") || !strings.Contains(string(data), "seo_title:") {
		t.Error("frontmatter was not re-attached to the reviewed draft")
	}
	if !strings.Contains(string(data), "# The Result That Holds") {
		t.Error("body lost during review")
	}
	// Reviewing one file of a generated set resyncs its siblings.
	if _, err := os.Stat(filepath.Join(dir, "2026-01-15-reviewed-body.md")); err != nil {
		t.Errorf("body sibling not resynced: %v", err)
	}
	// The resynced set is stamped with the configured identity.
	if fm, err := os.ReadFile(filepath.Join(dir, "2026-01-15-reviewed-frontmatter.yaml")); err != nil || !strings.Contains(string(fm), `permalink: "https://example.org/2026-01-15-reviewed"`) {
		t.Errorf("resynced frontmatter should use the configured site (%v):\n%s", err, fm)
	}
	if _, err := os.Stat(filepath.Join(dir, "2026-01-15-reviewed-frontmatter.yaml")); err != nil {
		t.Errorf("frontmatter sibling not resynced: %v", err)
	}
	// The reported word count covers the body, not the YAML.
	if want := validate.WordCount(strings.TrimSpace(validArticle("."))); done.Words != want {
		t.Errorf("done.Words = %d, want body-only count %d", done.Words, want)
	}
}

func TestSaveEnhancedWriteError(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "no-such-dir", "draft.md")
	if err := saveEnhanced(missing, "", "body text", frontmatter.Site{}); err == nil {
		t.Error("writing into a missing directory should error")
	}
}

func TestSaveEnhancedVariants(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "doc.md")
	if err := saveEnhanced(path, "title: Hello\n", "body text", frontmatter.Site{}); err != nil {
		t.Fatalf("saveEnhanced with FM: %v", err)
	}
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(content), "title: Hello") || !strings.Contains(string(content), "body text") {
		t.Errorf("unexpected content: %s", string(content))
	}
}

func TestReviewAppliesEdits(t *testing.T) {
	cfg := testConfig(t)
	draft := writeDraft(t)
	eng := &fakeEngine{
		name:         "fake",
		editResponse: `[{"find":"A single number tells the story.","replace":"A single number tells the whole story.","reason":"generic"}]`,
	}
	done, errText, logs := drain(t, cfg, []engine.Engine{eng}, Job{Sources: []string{writeSource(t)}, ReviewPath: draft})
	if errText != "" {
		t.Fatalf("review should succeed: %s", errText)
	}
	if done.Mode != "review" || done.OutputPath != draft {
		t.Errorf("unexpected done event: %+v", done)
	}
	data, _ := os.ReadFile(draft)
	if !strings.Contains(string(data), "whole story") {
		t.Error("surgical edit was not applied to the draft")
	}
	if !hasLog(logs, "applied 1 surgical edit") {
		t.Errorf("expected an applied-edits log, got %v", logs)
	}
}

func TestReviewNoEditsIsNoop(t *testing.T) {
	cfg := testConfig(t)
	draft := writeDraft(t)
	before, _ := os.ReadFile(draft)
	// default editResponse "[]" -> no edits.
	done, errText, _ := drain(t, cfg, []engine.Engine{&fakeEngine{name: "fake"}}, Job{Sources: []string{writeSource(t)}, ReviewPath: draft})
	if errText != "" {
		t.Fatalf("empty edits should still succeed: %s", errText)
	}
	if done.Mode != "review" {
		t.Errorf("mode = %q, want review", done.Mode)
	}
	after, _ := os.ReadFile(draft)
	if strings.TrimRight(string(after), "\n") != strings.TrimRight(string(before), "\n") {
		t.Error("no-op review should not change the draft body")
	}
}

func TestReviewInvalidEditsFails(t *testing.T) {
	cfg := testConfig(t)
	draft := writeDraft(t)
	// A find that occurs more than once (the repeated body sentence) is rejected.
	eng := &fakeEngine{name: "fake", editResponse: `[{"find":"The grounded result stands on its own and reads plainly. ","replace":"x","reason":"filler"}]`}
	_, errText, _ := drain(t, cfg, []engine.Engine{eng}, Job{Sources: []string{writeSource(t)}, ReviewPath: draft})
	if !strings.Contains(errText, "surgical edits failed") {
		t.Errorf("expected a surgical-edit failure, got %q", errText)
	}
}

func TestReviewMissingDraft(t *testing.T) {
	cfg := testConfig(t)
	_, errText, _ := drain(t, cfg, []engine.Engine{&fakeEngine{name: "fake"}}, Job{Sources: []string{writeSource(t)}, ReviewPath: "/no/such/draft.md"})
	if !strings.Contains(errText, "could not read draft") {
		t.Errorf("expected a read error, got %q", errText)
	}
}

func TestParseSurgicalEdits(t *testing.T) {
	edits, err := parseSurgicalEdits("prelude text [\n{\"find\":\"a\",\"replace\":\"b\",\"reason\":\"generic\"}\n] trailing")
	if err != nil || len(edits) != 1 || edits[0].Find != "a" {
		t.Fatalf("parse failed: %v %+v", err, edits)
	}
	if _, err := parseSurgicalEdits("no array here"); err == nil {
		t.Error("expected error when no JSON array present")
	}
	if _, err := parseSurgicalEdits("] ["); err == nil {
		t.Error("expected error when closing bracket precedes opening bracket")
	}
	if _, err := parseSurgicalEdits("[not valid json]"); err == nil {
		t.Error("expected error on malformed json array")
	}
	// Chain-of-thought preamble is stripped.
	if e, err := parseSurgicalEdits("<think>reasoning</think>[]"); err != nil || len(e) != 0 {
		t.Errorf("think-stripped empty array: %v %+v", err, e)
	}
}

func TestApplySurgicalEdits(t *testing.T) {
	src := "The quick brown fox jumps over the lazy dog."
	out, err := applySurgicalEdits(src, []surgicalEdit{{Find: "quick", Replace: "slow", Reason: "generic"}})
	if err != nil || out != "The slow brown fox jumps over the lazy dog." {
		t.Fatalf("apply failed: %v %q", err, out)
	}
	// Unsupported reason.
	if _, err := applySurgicalEdits(src, []surgicalEdit{{Find: "fox", Replace: "cat", Reason: "bogus"}}); err == nil {
		t.Error("expected error for unsupported reason")
	}
	// Non-unique find.
	if _, err := applySurgicalEdits("a a a", []surgicalEdit{{Find: "a", Replace: "b", Reason: "generic"}}); err == nil {
		t.Error("expected error for non-unique find")
	}
	// Overlapping edits.
	if _, err := applySurgicalEdits("abcdef", []surgicalEdit{
		{Find: "abc", Replace: "x", Reason: "generic"},
		{Find: "bcd", Replace: "y", Reason: "generic"},
	}); err == nil {
		t.Error("expected error for overlapping edits")
	}
	// Empty find.
	if _, err := applySurgicalEdits(src, []surgicalEdit{{Find: "", Replace: "x", Reason: "generic"}}); err == nil {
		t.Error("expected error for empty find")
	}
}

func TestReviewNoReadableSource(t *testing.T) {
	cfg := testConfig(t)
	draft := writeDraft(t)
	bad := filepath.Join(t.TempDir(), "x.xyz")
	os.WriteFile(bad, []byte("x"), 0o644)
	_, errText, _ := drain(t, cfg, []engine.Engine{&fakeEngine{name: "fake"}}, Job{Sources: []string{bad}, ReviewPath: draft})
	if !strings.Contains(errText, "no readable source") {
		t.Errorf("expected no-readable-source error, got %q", errText)
	}
}

func TestReviewInvalidJSON(t *testing.T) {
	cfg := testConfig(t)
	draft := writeDraft(t)
	eng := &fakeEngine{name: "fake", editResponse: "not a json array at all"}
	_, errText, _ := drain(t, cfg, []engine.Engine{eng}, Job{Sources: []string{writeSource(t)}, ReviewPath: draft})
	if !strings.Contains(errText, "valid surgical edits") {
		t.Errorf("expected invalid-edits error, got %q", errText)
	}
}

func TestReviewBreaksRules(t *testing.T) {
	cfg := testConfig(t)
	draft := writeDraft(t)
	// Replacing the H1 with non-heading text makes the enhanced draft fail the
	// house rules, so it is rejected rather than saved.
	eng := &fakeEngine{name: "fake", editResponse: `[{"find":"# The Result That Holds","replace":"Not a heading anymore","reason":"factual correction"}]`}
	_, errText, _ := drain(t, cfg, []engine.Engine{eng}, Job{Sources: []string{writeSource(t)}, ReviewPath: draft})
	if !strings.Contains(errText, "broke the rules") {
		t.Errorf("expected rule-break rejection, got %q", errText)
	}
}

func TestReviewExtractionFails(t *testing.T) {
	cfg := testConfig(t)
	draft := writeDraft(t)
	eng := &fakeEngine{name: "fake", failAll: errTest}
	_, errText, _ := drain(t, cfg, []engine.Engine{eng}, Job{Sources: []string{writeSource(t)}, ReviewPath: draft})
	if !strings.Contains(errText, "claim extraction failed") {
		t.Errorf("expected extraction failure in review, got %q", errText)
	}
}

func TestReviewEditGenerationFails(t *testing.T) {
	cfg := testConfig(t)
	draft := writeDraft(t)
	eng := &fakeEngine{name: "fake", failEdit: true}
	_, errText, _ := drain(t, cfg, []engine.Engine{eng}, Job{Sources: []string{writeSource(t)}, ReviewPath: draft})
	if !strings.Contains(errText, "review generation failed") {
		t.Errorf("expected review generation failure, got %q", errText)
	}
}

func TestReviewHonoursCustomStyleAndReportsUsage(t *testing.T) {
	cfg := testConfig(t)
	cfg.Style.BannedWords = []string{"custombanword"}
	draft := writeDraft(t)

	// An edit that introduces a word banned by cfg.Style (but not defaultStyle)
	// must be caught by reviewViolations and rejected.
	badEng := &fakeEngine{
		name:         "fake",
		editResponse: `[{"find":"A single number tells the story.","replace":"A single custombanword tells the story.","reason":"generic"}]`,
	}
	_, errText, _ := drain(t, cfg, []engine.Engine{badEng}, Job{Sources: []string{writeSource(t)}, ReviewPath: draft})
	if !strings.Contains(errText, "broke the rules") || !strings.Contains(errText, "custombanword") {
		t.Errorf("review should enforce custom cfg.Style.BannedWords, got %q", errText)
	}

	// And a successful review must populate DoneEvent.Usage from the runner.
	goodEng := &fakeEngine{name: "fake"}
	done, errText, _ := drain(t, cfg, []engine.Engine{goodEng}, Job{Sources: []string{writeSource(t)}, ReviewPath: draft})
	if errText != "" {
		t.Fatalf("review failed: %s", errText)
	}
	if !done.Usage.Reported || done.Usage.InputTokens == 0 {
		t.Errorf("DoneEvent.Usage should report the review run's token usage, got %+v", done.Usage)
	}
}

// Edits that change length apply as if each saw the original text, and
// edits that touch without overlapping are both applied; every allowed
// reason is accepted.
func TestApplySurgicalEditsInAnyOrder(t *testing.T) {
	out, err := applySurgicalEdits("abcdef", []surgicalEdit{
		{Find: "cd", Replace: "YYY", Reason: "filler"},
		{Find: "ab", Replace: "X", Reason: "generic"},
		{Find: "f", Replace: "", Reason: "weak ending"},
	})
	if err != nil || out != "XYYYe" {
		t.Errorf("out = %q, %v", out, err)
	}
	for _, r := range []string{"banned word", "generic", "repeated opening", "forced choppiness", "weak ending", "filler", "factual correction"} {
		if _, err := applySurgicalEdits("abc", []surgicalEdit{{Find: "b", Replace: "x", Reason: r}}); err != nil {
			t.Errorf("reason %q: %v", r, err)
		}
	}
}
