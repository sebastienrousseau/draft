// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package mcp

import (
	"bytes"
	"context"
	"encoding/json"
)

// era is the revision a request is served under.
type era int

const (
	modern era = iota
	legacy
)

// session is what a transport knows about its client: on stdio, whether
// the process has seen initialize; over HTTP, whether the request's header
// names the legacy revision.
type session struct {
	legacy bool
}

// reply is a response to send, and its error code (0 on success), which
// HTTP maps to a status.
type reply struct {
	body []byte
	code int
}

// decode parses one message, or returns the error reply for it.
func decode(line []byte) (*message, *reply) {
	trimmed := bytes.TrimSpace(line)
	if len(trimmed) > 0 && trimmed[0] == '[' {
		// Neither revision defines a batch: each message is one object.
		return nil, errorReply(nil, &rpcError{Code: codeInvalidRequest, Message: "batches are not supported"})
	}
	var m message
	if err := json.Unmarshal(trimmed, &m); err != nil {
		return nil, errorReply(nil, &rpcError{Code: codeParse, Message: "not JSON: " + err.Error()})
	}
	if m.Method == "" && (m.Result != nil || m.Error != nil) {
		return &m, nil // a response; this server sends no requests to answer
	}
	if m.JSONRPC != "2.0" || m.Method == "" || string(m.ID) == "null" {
		return nil, errorReply(m.ID, &rpcError{Code: codeInvalidRequest, Message: "not a JSON-RPC 2.0 request"})
	}
	return &m, nil
}

// classify decides the revision a request is served under.
func classify(m *message, sess *session) (era, *rpcError) {
	if m.Method == "initialize" {
		return legacy, nil
	}
	v, err := requestVersion(m.Params)
	switch {
	case err != nil:
		return modern, err
	case v != "":
		return modern, nil
	case sess.legacy:
		return legacy, nil
	}
	return modern, &rpcError{Code: codeInvalidParams,
		Message: "_meta lacks " + metaVersion + "; send it (" + Version + ") or open with initialize (" + LegacyVersion + ")"}
}

// replyTo answers one request. It returns nil for a notification or a
// response, which get no reply.
func (s *Server) replyTo(ctx context.Context, m *message, sess *session) *reply {
	if m.Method == "" {
		return nil
	}
	e, err := classify(m, sess)
	if m.isNotification() {
		return nil // initialized and cancelled are acted on by the transport
	}
	if err != nil {
		return errorReply(m.ID, err)
	}
	var res any
	if e == legacy {
		res, err = s.legacyMethod(ctx, m, sess)
	} else {
		res, err = s.modernMethod(ctx, m)
	}
	if err != nil {
		return errorReply(m.ID, err)
	}
	return resultReply(m.ID, res)
}

func (s *Server) modernMethod(ctx context.Context, m *message) (any, *rpcError) {
	var res map[string]any
	var err *rpcError
	switch m.Method {
	case "server/discover":
		res = map[string]any{"supportedVersions": []string{Version}, "capabilities": map[string]any{"tools": map[string]any{}},
			"ttlMs": listTTL, "cacheScope": "public", "_meta": map[string]any{metaServerInfo: s.info()}}
	case "tools/list":
		res = map[string]any{"tools": s.toolList(), "ttlMs": listTTL, "cacheScope": "public"}
	case "tools/call":
		res, err = s.call(ctx, m.Params)
	default:
		return nil, &rpcError{Code: codeMethodNotFound, Message: "method not found: " + m.Method}
	}
	if err != nil {
		return nil, err
	}
	res["resultType"] = "complete"
	return res, nil
}

func (s *Server) legacyMethod(ctx context.Context, m *message, sess *session) (any, *rpcError) {
	switch m.Method {
	case "initialize":
		sess.legacy = true
		return map[string]any{"protocolVersion": LegacyVersion, "capabilities": map[string]any{"tools": map[string]any{}},
			"serverInfo": s.info()}, nil
	case "ping":
		return map[string]any{}, nil
	case "tools/list":
		return map[string]any{"tools": s.toolList()}, nil
	case "tools/call":
		return s.call(ctx, m.Params)
	}
	return nil, &rpcError{Code: codeMethodNotFound, Message: "method not found: " + m.Method}
}

func resultReply(id json.RawMessage, res any) *reply {
	b, err := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": id, "result": res})
	if err != nil {
		// Only a tool's structured content can fail to encode.
		return errorReply(id, &rpcError{Code: codeInternal, Message: "the tool's result is not JSON: " + err.Error()})
	}
	return &reply{body: b}
}

func errorReply(id json.RawMessage, e *rpcError) *reply {
	if id == nil {
		id = json.RawMessage("null")
	}
	// An error holds a code, a message and string data: it always encodes.
	b, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": id, "error": e})
	return &reply{body: b, code: e.Code}
}
