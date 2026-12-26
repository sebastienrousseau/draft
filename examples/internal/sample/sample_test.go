// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package sample

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/sebastienrousseau/draft/config"
	"github.com/sebastienrousseau/draft/engine"
	"github.com/sebastienrousseau/draft/pipeline"
)

type scripted struct{}

func (scripted) Name() string { return "demo" }

func (scripted) Generate(_ context.Context, req engine.Request) (engine.Result, error) {
	if req.Kind == engine.KindExtract {
		return engine.Result{Text: Claim}, nil
	}
	return engine.Result{Text: Article}, nil
}

// The dashboard and pipeline examples end in a saved article. When draft
// began removing repeated sentences, the one sentence they repeated 110
// times stopped being an article, and both ended in a failure unnoticed.
func TestTheExamplesArticleIsSaved(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "router-s.txt")
	if err := os.WriteFile(src, []byte(Source), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg := config.Config{HomeDir: dir, DraftsDir: dir, MaxContinue: 3}
	events := make(chan pipeline.Event, 256)
	go func() {
		pipeline.NewRunner(cfg, []engine.Engine{scripted{}}, events).Run(context.Background(), pipeline.Job{Sources: []string{src}})
		close(events)
	}()
	saved := false
	for e := range events {
		switch ev := e.(type) {
		case pipeline.DoneEvent:
			saved = true
		case pipeline.ErrEvent:
			t.Error(string(ev))
		}
	}
	if !saved {
		t.Error("the examples' article was not saved")
	}
}
