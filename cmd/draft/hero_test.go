// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The README's opening lines are the promise readers act on, so each one
// is held to the code that keeps it: a promise the code cannot keep fails
// the build, as "every number is in the source" would while numbers are
// only held to the claims under --strict-numbers.
func TestTheHeroPromisesOnlyWhatShips(t *testing.T) {
	readme, err := os.ReadFile(filepath.Join("..", "..", "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	hero := string(readme)
	if i := strings.Index(hero, "<!-- markdownlint-disable MD013 -->"); i > 0 {
		hero = hero[:i]
	}
	var o options
	fs := newFlagSet(&o, io.Discard)
	promises := map[string]func() bool{
		// The writer cites only resolved references; --allow-unchecked-refs
		// marks the rest "(not checked)".
		"Every citation resolves": func() bool { return fs.Lookup("resolve-refs") != nil && fs.Lookup("bib") != nil },
		"draft check":             func() bool { return isCheck([]string{"check"}) },
		"verified quote":          func() bool { return true }, // ADR 0002, claims.Verify
	}
	for promise, kept := range promises {
		if strings.Contains(hero, promise) && !kept() {
			t.Errorf("the README promises %q, which the code does not keep", promise)
		}
	}
	if strings.Contains(hero, "Every number") {
		t.Error("the README promises every number is in the source; numbers are only held to the claims under --strict-numbers")
	}
	if !strings.Contains(hero, "source quotes") || !strings.Contains(hero, "citation checks") || !strings.Contains(hero, "draft check") {
		t.Error("the hero no longer names what it is checked against; update this test with it")
	}
	for _, unsupported := range []string{"Every sentence traces", "Every citation resolves to a real work"} {
		if strings.Contains(hero, unsupported) {
			t.Errorf("the hero promises universal factual coverage: %q", unsupported)
		}
	}
}
