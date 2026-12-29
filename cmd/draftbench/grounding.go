// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"encoding/json"
	"path/filepath"

	"github.com/sebastienrousseau/draft/bench/grounding"
)

type groundingLeaderboard struct {
	Schema   string                  `json:"schema"`
	Markdown string                  `json:"markdown"`
	Systems  []grounding.SuiteReport `json:"systems"`
}

func measureGrounding(o settings) ([]byte, error) {
	corpusDir := o.cases
	if corpusDir == "" {
		corpusDir = filepath.Join("claims", "testdata", "corpus")
	}
	cases, err := grounding.LoadRepositoryCorpus(corpusDir)
	if err != nil {
		return nil, err
	}
	grounded := grounding.EvaluateGrounded(cases, "draft (quote-verified)")
	singlePrompt := grounding.EvaluateUngatedBaseline(cases, "single-prompt baseline (ungated)")
	board := groundingLeaderboard{
		Schema:   "draft.grounding-leaderboard/v1",
		Markdown: grounding.RenderLeaderboardMarkdown(grounded, singlePrompt),
		Systems:  []grounding.SuiteReport{grounded, singlePrompt},
	}
	data, _ := json.MarshalIndent(board, "", "  ")
	return append(data, '\n'), nil
}
