// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

//go:build darwin || linux

package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"

	"github.com/sebastienrousseau/draft/internal/fsizetest"
)

// Under a file-size limit the open succeeds but a line past the limit is
// not written, which must not pass as a line appended. Go ignores SIGXFSZ, so the write returns
// EFBIG instead of killing the test.
func TestAppendLineReportsAFailedWrite(t *testing.T) {
	path := filepath.Join(t.TempDir(), "timings.tsv")
	var old syscall.Rlimit
	if err := syscall.Getrlimit(syscall.RLIMIT_FSIZE, &old); err != nil {
		t.Fatal(err)
	}
	small := old
	limit := fsizetest.Limit()
	small.Cur = uint64(limit)
	if err := syscall.Setrlimit(syscall.RLIMIT_FSIZE, &small); err != nil {
		t.Fatal(err)
	}
	err := appendLine(path, strings.Repeat("x", int(limit)+64))
	if rerr := syscall.Setrlimit(syscall.RLIMIT_FSIZE, &old); rerr != nil {
		t.Fatal(rerr)
	}
	if !errors.Is(err, syscall.EFBIG) {
		t.Errorf("appendLine = %v, want EFBIG", err)
	}
	if b, _ := os.ReadFile(path); int64(len(b)) > limit {
		t.Errorf("the file grew to %d bytes", len(b))
	}
}
