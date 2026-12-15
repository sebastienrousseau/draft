// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"

	"github.com/sebastienrousseau/draft/internal/atomicfile"
)

var writeCorrectionSet = atomicfile.WriteSet
var restoreCorrectionFile = atomicfile.Write
var writeCorrectionBackup = atomicfile.Write
var correctionSnapshotLimit int64 = batchSnapshotLimit

type correctionRecoveryError struct {
	publish, rollback error
	dir               string
}

func (e *correctionRecoveryError) Error() string {
	return fmt.Sprintf("publication failed: %v; rollback failed: %v; recover originals using %s/index.json", e.publish, e.rollback, e.dir)
}

func (e *correctionRecoveryError) Unwrap() error { return errors.Join(e.publish, e.rollback) }

func correctionRecoveryRequired(err error) bool {
	var recovery *correctionRecoveryError
	return errors.As(err, &recovery)
}

type correctionFile struct {
	data   []byte
	mode   os.FileMode
	exists bool
}

type correctionBackup struct {
	Path   string      `json:"path"`
	Backup string      `json:"backup,omitempty"`
	Mode   os.FileMode `json:"mode"`
	Exists bool        `json:"exists"`
}

func captureCorrectionFile(path string) (correctionFile, error) {
	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return correctionFile{}, nil
	}
	if err != nil {
		return correctionFile{}, err
	}
	data, err := batchSource(path, correctionSnapshotLimit)
	if err != nil {
		return correctionFile{}, err
	}
	return correctionFile{data: data, mode: info.Mode().Perm(), exists: true}, nil
}

func captureCorrectionFiles(paths []string) (map[string]correctionFile, error) {
	out := map[string]correctionFile{}
	remaining := correctionSnapshotLimit
	for _, path := range paths {
		file, err := captureCorrectionFile(path)
		if err != nil {
			return nil, err
		}
		remaining -= int64(len(file.data))
		if remaining < 0 {
			return nil, fmt.Errorf("article set exceeds the 64 MiB snapshot budget")
		}
		out[path] = file
	}
	return out, nil
}

func unchangedCorrections(originals map[string]correctionFile) error {
	for path, before := range originals {
		after, err := captureCorrectionFile(path)
		if err != nil {
			return err
		}
		if before.exists != after.exists || before.mode != after.mode || !bytes.Equal(before.data, after.data) {
			return fmt.Errorf("article set changed during fact-check; preserved %s", path)
		}
	}
	return nil
}

// Flushed backups precede publication. A failed rename restores the old set;
// an interrupted process leaves the private index and originals for recovery.
// The final renames cannot be one portable filesystem transaction. Other
// writers must not edit the set during this short publication window.
func publishCorrectionSet(files map[string][]byte, originals map[string]correctionFile, root string) error {
	if err := unchangedCorrections(originals); err != nil {
		return err
	}
	backup, err := backupCorrections(originals, root)
	if err != nil {
		return err
	}
	keep := false
	defer func() {
		if !keep {
			_ = os.RemoveAll(backup)
		}
	}()
	if err := unchangedCorrections(originals); err != nil {
		return err
	}
	if err := writeCorrectionSet(files, 0600); err != nil {
		if rollback := rollbackCorrections(files, originals); rollback != nil {
			keep = true
			return &correctionRecoveryError{publish: err, rollback: rollback, dir: backup}
		}
		return fmt.Errorf("publication failed; originals restored: %w", err)
	}
	return nil
}

func backupCorrections(originals map[string]correctionFile, root string) (dir string, err error) {
	dir, err = correctionTempDir(root, ".draft-recovery-*")
	if err != nil {
		return "", err
	}
	defer func() {
		if err != nil {
			_ = os.RemoveAll(dir)
		}
	}()
	paths := make([]string, 0, len(originals))
	for path := range originals {
		paths = append(paths, path)
	}
	slices.Sort(paths)
	index := make([]correctionBackup, 0, len(paths))
	for i, path := range paths {
		f := originals[path]
		entry := correctionBackup{Path: path, Exists: f.exists, Mode: f.mode}
		if f.exists {
			entry.Backup = fmt.Sprintf("%03d.bak", i)
			if err = writeCorrectionBackup(filepath.Join(dir, entry.Backup), f.data, 0600); err != nil {
				return dir, err
			}
		}
		index = append(index, entry)
	}
	encoded, _ := json.MarshalIndent(index, "", "  ")
	err = writeCorrectionBackup(filepath.Join(dir, "index.json"), encoded, 0600)
	return dir, err
}

func rollbackCorrections(files map[string][]byte, originals map[string]correctionFile) error {
	var problems []error
	for path, proposed := range files {
		if err := rollbackCorrection(path, proposed, originals[path]); err != nil {
			problems = append(problems, err)
		}
	}
	return errors.Join(problems...)
}

func rollbackCorrection(path string, proposed []byte, before correctionFile) error {
	after, err := captureCorrectionFile(path)
	if err != nil {
		return err
	}
	if before.exists == after.exists && before.mode == after.mode && bytes.Equal(before.data, after.data) {
		return nil
	}
	if !after.exists || !bytes.Equal(after.data, proposed) {
		return fmt.Errorf("preserved a concurrent change to %s", path)
	}
	if !before.exists {
		return os.Remove(path)
	}
	return restoreCorrectionFile(path, before.data, before.mode)
}
