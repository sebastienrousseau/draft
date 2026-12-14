// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package mcp

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"strings"
	"testing"
	"time"
)

// A cancelled call stops, and its reply is never sent.
func TestCancelledCallGetsNoReply(t *testing.T) {
	stopped := make(chan struct{})
	block := Tool{Name: "block", InputSchema: json.RawMessage(`{"type":"object"}`), Call: func(ctx context.Context, _ json.RawMessage) Result {
		<-ctx.Done()
		close(stopped)
		return Result{Text: "late"}
	}}
	s := &Server{Name: "draft", Version: "t", Tools: []Tool{block, echo}}
	in, feed := io.Pipe()
	var out bytes.Buffer
	done := make(chan error, 1)
	go func() { done <- s.ServeStdio(context.Background(), in, &out) }()
	write := func(l string) { _, _ = io.WriteString(feed, l+"\n") }
	write(`{"jsonrpc":"2.0","id":7,"method":"tools/call","params":{"name":"block",` + modernMeta + `}}`)
	write(`{"jsonrpc":"2.0","method":"notifications/cancelled","params":{"requestId":7,"reason":"user"}}`)
	select {
	case <-stopped:
	case <-time.After(5 * time.Second):
		t.Fatal("the call was not cancelled")
	}
	write(`{"jsonrpc":"2.0","id":8,"method":"tools/call","params":{"name":"echo","arguments":{"text":"after"},` + modernMeta + `}}`)
	_ = feed.Close()
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out.String(), `"id":7`) || !strings.Contains(out.String(), `"id":8`) {
		t.Errorf("stdout = %s", out.String())
	}
}

func TestOverlongMessageEndsTheSession(t *testing.T) {
	long := strings.Repeat("x", maxMessage+1)
	err := testServer().ServeStdio(context.Background(), strings.NewReader(long+"\n"), io.Discard)
	if !errors.Is(err, bufio.ErrTooLong) {
		t.Errorf("err = %v", err)
	}
}

// Several calls in flight each get exactly one reply, on its own line.
func TestConcurrentCallsReplyOncePerLine(t *testing.T) {
	var in strings.Builder
	for i := range 20 {
		in.WriteString(`{"jsonrpc":"2.0","id":` + itoa(i) + `,"method":"tools/call","params":{"name":"echo","arguments":{"text":"x"},` + modernMeta + "}}\n")
	}
	var out bytes.Buffer
	if err := testServer().ServeStdio(context.Background(), strings.NewReader(in.String()), &out); err != nil {
		t.Fatal(err)
	}
	seen := map[float64]bool{}
	for _, l := range strings.Split(strings.TrimSpace(out.String()), "\n") {
		var m map[string]any
		if json.Unmarshal([]byte(l), &m) != nil {
			t.Fatalf("interleaved or broken line %q", l)
		}
		seen[m["id"].(float64)] = true
	}
	if len(seen) != 20 {
		t.Errorf("%d distinct replies", len(seen))
	}
}

func itoa(i int) string { b, _ := json.Marshal(i); return string(b) }

// A tool whose structured content cannot be encoded is an internal error,
// not an empty line.
func TestUnencodableResultIsAnInternalError(t *testing.T) {
	bad := Tool{Name: "bad", InputSchema: json.RawMessage(`{"type":"object"}`), Call: func(context.Context, json.RawMessage) Result {
		return Result{Text: "x", Structured: map[string]any{"f": func() {}}}
	}}
	s := &Server{Name: "draft", Version: "t", Tools: []Tool{bad}}
	var out bytes.Buffer
	_ = s.ServeStdio(context.Background(), strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"bad",`+modernMeta+"}}\n"), &out)
	var m map[string]any
	if json.Unmarshal(out.Bytes(), &m) != nil || errCode(m) != -32603 {
		t.Errorf("stdout = %q", out.String())
	}
}
