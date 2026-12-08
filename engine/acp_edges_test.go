// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package engine

import (
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/sebastienrousseau/draft/config"
)

// The agent is up, but the turn's own sandbox cannot be made: the prompt is
// never sent rather than run in the user's working directory.
func TestACPRefusesATurnWithoutItsSandbox(t *testing.T) {
	withExec("acp-agent", func() {
		orig := mkTempDir
		mkTempDir = func(dir, pattern string) (string, error) {
			if pattern == "draft-acp-session-" {
				return "", errors.New("disk full")
			}
			return orig(dir, pattern)
		}
		defer func() { mkTempDir = orig }()
		a := acpEngine(t, config.Config{})
		_, err := a.Generate(context.Background(), Request{Prompt: "x"})
		if err == nil || !strings.Contains(err.Error(), "isolated working directory") || !strings.Contains(err.Error(), "disk full") {
			t.Errorf("err = %v", err)
		}
	})
}

// An agent whose pipes cannot be wired fails to start, and the directory
// made for it is not left behind.
func TestACPStartFailsWhenItsPipesCannotBeWired(t *testing.T) {
	for _, tc := range []struct {
		name string
		wire func(*exec.Cmd)
		want string
	}{
		{"stdin", func(c *exec.Cmd) { c.Stdin = strings.NewReader("") }, "Stdin already set"},
		{"stdout", func(c *exec.Cmd) { c.Stdout = io.Discard }, "Stdout already set"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			origExec, origMk := execCommand, mkTempDir
			defer func() { execCommand, mkTempDir = origExec, origMk }()
			execCommand = func(ctx context.Context, name string, args ...string) *exec.Cmd {
				cmd := fakeExec("acp-agent")(ctx, name, args...)
				tc.wire(cmd)
				return cmd
			}
			var made string
			mkTempDir = func(dir, pattern string) (string, error) {
				d, err := origMk(dir, pattern)
				made = d
				return d, err
			}
			a := acpEngine(t, config.Config{})
			if _, err := a.Generate(context.Background(), Request{Prompt: "x"}); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("err = %v, want %q", err, tc.want)
			}
			if _, err := os.Stat(made); made == "" || !os.IsNotExist(err) {
				t.Errorf("the agent's directory %q was kept (%v)", made, err)
			}
		})
	}
}

// A turn the agent reports as cancelled because draft's own context ended is
// that context's error, so a caller sees its deadline, not the agent's word.
func TestACPCancelledTurnAfterTheContextEndedIsTheContextError(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	a := &ACP{provider: Provider{Name: "fake"}}
	if _, err := a.result(ctx, "cancelled", "partial"); !errors.Is(err, context.Canceled) {
		t.Errorf("err = %v, want context.Canceled", err)
	}
}

// A stream that breaks keeps what arrived before the break, alongside the
// read error, and a delta event carries its text in "delta".
func TestAgyStreamKeepsTextBeforeAReadError(t *testing.T) {
	stream := &errReader{data: `{"event":"content_block_delta","delta":{"text":"partial"}}` + "\n"}
	var streamed strings.Builder
	out, _, err := parseAgyStreamJSON(stream, func(s string) { streamed.WriteString(s) })
	if !errors.Is(err, errBrokenPipe) || out != "partial" || streamed.String() != "partial" {
		t.Errorf("out = %q, streamed = %q, err = %v", out, streamed.String(), err)
	}
}
