// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package engine

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

// parseCodexStream reads the events of "codex exec --json": the last message
// is the answer, as it is without --json. The stream also holds what the plain
// output does not: the tokens used, why a turn failed, and any tool codex
// started, which ends the call.
func parseCodexStream(r io.Reader, onChunk func(string)) (string, Usage, error) {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(nil, 16*1024*1024)
	var turn codexTurn
	for scanner.Scan() {
		var ev codexEvent
		if err := json.Unmarshal(scanner.Bytes(), &ev); err != nil {
			continue // a banner or a warning, not an event
		}
		if err := turn.apply(ev, onChunk); err != nil {
			return "", turn.usage, err
		}
	}
	return turn.answer, turn.usage, scanner.Err()
}

// codexEvent is the part of one event that draft reads.
type codexEvent struct {
	Type string `json:"type"`
	Item struct {
		Type string `json:"type"`
		Text string `json:"text"`
	} `json:"item"`
	Error struct {
		Message string `json:"message"`
	} `json:"error"`
	// CachedInputTokens is not read: it is a part of input_tokens.
	Usage struct {
		InputTokens  int `json:"input_tokens"`
		OutputTokens int `json:"output_tokens"`
	} `json:"usage"`
}

// codexTurn is what the events so far come to.
type codexTurn struct {
	answer string
	usage  Usage
}

func (t *codexTurn) apply(ev codexEvent, onChunk func(string)) error {
	if isCodexTool(ev.Item.Type) {
		return fmt.Errorf("%w (%s)", ErrToolUse, ev.Item.Type)
	}
	switch ev.Type {
	case "item.completed":
		if ev.Item.Type == "agent_message" {
			t.answer = ev.Item.Text
			if onChunk != nil {
				onChunk(ev.Item.Text)
			}
		}
	case "turn.completed":
		use := ev.Usage
		t.usage = Usage{InputTokens: use.InputTokens, OutputTokens: use.OutputTokens, Reported: use.InputTokens+use.OutputTokens > 0}
	case "turn.failed":
		return sessionFailure("", 0, ev.Error.Message)
	}
	return nil
}

// isCodexTool reports whether an item is codex running a tool. Its other items
// are messages, reasoning, plans and warnings.
func isCodexTool(kind string) bool {
	switch kind {
	case "command_execution", "file_change", "web_search":
		return true
	}
	return strings.HasSuffix(kind, "tool_call")
}
