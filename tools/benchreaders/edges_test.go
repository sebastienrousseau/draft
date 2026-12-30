// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/sebastienrousseau/draft/internal/pdf"
)

// main hands os.Args to run and exits with its code. go test makes a test's
// os.Exit(0) panic rather than end the process, which is what lets the
// exit be observed here.
func TestTheBenchmarkExitsWithRunsCode(t *testing.T) {
	if f := flag.Lookup("test.paniconexit0"); f == nil || f.Value.String() != "true" {
		t.Skip("os.Exit(0) would end the test binary: run under go test")
	}
	bench := fakeBench(t)
	origArgs, origStdout := os.Args, os.Stdout
	t.Cleanup(func() { os.Args, os.Stdout = origArgs, origStdout })
	os.Args = []string{"benchreaders", "pick", "-bench", bench, "-n", "2"}
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stdout = w
	var exited any
	func() {
		defer func() { exited = recover() }()
		main()
	}()
	_ = w.Close()
	out, _ := io.ReadAll(r)
	if !strings.Contains(fmt.Sprint(exited), "os.Exit(0)") || strings.Count(string(out), "\n") != 2 {
		t.Errorf("exit %v, stdout %q", exited, out)
	}
}

// A benchmark is categories of PDFs; one with none has nothing to share.
func TestPickNeedsACategory(t *testing.T) {
	bench := t.TempDir()
	if err := writeFile(filepath.Join(bench, "pdfs", "loose.pdf"), "%PDF"); err != nil {
		t.Fatal(err)
	}
	if err := pick(bench, 1, io.Discard); err == nil || !strings.Contains(err.Error(), "no categories under") {
		t.Errorf("pick = %v", err)
	}
}

// A category name that is not a valid pattern is refused, not read as one.
func TestPickRefusesACategoryThatIsAPattern(t *testing.T) {
	bench := t.TempDir()
	if err := os.MkdirAll(filepath.Join(bench, "pdfs", "["), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := pick(bench, 1, io.Discard); !errors.Is(err, filepath.ErrBadPattern) {
		t.Errorf("pick = %v, want ErrBadPattern", err)
	}
}

// A "PDF" that cannot be read has no digest to pin, and stops the pick.
func TestPickStopsAtAnUnreadablePDF(t *testing.T) {
	bench := t.TempDir()
	if err := os.MkdirAll(filepath.Join(bench, "pdfs", "a", "dir.pdf"), 0o750); err != nil {
		t.Fatal(err)
	}
	var out strings.Builder
	if err := pick(bench, 1, &out); err == nil || out.Len() != 0 {
		t.Errorf("pick = %v, wrote %q; want an error and nothing listed", err, out.String())
	}
}

// A line too long to scan is an error, not the end of the list.
func TestReadSubsetReportsAnOverlongLine(t *testing.T) {
	path := filepath.Join(t.TempDir(), "s.txt")
	if err := os.WriteFile(path, []byte(strings.Repeat("0", bufio.MaxScanTokenSize+1)), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := readSubset(path); !errors.Is(err, bufio.ErrTooLong) {
		t.Errorf("readSubset = %v, want bufio.ErrTooLong", err)
	}
}

// subsetOf pins every PDF of bench in a list, as pick would.
func subsetOf(t *testing.T, bench string, pdfs ...string) []entry {
	t.Helper()
	var list []entry
	for _, p := range pdfs {
		sum, err := fileSHA256(filepath.Join(bench, "pdfs", p))
		if err != nil {
			t.Fatal(err)
		}
		list = append(list, entry{sum, p})
	}
	return list
}

// A benchmark directory whose name is not a valid pattern cannot have its
// tests found, and staging says so rather than staging no tests.
func TestStageRefusesABenchThatIsAPattern(t *testing.T) {
	bench := filepath.Join(t.TempDir(), "bench[")
	if err := writeFile(filepath.Join(bench, "pdfs", "a", "one.pdf"), "%PDF"); err != nil {
		t.Fatal(err)
	}
	c := config{bench: bench, out: t.TempDir()}
	if err := stage(c, subsetOf(t, bench, "a/one.pdf")); !errors.Is(err, filepath.ErrBadPattern) {
		t.Errorf("stage = %v, want ErrBadPattern", err)
	}
}

// A test file that cannot be opened, or read, stops staging: a subset
// scored without some of its tests would score higher than it should.
func TestStageStopsAtAnUnreadableTestFile(t *testing.T) {
	bench := fakeBench(t)
	list := subsetOf(t, bench, "a/one.pdf")
	if err := os.Mkdir(filepath.Join(bench, "dir.jsonl"), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := stage(config{bench: bench, out: t.TempDir()}, list); err == nil || !strings.Contains(err.Error(), "dir.jsonl") {
		t.Errorf("stage with a directory of tests = %v", err)
	}
	if runtime.GOOS == "windows" {
		return // a symbolic link needs privileges there
	}
	if err := os.Remove(filepath.Join(bench, "dir.jsonl")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(bench, "absent"), filepath.Join(bench, "dangling.jsonl")); err != nil {
		t.Fatal(err)
	}
	if err := stage(config{bench: bench, out: t.TempDir()}, list); !os.IsNotExist(err) {
		t.Errorf("stage with a dangling test file = %v, want it reported missing", err)
	}
}

// A reading that cannot be written stops the run: recorded nowhere, it
// would be read again on every resume without anyone being told.
func TestReadOneReportsAnUnwritableReading(t *testing.T) {
	out := t.TempDir()
	if err := os.WriteFile(filepath.Join(out, pdf.ReaderPDFToText), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := readOne(context.Background(), out, pdf.ReaderPDFToText, "a/one.pdf", pdf.OCRServer{}); err == nil {
		t.Error("a reading under a file was reported written")
	}
}

func TestCopyFileReportsAMissingSource(t *testing.T) {
	if err := copyFile(filepath.Join(t.TempDir(), "absent"), filepath.Join(t.TempDir(), "dst")); !os.IsNotExist(err) {
		t.Errorf("copyFile = %v, want the source reported missing", err)
	}
}
