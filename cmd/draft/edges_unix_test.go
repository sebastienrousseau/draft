// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

//go:build unix

package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sebastienrousseau/draft/check"
)

// inUnsearchableDir runs the test from a working directory it may not
// search, the one state in which a relative path has no absolute form: the
// working directory cannot be found. Root searches any directory.
func inUnsearchableDir(t *testing.T) {
	t.Helper()
	if os.Geteuid() == 0 {
		t.Skip("root searches any directory")
	}
	dir := t.TempDir()
	t.Chdir(dir)
	if err := os.Chmod(dir, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0o700) })
}

func TestRelativePathsAreRefusedWhenTheWorkingDirectoryIsLost(t *testing.T) {
	cfg, full := sourceFile(t, "paper.txt")
	inUnsearchableDir(t)
	if jobs, err := buildJobs(cfg, []string{full}, "draft.md"); err == nil || jobs != nil || strings.Contains(err.Error(), "not found") {
		t.Errorf("--review of a relative path: %v, %v", jobs, err)
	}
	if body, manifest, err := locateSet("paper-final.md"); err == nil || body != "" || manifest != "" {
		t.Errorf("locateSet resolved %q, %q, %v", body, manifest, err)
	}
}

// The doctor must find an unwritable drafts directory before a run spends
// ten minutes on a model, not after.
func TestDirWritableRefusesAReadOnlyDirectory(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root writes to any directory")
	}
	dir := t.TempDir()
	if err := os.Chmod(dir, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0o700) })
	if err := dirWritable(dir); err == nil {
		t.Error("dirWritable(read-only) = nil")
	}
}

// A Zotero library resolves references offline. The library is read with
// the sqlite3 tool; a stand-in on PATH answers as it would for one record, so
// the test needs no sqlite3 and no real library.
func TestCheckResolvesAgainstAZoteroLibrary(t *testing.T) {
	path := checkEnv(t, answering{})
	bin, lib := t.TempDir(), t.TempDir()
	script := "#!/bin/sh\nprintf '%s' '[{\"id\":1,\"title\":\"The Book of Routing\",\"date\":\"1999\",\"author\":\"Brown\"}]'\n"
	if err := os.WriteFile(filepath.Join(bin, "sqlite3"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(lib, "zotero.sqlite"), []byte("library"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	var out, errOut bytes.Buffer
	run([]string{"check", "--offline", "--no-support", "--json", "--zotero", lib, path}, &out, &errOut)
	var rep check.Report
	if err := json.Unmarshal(out.Bytes(), &rep); err != nil {
		t.Fatalf("%v\n%s", err, errOut.String())
	}
	if rep.Summary.Resolved != 1 {
		t.Errorf("summary %+v", rep.Summary)
	}
}
