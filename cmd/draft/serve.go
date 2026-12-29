// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/sebastienrousseau/draft/internal/mcp"
)

// serveStdin is what `draft serve` reads on stdio; a test replaces it.
var serveStdin io.Reader = os.Stdin

// subcommand returns the handler for the subcommand argv names, or nil
// when it names none and is a run over sources.
func subcommand(argv []string) func([]string, io.Writer, io.Writer) int {
	if len(argv) > 0 && argv[0] == "factcheck" {
		return runFactcheck
	}
	switch {
	case len(argv) > 0 && argv[0] == "run":
		return runBatch
	case len(argv) > 0 && argv[0] == "queue":
		return runQueue
	case isCheck(argv):
		return runCheck
	case isServe(argv):
		return runServe
	case isReview(argv):
		return runReview
	}
	return nil
}

func isServe(argv []string) bool {
	return len(argv) > 0 && strings.TrimSpace(argv[0]) == "serve"
}

// runServe is `draft serve`: draft's checks as tools an agent calls over
// the Model Context Protocol (ADR 0025), on stdio or, with --http, on a
// loopback address. The tools read files under --root and write none.
func runServe(argv []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("draft serve", flag.ContinueOnError)
	fs.SetOutput(stderr)
	root := fs.String("root", ".", "folder the tools may read; a path outside it is refused")
	addr := fs.String("http", "", "serve Streamable HTTP on this loopback address (127.0.0.1:7777) instead of stdio")
	if code, stop := parseFlags(fs, argv); stop {
		return code
	}
	if fs.NArg() > 0 {
		fmt.Fprintln(stderr, "usage: draft serve [--root DIR] [--http 127.0.0.1:PORT]")
		return 2
	}
	dir, err := servedRoot(*root)
	if err != nil {
		fmt.Fprintln(stderr, "draft serve:", err)
		return 2
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	s := &mcp.Server{Name: "draft", Version: version, Tools: draftTools(dir)}
	if *addr == "" {
		err = s.ServeStdio(ctx, serveStdin, stdout)
	} else {
		err = s.ListenAndServe(ctx, *addr, func(a string) { fmt.Fprintf(stderr, "draft serve: listening on http://%s/\n", a) })
	}
	if err != nil {
		fmt.Fprintln(stderr, "draft serve:", err)
		return 1
	}
	return 0
}
