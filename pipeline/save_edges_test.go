// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/sebastienrousseau/draft/engine"
)

// An article that passes every rule but cannot be saved fails the run with
// the reason, and reports no finished draft.
func TestARunThatCannotSaveFails(t *testing.T) {
	events := make(chan Event, 4096)
	r := NewRunner(testConfig(t), []engine.Engine{okEngine("fake")}, events)
	dated := r.datedDir()
	if err := os.MkdirAll(dated, 0o755); err != nil {
		t.Fatal(err)
	}
	// A file where the body folder goes stops the set being claimed.
	if err := os.WriteFile(filepath.Join(dated, "source"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	dones, errs, _ := collect(t, r, events, Job{Sources: []string{writeSource(t)}})
	if len(dones) != 0 || len(errs) != 1 {
		t.Fatalf("dones %+v, errs %q", dones, errs)
	}
	if _, err := os.Stat(filepath.Join(dated, "final")); err == nil {
		t.Error("a set was started after the body folder could not be made")
	}
}

// Close skips a kind with no chain rather than dereferencing it.
func TestCloseSkipsAMissingChain(t *testing.T) {
	c := &closingEngine{funcEngine: funcEngine{name: "acp"}}
	r := &Runner{chains: map[engine.Kind]*chainState{
		engine.KindWrite:   nil,
		engine.KindExtract: {engines: []engine.Engine{c}},
	}}
	if err := r.Close(); err != nil || c.closed != 1 {
		t.Errorf("Close = %v, closed %d time(s)", err, c.closed)
	}
}

// A body file left by another run takes its stem even when its frontmatter
// and final files never appeared, and is left as it was.
func TestClaimSetStepsPastAnOrphanBody(t *testing.T) {
	out := t.TempDir()
	orphan := filepath.Join(out, "source", "2026-01-01-title-body.md")
	if err := os.MkdirAll(filepath.Dir(orphan), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(orphan, []byte("another run"), 0o644); err != nil {
		t.Fatal(err)
	}
	set, err := claimSet(out, "2026-01-01-title")
	if err != nil || set.stem != "2026-01-01-title-2" {
		t.Fatalf("claimSet = %+v, %v", set, err)
	}
	if data, _ := os.ReadFile(orphan); string(data) != "another run" {
		t.Errorf("the orphan body was overwritten: %q", data)
	}
}

// When the working directory cannot be found a relative path cannot be made
// absolute, and is returned as given rather than as an error or an empty
// string.
func TestAbsOrKeepsAPathWhenTheWorkingDirectoryIsLost(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("directory permissions do not hide the working directory on Windows")
	}
	if os.Getuid() == 0 {
		t.Skip("root ignores directory permissions")
	}
	cwd := t.TempDir()
	t.Chdir(cwd)
	// Without search permission "." cannot be looked up, so Getwd fails.
	if err := os.Chmod(cwd, 0o000); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(cwd, 0o700) })
	if got := absOr("paper.pdf"); got != "paper.pdf" {
		t.Errorf("absOr = %q", got)
	}
	if abs := filepath.Join(string(filepath.Separator), "a.pdf"); absOr(abs) != abs {
		t.Errorf("an absolute path changed: %q", absOr(abs))
	}
}

// A source that opens but cannot be read, a folder, has no digest.
func TestFileSHA256ReportsAnUnreadableFile(t *testing.T) {
	if sum, err := fileSHA256(t.TempDir()); err == nil || sum != "" {
		t.Errorf("fileSHA256 of a folder = %q, %v", sum, err)
	}
}

// A review that cannot make its output folder stops before any model call
// and leaves the draft as it was.
func TestAReviewThatCannotMakeItsFolderFails(t *testing.T) {
	cfg := testConfig(t)
	blocker := filepath.Join(t.TempDir(), "not-a-dir")
	if err := os.WriteFile(blocker, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	cfg.DraftsDir = blocker
	draft := writeDraft(t)
	eng := &fakeEngine{name: "fake"}
	done, errText, _ := drain(t, cfg, []engine.Engine{eng}, Job{Sources: []string{writeSource(t)}, ReviewPath: draft})
	if errText == "" || done.OutputPath != "" || eng.extractCalls != 0 || eng.lastEditPrompt != "" {
		t.Errorf("error %q, done %+v, %d extraction(s)", errText, done, eng.extractCalls)
	}
	if data, _ := os.ReadFile(draft); string(data) != validArticle(".") {
		t.Error("the draft changed")
	}
}

// A reviewed file that names itself part of a set but cannot be resynced as
// one is reported: the edit is on disk, its siblings are not in step.
func TestAReviewWhoseSetCannotResyncFails(t *testing.T) {
	draft := filepath.Join(t.TempDir(), "2026-01-15-reviewed-frontmatter.yaml")
	if err := os.WriteFile(draft, []byte(validArticle(".")), 0o644); err != nil {
		t.Fatal(err)
	}
	done, errText, _ := drain(t, testConfig(t), []engine.Engine{&fakeEngine{name: "fake"}}, Job{Sources: []string{writeSource(t)}, ReviewPath: draft})
	if !strings.Contains(errText, "draft enhanced but its generated set failed to resync") || done.OutputPath != "" {
		t.Errorf("error %q, done %+v", errText, done)
	}
}

// What the grounding check only warns about is still passed on after a
// review, so a softened claim the edit left standing is not missed.
func TestAReviewPassesOnGroundingWarnings(t *testing.T) {
	draft := filepath.Join(t.TempDir(), "draft.md")
	article := validArticle(" The work proves the system reached the score on the test set.")
	if err := os.WriteFile(draft, []byte(article), 0o644); err != nil {
		t.Fatal(err)
	}
	hedged := strings.Replace(extractionResponse, "STRENGTH: demonstrated", "STRENGTH: hedged", 1)
	eng := &fakeEngine{name: "fake", extractResponse: hedged}
	_, errText, logs := drain(t, testConfig(t), []engine.Engine{eng}, Job{Sources: []string{writeSource(t)}, ReviewPath: draft})
	if errText != "" {
		t.Fatalf("review failed: %s", errText)
	}
	if !hasLog(logs, "review: possible hedge upgrade") {
		t.Errorf("logs %q", logs)
	}
}
