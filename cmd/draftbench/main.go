// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

// draftbench measures checker behaviour; it does not write or publish articles.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/sebastienrousseau/draft/internal/atomicfile"
)

var exit = os.Exit

func main() { exit(run(context.Background(), os.Args[1:], os.Stdout, os.Stderr)) }

type settings struct {
	sources, cases, cache, out, registry, backend, baseline, current string
	openAlex                                                         string
	record                                                           bool
	limit                                                            int
	timeout                                                          time.Duration
}

func run(ctx context.Context, args []string, out, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintln(stderr, "usage: draftbench prepare|run|compare|grounding [flags]")
		return 2
	}
	options, err := parse(args[1:], stderr)
	if errors.Is(err, flag.ErrHelp) {
		return 0
	}
	if err != nil {
		return 2
	}
	ctx, cancel := context.WithTimeout(ctx, options.timeout)
	defer cancel()
	var data []byte
	switch args[0] {
	case "prepare":
		data, err = prepare(ctx, options, stderr)
	case "run":
		data, err = measure(ctx, options)
	case "compare":
		err = compare(options)
		data = []byte("draftbench: no drop greater than two percentage points\n")
	case "grounding":
		data, err = measureGrounding(options)
	default:
		err = fmt.Errorf("unknown command %q", args[0])
	}
	if err == nil {
		err = writeOutput(out, options.out, data)
	}
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	return 0
}
func parse(args []string, stderr io.Writer) (settings, error) {
	var o settings
	f := flag.NewFlagSet("draftbench", flag.ContinueOnError)
	f.SetOutput(stderr)
	f.StringVar(&o.sources, "sources", "", "source catalogue (default: embedded reviewed catalogue)")
	f.StringVar(&o.cases, "cases", "", "JSONL cases (default: complete authored corpus)")
	f.StringVar(&o.cache, "cache", ".gen/draftbench-cache", "verified inputs and registry response cache")
	f.StringVar(&o.out, "out", "", "output path (default: stdout)")
	f.StringVar(&o.registry, "registry", "synthetic", "synthetic or live bibliographic registry")
	f.StringVar(&o.openAlex, "openalex", "", "live: answer OpenAlex from recordings in this directory, never the API")
	f.BoolVar(&o.record, "record", false, "with -openalex: ask the OpenAlex API and record its answers there")
	f.StringVar(&o.backend, "backend", "verbatim", "verbatim lexical baseline or an explicit engine name")
	f.StringVar(&o.baseline, "baseline", "", "measured baseline report for comparison")
	f.StringVar(&o.current, "current", "", "current report for comparison")
	f.IntVar(&o.limit, "limit", 4, "prepare: cases per source/task/gold stratum, 0 for all")
	f.DurationVar(&o.timeout, "timeout", 30*time.Minute, "campaign deadline, maximum 45m")
	if err := f.Parse(args); err != nil {
		return o, err
	}
	if f.NArg() != 0 || o.timeout <= 0 || o.timeout > 45*time.Minute {
		return o, fmt.Errorf("unexpected arguments or invalid timeout")
	}
	return o, nil
}
func writeOutput(out io.Writer, path string, data []byte) error {
	if path != "" {
		return atomicfile.Write(path, data, 0600)
	}
	_, err := out.Write(data)
	return err
}
