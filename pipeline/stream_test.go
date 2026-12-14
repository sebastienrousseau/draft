// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sebastienrousseau/draft/engine"
)

// streamingEngine streams one chunk per call that asks for a preview, naming
// the call, so a test can tell which of the writing calls reached the UI.
type streamingEngine struct{ *fakeEngine }

func (s streamingEngine) Generate(ctx context.Context, req engine.Request) (engine.Result, error) {
	if req.OnChunk != nil {
		req.OnChunk(streamLabel(req))
	}
	return s.fakeEngine.Generate(ctx, req)
}

func streamLabel(req engine.Request) string {
	switch {
	case req.Kind == engine.KindEdit:
		return "edit"
	case strings.Contains(req.Prompt, "YOUR PREVIOUS DRAFT FAILED"):
		return "rewrite"
	case req.NumPredict == continuePredictTokens:
		return "continue"
	default:
		return "write"
	}
}

// streamed runs job and returns the preview chunks it emitted, in order.
func streamed(t *testing.T, retries int, eng engine.Engine, job Job) ([]string, string) {
	t.Helper()
	cfg := testConfig(t)
	cfg.WriteRetries = retries
	events := make(chan Event, 1024)
	done := make(chan struct{})
	var tokens []string
	var errText string
	go func() {
		for e := range events {
			switch ev := e.(type) {
			case TokenEvent:
				tokens = append(tokens, string(ev))
			case ErrEvent:
				errText = string(ev)
			}
		}
		close(done)
	}()
	NewRunner(cfg, []engine.Engine{eng}, events).Run(context.Background(), job)
	close(events)
	<-done
	return tokens, errText
}

// A preview that animates only the first call would freeze while the
// article is concluded or rewritten, which reads as a hang.
func TestEveryWritingCallStreamsItsPreview(t *testing.T) {
	eng := streamingEngine{&fakeEngine{name: "fake", writer: func(call int) (string, bool) {
		switch call {
		case 1:
			return "# Bad\n\n## S\n\ntoo short and then", true // stops mid-sentence
		case 2:
			return " it ends.", false // concludes, still too short
		default:
			return validArticle("."), false
		}
	}}}
	tokens, errText := streamed(t, 1, eng, Job{Sources: []string{writeSource(t)}})
	if errText != "" {
		t.Fatalf("run failed: %s", errText)
	}
	if got := strings.Join(tokens, " "); got != "write continue rewrite" {
		t.Errorf("previews streamed %q, want the write, the continuation and the rewrite", got)
	}
}

func TestTheReviewStreamsItsPreview(t *testing.T) {
	draft := filepath.Join(t.TempDir(), "draft.md")
	if err := os.WriteFile(draft, []byte(validArticle(".")), 0o644); err != nil {
		t.Fatal(err)
	}
	tokens, errText := streamed(t, 0, streamingEngine{&fakeEngine{name: "fake"}}, Job{Sources: []string{writeSource(t)}, ReviewPath: draft})
	if errText != "" {
		t.Fatalf("review failed: %s", errText)
	}
	if got := strings.Join(tokens, " "); got != "edit" {
		t.Errorf("previews streamed %q, want the edit's", got)
	}
}
