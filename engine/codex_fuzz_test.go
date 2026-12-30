// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package engine

import (
	"errors"
	"strings"
	"testing"
)

// Whatever else codex prints, a tool that ran ends the call and an answer is
// not lost to the lines around it.
func FuzzCodexEvents(f *testing.F) {
	f.Add(`{"type":"thread.started","thread_id":"t"}`)
	f.Add("Reading prompt from stdin...\n" + `{"type":"turn.completed","usage":{"input_tokens":3,"output_tokens":-1}}`)
	f.Add(`{"type":"turn.failed","error":{"message":"usage limit"}}`)
	f.Add(`{"type":"item.completed","item":{"type":"reasoning","text":"x"}}` + "\n{\"type\":")
	f.Fuzz(func(t *testing.T, around string) {
		const answer = `{"type":"item.completed","item":{"type":"agent_message","text":"the answer"}}`
		const tool = `{"type":"item.started","item":{"type":"command_execution","text":"ls"}}`
		_, _, before := parseCodexStream(strings.NewReader(around), nil)
		got, _, err := parseCodexStream(strings.NewReader(around+"\n"+answer+"\n"), nil)
		if before == nil && (err != nil || got != "the answer") {
			t.Errorf("answer after %q = %q, %v", around, got, err)
		}
		if _, _, err := parseCodexStream(strings.NewReader(around+"\n"+tool+"\n"+answer+"\n"), nil); before == nil && !errors.Is(err, ErrToolUse) {
			t.Errorf("a tool after %q gives %v", around, err)
		}
	})
}
