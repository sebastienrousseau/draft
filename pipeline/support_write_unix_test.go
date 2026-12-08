// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

//go:build linux || darwin

package pipeline

import (
	"context"
	"errors"
	"net/url"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"testing"

	"github.com/sebastienrousseau/draft/internal/fsizetest"
)

// A PDF that cannot be written out in full is not read, and its partial
// copy is not left behind. A disk filling up mid-write is the real case; a
// file-size limit is how a test gets the same refusal from the kernel.
func TestDownloadReportsAPDFItCannotWrite(t *testing.T) {
	read := stubFullText(t, citedFullText)
	tmp := t.TempDir()
	t.Setenv("TMPDIR", tmp)
	r, _, _ := supportRunner(t, checkingConfig(t), "", false)
	limit := fsizetest.Limit()
	r.refClient = pdfClient("%PDF-1.4 " + strings.Repeat("x", int(limit)+8192))
	u, _ := url.Parse("https://example.org/a.pdf")

	// Ignored, SIGXFSZ turns a write past the limit into EFBIG instead of
	// ending the test binary.
	signal.Ignore(syscall.SIGXFSZ)
	defer signal.Reset(syscall.SIGXFSZ)
	var old syscall.Rlimit
	if err := syscall.Getrlimit(syscall.RLIMIT_FSIZE, &old); err != nil {
		t.Fatal(err)
	}
	limited := old
	limited.Cur = uint64(limit)
	if err := syscall.Setrlimit(syscall.RLIMIT_FSIZE, &limited); err != nil {
		t.Fatal(err)
	}
	_, err := r.download(context.Background(), u)
	// Lift the limit before anything else in the process writes a file.
	if rerr := syscall.Setrlimit(syscall.RLIMIT_FSIZE, &old); rerr != nil {
		t.Fatal(rerr)
	}

	if !errors.Is(err, syscall.EFBIG) {
		t.Errorf("download = %v, want the write's failure", err)
	}
	if len(*read) != 0 {
		t.Errorf("the reader was handed %q", *read)
	}
	if left, _ := os.ReadDir(tmp); len(left) != 0 {
		t.Errorf("the partial PDF was left behind: %v", left)
	}
}
