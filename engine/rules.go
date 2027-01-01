// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package engine

import (
	"context"
	"errors"

	"github.com/sebastienrousseau/draft/config"
	"github.com/sebastienrousseau/draft/internal/picks"
)

// Rules is an engine without a model: it chooses sentences by their words. A
// digest quotes and writes nothing, so it can be made on a machine no model
// fits: qwen3.5:4b holds 5.6 of an 8 GB laptop's memory (docs/memory.md).
type Rules struct{}

// Name is what the engine is called in settings and records.
func (Rules) Name() string { return config.EngineRules }

// resolvedModel says that there is none.
func (Rules) resolvedModel() string { return "none" }

// SupportsSchema is true so the pipeline asks for sentences by number.
func (Rules) SupportsSchema() bool { return true }

// Generate answers which of req.Choices state something. It has no title or
// heading to offer, and the digest then does without one. What it is asked to
// check or edit it refuses, since an empty answer could pass for approval.
func (Rules) Generate(ctx context.Context, req Request) (Result, error) {
	if req.Kind == KindEdit {
		return Result{}, errors.New("the rules engine checks and edits nothing; choose another --engine for that")
	}
	if len(req.Choices) == 0 {
		return Result{}, ctx.Err()
	}
	return Result{Text: picks.Choose(req.Choices)}, ctx.Err()
}
