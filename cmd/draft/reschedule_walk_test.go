// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"context"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/sebastienrousseau/draft/config"
	"github.com/sebastienrousseau/draft/engine"
	"github.com/sebastienrousseau/draft/pipeline"
	"github.com/sebastienrousseau/draft/provenance"
)

func makeRealSet(t *testing.T, draftsDir, dateStr string) string {
	t.Helper()
	cfg, src := tmpSource(t, "paper.txt")
	cfg.DraftsDir = draftsDir
	cfg.KeepArtifacts = true
	runner := pipeline.NewRunner(cfg, []engine.Engine{stubEngine{}}, nil)
	var out strings.Builder
	if failures := runHeadless(context.Background(), cfg, runner, []pipeline.Job{{Sources: []string{src}}}, &out, io.Discard); failures != 0 {
		t.Fatalf("failed to generate test set")
	}
	created := strings.TrimSpace(out.String())
	if dateStr == "" {
		return created
	}
	var rOut, rErr strings.Builder
	if code := run([]string{"reschedule", created, "--to", dateStr}, &rOut, &rErr); code != 0 {
		t.Fatalf("seed reschedule to %s failed (%d): %s", dateStr, code, rErr.String())
	}
	return strings.TrimSpace(rOut.String())
}

func TestRescheduleRewritesEveryDateFieldAndVerifies(t *testing.T) {
	root := t.TempDir()
	drafts := filepath.Join(root, "drafts")
	set1 := makeRealSet(t, drafts, "2026-08-10")

	// Verify the rescheduled set passes `draft --verify`.
	var vOut, vErr strings.Builder
	if code := run([]string{"--verify", set1}, &vOut, &vErr); code != 0 {
		t.Fatalf("rescheduled set failed --verify (%d): %s\n%s", code, vOut.String(), vErr.String())
	}
	// Every date field in the rescheduled final file reflects 2026-08-10 / August 10, 2026 / 10 Aug 2026.
	content, err := os.ReadFile(set1)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"2026-08-10", "August 10, 2026", "10 Aug 2026"} {
		if !strings.Contains(string(content), want) {
			t.Errorf("rescheduled final missing %q:\n%s", want, content)
		}
	}

	// Rescheduling by day-directory path also works (`--to` before positional arg).
	var rOut, rErr strings.Builder
	if code := run([]string{"reschedule", "--to", "2026-08-12", filepath.Join(drafts, "2026-08-10")}, &rOut, &rErr); code != 0 {
		t.Fatalf("reschedule day folder failed (%d): %s", code, rErr.String())
	}
}

func TestRescheduleRefusesOccupiedDayAndBadInputs(t *testing.T) {
	root := t.TempDir()
	drafts := filepath.Join(root, "drafts")
	set1 := makeRealSet(t, drafts, "2026-09-01")
	_ = makeRealSet(t, drafts, "2026-09-02")

	var out, errb strings.Builder
	// Occupied target day refused; original set1 stays intact.
	if code := run([]string{"reschedule", set1, "--to", "2026-09-02"}, &out, &errb); code == 0 || !strings.Contains(errb.String(), "occupied") {
		t.Fatalf("expected occupied error, got code=%d err=%s", code, errb.String())
	}
	// Same day refused.
	errb.Reset()
	if code := run([]string{"reschedule", set1, "--to", "2026-09-01"}, &out, &errb); code == 0 {
		t.Error("expected same-day error")
	}
	// Usage / invalid date / missing set errors.
	for _, argv := range [][]string{
		{"reschedule"},
		{"reschedule", "--help"},
		{"reschedule", "--bad-flag"},
		{"reschedule", set1, "--to", "not-a-date"},
		{"reschedule", filepath.Join(root, "missing-final.md"), "--to", "2026-09-10"},
		{"reschedule", root, "--to", "2026-09-10"},
	} {
		_ = run(argv, &out, &errb)
	}
	// Undated stem fallback in splitDatedStem, and undated day folder error in planReschedule.
	if _, slug, err := splitDatedStem("plain-slug", "2026-09-01"); err != nil || slug != "plain-slug" {
		t.Errorf("splitDatedStem fallback = %q, %v", slug, err)
	}
	if _, _, err := splitDatedStem("plain-slug", "not-a-date"); err == nil {
		t.Error("expected splitDatedStem error when neither stem nor folder carries date")
	}
	undatedBody := filepath.Join(root, "undated", "source", "plain-body.md")
	_ = os.MkdirAll(filepath.Dir(undatedBody), 0o755)
	_ = os.WriteFile(undatedBody, []byte("# T\n\nBody.\n"), 0o644)
	if _, err := planReschedule(undatedBody, parseTestDate("2026-09-20")); err == nil {
		t.Error("expected planReschedule error on undated folder and stem")
	}
	if _, err := planReschedule("not-a-set.txt", parseTestDate("2026-09-20")); err == nil {
		t.Error("expected locateSet error on non-set filename")
	}
	// Empty target directory is allowed; regular file at target day fails ensureUnoccupiedDay.
	emptyDay := filepath.Join(drafts, "2026-09-18")
	_ = os.MkdirAll(emptyDay, 0o755)
	if err := ensureUnoccupiedDay(emptyDay); err != nil {
		t.Errorf("empty target day should be allowed: %v", err)
	}
	fileDay := filepath.Join(drafts, "2026-09-19")
	_ = os.WriteFile(fileDay, []byte("blocker"), 0o644)
	if err := ensureUnoccupiedDay(fileDay); err == nil {
		t.Error("expected error when target day is a regular file")
	}
	// Read-only drafts root fails MkdirTemp in rescheduleSet.
	roRoot := filepath.Join(root, "ro-drafts")
	roSet := makeRealSet(t, roRoot, "2026-09-05")
	_ = os.Chmod(roRoot, 0o500)
	if _, err := rescheduleSet(roSet, parseTestDate("2026-09-06")); err == nil {
		t.Error("expected MkdirTemp error on read-only drafts root")
	}
	_ = os.Chmod(roRoot, 0o755)

	// Missing frontmatter or body in stageRescheduledSet returns an error.
	brokenSet := makeRealSet(t, drafts, "2026-09-07")
	brokenStem := strings.TrimSuffix(filepath.Base(brokenSet), "-final.md")
	_ = os.Remove(filepath.Join(drafts, "2026-09-07", "yaml", brokenStem+"-frontmatter.yaml"))
	if _, err := rescheduleSet(brokenSet, parseTestDate("2026-09-08")); err == nil {
		t.Error("expected error when frontmatter file is missing")
	}
	_ = os.Remove(filepath.Join(drafts, "2026-09-07", "source", brokenStem+"-body.md"))
	if _, err := rescheduleSet(brokenSet, parseTestDate("2026-09-08")); err == nil {
		t.Error("expected error when body file is missing")
	}
	// collectSiblingFiles handles missing directory and unreadable file gracefully.
	collectSiblingFiles(reschedulePlan{oldDay: filepath.Join(root, "no-such-day")}, root, "provenance", map[string][]byte{})
	unreadableDir := filepath.Join(root, "unreadable-day", "provenance")
	_ = os.MkdirAll(unreadableDir, 0o755)
	unreadableFile := filepath.Join(unreadableDir, "bad.json")
	_ = os.WriteFile(unreadableFile, []byte("{}"), 0o000)
	t.Cleanup(func() { _ = os.Chmod(unreadableFile, 0o600) })
	collectSiblingFiles(reschedulePlan{oldDay: filepath.Join(root, "unreadable-day")}, root, "provenance", map[string][]byte{})

	// Pre-commit verification failure leaves original set untouched when body was tampered with.
	bodyPath := filepath.Join(drafts, "2026-09-01", "source", strings.TrimSuffix(filepath.Base(set1), "-final.md")+"-body.md")
	_ = os.WriteFile(bodyPath, []byte("# Tampered\n\nTampered body.\n"), 0o644)
	errb.Reset()
	if code := run([]string{"reschedule", set1, "--to", "2026-09-15"}, &out, &errb); code == 0 || !strings.Contains(errb.String(), "failed provenance verification") {
		t.Errorf("expected tampered set to fail pre-commit verify, got %d: %s", code, errb.String())
	}
}

func TestVerifyDirSummaryVerboseJSONAndAttestDir(t *testing.T) {
	root := t.TempDir()
	drafts := filepath.Join(root, "drafts")
	set1 := makeRealSet(t, drafts, "2026-10-01")
	set2 := makeRealSet(t, drafts, "2026-10-02")
	_ = set1

	var out, errb strings.Builder
	// Summary pass across folder.
	if code := run([]string{"--verify", drafts}, &out, &errb); code != 0 || !strings.Contains(out.String(), "verified 2/2 set(s)") {
		t.Fatalf("verify dir summary (%d):\n%s\n%s", code, out.String(), errb.String())
	}
	// Verbose pass across folder (-v).
	out.Reset()
	if code := run([]string{"--verify", drafts, "-v"}, &out, &errb); code != 0 || !strings.Contains(out.String(), "PROVENANCE") {
		t.Fatalf("verify dir -v (%d):\n%s", code, out.String())
	}
	// JSON pass across folder.
	out.Reset()
	if code := run([]string{"--verify", drafts, "--json"}, &out, &errb); code != 0 {
		t.Fatalf("verify dir --json (%d): %s", code, errb.String())
	}
	var recs []provenance.VerificationRecord
	if err := json.Unmarshal([]byte(out.String()), &recs); err != nil || len(recs) != 2 {
		t.Fatalf("verify dir --json records = %d, %v", len(recs), err)
	}

	// Tamper with set2 body -> folder verify fails (both summary and JSON)!
	body2 := filepath.Join(drafts, "2026-10-02", "source", strings.TrimSuffix(filepath.Base(set2), "-final.md")+"-body.md")
	_ = os.WriteFile(body2, []byte("# Edited\n\nReviewer edited this body.\n"), 0o644)
	out.Reset()
	if code := run([]string{"--verify", drafts}, &out, &errb); code != 1 || !strings.Contains(out.String(), "FAIL") {
		t.Fatalf("expected verify dir failure after edit, got %d:\n%s", code, out.String())
	}
	out.Reset()
	if code := run([]string{"--verify", drafts, "--json"}, &out, &errb); code != 1 {
		t.Fatalf("expected verify dir --json failure after edit, got %d", code)
	}

	// Attest the whole directory (`--attest DIR --reviewed-by Ada`) -> both sets verify again!
	out.Reset()
	errb.Reset()
	if code := run([]string{"--attest", drafts, "--reviewed-by", "Ada Lovelace"}, &out, &errb); code != 0 {
		t.Fatalf("attest dir failed (%d): %s", code, errb.String())
	}
	out.Reset()
	if code := run([]string{"--verify", drafts}, &out, &errb); code != 0 || !strings.Contains(out.String(), "verified 2/2 set(s)") {
		t.Fatalf("verify dir after attest failed (%d):\n%s", code, out.String())
	}

	// Empty directory fails cleanly on both --verify and --attest.
	empty := filepath.Join(root, "empty")
	_ = os.MkdirAll(empty, 0o755)
	if code := run([]string{"--verify", empty}, &out, &errb); code != 1 {
		t.Errorf("empty verify dir code = %d, want 1", code)
	}
	if code := run([]string{"--attest", empty, "--reviewed-by", "Ada"}, &out, &errb); code != 1 {
		t.Errorf("empty attest dir code = %d, want 1", code)
	}
	// Frontmatter CLI with --frontmatter-profile and --refresh-curated.
	out.Reset()
	if code := run([]string{"--frontmatter", body2, "--frontmatter-profile", "hugo", "--refresh-curated"}, &out, &errb); code != 0 {
		t.Errorf("frontmatter CLI hugo+refresh failed (%d): %s", code, errb.String())
	}
	if code := run([]string{"--frontmatter", body2, "--frontmatter-profile", "bogus"}, &out, &errb); code != 2 {
		t.Errorf("frontmatter CLI bogus profile code = %d, want 2", code)
	}
	if code := run([]string{"--frontmatter-profile", "bogus", "paper.pdf"}, &out, &errb); code != 2 {
		t.Errorf("checkConfig bogus frontmatter profile code = %d, want 2", code)
	}
	if code := run([]string{"--entailment", "bogus", "paper.pdf"}, &out, &errb); code != 2 {
		t.Errorf("checkConfig bogus entailment code = %d, want 2", code)
	}
	// Removing final.md exercises discoverSets falling back to source/*-body.md, and removing body.md exercises evaluateSetRecord loadSet failure.
	_ = os.Remove(set2)
	_ = os.Remove(body2)
	out.Reset()
	if code := run([]string{"--verify", drafts}, &out, &errb); code != 1 || !strings.Contains(out.String(), "cannot read the article body") {
		t.Errorf("expected loadSet error in verify dir summary, got code=%d:\n%s", code, out.String())
	}
	_ = config.Config{}
}

func parseTestDate(s string) time.Time {
	d, _ := time.Parse("2006-01-02", s)
	return d
}
