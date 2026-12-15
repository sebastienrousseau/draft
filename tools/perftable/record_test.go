// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/sebastienrousseau/draft/bench/perf"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func write(t *testing.T, path string, data []byte) {
	t.Helper()
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
}
func fixture(t *testing.T) settings {
	t.Helper()
	dir := t.TempDir()
	o := settings{record: filepath.Join(dir, "incoming.jsonl"), raw: filepath.Join(dir, "raw.jsonl"), report: filepath.Join(dir, "record.json"), readme: filepath.Join(dir, "README.md"), revision: strings.Repeat("a", 40), goVersion: "go1.27.5"}
	var raw strings.Builder
	for _, line := range []string{"goos: darwin\n", "goarch: arm64\n", "cpu: Fixture CPU\n"} {
		fmt.Fprintf(&raw, "{\"Time\":\"2026-12-15T11:00:00Z\",\"Action\":\"output\",\"Package\":\"fixture/claims\",\"Output\":%q}\n", line)
	}
	for i := 0; i < 5; i++ {
		fmt.Fprintln(&raw, `{"Time":"2026-12-15T11:00:01Z","Action":"output","Package":"fixture/claims","Output":"BenchmarkParse-2 100 100 ns/op 32 B/op 2 allocs/op\n"}`)
	}
	fmt.Fprintln(&raw, `{"Time":"2026-12-15T11:00:02Z","Action":"pass","Package":"fixture/claims"}`)
	write(t, o.record, []byte(raw.String()))
	write(t, o.readme, []byte("before\n"+perf.Begin+"\nold\n"+perf.End+"\nafter\n"))
	return o
}
func arguments(o settings) []string {
	return []string{"-record", o.record, "-raw", o.raw, "-report", o.report, "-readme", o.readme, "-revision", o.revision, "-go-version", o.goVersion}
}
func TestRecordingIsReplayableAndDriftChecksNeverWrite(t *testing.T) {
	o := fixture(t)
	var out, stderr bytes.Buffer
	if code := run(arguments(o), &out, &stderr); code != 0 {
		t.Fatal(code, stderr.String())
	}
	o.record = ""
	o.check = true
	if err := execute(o); err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(o.readme)
	if err != nil {
		t.Fatal(err)
	}
	write(t, o.readme, []byte(strings.Replace(string(before), "100 ns", "99 ns", 1)))
	if err := execute(o); err == nil {
		t.Fatal("README drift accepted")
	}
	drifted, err := os.ReadFile(o.readme)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(before, drifted) {
		t.Fatal("check rewrote drift instead of reporting it")
	}
	o.check = false
	if err := execute(o); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(o.report)
	if err != nil {
		t.Fatal(err)
	}
	var r perf.Record
	if err = json.Unmarshal(data, &r); err != nil {
		t.Fatal(err)
	}
	r.Benchmarks[0].Samples[0].Nanoseconds = 50
	write(t, o.report, encode(r))
	if _, _, err := observations(o); err == nil {
		t.Fatal("edited observations accepted")
	}
}
func TestCommandRejectsMalformedOrUnavailableInputs(t *testing.T) {
	var sink bytes.Buffer
	for _, args := range [][]string{{"-unknown"}, {"extra"}, {"-check", "-record", "raw"}, {"-report", "missing"}} {
		if run(args, &sink, &sink) == 0 {
			t.Fatal(args)
		}
	}
	o := fixture(t)
	o.record = "missing"
	if err := execute(o); err == nil {
		t.Fatal("missing raw")
	}
	o = fixture(t)
	write(t, o.record, []byte("{"))
	if err := execute(o); err == nil {
		t.Fatal("malformed raw")
	}
	o = fixture(t)
	o.readme = "missing"
	if err := execute(o); err == nil {
		t.Fatal("missing README")
	}
	o = fixture(t)
	write(t, o.readme, []byte("no markers"))
	if err := execute(o); err == nil {
		t.Fatal("missing markers")
	}
	o = fixture(t)
	o.raw = o.readme
	if err := execute(o); err == nil {
		t.Fatal("colliding output paths")
	}
	o = fixture(t)
	o.report = filepath.Join(t.TempDir(), "absent", "record.json")
	if err := execute(o); err == nil {
		t.Fatal("failed write")
	}
}
func TestStoredReportAndRawMustBothVerify(t *testing.T) {
	o := fixture(t)
	if err := execute(o); err != nil {
		t.Fatal(err)
	}
	o.record = ""
	original, err := os.ReadFile(o.report)
	if err != nil {
		t.Fatal(err)
	}
	write(t, o.report, []byte("{}"))
	if _, _, err := observations(o); err == nil {
		t.Fatal("invalid record")
	}
	write(t, o.report, original)
	originalRaw, err := os.ReadFile(o.raw)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(o.raw); err != nil {
		t.Fatal(err)
	}
	if _, _, err := observations(o); err == nil {
		t.Fatal("missing stored raw")
	}
	write(t, o.raw, []byte("{"))
	if _, _, err := observations(o); err == nil {
		t.Fatal("corrupt stored raw")
	}
	write(t, o.raw, originalRaw)
	if _, err := read(o.raw, 4); err == nil {
		t.Fatal("byte limit")
	}
}

type brokenWriter struct{}

func (brokenWriter) Write([]byte) (int, error) { return 0, errors.New("write failed") }
func TestStatusWriteAndEntrypoint(t *testing.T) {
	o := fixture(t)
	if run(arguments(o), brokenWriter{}, &bytes.Buffer{}) == 0 {
		t.Fatal("status write failure")
	}
	original, args := exit, os.Args
	t.Cleanup(func() { exit = original; os.Args = args })
	code := -1
	exit = func(c int) { code = c }
	os.Args = []string{"perftable", "-help"}
	main()
	if code != 0 {
		t.Fatal(code)
	}
}
