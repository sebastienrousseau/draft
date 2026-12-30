// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package engine

import (
	"context"
	"errors"
	"fmt"
	"strings"
)

// newSession opens an agent session in dir and selects the configured model.
func (a *ACP) newSession(ctx context.Context, conn *acpConn, dir string) (string, error) {
	var created struct {
		SessionID string `json:"sessionId"`
	}
	params := map[string]any{"cwd": dir, "mcpServers": []any{}}
	if a.provider.SessionMeta != nil {
		params["_meta"] = a.provider.SessionMeta
	}
	if err := conn.call(ctx, "session/new", params, &created); err != nil {
		return "", fmt.Errorf("%s: session/new: %w", a.provider.Name, err)
	}
	if a.model == "" || a.model == "default" {
		return created.SessionID, nil
	}
	// A model the agent does not know is a configuration error worth
	// surfacing; an agent that lacks the method altogether is not.
	err := conn.call(ctx, "session/set_model", map[string]any{"sessionId": created.SessionID, "modelId": a.model}, nil)
	var rpcErr *acpError
	if err != nil && (!errors.As(err, &rpcErr) || rpcErr.Code != acpMethodNotFound) {
		return "", fmt.Errorf("%s: session/set_model %q: %w", a.provider.Name, a.model, err)
	}
	return created.SessionID, nil
}

// prompt runs one turn in session id and turns what came back into the call's
// outcome. The session's own verdict outranks the reply: a turn that ran a
// tool or passed the output cap was cancelled, and its text is not wanted.
func (a *ACP) prompt(ctx context.Context, conn *acpConn, id string, req Request) (Result, error) {
	sess := conn.openSession(id, req.OnChunk)
	defer conn.closeSession(id)

	var turn struct {
		StopReason string `json:"stopReason"`
	}
	params := map[string]any{
		"sessionId": id,
		"prompt":    []map[string]any{{"type": "text", "text": req.Prompt}},
	}
	err := conn.call(ctx, "session/prompt", params, &turn)
	if verdict := sess.verdict(); verdict != nil {
		return Result{}, fmt.Errorf("%s: %w", a.provider.Name, verdict)
	}
	if err != nil {
		if ctx.Err() != nil {
			// Tell the agent to stop spending on a turn nobody will read.
			conn.notify("session/cancel", map[string]any{"sessionId": id})
			return Result{}, ctx.Err()
		}
		return Result{}, fmt.Errorf("%s: session/prompt: %w", a.provider.Name, err)
	}
	return a.result(ctx, turn.StopReason, sess.text())
}

// result turns a finished turn's stop reason and collected text into the
// call's outcome.
func (a *ACP) result(ctx context.Context, stopReason, text string) (Result, error) {
	switch strings.ToLower(strings.TrimSpace(stopReason)) {
	case "refusal":
		return Result{}, fmt.Errorf("%s: %w", a.provider.Name, ErrRefused)
	case "cancelled":
		if ctx.Err() != nil {
			return Result{}, ctx.Err()
		}
		return Result{}, fmt.Errorf("%s: the agent cancelled the turn", a.provider.Name)
	case "max_tokens", "max_turn_requests":
		return Result{Text: strings.TrimSpace(text), Truncated: true}, nil
	default:
		return Result{Text: strings.TrimSpace(text)}, nil
	}
}
