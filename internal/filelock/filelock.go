// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

// Package filelock keeps two draft processes from changing one file at once.
//
// The operating system holds the lock and lets go of it when the process ends,
// however it ends, so a crash leaves nothing to clean up. The lock file itself
// stays: removing it would let two processes hold locks on two files of the
// same name.
package filelock

import (
	"errors"
	"fmt"
	"os"
	"time"
)

// ErrHeld is returned when another process, or another caller in this one,
// has the lock.
var ErrHeld = errors.New("held by another process")

// retryEvery is how often Lock asks again.
const retryEvery = 10 * time.Millisecond

// TryLock takes the lock at path, or returns ErrHeld at once.
func TryLock(path string) (unlock func(), err error) {
	f, err := openLocked(path)
	if err != nil {
		return nil, err
	}
	return func() { _ = f.Close() }, nil
}

// Lock takes the lock at path, waiting up to wait for its holder.
func Lock(path string, wait time.Duration) (unlock func(), err error) {
	for deadline := time.Now().Add(wait); ; time.Sleep(retryEvery) {
		unlock, err = TryLock(path)
		if !errors.Is(err, ErrHeld) || time.Now().After(deadline) {
			return unlock, err
		}
	}
}

func lockError(path string, held bool, err error) error {
	if held {
		return fmt.Errorf("%s: %w", path, ErrHeld)
	}
	return &os.PathError{Op: "lock", Path: path, Err: err}
}
