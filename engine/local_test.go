// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package engine

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/sebastienrousseau/draft/config"
)

// api:local speaks OpenAI Chat Completions to a server on this machine
// (llama-server, mlx_lm.server, oMLX): no key, thinking off, and any
// thinking the server returns anyway is cut before the answer.
func TestLocalEngineSpeaksOpenAIToALoopbackServer(t *testing.T) {
	var got map[string]any
	var auth, path string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth, path = r.Header.Get("Authorization"), r.URL.Path
		body, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(body, &got)
		_, _ = io.WriteString(w, `{"choices":[{"message":{"content":"<think>plan</think>\nCLAIM: x"},"finish_reason":"stop"}],"usage":{"prompt_tokens":3,"completion_tokens":2}}`)
	}))
	defer srv.Close()
	e, ok := NewEngine(config.EngineLocal, config.Config{LocalURL: srv.URL + "/v1"})
	if !ok {
		t.Fatal("api:local is not an engine")
	}
	res, err := e.Generate(context.Background(), Request{Prompt: "p", NumPredict: 100})
	if err != nil {
		t.Fatal(err)
	}
	if res.Text != "CLAIM: x" || !res.Usage.Reported {
		t.Errorf("result %+v", res)
	}
	if auth != "" || path != "/v1/chat/completions" {
		t.Errorf("sent Authorization %q to %s", auth, path)
	}
	if _, named := got["model"]; named {
		t.Error("a model was named though none was set; the server's own should be used")
	}
	// llama-server reads chat_template_kwargs; Ollama's /v1 ignores it and
	// reads reasoning_effort "none" (measured 2026-12-22: 1.9 s and an
	// answer, against 6.7 s and an empty content beside its reasoning).
	if kw, _ := got["chat_template_kwargs"].(map[string]any); kw["enable_thinking"] != false || got["reasoning_effort"] != "none" {
		t.Errorf("thinking not turned off both ways: %v", got)
	}
	e, _ = NewEngine(config.EngineLocal, config.Config{LocalURL: srv.URL + "/v1", LocalModel: "qwen3.5-4b"})
	if _, err := e.Generate(context.Background(), Request{Prompt: "p"}); err != nil || got["model"] != "qwen3.5-4b" {
		t.Errorf("model %v, %v", got["model"], err)
	}
	if ResolveModel(config.Config{LocalModel: "m"}, e) != "qwen3.5-4b" {
		t.Error("ResolveModel does not report the local model")
	}
}

func TestLocalEngineRefusesAServerOffThisMachine(t *testing.T) {
	e, _ := NewEngine(config.EngineLocal, config.Config{LocalURL: "http://192.0.2.1:8080/v1"})
	_, err := e.Generate(context.Background(), Request{Prompt: "secret source text"})
	if err == nil || !strings.Contains(err.Error(), "not on this machine") {
		t.Errorf("err = %v", err)
	}
	if err := Validate(config.Config{Engine: config.EngineLocal}); err != nil {
		t.Errorf("api:local does not validate: %v", err)
	}
}

// A server that thought anyway and ran out of tokens answers with
// reasoning and no content; that is an error, never an empty extraction.
func TestALocalAnswerOfOnlyReasoningIsAnError(t *testing.T) {
	for _, field := range []string{"reasoning", "reasoning_content"} {
		_, _, _, err := parseLocal([]byte(`{"choices":[{"message":{"content":"","` + field + `":"Thinking..."},"finish_reason":"length"}]}`))
		if err == nil || !strings.Contains(err.Error(), "only reasoning") {
			t.Errorf("%s: err = %v", field, err)
		}
	}
	if text, _, _, err := parseLocal([]byte(`{"choices":[{"message":{"content":"ok","reasoning":"r"}}]}`)); err != nil || text != "ok" {
		t.Errorf("an answer beside reasoning: %q, %v", text, err)
	}
	if text, _, _, err := parseLocal([]byte(`{"choices":[{"message":{"content":"</think>ok"}}]}`)); err != nil || text != "ok" {
		t.Errorf("an answer after a bare closing tag: %q, %v", text, err)
	}
	if _, _, _, err := parseLocal([]byte(`not json`)); err == nil {
		t.Error("a malformed body was accepted")
	}
}
