// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A forced engine that is not installed is refused before any work, with
// exit 2, instead of a run that quietly comes from Ollama.
func TestForcedMissingEngineExitsTwo(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	src := filepath.Join(t.TempDir(), "paper.md")
	if err := os.WriteFile(src, []byte("# Paper\n\nA sentence.\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	var out, errb bytes.Buffer
	code := run([]string{"--engine", "claude", "--json", src}, &out, &errb)
	if code != 2 {
		t.Fatalf("exit = %d, want 2\nstderr: %s", code, errb.String())
	}
	if !strings.Contains(errb.String(), "claude is not installed") {
		t.Errorf("stderr lacks the reason: %s", errb.String())
	}
}

// --doctor still runs with a forced engine missing: it is how the user finds
// out what is installed.
func TestDoctorRunsWithAForcedMissingEngine(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	var out, errb bytes.Buffer
	run([]string{"--engine", "claude", "--doctor"}, &out, &errb)
	if strings.Contains(errb.String(), "is not installed") {
		t.Errorf("--doctor was refused: %s", errb.String())
	}
}

func TestNoFallbackFlagReachesTheConfig(t *testing.T) {
	var o options
	if err := newFlagSet(&o, io.Discard).Parse([]string{"--no-fallback", "x.md"}); err != nil {
		t.Fatal(err)
	}
	if !o.flags.NoFallback {
		t.Error("--no-fallback did not set NoFallback")
	}
}
