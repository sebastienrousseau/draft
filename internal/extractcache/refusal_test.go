// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package extractcache

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

// A directory the user does not own cannot be made private, so it is not
// used: the cache would otherwise sit wherever its owner lets others read.
func TestOpenRefusesADirectoryItCannotMakePrivate(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX directory modes are not modelled on Windows")
	}
	// As root the chmod would succeed, and change the filesystem root itself.
	if os.Geteuid() == 0 {
		t.Skip("root may change the mode of any directory")
	}
	if c := Open("/"); c != nil {
		t.Errorf("Open(%q) = %+v, want a cache that always misses", "/", c)
	}
}

// A shard that cannot be removed stops Clear with the error, rather than
// reporting a cache cleared that still holds entries.
func TestClearReportsAShardItCannotRemove(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX directory modes are not modelled on Windows")
	}
	if os.Geteuid() == 0 {
		t.Skip("root may remove from a read-only directory")
	}
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "ab"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(dir, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0o700) })
	if err := Clear(dir); err == nil {
		t.Error("Clear() reported success with a shard left behind")
	}
	if _, err := os.Stat(filepath.Join(dir, "ab")); err != nil {
		t.Errorf("the shard went after all: %v", err)
	}
}
