// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package engine

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/sebastienrousseau/draft/config"
)

func TestCappedReaderRejectsTheNextReadAtTheLimit(t *testing.T) {
	r := &cappedReader{r: strings.NewReader("abc"), left: 2}
	buf := make([]byte, 2)
	if n, err := r.Read(buf); n != 2 || err != nil || string(buf) != "ab" {
		t.Fatalf("%q %d %v", buf, n, err)
	}
	if n, err := r.Read(buf); n != 0 || !errors.Is(err, ErrOutputTooLarge) {
		t.Fatalf("exhausted read %d %v", n, err)
	}
}

// A provider that writes without end is stopped once it passes the cap,
// whatever format it speaks, and the call says why rather than waiting for
// its timeout. The helper writes 8 MiB against a 1 MiB cap.
func TestProviderOutputIsCappedInTotal(t *testing.T) {
	orig := providerOutputLimit
	providerOutputLimit = 1 << 20
	t.Cleanup(func() { providerOutputLimit = orig })
	for _, name := range []string{"cursor-agent", "codex", "claude"} { // text and both event streams
		t.Run(name, func(t *testing.T) {
			withExec("flood", func() {
				s, _ := NewSession(name, config.Config{CallTimeout: 20 * time.Second})
				start := time.Now()
				_, err := s.Generate(context.Background(), Request{Prompt: "x"})
				if !errors.Is(err, ErrOutputTooLarge) {
					t.Errorf("Generate = %v, want ErrOutputTooLarge", err)
				}
				if d := time.Since(start); d > 10*time.Second {
					t.Errorf("returned after %s: the flood was read to the timeout", d)
				}
			})
		})
	}
}

// An Ollama server that streams without stopping is held to the same cap.
func TestOllamaOutputIsCappedInTotal(t *testing.T) {
	orig := providerOutputLimit
	providerOutputLimit = 1 << 20
	t.Cleanup(func() { providerOutputLimit = orig })
	line := []byte(`{"response":"` + strings.Repeat("x", 1000) + `","done":false}` + "\n")
	o := ollamaFor(t, func(w http.ResponseWriter, r *http.Request) {
		for range 8 << 10 {
			if _, err := w.Write(line); err != nil {
				return
			}
		}
	})
	res, err := o.Generate(context.Background(), Request{Kind: KindWrite})
	if !errors.Is(err, ErrOutputTooLarge) {
		t.Errorf("Generate = %v (%d bytes), want ErrOutputTooLarge", err, len(res.Text))
	}
}

// An ACP agent's turn is held to the same cap on the text it streams, and
// the turn is cancelled rather than read until the call times out.
func TestACPOutputIsCappedInTotal(t *testing.T) {
	orig := providerOutputLimit
	providerOutputLimit = 1 << 20
	t.Cleanup(func() { providerOutputLimit = orig })
	withExec("acp-agent", func() {
		a := acpEngine(t, config.Config{})
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		res, err := a.Generate(ctx, Request{Prompt: "FLOOD"})
		if !errors.Is(err, ErrOutputTooLarge) {
			t.Fatalf("Generate = %v (%d bytes), want ErrOutputTooLarge", err, len(res.Text))
		}
	})
}
