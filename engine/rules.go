// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package engine

import (
	"context"
	"errors"

	"github.com/sebastienrousseau/draft/config"
)

// Rules is an engine without a model. A run with it quotes its source's
// abstract, which no engine is asked for, so it can be made on a machine no
// model fits: qwen3.5:4b holds 5.6 of an 8 GB laptop's memory (docs/memory.md).
type Rules struct{}

// Name is what the engine is called in settings and records.
func (Rules) Name() string { return config.EngineRules }

// resolvedModel says that there is none.
func (Rules) resolvedModel() string { return "none" }

// Generate refuses: an empty answer could pass for approval.
func (Rules) Generate(context.Context, Request) (Result, error) {
	return Result{}, errors.New("the rules engine has no model to ask; choose another --engine for that")
}
