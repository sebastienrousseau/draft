// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func correctionPublication(t *testing.T) (string, string, map[string][]byte, map[string]correctionFile) {
	t.Helper()
	dir := t.TempDir()
	old, added := filepath.Join(dir, "body.md"), filepath.Join(dir, "log.json")
	if err := os.WriteFile(old, []byte("original"), 0640); err != nil {
		t.Fatal(err)
	}
	initial, err := captureCorrectionFiles([]string{old, added})
	if err != nil {
		t.Fatal(err)
	}
	return old, added, map[string][]byte{old: []byte("corrected"), added: []byte("log")}, initial
}

func TestCorrectionSnapshotAcceptsExactBudgetAndMissingFiles(t *testing.T) {
	old, added, _, _ := correctionPublication(t)
	original := correctionSnapshotLimit
	t.Cleanup(func() { correctionSnapshotLimit = original })
	correctionSnapshotLimit = int64(len("original"))
	files, err := captureCorrectionFiles([]string{old, added})
	if err != nil || string(files[old].data) != "original" || files[added].exists {
		t.Fatalf("exact snapshot budget refused: %+v, %v", files, err)
	}
	writeFile(t, added, "x")
	if _, err := captureCorrectionFiles([]string{old, added}); err == nil {
		t.Fatal("one byte over the combined snapshot budget accepted")
	}
}

func TestCorrectionRollbackNeedsNoWriteForAnUnchangedFile(t *testing.T) {
	old, _, files, initial := correctionPublication(t)
	original := restoreCorrectionFile
	t.Cleanup(func() { restoreCorrectionFile = original })
	restoreCorrectionFile = func(string, []byte, os.FileMode) error {
		return errors.New("restoration storage unavailable")
	}
	if err := rollbackCorrection(old, files[old], initial[old]); err != nil {
		t.Fatalf("unchanged original needed a second write: %v", err)
	}
	got, err := os.ReadFile(old)
	if err != nil || string(got) != "original" {
		t.Fatalf("unchanged original lost: %q, %v", got, err)
	}
}

func TestCorrectionPublicationRestoresOriginalsAfterPartialFailure(t *testing.T) {
	old, added, files, initial := correctionPublication(t)
	original := writeCorrectionSet
	t.Cleanup(func() { writeCorrectionSet = original })
	writeCorrectionSet = func(map[string][]byte, os.FileMode) error {
		if err := original(map[string][]byte{old: files[old], added: files[added]}, 0600); err != nil {
			return err
		}
		return errors.New("publication failed")
	}
	err := publishCorrectionSet(files, initial, filepath.Dir(old))
	got, readErr := os.ReadFile(old)
	info, statErr := os.Stat(old)
	if err == nil || readErr != nil || statErr != nil || string(got) != "original" || info.Mode().Perm() != initial[old].mode {
		t.Fatalf("original was not restored: %q %v %v %v", got, err, readErr, statErr)
	}
	if _, err := os.Stat(added); !os.IsNotExist(err) {
		t.Fatal("failed publication left a new file")
	}
}

func TestCorrectionPublicationPreservesConcurrentEdits(t *testing.T) {
	old, added, files, initial := correctionPublication(t)
	if err := os.WriteFile(old, []byte("editor changes"), 0640); err != nil {
		t.Fatal(err)
	}
	if err := publishCorrectionSet(files, initial, filepath.Dir(old)); err == nil {
		t.Fatal("concurrent edit overwritten")
	}
	got, err := os.ReadFile(old)
	if err != nil || string(got) != "editor changes" {
		t.Fatal("editor changes lost")
	}
	if _, err := os.Stat(added); !os.IsNotExist(err) {
		t.Fatal("concurrent-edit refusal published a log")
	}
}

func TestCorrectionPublicationKeepsBackupsIfRollbackFails(t *testing.T) {
	old, _, files, initial := correctionPublication(t)
	originalWrite, originalRestore := writeCorrectionSet, restoreCorrectionFile
	t.Cleanup(func() { writeCorrectionSet, restoreCorrectionFile = originalWrite, originalRestore })
	writeCorrectionSet = func(map[string][]byte, os.FileMode) error {
		if err := originalWrite(map[string][]byte{old: files[old]}, 0600); err != nil {
			return err
		}
		return errors.New("partial write")
	}
	restoreCorrectionFile = func(string, []byte, os.FileMode) error { return errors.New("restore failed") }
	if err := publishCorrectionSet(files, initial, filepath.Dir(old)); err == nil || !strings.Contains(err.Error(), "recover") {
		t.Fatalf("missing recovery path: %v", err)
	}
	dirs, err := filepath.Glob(filepath.Join(filepath.Dir(old), ".draft-recovery-*"))
	if err != nil || len(dirs) != 1 {
		t.Fatalf("backup lost: %v %v", dirs, err)
	}
	entries, err := os.ReadDir(dirs[0])
	if err != nil || len(entries) < 2 {
		t.Fatal("recovery directory has no original and index")
	}
}
