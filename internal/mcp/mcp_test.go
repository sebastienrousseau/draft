// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"testing"
)

// echo is a tool that returns its argument, or a tool error when asked.
var echo = Tool{
	Name:        "echo",
	Title:       "Echo",
	Description: "Returns its text.",
	InputSchema: json.RawMessage(`{"type":"object","properties":{"text":{"type":"string"}},"required":["text"],"additionalProperties":false}`),
	ReadOnly:    true,
	Call: func(_ context.Context, args json.RawMessage) Result {
		var a struct{ Text string }
		if err := json.Unmarshal(args, &a); err != nil || a.Text == "" {
			return Result{Text: "text is required", IsError: true}
		}
		return Result{Text: a.Text, Structured: map[string]string{"text": a.Text}}
	},
}

func testServer() *Server { return &Server{Name: "draft", Version: "0.0.0-test", Tools: []Tool{echo}} }

const modernMeta = `"_meta":{"io.modelcontextprotocol/protocolVersion":"2026-07-28","io.modelcontextprotocol/clientCapabilities":{}}`

// exchange runs lines through one stdio session and returns each reply,
// decoded, in order.
func exchange(t *testing.T, lines ...string) []map[string]any {
	t.Helper()
	var out bytes.Buffer
	if err := testServer().ServeStdio(context.Background(), strings.NewReader(strings.Join(lines, "\n")+"\n"), &out); err != nil {
		t.Fatal(err)
	}
	var replies []map[string]any
	for _, l := range strings.Split(strings.TrimSpace(out.String()), "\n") {
		if l == "" {
			continue
		}
		var m map[string]any
		if err := json.Unmarshal([]byte(l), &m); err != nil {
			t.Fatalf("stdout holds a line that is not JSON: %q", l)
		}
		replies = append(replies, m)
	}
	return replies
}

func errCode(m map[string]any) float64 {
	e, _ := m["error"].(map[string]any)
	c, _ := e["code"].(float64)
	return c
}

func result(t *testing.T, m map[string]any) map[string]any {
	t.Helper()
	r, ok := m["result"].(map[string]any)
	if !ok {
		t.Fatalf("no result in %v", m)
	}
	return r
}

// A 2026-07-28 client sends no handshake: every request carries its version.
func TestModernRequestsAreServedStatelessly(t *testing.T) {
	r := exchange(t,
		`{"jsonrpc":"2.0","id":1,"method":"server/discover","params":{`+modernMeta+`}}`,
		`{"jsonrpc":"2.0","id":2,"method":"tools/list","params":{`+modernMeta+`}}`,
		`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"echo","arguments":{"text":"hi"},`+modernMeta+`}}`,
	)
	if len(r) != 3 {
		t.Fatalf("%d replies", len(r))
	}
	d := result(t, r[0])
	if d["resultType"] != "complete" || d["cacheScope"] == nil || d["ttlMs"] == nil {
		t.Errorf("discover result %v", d)
	}
	if v, _ := d["supportedVersions"].([]any); len(v) != 1 || v[0] != "2026-07-28" {
		t.Errorf("supportedVersions %v", d["supportedVersions"])
	}
	if c, _ := d["capabilities"].(map[string]any); c["tools"] == nil {
		t.Errorf("no tools capability: %v", d)
	}
	l := result(t, r[1])
	tools, _ := l["tools"].([]any)
	if l["resultType"] != "complete" || len(tools) != 1 || l["ttlMs"] == nil {
		t.Errorf("tools/list result %v", l)
	}
	tool := tools[0].(map[string]any)
	if a, _ := tool["annotations"].(map[string]any); a["readOnlyHint"] != true || a["destructiveHint"] != false {
		t.Errorf("annotations %v", tool["annotations"])
	}
	c := result(t, r[2])
	if c["resultType"] != "complete" || c["isError"] != false || c["structuredContent"] == nil {
		t.Errorf("tools/call result %v", c)
	}
	if content, _ := c["content"].([]any); len(content) != 1 || content[0].(map[string]any)["text"] != "hi" {
		t.Errorf("content %v", c["content"])
	}
}

// A 2025-11-25 client opens with initialize, and gets that revision's
// shapes: no resultType, and ping answered.
func TestLegacyClientInitialisesFirst(t *testing.T) {
	r := exchange(t,
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-11-25","capabilities":{},"clientInfo":{"name":"old","version":"1"}}}`,
		`{"jsonrpc":"2.0","method":"notifications/initialized"}`,
		`{"jsonrpc":"2.0","id":2,"method":"ping"}`,
		`{"jsonrpc":"2.0","id":3,"method":"tools/list"}`,
		`{"jsonrpc":"2.0","id":"x","method":"tools/call","params":{"name":"echo","arguments":{}}}`,
	)
	if len(r) != 4 {
		t.Fatalf("%d replies (a notification must get none): %v", len(r), r)
	}
	init := result(t, r[0])
	if init["protocolVersion"] != "2025-11-25" || init["serverInfo"] == nil || init["resultType"] != nil {
		t.Errorf("initialize result %v", init)
	}
	if p := result(t, r[1]); len(p) != 0 {
		t.Errorf("ping result %v, want {}", p)
	}
	if l := result(t, r[2]); l["resultType"] != nil || l["tools"] == nil {
		t.Errorf("legacy tools/list %v", l)
	}
	if c := result(t, r[3]); c["isError"] != true || r[3]["id"] != "x" {
		t.Errorf("a tool's own failure is a result with isError, not a protocol error: %v", r[3])
	}
}

// A legacy client asking for a version the server lacks is offered the one
// it has.
func TestLegacyVersionNegotiation(t *testing.T) {
	r := exchange(t, `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2024-11-05","capabilities":{},"clientInfo":{"name":"old","version":"1"}}}`)
	if result(t, r[0])["protocolVersion"] != "2025-11-25" {
		t.Errorf("%v", r[0])
	}
}

func TestEachProtocolErrorHasItsCode(t *testing.T) {
	cases := []struct {
		name, line string
		code       float64
	}{
		{"no version and no handshake", `{"jsonrpc":"2.0","id":1,"method":"tools/list"}`, -32602},
		{"no client capabilities", `{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{"_meta":{"io.modelcontextprotocol/protocolVersion":"2026-07-28"}}}`, -32602},
		{"unsupported version", `{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{"_meta":{"io.modelcontextprotocol/protocolVersion":"2030-01-01","io.modelcontextprotocol/clientCapabilities":{}}}}`, -32022},
		{"unknown method", `{"jsonrpc":"2.0","id":1,"method":"resources/list","params":{` + modernMeta + `}}`, -32601},
		{"unknown tool", `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"rm","arguments":{},` + modernMeta + `}}`, -32602},
		{"ping is not in 2026-07-28", `{"jsonrpc":"2.0","id":1,"method":"ping","params":{` + modernMeta + `}}`, -32601},
		{"not JSON", `{"jsonrpc":`, -32700},
		{"a batch", `[{"jsonrpc":"2.0","id":1,"method":"tools/list"}]`, -32600},
		{"no method", `{"jsonrpc":"2.0","id":1}`, -32600},
		{"null id", `{"jsonrpc":"2.0","id":null,"method":"tools/list","params":{` + modernMeta + `}}`, -32600},
		{"wrong jsonrpc", `{"jsonrpc":"1.0","id":1,"method":"tools/list","params":{` + modernMeta + `}}`, -32600},
	}
	for _, c := range cases {
		r := exchange(t, c.line)
		if len(r) != 1 || errCode(r[0]) != c.code {
			t.Errorf("%s: got %v, want code %v", c.name, r, c.code)
		}
	}
	r := exchange(t, `{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{"_meta":{"io.modelcontextprotocol/protocolVersion":"2030-01-01","io.modelcontextprotocol/clientCapabilities":{}}}}`)
	data, _ := r[0]["error"].(map[string]any)["data"].(map[string]any)
	if data["requested"] != "2030-01-01" || data["supported"] == nil {
		t.Errorf("unsupported-version data %v", data)
	}
}

// Unknown notifications, and responses a client sends, get no reply.
func TestNotificationsGetNoReply(t *testing.T) {
	r := exchange(t,
		`{"jsonrpc":"2.0","method":"notifications/whatever"}`,
		`{"jsonrpc":"2.0","method":"notifications/cancelled","params":{"requestId":99}}`,
		`{"jsonrpc":"2.0","id":5,"result":{}}`,
		``,
	)
	if len(r) != 0 {
		t.Errorf("replies %v", r)
	}
}
