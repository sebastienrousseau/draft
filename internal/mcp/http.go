// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package mcp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"time"
)

// ErrNotLoopback is an address to listen on that is not this machine's
// loopback. The server has no authentication, so anyone who can reach the
// port could run its tools; it listens on loopback only, as the
// specification advises a local server to.
var ErrNotLoopback = errors.New("draft serve listens on loopback only (127.0.0.1, ::1 or localhost)")

// CheckLoopback returns ErrNotLoopback unless addr's host is loopback.
func CheckLoopback(addr string) error {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return err
	}
	if host == "localhost" {
		return nil
	}
	if ip := net.ParseIP(host); ip != nil && ip.IsLoopback() {
		return nil
	}
	return fmt.Errorf("%s: %w", addr, ErrNotLoopback)
}

// ListenAndServe serves the Streamable HTTP transport on addr, a loopback
// address, until ctx ends. ready, when not nil, receives the address bound,
// which tells a caller the port when addr asked for port 0.
func (s *Server) ListenAndServe(ctx context.Context, addr string, ready func(string)) error {
	if err := CheckLoopback(addr); err != nil {
		return err
	}
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	if ready != nil {
		ready(ln.Addr().String())
	}
	return s.serve(ctx, ln)
}

// serve answers on ln until ctx ends, which is not an error, or the
// listener fails, which is.
func (s *Server) serve(ctx context.Context, ln net.Listener) error {
	srv := &http.Server{Handler: s.Handler(), ReadHeaderTimeout: 10 * time.Second}
	go func() {
		<-ctx.Done()
		_ = srv.Close()
	}()
	if err := srv.Serve(ln); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

// Handler is the Streamable HTTP transport: one endpoint, POST only, each
// request answered with one JSON object. Neither revision needs a GET
// stream for tools, and none is offered.
func (s *Server) Handler() http.Handler {
	return http.HandlerFunc(s.serveHTTP)
}

func (s *Server) serveHTTP(w http.ResponseWriter, r *http.Request) {
	if !localOrigin(r.Header.Get("Origin")) {
		// A web page the user visits must not drive the server through
		// their browser (DNS rebinding); the specification requires 403.
		http.Error(w, "forbidden origin", http.StatusForbidden)
		return
	}
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		http.Error(w, "POST only", http.StatusMethodNotAllowed)
		return
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, maxMessage+1))
	if err != nil || len(body) > maxMessage {
		http.Error(w, "message too long or unreadable", http.StatusRequestEntityTooLarge)
		return
	}
	m, bad := decode(body)
	if bad != nil {
		writeReply(w, bad)
		return
	}
	sess := session{legacy: r.Header.Get("MCP-Protocol-Version") == LegacyVersion}
	if e := checkHeaders(r.Header, m); e != nil {
		writeReply(w, errorReply(m.ID, e))
		return
	}
	rep := s.replyTo(r.Context(), m, &sess)
	if rep == nil {
		w.WriteHeader(http.StatusAccepted) // a notification or a response
		return
	}
	writeReply(w, rep)
}

// checkHeaders applies the transport's header rules. A legacy request
// names its revision in MCP-Protocol-Version and needs nothing more;
// initialize precedes that header. A 2026-07-28 request repeats its
// method, tool and version in headers, which must match the body.
func checkHeaders(h http.Header, m *message) *rpcError {
	v := h.Get("MCP-Protocol-Version")
	if m.Method == "" || m.Method == "initialize" || v == LegacyVersion {
		return nil
	}
	if e := headerVersion(v); e != nil {
		return e
	}
	if body, err := requestVersion(m.Params); err != nil || body != v {
		return &rpcError{Code: codeHeaderMismatch, Message: "MCP-Protocol-Version does not match _meta"}
	}
	if h.Get("Mcp-Method") != m.Method {
		return &rpcError{Code: codeHeaderMismatch, Message: "Mcp-Method does not match the request's method"}
	}
	if m.Method == "tools/call" && h.Get("Mcp-Name") != toolName(m.Params) {
		return &rpcError{Code: codeHeaderMismatch, Message: "Mcp-Name does not match the tool called"}
	}
	return nil
}

// headerVersion refuses a version header that is not 2026-07-28. An absent
// one means 2025-03-26, the older revision says, which this server does
// not speak.
func headerVersion(v string) *rpcError {
	if v == "" {
		v = "2025-03-26"
	}
	if v == Version {
		return nil
	}
	return &rpcError{Code: codeUnsupportedVersion, Message: "unsupported protocol version " + v,
		Data: map[string]any{"supported": []string{Version, LegacyVersion}, "requested": v}}
}

func toolName(params json.RawMessage) string {
	var p callParams
	_ = json.Unmarshal(params, &p)
	return p.Name
}

// localOrigin accepts no Origin (a client that is not a browser) or one
// on this machine's loopback.
func localOrigin(origin string) bool {
	if origin == "" {
		return true
	}
	u, err := url.Parse(origin)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
		return false
	}
	h := u.Hostname()
	if h == "localhost" {
		return true
	}
	ip := net.ParseIP(h)
	return ip != nil && ip.IsLoopback()
}

// writeReply sends a reply with the status the specification gives its
// error: 404 for an unknown method, 400 for a request the server refuses
// to read, 500 for its own failure.
func writeReply(w http.ResponseWriter, r *reply) {
	status := http.StatusOK
	switch r.code {
	case codeMethodNotFound:
		status = http.StatusNotFound
	case codeParse, codeInvalidRequest, codeInvalidParams, codeHeaderMismatch, codeUnsupportedVersion:
		status = http.StatusBadRequest
	case codeInternal:
		status = http.StatusInternalServerError
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = w.Write(r.body)
}
