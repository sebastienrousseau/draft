// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

//go:build darwin || linux

package check

import (
	"bytes"
	"context"
	"errors"
	"syscall"
	"testing"

	"github.com/sebastienrousseau/draft/internal/fsizetest"
)

// A body the disk will not take (here, past a file-size limit) is an error,
// not a truncated PDF handed to the reader. Go ignores SIGXFSZ, so the write
// returns EFBIG instead of killing the test.
func TestReadPDFFailsWhenTheBodyCannotBeWritten(t *testing.T) {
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
	called := false
	_, err := ReadPDF(context.Background(), append([]byte("%PDF-1.4 "), bytes.Repeat([]byte("x"), int(limit)+4096)...), func(context.Context, string) (string, error) {
		called = true
		return "", nil
	})
	if rerr := syscall.Setrlimit(syscall.RLIMIT_FSIZE, &old); rerr != nil {
		t.Fatal(rerr)
	}
	if !errors.Is(err, syscall.EFBIG) || called {
		t.Errorf("err = %v, reader called = %v", err, called)
	}
}
