// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package engine

import (
	"testing"

	"github.com/sebastienrousseau/draft/config"
)

func TestTheRulesEngineAnswersNothing(t *testing.T) {
	cfg := config.Config{Engine: config.EngineRules}
	if err := Validate(cfg); err != nil {
		t.Fatal(err)
	}
	chain := Chain(cfg)
	if len(chain) != 1 || chain[0].Name() != config.EngineRules || ResolveModel(cfg, chain[0]) != "none" {
		t.Fatalf("chain %v", chain)
	}
	for _, kind := range []Kind{KindExtract, KindWrite, KindEdit} {
		if res, err := (Rules{}).Generate(t.Context(), Request{Kind: kind, Prompt: "Is this right?"}); err == nil || res.Text != "" {
			t.Errorf("%v: answered %q", kind, res.Text)
		}
	}
}
