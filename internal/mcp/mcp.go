// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

// Package mcp serves tools over the Model Context Protocol, so an agent can
// call draft's checks. It speaks two revisions at once, as the 2026-07-28
// specification allows a "dual-era" server to: 2026-07-28, which has no
// handshake and carries its version in every request's _meta, and 2025-11-25,
// which opens with initialize. A request carrying the modern _meta is served
// statelessly; an initialize request selects the older revision for the rest
// of the stdio process, or, over HTTP, for requests whose
// MCP-Protocol-Version header names it.
//
// The package offers tools only (no resources, prompts or sampling) and
// knows nothing of draft: the caller supplies the tools.
package mcp

import (
	"context"
	"encoding/json"
)

// The revisions served. Legacy is answered to every initialize, whatever
// the client asks for, as the older revision's negotiation allows.
const (
	Version       = "2026-07-28"
	LegacyVersion = "2025-11-25"
)

// listTTL is how long a client may cache the tool list and the discover
// result, in milliseconds. The tools are fixed for the life of the process.
const listTTL = 3_600_000

// JSON-RPC and MCP error codes this server sends.
const (
	codeParse              = -32700
	codeInvalidRequest     = -32600
	codeMethodNotFound     = -32601
	codeInvalidParams      = -32602
	codeInternal           = -32603
	codeHeaderMismatch     = -32020
	codeUnsupportedVersion = -32022
)

// A Tool is one callable function. Call receives the arguments as sent,
// and reports a failure of its own (bad arguments, a file that cannot be
// read) as a Result with IsError, which the specification asks clients to
// show the model; only a malformed request is a protocol error.
type Tool struct {
	Name, Title, Description string
	// InputSchema is a JSON Schema object for the arguments.
	InputSchema json.RawMessage
	// ReadOnly and OpenWorld become the readOnlyHint and openWorldHint
	// annotations, hints a client must not trust from a server it does not.
	ReadOnly, OpenWorld bool
	Call                func(ctx context.Context, args json.RawMessage) Result
}

// A Result is what a tool returns: text for the model, and the same
// content as a JSON object when the tool has one.
type Result struct {
	Text       string
	Structured any
	IsError    bool
}

// Server holds the tools and the name and version it reports.
type Server struct {
	Name, Version string
	Tools         []Tool
}

// rpcError is a JSON-RPC error object.
type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
}

// message is any JSON-RPC message a client sends. ID is absent on a
// notification and the JSON literal null when a client sends null.
type message struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params"`
	Result  json.RawMessage `json:"result"`
	Error   json.RawMessage `json:"error"`
}

func (m *message) isNotification() bool { return m.ID == nil }

// meta is the part of a request's params every method shares.
type meta struct {
	Meta map[string]json.RawMessage `json:"_meta"`
}

const (
	metaVersion      = "io.modelcontextprotocol/protocolVersion"
	metaCapabilities = "io.modelcontextprotocol/clientCapabilities"
	metaServerInfo   = "io.modelcontextprotocol/serverInfo"
)

// requestVersion returns the version a request's _meta names, or "" when it
// names none, which is how a legacy request looks.
func requestVersion(params json.RawMessage) (string, *rpcError) {
	var p meta
	if len(params) > 0 && json.Unmarshal(params, &p) != nil {
		return "", &rpcError{Code: codeInvalidParams, Message: "params is not an object"}
	}
	raw, ok := p.Meta[metaVersion]
	if !ok {
		return "", nil
	}
	var v string
	if json.Unmarshal(raw, &v) != nil || v == "" {
		return "", &rpcError{Code: codeInvalidParams, Message: metaVersion + " is not a string"}
	}
	if v != Version {
		return "", &rpcError{Code: codeUnsupportedVersion, Message: "unsupported protocol version " + v,
			Data: map[string]any{"supported": []string{Version}, "requested": v}}
	}
	if _, ok := p.Meta[metaCapabilities]; !ok {
		return "", &rpcError{Code: codeInvalidParams, Message: "_meta lacks " + metaCapabilities}
	}
	return v, nil
}

func (s *Server) info() map[string]string {
	return map[string]string{"name": s.Name, "version": s.Version}
}

// tool returns the tool named name.
func (s *Server) tool(name string) (Tool, bool) {
	for _, t := range s.Tools {
		if t.Name == name {
			return t, true
		}
	}
	return Tool{}, false
}

// toolList is the tools as both revisions describe them.
func (s *Server) toolList() []map[string]any {
	out := make([]map[string]any, 0, len(s.Tools))
	for _, t := range s.Tools {
		d := map[string]any{"name": t.Name, "description": t.Description, "inputSchema": t.InputSchema,
			"annotations": map[string]bool{"readOnlyHint": t.ReadOnly, "destructiveHint": false, "openWorldHint": t.OpenWorld}}
		if t.Title != "" {
			d["title"] = t.Title
		}
		out = append(out, d)
	}
	return out
}

// callParams is tools/call's params.
type callParams struct {
	Name      string          `json:"name"`
	Arguments json.RawMessage `json:"arguments"`
}

// call runs a tool and shapes its result. The text block carries the
// structured content serialised when there is some, as the specification
// asks of a tool that returns structured content.
func (s *Server) call(ctx context.Context, params json.RawMessage) (map[string]any, *rpcError) {
	var p callParams
	if json.Unmarshal(params, &p) != nil || p.Name == "" {
		return nil, &rpcError{Code: codeInvalidParams, Message: "tools/call needs a tool name"}
	}
	t, ok := s.tool(p.Name)
	if !ok {
		return nil, &rpcError{Code: codeInvalidParams, Message: "unknown tool: " + p.Name}
	}
	if len(p.Arguments) == 0 || string(p.Arguments) == "null" {
		p.Arguments = json.RawMessage("{}")
	}
	r := t.Call(ctx, p.Arguments)
	out := map[string]any{"content": []map[string]string{{"type": "text", "text": r.Text}}, "isError": r.IsError}
	if r.Structured != nil {
		out["structuredContent"] = r.Structured
	}
	return out, nil
}
