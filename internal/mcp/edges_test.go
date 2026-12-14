// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package mcp

import (
	"context"
	"encoding/json"
	"testing"
)

const legacyInit = `{"jsonrpc":"2.0","id":0,"method":"initialize","params":{"protocolVersion":"2025-11-25","capabilities":{},"clientInfo":{"name":"old","version":"1"}}}`

func TestMalformedMetaIsInvalidParams(t *testing.T) {
	for _, line := range []string{
		`{"jsonrpc":"2.0","id":1,"method":"tools/list","params":"x"}`,
		`{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{"_meta":{"io.modelcontextprotocol/protocolVersion":7}}}`,
		`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"",` + modernMeta + `}}`,
	} {
		if r := exchange(t, line); errCode(r[0]) != -32602 {
			t.Errorf("%s: %v", line, r)
		}
	}
}

func TestLegacyUnknownMethod(t *testing.T) {
	r := exchange(t, legacyInit, `{"jsonrpc":"2.0","id":1,"method":"resources/list"}`)
	if errCode(r[1]) != -32601 {
		t.Errorf("%v", r[1])
	}
}

// Null arguments are no arguments, and a tool without a title is listed
// without one.
func TestNullArgumentsAndUntitledTool(t *testing.T) {
	r := exchange(t, legacyInit,
		`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"echo","arguments":null}}`,
		`{"jsonrpc":"2.0","id":2,"method":"tools/list"}`)
	byID := map[float64]map[string]any{}
	for _, m := range r {
		byID[m["id"].(float64)] = m
	}
	if c := result(t, byID[1]); c["isError"] != true {
		t.Errorf("echo with no text: %v", c)
	}
	tool := result(t, byID[2])["tools"].([]any)[0].(map[string]any)
	if tool["title"] != "Echo" {
		t.Errorf("title %v", tool["title"])
	}
	s := &Server{Name: "d", Version: "t", Tools: []Tool{{Name: "x", InputSchema: json.RawMessage(`{"type":"object"}`)}}}
	if _, ok := s.toolList()[0]["title"]; ok {
		t.Error("an untitled tool was given a title")
	}
}

func TestInvalidCancellationIsIgnored(t *testing.T) {
	st := &stdio{server: testServer(), inflight: map[string]context.CancelFunc{}}
	st.cancel(json.RawMessage(`{"reason":"no id"}`))
	st.cancel(json.RawMessage(`[`))
	st.cancel(json.RawMessage(`{"requestId":404}`))
}
