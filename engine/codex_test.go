// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package engine

import (
	"context"
	"errors"
	"os/exec"
	"strings"
	"testing"

	"github.com/sebastienrousseau/draft/config"
)

// The streams are what codex-cli 0.175.0 printed on 2026-12-30.
const (
	codexAnswered = `{"type":"thread.started","thread_id":"01a2"}
{"type":"turn.started"}
{"type":"item.completed","item":{"id":"item_0","type":"agent_message","text":"harbour"}}
{"type":"turn.completed","usage":{"input_tokens":18931,"cached_input_tokens":12416,"cache_write_input_tokens":0,"output_tokens":6,"reasoning_output_tokens":0}}
`
	codexRefusedModel = `{"type":"thread.started","thread_id":"01a2"}
{"type":"item.completed","item":{"id":"item_0","type":"error","message":"Model metadata not found."}}
{"type":"turn.started"}
{"type":"error","message":"The model is not supported."}
{"type":"turn.failed","error":{"message":"The model is not supported."}}
`
	codexRanATool = `{"type":"turn.started"}
{"type":"item.completed","item":{"id":"item_0","type":"agent_message","text":"I will run it."}}
{"type":"item.started","item":{"id":"item_1","type":"command_execution","command":"ls","status":"in_progress"}}
{"type":"item.completed","item":{"id":"item_2","type":"agent_message","text":"SECRET"}}
`
)

func TestACodexRunRecordsItsTokens(t *testing.T) {
	var seen []string
	text, use, err := parseCodexStream(strings.NewReader("a banner\n"+codexAnswered), func(s string) { seen = append(seen, s) })
	if err != nil || text != "harbour" || len(seen) != 1 || seen[0] != "harbour" {
		t.Fatalf("text %q, shown %q, err %v", text, seen, err)
	}
	// The cached tokens are part of the input, not added to it.
	if want := (Usage{InputTokens: 18931, OutputTokens: 6, Reported: true}); use != want {
		t.Errorf("usage %+v, want %+v", use, want)
	}
}

func TestACodexRunWithoutTokensSaysSo(t *testing.T) {
	text, use, err := parseCodexStream(strings.NewReader(`{"type":"item.completed","item":{"type":"agent_message","text":"x"}}`+"\n"+`{"type":"turn.completed"}`), nil)
	if text != "x" || use.Reported || err != nil {
		t.Errorf("%q %+v %v", text, use, err)
	}
	for _, one := range []string{`{"input_tokens":1}`, `{"output_tokens":1}`} {
		if _, use, _ := parseCodexStream(strings.NewReader(`{"type":"turn.completed","usage":`+one+`}`), nil); !use.Reported {
			t.Errorf("%s was not counted", one)
		}
	}
}

// What it says on the way to its answer is not part of it.
func TestTheLastCodexMessageIsTheAnswer(t *testing.T) {
	text, _, _ := parseCodexStream(strings.NewReader(`{"type":"item.completed","item":{"type":"agent_message","text":"Thinking."}}
{"type":"item.started","item":{"type":"agent_message","text":"not yet"}}
{"type":"item.completed","item":{"type":"reasoning","text":"why"}}
{"type":"item.completed","item":{"type":"agent_message","text":"The answer."}}`), nil)
	if text != "The answer." {
		t.Errorf("answer %q", text)
	}
}

func TestACodexFailureGivesItsReason(t *testing.T) {
	text, _, err := parseCodexStream(strings.NewReader(codexRefusedModel), nil)
	if text != "" || err == nil || err.Error() != "The model is not supported." || !isStreamVerdict(err) {
		t.Errorf("text %q, err %v", text, err)
	}
	// The command exits 1 too, and says nothing on stderr.
	old := execCommand
	t.Cleanup(func() { execCommand = old })
	execCommand = func(ctx context.Context, _ string, _ ...string) *exec.Cmd {
		return exec.CommandContext(ctx, "sh", "-c", `cat >/dev/null; printf '%s\n' "$0"; exit 1`, codexRefusedModel)
	}
	s, _ := NewSession("codex", config.Config{})
	if _, err := s.Generate(context.Background(), Request{Prompt: "hi"}); err == nil || err.Error() != "codex: The model is not supported." {
		t.Errorf("err %v", err)
	}
}

func TestTheAnswerOfACodexRunWithAToolIsDiscarded(t *testing.T) {
	text, _, err := parseCodexStream(strings.NewReader(codexRanATool), nil)
	if text != "" || !errors.Is(err, ErrToolUse) || !strings.Contains(err.Error(), "command_execution") {
		t.Errorf("text %q, err %v", text, err)
	}
	for _, kind := range []string{"file_change", "mcp_tool_call", "web_search", "some_new_tool_call"} {
		if _, _, err := parseCodexStream(strings.NewReader(`{"type":"item.completed","item":{"type":"`+kind+`"}}`), nil); !errors.Is(err, ErrToolUse) {
			t.Errorf("%s: %v", kind, err)
		}
	}
}

func TestACodexStreamThatBreaksOffIsAnError(t *testing.T) {
	if _, _, err := parseCodexStream(&errReader{data: codexAnswered}, nil); !errors.Is(err, errBrokenPipe) {
		t.Errorf("err %v", err)
	}
}

// One event holds a whole answer, however long it is.
func TestALongCodexAnswerIsReadWhole(t *testing.T) {
	long := strings.Repeat("a", 9<<20)
	text, _, err := parseCodexStream(strings.NewReader(`{"type":"item.completed","item":{"type":"agent_message","text":"`+long+`"}}`), nil)
	if len(text) != len(long) || err != nil {
		t.Errorf("read %d bytes of %d: %v", len(text), len(long), err)
	}
}
