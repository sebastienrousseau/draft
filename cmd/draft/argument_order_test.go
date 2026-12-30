// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"flag"
	"io"
	"slices"
	"strings"
	"testing"
)

func TestOptionsAndFilesMayComeInAnyOrder(t *testing.T) {
	for line, want := range map[string]string{
		"":                             "",
		"a.pdf":                        "a.pdf",
		"--out d a.pdf":                "a.pdf | d",
		"a.pdf --out d":                "a.pdf | d",
		"a.pdf --out d b.pdf --json":   "a.pdf b.pdf | d json",
		"--json a.pdf -- --out d":      "a.pdf --out d | json",
		"-- -odd.pdf --json":           "-odd.pdf --json",
		"a.pdf - --out=d":              "a.pdf - | d",
		"a.pdf --out d --out e --json": "a.pdf | e json",
	} {
		fs := flag.NewFlagSet("t", flag.ContinueOnError)
		fs.SetOutput(io.Discard)
		out, asJSON := fs.String("out", "", ""), fs.Bool("json", false, "")
		if code, stop := parseFlags(fs, strings.Fields(line)); stop {
			t.Errorf("%q stops with %d", line, code)
		}
		files, opts, _ := strings.Cut(want, " | ")
		wantOut, wantJSON := strings.TrimSpace(strings.TrimSuffix(opts, "json")), strings.HasSuffix(opts, "json")
		if !slices.Equal(fs.Args(), strings.Fields(files)) || *out != wantOut || *asJSON != wantJSON {
			t.Errorf("%q = files %q, out %q, json %v; want %q", line, fs.Args(), *out, *asJSON, want)
		}
	}
}

func TestAWrongOptionAfterAFileIsRefused(t *testing.T) {
	for _, arg := range []string{"--nonsense", "--out"} {
		fs := flag.NewFlagSet("t", flag.ContinueOnError)
		fs.SetOutput(io.Discard)
		fs.String("out", "", "")
		if code, stop := parseFlags(fs, []string{"a.pdf", arg}); code != 2 || !stop {
			t.Errorf("a.pdf %s = %d, %v; want 2, true", arg, code, stop)
		}
	}
	if code, stop := parseFlags(flag.NewFlagSet("t", flag.ContinueOnError), []string{"a.pdf", "-h"}); code != 0 || !stop {
		t.Errorf("a.pdf -h = %d, %v; want 0, true", code, stop)
	}
}
