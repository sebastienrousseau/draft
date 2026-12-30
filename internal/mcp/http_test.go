// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package mcp

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func post(t *testing.T, body string, headers map[string]string) (*http.Response, map[string]any) {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/mcp", strings.NewReader(body))
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	testServer().Handler().ServeHTTP(rec, req)
	res := rec.Result()
	var m map[string]any
	_ = json.NewDecoder(res.Body).Decode(&m)
	return res, m
}

func modernHeaders(method, name string) map[string]string {
	h := map[string]string{"MCP-Protocol-Version": Version, "Mcp-Method": method, "Content-Type": "application/json"}
	if name != "" {
		h["Mcp-Name"] = name
	}
	return h
}

func TestHTTPModernCall(t *testing.T) {
	res, m := post(t, `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"echo","arguments":{"text":"hi"},`+modernMeta+`}}`, modernHeaders("tools/call", "echo"))
	if res.StatusCode != 200 || res.Header.Get("Content-Type") != "application/json" || result(t, m)["isError"] != false {
		t.Errorf("%d %v", res.StatusCode, m)
	}
}

func TestHTTPLegacyFlow(t *testing.T) {
	res, m := post(t, legacyInit, nil)
	if res.StatusCode != 200 || result(t, m)["protocolVersion"] != LegacyVersion || res.Header.Get("Mcp-Session-Id") != "" {
		t.Errorf("initialize: %d %v (no session is minted)", res.StatusCode, m)
	}
	res, m = post(t, `{"jsonrpc":"2.0","id":2,"method":"tools/list"}`, map[string]string{"MCP-Protocol-Version": LegacyVersion})
	if res.StatusCode != 200 || result(t, m)["tools"] == nil {
		t.Errorf("tools/list: %d %v", res.StatusCode, m)
	}
	res, _ = post(t, `{"jsonrpc":"2.0","method":"notifications/initialized"}`, map[string]string{"MCP-Protocol-Version": LegacyVersion})
	if res.StatusCode != http.StatusAccepted {
		t.Errorf("notification: %d", res.StatusCode)
	}
}

func TestHTTPHeaderRules(t *testing.T) {
	call := `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"echo","arguments":{"text":"hi"},` + modernMeta + `}}`
	cases := []struct {
		name    string
		body    string
		headers map[string]string
		status  int
		code    float64
	}{
		{"no version header", `{"jsonrpc":"2.0","id":1,"method":"tools/list"}`, nil, 400, -32022},
		{"unknown version header", call, map[string]string{"MCP-Protocol-Version": "2030-01-01"}, 400, -32022},
		{"method header differs", call, modernHeaders("tools/list", "echo"), 400, -32020},
		{"name header differs", call, modernHeaders("tools/call", "other"), 400, -32020},
		{"name header missing", call, modernHeaders("tools/call", ""), 400, -32020},
		{"header and _meta differ", `{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{}}`, modernHeaders("tools/list", ""), 400, -32020},
		{"unknown method", `{"jsonrpc":"2.0","id":1,"method":"resources/list","params":{` + modernMeta + `}}`, modernHeaders("resources/list", ""), 404, -32601},
		{"not JSON", `{`, nil, 400, -32700},
		{"invalid params", `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"","arguments":{},` + modernMeta + `}}`, modernHeaders("tools/call", ""), 400, -32602},
	}
	for _, c := range cases {
		res, m := post(t, c.body, c.headers)
		if res.StatusCode != c.status || errCode(m) != c.code {
			t.Errorf("%s: %d %v, want %d %v", c.name, res.StatusCode, m, c.status, c.code)
		}
	}
}

func TestHTTPInternalErrorIs500(t *testing.T) {
	bad := Tool{Name: "bad", InputSchema: json.RawMessage(`{"type":"object"}`), Call: func(context.Context, json.RawMessage) Result {
		return Result{Structured: map[string]any{"f": func() {}}}
	}}
	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"bad",`+modernMeta+`}}`))
	for k, v := range modernHeaders("tools/call", "bad") {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	(&Server{Name: "d", Version: "t", Tools: []Tool{bad}}).Handler().ServeHTTP(rec, req)
	if rec.Code != 500 {
		t.Errorf("%d", rec.Code)
	}
}

func TestHTTPRefusesForeignOriginsAndOtherMethods(t *testing.T) {
	for _, origin := range []string{"https://evil.example", "null", "file://x", "http://192.168.1.2:8080", "%zz"} {
		res, _ := post(t, legacyInit, map[string]string{"Origin": origin})
		if res.StatusCode != http.StatusForbidden {
			t.Errorf("origin %q: %d", origin, res.StatusCode)
		}
	}
	for _, origin := range []string{"http://localhost:3000", "http://127.0.0.1", "https://[::1]:8443"} {
		if res, _ := post(t, legacyInit, map[string]string{"Origin": origin}); res.StatusCode != 200 {
			t.Errorf("origin %q: %d", origin, res.StatusCode)
		}
	}
	for _, method := range []string{http.MethodGet, http.MethodDelete} {
		rec := httptest.NewRecorder()
		testServer().Handler().ServeHTTP(rec, httptest.NewRequest(method, "/", nil))
		if rec.Code != http.StatusMethodNotAllowed || rec.Header().Get("Allow") != "POST" {
			t.Errorf("%s: %d", method, rec.Code)
		}
	}
	rec := httptest.NewRecorder()
	testServer().Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(strings.Repeat(" ", maxMessage+1))))
	if rec.Code != http.StatusRequestEntityTooLarge {
		t.Errorf("overlong body: %d", rec.Code)
	}
}

func TestServeRefusesNonLoopbackBind(t *testing.T) {
	for _, addr := range []string{"0.0.0.0:7777", ":7777", "192.168.1.2:7777", "[::]:7777", "example.org:7777"} {
		if err := testServer().ListenAndServe(context.Background(), addr, nil); !errors.Is(err, ErrNotLoopback) {
			t.Errorf("%s: %v", addr, err)
		}
	}
	if err := CheckLoopback("no-port"); err == nil {
		t.Error("an address without a port was accepted")
	}
	for _, addr := range []string{"127.0.0.1:7777", "[::1]:7777", "localhost:7777"} {
		if err := CheckLoopback(addr); err != nil {
			t.Errorf("%s: %v", addr, err)
		}
	}
}

// The listener serves until its context ends, and reports the port it got.
func TestListenAndServeOnLoopback(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	addrs := make(chan string, 1)
	done := make(chan error, 1)
	go func() { done <- testServer().ListenAndServe(ctx, "127.0.0.1:0", func(a string) { addrs <- a }) }()
	addr := <-addrs
	res, err := http.Post("http://"+addr+"/", "application/json", strings.NewReader(legacyInit))
	if err != nil {
		t.Fatal(err)
	}
	b, _ := io.ReadAll(res.Body)
	_ = res.Body.Close()
	if !strings.Contains(string(b), LegacyVersion) {
		t.Errorf("%s", b)
	}
	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Error(err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("did not stop")
	}
}

// failing is a listener whose Accept fails at once.
type failing struct{ net.Listener }

func (failing) Accept() (net.Conn, error) { return nil, errors.New("accept failed") }
func (failing) Close() error              { return nil }

func TestAFailingListenerStopsTheServer(t *testing.T) {
	taken, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer taken.Close()
	if err := testServer().ListenAndServe(context.Background(), taken.Addr().String(), nil); err == nil {
		t.Error("listened on a port already taken")
	}
	if err := testServer().serve(context.Background(), failing{}); err == nil || !strings.Contains(err.Error(), "accept failed") {
		t.Errorf("serve = %v", err)
	}
}
