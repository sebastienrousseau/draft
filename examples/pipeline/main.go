// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

// Command pipeline runs the full drafting pipeline end to end against an
// in-process demo engine — no network, no LLM, no session CLI. It shows how the
// Runner streams progress events and where it writes the finished article.
//
// Run it with:
//
//	go run ./examples/pipeline
package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/sebastienrousseau/draft/config"
	"github.com/sebastienrousseau/draft/engine"
	"github.com/sebastienrousseau/draft/examples/internal/sample"
	"github.com/sebastienrousseau/draft/pipeline"
)

// demoEngine is a deterministic engine.Engine: it returns a fixed claim record
// for extraction and a valid grounded article for writing.
type demoEngine struct{}

func (demoEngine) Name() string { return "demo" }

func (demoEngine) Generate(_ context.Context, req engine.Request) (engine.Result, error) {
	if req.Kind == engine.KindExtract {
		return engine.Result{Text: sample.Claim}, nil
	}
	return engine.Result{Text: sample.Article}, nil
}

func main() {
	dir, err := os.MkdirTemp("", "draft-example-*")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)

	src := filepath.Join(dir, "router-s.txt")
	_ = os.WriteFile(src, []byte(sample.Source), 0o644)
	notes := filepath.Join(dir, "notes.txt")
	_ = os.WriteFile(notes, []byte("The dense baseline was trained on the same token budget."), 0o644)

	// A Job with several sources is one merged draft — the CLI's --merge.
	// One source per Job (the default) yields one draft per source instead.
	cfg := config.Config{HomeDir: dir, DraftsDir: dir, MaxContinue: 3}
	events := make(chan pipeline.Event, 256)
	go func() {
		pipeline.NewRunner(cfg, []engine.Engine{demoEngine{}}, events).
			Run(context.Background(), pipeline.Job{Sources: []string{src, notes}})
		close(events)
	}()

	for e := range events {
		switch ev := e.(type) {
		case pipeline.LogEvent:
			fmt.Println("·", string(ev))
		case pipeline.DoneEvent:
			fmt.Printf("\n✓ %d words via %s\n  %s\n", ev.Words, ev.Engine, ev.OutputPath)
		case pipeline.ErrEvent:
			fmt.Println("×", string(ev))
		}
	}
}
