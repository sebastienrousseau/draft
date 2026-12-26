// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/sebastienrousseau/draft/engine"
)

// logsOf runs f on a runner and returns what it logged.
func logsOf(t *testing.T, f func(r *Runner)) []string {
	t.Helper()
	events := make(chan Event, 16)
	f(NewRunner(testConfig(t), nil, events))
	close(events)
	var logs []string
	for e := range events {
		if l, ok := e.(LogEvent); ok {
			logs = append(logs, string(l))
		}
	}
	return logs
}

// The claim pool and the paragraph split each say what they did, and say
// nothing when they did nothing.
func TestPoolAndSplitLogOnlyWhatTheyDid(t *testing.T) {
	if logs := logsOf(t, func(r *Runner) { r.logPooled(0) }); len(logs) != 0 {
		t.Errorf("an empty pool logged %q", logs)
	}
	if logs := logsOf(t, func(r *Runner) { r.logPooled(3) }); len(logs) != 1 || !strings.Contains(logs[0], "added 3 verified claim(s)") {
		t.Errorf("a pool of 3 logged %q", logs)
	}
	short := "# T\n\nOne. Two."
	if logs := logsOf(t, func(r *Runner) { r.splitParagraphs(short) }); len(logs) != 0 {
		t.Errorf("nothing to split logged %q", logs)
	}
	long := "# T\n\n" + strings.Repeat("A sentence ends here. ", 12)
	if logs := logsOf(t, func(r *Runner) { r.cfg.Skeleton.MaxParagraphSentences = 5; r.splitParagraphs(long) }); len(logs) != 1 || !strings.Contains(logs[0], "split 1 long paragraph(s)") {
		t.Errorf("one split logged %q", logs)
	}
}

type tokenCounter struct{ err error }

func (tokenCounter) Name() string { return "fake" }

func (u tokenCounter) Generate(context.Context, engine.Request) (engine.Result, error) {
	return engine.Result{Text: "CLAIM: x", Usage: engine.Usage{InputTokens: 7, Reported: true}}, u.err
}

// A direct extraction call counts its tokens when it succeeds, and a
// failed one adds none.
func TestADirectExtractionCountsOnlyAnAnswer(t *testing.T) {
	r := NewRunner(testConfig(t), nil, nil)
	if _, err := r.extractCall(context.Background(), engine.Request{}, tokenCounter{}, nil); err != nil || r.currentUsage().InputTokens != 7 {
		t.Fatalf("a direct call: usage %+v, err %v", r.currentUsage(), err)
	}
	if _, err := r.extractCall(context.Background(), engine.Request{}, tokenCounter{err: errors.New("down")}, nil); err == nil || r.currentUsage().InputTokens != 7 {
		t.Fatalf("a failed call counted: usage %+v, err %v", r.currentUsage(), err)
	}
}
