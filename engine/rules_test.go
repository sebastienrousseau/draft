// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package engine

import (
	"context"
	"testing"

	"github.com/sebastienrousseau/draft/config"
)

func TestTheRulesEngineChoosesAndWritesNothing(t *testing.T) {
	cfg := config.Config{Engine: config.EngineRules}
	if err := Validate(cfg); err != nil {
		t.Fatal(err)
	}
	chain := Chain(cfg)
	if len(chain) != 1 || chain[0].Name() != config.EngineRules || ResolveModel(cfg, chain[0]) != "none" {
		t.Fatalf("chain %v", chain)
	}
	e := Rules{}
	ctx, cancel := context.WithCancel(t.Context())
	res, err := e.Generate(ctx, Request{Kind: KindExtract, Choices: []string{"It is.", "The load fell by 20% in May."}})
	if err != nil || res.Text != `{"facts":["2 result"]}` || !e.SupportsSchema() {
		t.Errorf("chose %q, %v", res.Text, err)
	}
	if res, err := e.Generate(ctx, Request{Kind: KindWrite, Prompt: "Name this."}); err != nil || res.Text != "" {
		t.Errorf("wrote %q, %v", res.Text, err)
	}
	if _, err := e.Generate(ctx, Request{Kind: KindEdit, Prompt: "Is this right?"}); err == nil {
		t.Error("it checked an article")
	}
	cancel()
	for _, req := range []Request{{Kind: KindWrite}, {Kind: KindExtract, Choices: []string{"x"}}} {
		if _, err := e.Generate(ctx, req); err == nil {
			t.Error("a cancelled run went on")
		}
	}
}
