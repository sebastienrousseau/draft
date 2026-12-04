// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

// Command benchreaders runs draft's document readers over a pinned subset of
// olmOCR-Bench (allenai/olmOCR-bench) and lays out what each read the way
// the benchmark's own scorer expects, so the readers are compared by the
// same tests that rank published parsers. See ADR 0020 and `make
// bench-readers`.
//
//	benchreaders pick -bench DIR -n 200 > subset.txt
//	benchreaders run  -bench DIR -subset subset.txt -out DIR
//
// pick chooses the subset: the same share of every category, by a hash of
// each file's name, so the choice does not move when files are added.
// subset.txt lists each PDF with its SHA-256, and run refuses one that has
// changed. run writes, under -out, the subset's tests and PDFs and one
// folder per reader; score it with
//
//	python -m olmocr.bench.benchmark --dir OUT
//
// Every reader reads through internal/pdf, as draft does. auto is not run:
// it is pdftotext's page or olmocr's, as pdf.NeedsVLM picks, which is what the
// reader does, so it is assembled from those two folders. A page already
// read is not read again, so an interrupted run resumes.
package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
)

func main() {
	os.Exit(run(context.Background(), os.Args[1:], os.Stdout, os.Stderr))
}

func run(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintln(stderr, "usage: benchreaders pick|run [flags]")
		return 2
	}
	fs := flag.NewFlagSet(args[0], flag.ContinueOnError)
	fs.SetOutput(stderr)
	bench := fs.String("bench", "", "olmOCR-Bench bench_data directory")
	n := fs.Int("n", 200, "pick: subset size")
	subset := fs.String("subset", "", "run: subset list written by pick")
	out := fs.String("out", "", "run: output directory")
	ocrURL := fs.String("ocr-url", "", "run: olmocr server (default: the local Ollama)")
	ocrModel := fs.String("ocr-model", "", "run: olmocr model")
	readers := fs.String("readers", strings.Join(readersRun, ","), "run: readers to run, of "+strings.Join(readersRun, ", "))
	if err := fs.Parse(args[1:]); err != nil {
		return 2
	}
	var err error
	switch args[0] {
	case "pick":
		err = pick(*bench, *n, stdout)
	case "run":
		err = runBench(ctx, config{bench: *bench, subset: *subset, out: *out, ocrURL: *ocrURL, ocrModel: *ocrModel,
			readers: strings.Split(*readers, ",")}, stderr)
	default:
		err = fmt.Errorf("unknown command %q (want pick or run)", args[0])
	}
	if err != nil {
		fmt.Fprintln(stderr, "benchreaders:", err)
		return 1
	}
	return 0
}
