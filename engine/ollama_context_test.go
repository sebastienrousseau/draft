// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package engine

import (
	"encoding/json"
	"strings"
	"testing"
)

func contextLengthOf(t *testing.T, o *Ollama, req Request) int {
	t.Helper()
	body, err := o.requestBody(req)
	if err != nil {
		t.Fatal(err)
	}
	var payload struct {
		Options struct {
			NumCtx int `json:"num_ctx"`
		} `json:"options"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		t.Fatal(err)
	}
	return payload.Options.NumCtx
}

// On 2026-12-22 the article's opening prompt measured 7,755 tokens against
// an 8,192 context: Ollama left its 1,030-token answer 437 tokens and cut
// it short, and the whole-article retry was refused outright. A call whose
// prompt and answer need more than the configured context gets more.
func TestAPromptLargerThanTheContextGetsALargerOne(t *testing.T) {
	o := &Ollama{numCtx: 8192, numPred: 4096}
	if got := contextLengthOf(t, o, Request{Prompt: "short", NumPredict: 512}); got != 8192 {
		t.Errorf("a prompt that fits: num_ctx %d, want the configured 8192", got)
	}
	// 33,584 characters, the measured opening, and its 1,030-token answer.
	opening := Request{Prompt: strings.Repeat("x", 33584), NumPredict: 1030}
	got := contextLengthOf(t, o, opening)
	if need := 33584*10/charsPerTenTokens + 1030; got < need || got%contextStep != 0 {
		t.Errorf("the opening: num_ctx %d, want a multiple of %d of at least %d", got, contextStep, need)
	}
	// The measured section-shortening prompt, 13,803 characters, is the
	// call that failed at a 4,096 context.
	if got := contextLengthOf(t, &Ollama{numCtx: 4096, numPred: 4096}, Request{Prompt: strings.Repeat("x", 13803), NumPredict: 1199}); got != 6144 {
		t.Errorf("a shortening at a 4,096 context: num_ctx %d, want 6144", got)
	}
	if got := contextLengthOf(t, &Ollama{numCtx: 65536, numPred: 4096}, opening); got != 65536 {
		t.Errorf("a context set past the ceiling: num_ctx %d, want it kept", got)
	}
	if got := contextLengthOf(t, o, Request{Prompt: strings.Repeat("x", 1<<20), NumPredict: 1030}); got != maxContext {
		t.Errorf("a prompt past every context: num_ctx %d, want the %d ceiling", got, maxContext)
	}
}

// Ollama reloads the model whenever num_ctx changes. Going back down after
// each long prompt reloaded it seven times in one article (2026-12-22) and
// grew swap by 0.8 GiB; once raised, the context stays raised.
func TestARaisedContextIsKept(t *testing.T) {
	o := &Ollama{numCtx: 4096, numPred: 4096}
	if got := contextLengthOf(t, o, Request{Prompt: strings.Repeat("x", 13803), NumPredict: 1199}); got != 6144 {
		t.Fatalf("raised to %d, want 6144", got)
	}
	if got := contextLengthOf(t, o, Request{Prompt: "short", NumPredict: 512}); got != 6144 {
		t.Errorf("a short prompt after it: num_ctx %d, want the raised 6144 kept", got)
	}
}

// A call that needs exactly the context it has keeps it, and one that
// needs exactly a step more gets that step, not the one after.
func TestAContextIsSizedToTheExactNeed(t *testing.T) {
	if got := contextLengthOf(t, &Ollama{numCtx: 5000, numPred: 8192}, Request{NumPredict: 5000}); got != 5000 {
		t.Errorf("a call needing exactly the configured 5,000: num_ctx %d, want 5000", got)
	}
	if got := contextLengthOf(t, &Ollama{numCtx: 4096, numPred: 8192}, Request{NumPredict: 6144}); got != 6144 {
		t.Errorf("a call needing exactly 6,144: num_ctx %d, want 6144", got)
	}
}
