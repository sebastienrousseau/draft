// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"fmt"
	"os"
	"path/filepath"
)

type correctionWorkspace struct {
	path, lock string
	keep       bool
}

var correctionTempDir = os.MkdirTemp

func reserveCorrection(set *correctionSet) (*correctionWorkspace, error) {
	lockPath := filepath.Join(filepath.Dir(set.manifestPath), "."+set.stem+".factcheck.lock")
	lock, err := os.OpenFile(lockPath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return nil, fmt.Errorf("cannot reserve the article set for fact-checking: %w", err)
	}
	_ = lock.Close()
	work, err := correctionTempDir(filepath.Dir(set.manifestPath), ".draft-factcheck-*")
	if err != nil {
		_ = os.Remove(lockPath)
		return nil, err
	}
	return &correctionWorkspace{path: work, lock: lockPath}, nil
}

func (w *correctionWorkspace) close() {
	_ = os.Remove(w.lock)
	if !w.keep {
		_ = os.RemoveAll(w.path)
	}
}
