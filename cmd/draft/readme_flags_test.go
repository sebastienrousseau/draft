// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"flag"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// undocumentedFlags parse but stay out of the README's flag table: the
// deprecated alias, which the README covers in its deprecation note instead.
var undocumentedFlags = map[string]bool{"claude-model": true, "v": true}

// The README's flag table is written by hand, and it had drifted: five
// flags the CLI accepts (--reader, --style, --second-gate, --trust-config,
// --man) were missing from it. Read the names from the flag set itself and
// require a row for each, so a new flag cannot ship undocumented.
func TestEveryFlagIsInTheReadmeTable(t *testing.T) {
	readme, err := os.ReadFile(filepath.Join("..", "..", "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	main, _ := splitCheckSection(string(readme))
	rows := readmeFlagRows(main)
	if len(rows) < 20 {
		t.Fatalf("found only %d flag rows in the README; the scan is broken", len(rows))
	}
	var o options
	fs := newFlagSet(&o, io.Discard)
	fs.VisitAll(func(f *flag.Flag) {
		if !undocumentedFlags[f.Name] && !rows[f.Name] {
			t.Errorf("--%s is accepted by the CLI but has no row in the README flag table", f.Name)
		}
	})
	for name := range rows {
		if fs.Lookup(name) == nil {
			t.Errorf("the README flag table documents --%s, which the CLI does not accept", name)
		}
	}
}

// TestEveryCheckFlagIsInTheReadmeTable holds `draft check`'s flags to the
// table in the README's "Checking a manuscript" section the same way.
func TestEveryCheckFlagIsInTheReadmeTable(t *testing.T) {
	readme, err := os.ReadFile(filepath.Join("..", "..", "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	_, section := splitCheckSection(string(readme))
	rows := readmeFlagRows(section)
	var o checkOptions
	fs := newCheckFlagSet(&o, io.Discard)
	fs.VisitAll(func(f *flag.Flag) {
		if !rows[f.Name] {
			t.Errorf("draft check --%s has no row in the README's check flag table", f.Name)
		}
	})
	for name := range rows {
		if fs.Lookup(name) == nil {
			t.Errorf("the README's check flag table documents --%s, which draft check does not accept", name)
		}
	}
	if len(rows) == 0 {
		t.Error("no check flag table found")
	}
}

// checkHeading opens the README section on `draft check`.
const checkHeading = "\n### Checking a manuscript\n"

// splitCheckSection is the README without its `draft check` section, and
// that section, up to the next third-level heading.
func splitCheckSection(readme string) (rest, section string) {
	start := strings.Index(readme, checkHeading)
	if start < 0 {
		return readme, ""
	}
	end := strings.Index(readme[start+len(checkHeading):], "\n### ")
	if end < 0 {
		return readme[:start], readme[start:]
	}
	end += start + len(checkHeading)
	return readme[:start] + readme[end:], readme[start:end]
}

// readmeFlagRows returns the flag names that begin a row of a Markdown table
// in the README: lines of the form "| `--name ...` | description |".
func readmeFlagRows(readme string) map[string]bool {
	re := regexp.MustCompile("(?m)^\\| `--([a-z][a-z-]*)")
	rows := map[string]bool{}
	for _, m := range re.FindAllStringSubmatch(readme, -1) {
		rows[m[1]] = true
	}
	return rows
}
