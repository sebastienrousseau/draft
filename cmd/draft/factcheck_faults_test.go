// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sebastienrousseau/draft/config"
	"github.com/sebastienrousseau/draft/internal/c2pa/c2patest"
	"github.com/sebastienrousseau/draft/pipeline"
)

type correctionBadOutput struct{}

func (correctionBadOutput) Write([]byte) (int, error) { return 0, errors.New("stdout failed") }

func TestFactcheckArgumentAndConfigurationErrors(t *testing.T) {
	var out bytes.Buffer
	for _, args := range [][]string{{"factcheck"}, {"factcheck", "--unknown"}, {"factcheck", "x", "y"}, {"factcheck", "not-a-set.txt"}} {
		if code := run(args, &out, &out); code == 0 {
			t.Fatalf("invalid args accepted: %v", args)
		}
	}
	article, _ := factcheckFixture(t, correctionAnswer)
	t.Setenv("DRAFT_ENGINE", "unknown-provider")
	if code := run([]string{"factcheck", article}, &out, &out); code != 2 {
		t.Fatalf("bad configuration: %d %s", code, out.String())
	}
	t.Setenv("DRAFT_ENGINE", "claude")
	t.Setenv("PATH", t.TempDir())
	if code := run([]string{"factcheck", article}, &out, &out); code != 2 {
		t.Fatalf("unavailable provider: %d %s", code, out.String())
	}
}

func TestFactcheckReportsOutputFailureWithoutDestroyingPublishedEvidence(t *testing.T) {
	article, _ := factcheckFixture(t, correctionAnswer)
	var stderr bytes.Buffer
	if code := run([]string{"factcheck", article}, correctionBadOutput{}, &stderr); code != 1 || !strings.Contains(stderr.String(), "completed") {
		t.Fatalf("output error lost: %d %s", code, stderr.String())
	}
	var stdout bytes.Buffer
	if code := run([]string{"--json", "--verify", article}, &stdout, &stderr); code != 0 {
		t.Fatal("stdout failure destroyed the valid set")
	}
}

func TestCorrectionWorkspaceFailureReleasesItsLock(t *testing.T) {
	article, _ := factcheckFixture(t, correctionAnswer)
	set, err := loadCorrectionSet(article)
	if err != nil {
		t.Fatal(err)
	}
	original := correctionTempDir
	t.Cleanup(func() { correctionTempDir = original })
	correctionTempDir = func(string, string) (string, error) { return "", errors.New("disk full") }
	if _, err := reserveCorrection(set); err == nil {
		t.Fatal("workspace failure ignored")
	}
	correctionTempDir = original
	w, err := reserveCorrection(set)
	if err != nil {
		t.Fatalf("failed workspace left a stale lock: %v", err)
	}
	defer w.close()
	if _, err := reserveCorrection(set); err == nil {
		t.Fatal("simultaneous fact-check acquired the same lock")
	}
}

func TestCorrectionCaptureAndBackupFailuresNeverPublish(t *testing.T) {
	old, _, files, initial := correctionPublication(t)
	for _, path := range []string{filepath.Dir(old), filepath.Join(filepath.Dir(old), strings.Repeat("a", 300))} {
		if _, err := captureCorrectionFile(path); err == nil {
			t.Fatalf("unreadable input accepted: %s", path)
		}
		if _, err := captureCorrectionFiles([]string{path}); err == nil {
			t.Fatal("capture failure ignored")
		}
		if err := unchangedCorrections(map[string]correctionFile{path: {}}); err == nil {
			t.Fatal("capture failure hidden by guard")
		}
	}
	if err := publishCorrectionSet(files, initial, filepath.Join(t.TempDir(), "absent")); err == nil {
		t.Fatal("backup directory failure ignored")
	}
	original := writeCorrectionBackup
	t.Cleanup(func() { writeCorrectionBackup = original })
	for _, failIndex := range []bool{false, true} {
		writeCorrectionBackup = func(path string, data []byte, mode os.FileMode) error {
			if !failIndex || filepath.Base(path) == "index.json" {
				return errors.New("backup write failed")
			}
			return original(path, data, mode)
		}
		if err := publishCorrectionSet(files, initial, filepath.Dir(old)); err == nil {
			t.Fatal("backup failure published changes")
		}
		got, err := os.ReadFile(old)
		if err != nil || string(got) != "original" {
			t.Fatal("backup failure touched original")
		}
	}
}

func TestCorrectionBackupSnapshotIsBoundedAndGuarded(t *testing.T) {
	old, added, files, initial := correctionPublication(t)
	limit := correctionSnapshotLimit
	t.Cleanup(func() { correctionSnapshotLimit = limit })
	correctionSnapshotLimit = 8
	writeFile(t, added, "another")
	if _, err := captureCorrectionFiles([]string{old, added}); err == nil {
		t.Fatal("total snapshot budget ignored")
	}
	correctionSnapshotLimit = limit
	if err := os.Remove(added); err != nil {
		t.Fatal(err)
	}
	original := writeCorrectionBackup
	t.Cleanup(func() { writeCorrectionBackup = original })
	writeCorrectionBackup = func(path string, data []byte, mode os.FileMode) error {
		err := original(path, data, mode)
		if filepath.Base(path) == "index.json" {
			writeFile(t, old, "new editor changes")
		}
		return err
	}
	if err := publishCorrectionSet(files, initial, filepath.Dir(old)); err == nil {
		t.Fatal("changes during backup were overwritten")
	}
	got, err := os.ReadFile(old)
	if err != nil || string(got) != "new editor changes" {
		t.Fatal("backup race erased editor changes")
	}
}

func TestCorrectionRollbackPreservesLaterEditorChanges(t *testing.T) {
	old, _, files, initial := correctionPublication(t)
	writeFile(t, old, "newer editor changes")
	if err := rollbackCorrections(files, initial); err == nil {
		t.Fatal("rollback overwrote unrelated changes")
	}
	got, err := os.ReadFile(old)
	if err != nil || string(got) != "newer editor changes" {
		t.Fatal("editor changes lost")
	}
	bad := filepath.Join(filepath.Dir(old), strings.Repeat("x", 300))
	if err := rollbackCorrection(bad, nil, correctionFile{}); err == nil {
		t.Fatal("rollback read failure ignored")
	}
	pub, restore := errors.New("publish"), errors.New("restore")
	err = &correctionRecoveryError{publish: pub, rollback: restore, dir: t.TempDir()}
	if !correctionRecoveryRequired(err) || !errors.Is(err, pub) || !errors.Is(err, restore) || correctionRecoveryRequired(nil) {
		t.Fatal("recovery lost typed causes")
	}
}

func TestFactcheckPublicationErrorAndCancellationLeaveTheSetUntouched(t *testing.T) {
	article, _ := factcheckFixture(t, correctionAnswer)
	set, err := loadCorrectionSet(article)
	if err != nil {
		t.Fatal(err)
	}
	work, err := os.MkdirTemp(filepath.Dir(set.manifestPath), ".draft-factcheck-*")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.RemoveAll(work) }()
	p := pipeline.FactcheckResult{Body: "The score was 0.82.\n"}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := set.publish(ctx, config.Config{}, work, p, nil); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancellation ignored: %v", err)
	}
	original := writeCorrectionSet
	t.Cleanup(func() { writeCorrectionSet = original })
	writeCorrectionSet = func(map[string][]byte, os.FileMode) error { return errors.New("publish failed") }
	if _, err := set.publish(context.Background(), config.Config{}, work, p, nil); err == nil {
		t.Fatal("publish error ignored")
	}
	// The guard checks files actually published as well as unchanged inputs.
	got, err := os.ReadFile(set.bodyPath)
	if err != nil || string(got) != set.body {
		t.Fatal("failed publication changed article")
	}
}

func TestFactcheckWithRealC2PACredential(t *testing.T) {
	if !c2paAvailable() {
		t.Skip("c2patool not installed")
	}
	article, _ := factcheckFixture(t, correctionAnswer)
	cert, key := c2patest.MustChain(t.TempDir())
	t.Setenv("DRAFT_C2PA_CERT", cert)
	t.Setenv("DRAFT_C2PA_KEY", key)
	var stdout, stderr bytes.Buffer
	if code := run([]string{"factcheck", article}, &stdout, &stderr); code != 0 {
		t.Fatalf("native signing: %d %s", code, stderr.String())
	}
	stdout.Reset()
	if code := run([]string{"--json", "--verify", article}, &stdout, &stderr); code != 0 {
		t.Fatalf("native signature verification: %d %s %s", code, stdout.String(), stderr.String())
	}
}
