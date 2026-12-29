// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package filelock

import (
	"errors"
	"path/filepath"
	"testing"
	"time"
)

func TestLockIsHeldByOneAtATime(t *testing.T) {
	path := filepath.Join(t.TempDir(), "q.lock")
	unlock, err := TryLock(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := TryLock(path); !errors.Is(err, ErrHeld) {
		t.Errorf("second TryLock = %v, want ErrHeld", err)
	}
	if _, err := Lock(path, 2*retryEvery); !errors.Is(err, ErrHeld) {
		t.Errorf("Lock on a held lock = %v, want ErrHeld once the wait is over", err)
	}
	go func() {
		time.Sleep(3 * retryEvery)
		unlock()
	}()
	again, err := Lock(path, time.Minute)
	if err != nil {
		t.Fatalf("Lock did not wait for the holder: %v", err)
	}
	again()
}

func TestLockReportsAPathItCannotOpen(t *testing.T) {
	if _, err := Lock(filepath.Join(t.TempDir(), "missing", "q.lock"), time.Minute); err == nil || errors.Is(err, ErrHeld) {
		t.Errorf("Lock in a missing folder = %v, want its own error, at once", err)
	}
}
