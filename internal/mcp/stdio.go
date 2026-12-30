// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package mcp

import (
	"bufio"
	"context"
	"encoding/json"
	"io"
	"sync"
)

// maxMessage bounds one message, so a client cannot make the server hold
// an unbounded line.
const maxMessage = 4 << 20

// ServeStdio reads one message a line from r and writes each reply as one
// line to w, until r ends. A message over 4 MiB ends the session with
// bufio.ErrTooLong. A tool call runs beside the reading, so a
// notifications/cancelled for it can stop it; its reply is then not sent,
// as the specification asks. Nothing but replies is written to w.
func (s *Server) ServeStdio(ctx context.Context, r io.Reader, w io.Writer) error {
	st := &stdio{server: s, w: w, inflight: map[string]context.CancelFunc{}}
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 64<<10), maxMessage)
	for sc.Scan() {
		if len(sc.Bytes()) > 0 {
			st.receive(ctx, sc.Bytes())
		}
	}
	st.wg.Wait()
	return sc.Err()
}

// stdio is one process's connection: its session, the tool calls still
// running, and the lock that keeps two replies from interleaving.
type stdio struct {
	server   *Server
	sess     session
	w        io.Writer
	mu       sync.Mutex
	wg       sync.WaitGroup
	inflight map[string]context.CancelFunc
}

func (st *stdio) receive(ctx context.Context, line []byte) {
	m, bad := decode(line)
	if bad != nil {
		st.write(bad)
		return
	}
	if m.Method == "notifications/cancelled" {
		st.cancel(m.Params)
		return
	}
	if m.Method != "tools/call" || m.isNotification() {
		// Everything but a tool call is answered at once and in order,
		// which also keeps initialize ahead of what follows it.
		st.write(st.server.replyTo(ctx, m, &st.sess))
		return
	}
	st.start(ctx, m)
}

// start runs a tool call in its own goroutine, cancellable by its id.
func (st *stdio) start(ctx context.Context, m *message) {
	callCtx, cancel := context.WithCancel(ctx)
	key := string(m.ID)
	st.mu.Lock()
	st.inflight[key] = cancel
	sess := st.sess
	st.mu.Unlock()
	st.wg.Add(1)
	go func() {
		defer st.wg.Done()
		defer cancel()
		r := st.server.replyTo(callCtx, m, &sess)
		st.mu.Lock()
		defer st.mu.Unlock()
		if _, live := st.inflight[key]; !live {
			return // cancelled: the client expects no reply
		}
		delete(st.inflight, key)
		st.writeLocked(r)
	}()
}

func (st *stdio) cancel(params json.RawMessage) {
	var p struct {
		RequestID json.RawMessage `json:"requestId"`
	}
	if json.Unmarshal(params, &p) != nil || p.RequestID == nil {
		return // an invalid cancellation is ignored
	}
	st.mu.Lock()
	defer st.mu.Unlock()
	if cancel, ok := st.inflight[string(p.RequestID)]; ok {
		delete(st.inflight, string(p.RequestID))
		cancel()
	}
}

func (st *stdio) write(r *reply) {
	st.mu.Lock()
	defer st.mu.Unlock()
	st.writeLocked(r)
}

// writeLocked writes one reply line. json.Marshal escapes newlines, so a
// reply is always one line. A write error means the client has gone; the
// read side ends with it.
func (st *stdio) writeLocked(r *reply) {
	if r == nil {
		return
	}
	_, _ = st.w.Write(append(r.body, '\n'))
}
