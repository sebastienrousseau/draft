// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

// perftable renders dated native observations without rerunning benchmarks in a
// documentation drift check. Recording and checking are separate operations.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/sebastienrousseau/draft/bench/perf"
	"github.com/sebastienrousseau/draft/internal/atomicfile"
)

var exit = os.Exit

func main() { exit(run(os.Args[1:], os.Stdout, os.Stderr)) }

type settings struct {
	record, raw, report, readme, revision, goVersion string
	check, dirty                                     bool
}

func run(args []string, stdout, stderr io.Writer) int {
	o, err := parse(args, stderr)
	if errors.Is(err, flag.ErrHelp) {
		return 0
	}
	if err != nil {
		return 2
	}
	if err = execute(o); err == nil {
		_, err = fmt.Fprintln(stdout, "performance table matches the recorded native observations")
	}
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	return 0
}
func parse(args []string, stderr io.Writer) (settings, error) {
	var o settings
	f := flag.NewFlagSet("perftable", flag.ContinueOnError)
	f.SetOutput(stderr)
	f.StringVar(&o.record, "record", "", "native go test -json output to record")
	f.StringVar(&o.raw, "raw", "bench/perf/observations.jsonl", "stored native observations")
	f.StringVar(&o.report, "report", "bench/perf/measurements.json", "validated measurement record")
	f.StringVar(&o.readme, "readme", "README.md", "README with generated performance markers")
	f.StringVar(&o.revision, "revision", "", "record: measured source revision")
	f.StringVar(&o.goVersion, "go-version", "", "record: measured Go version")
	f.BoolVar(&o.dirty, "dirty", false, "record: measured working tree contained modifications")
	f.BoolVar(&o.check, "check", false, "check without writing or measuring")
	if err := f.Parse(args); err != nil {
		return o, err
	}
	if f.NArg() != 0 || (o.check && o.record != "") {
		return o, fmt.Errorf("unexpected arguments or conflicting check/record modes")
	}
	return o, nil
}
func execute(o settings) error {
	r, raw, err := observations(o)
	if err != nil {
		return err
	}
	readme, err := read(o.readme, 2<<20)
	if err != nil {
		return err
	}
	updated, err := perf.Replace(string(readme), r)
	if err != nil {
		return err
	}
	if o.check {
		if updated != string(readme) {
			return fmt.Errorf("README performance table differs from recorded observations")
		}
		return nil
	}
	files := map[string][]byte{filepath.Clean(o.readme): []byte(updated)}
	if o.record != "" {
		files[filepath.Clean(o.raw)] = raw
		files[filepath.Clean(o.report)] = encode(r)
		if len(files) != 3 {
			return fmt.Errorf("raw, report and README paths must be distinct")
		}
	}
	return atomicfile.WriteSet(files, 0644)
}
