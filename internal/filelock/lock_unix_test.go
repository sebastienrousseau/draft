// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

//go:build !windows

package filelock

import (
	"errors"
	"path/filepath"
	"syscall"
	"testing"
)

// A folder that cannot be locked, such as some network shares, is reported as
// that and not as a lock someone holds.
func TestAFileSystemWithoutLocks(t *testing.T) {
	defer func(f func(int, int) error) { flock = f }(flock)
	flock = func(int, int) error { return syscall.ENOTSUP }
	if _, err := TryLock(filepath.Join(t.TempDir(), "q.lock")); !errors.Is(err, syscall.ENOTSUP) || errors.Is(err, ErrHeld) {
		t.Errorf("TryLock = %v, want ENOTSUP", err)
	}
}
