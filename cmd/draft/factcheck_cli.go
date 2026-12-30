// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"

	"github.com/sebastienrousseau/draft/config"
	"github.com/sebastienrousseau/draft/engine"
	"github.com/sebastienrousseau/draft/pipeline"
)

var newFactcheckRunner = pipeline.NewRoutedRunner

const factcheckUsage = "usage: draft factcheck [provider flags] ARTICLE-SET-FILE"

func runFactcheck(args []string, stdout, stderr io.Writer) int {
	stderr = terminalWriter{stderr}
	fs := commandFlags("draft factcheck", factcheckUsage, stderr)
	var flags config.Flags
	addProviderFlags(fs, &flags)
	if code, stop := parseFlags(fs, args); stop {
		return code
	}
	if fs.NArg() != 1 {
		fmt.Fprintln(stderr, factcheckUsage)
		return 2
	}
	cfg := config.Load(flags)
	cfg.Version = version
	if code := checkConfig(cfg, stderr); code != 0 {
		return code
	}
	if err := engine.CheckInstalled(cfg); err != nil {
		fmt.Fprintln(stderr, "draft factcheck:", err)
		return 2
	}
	ctx, stop := jobContext(cfg, stderr)
	defer stop()
	result, err := correctArticleSet(ctx, cfg, fs.Arg(0), stderr)
	if err != nil {
		fmt.Fprintln(stderr, "draft factcheck:", err)
		return 1
	}
	if err := json.NewEncoder(stdout).Encode(result); err != nil {
		fmt.Fprintln(stderr, "draft factcheck: completed, but could not report the result:", err)
		return 1
	}
	return 0
}

type correctionOutcome struct {
	Article string `json:"article"`
	Log     string `json:"log,omitempty"`
	Changes int    `json:"changes"`
}

func correctArticleSet(ctx context.Context, cfg config.Config, path string, stderr io.Writer) (correctionOutcome, error) {
	set, err := loadCorrectionSet(path)
	if err != nil {
		return correctionOutcome{}, err
	}
	workspace, err := reserveCorrection(set)
	if err != nil {
		return correctionOutcome{}, err
	}
	defer workspace.close()
	work := workspace.path
	job, sources, err := set.pinSources(work)
	if err != nil {
		return correctionOutcome{}, err
	}
	if err := set.requireSigning(ctx, cfg); err != nil {
		return correctionOutcome{}, err
	}
	proposal, err := proposeCorrection(ctx, cfg, job, set, stderr)
	if err != nil {
		return correctionOutcome{}, err
	}
	if err := set.unchangedSources(); err != nil {
		return correctionOutcome{}, err
	}
	if err := unchangedCorrections(set.before); err != nil {
		return correctionOutcome{}, err
	}
	if len(proposal.Changes) == 0 {
		return correctionOutcome{Article: set.finalPath}, nil
	}
	outcome, err := set.publish(ctx, cfg, work, proposal, sources)
	workspace.keep = err == nil || correctionRecoveryRequired(err)
	return outcome, err
}

func proposeCorrection(ctx context.Context, cfg config.Config, job pipeline.Job, set *correctionSet, stderr io.Writer) (pipeline.FactcheckResult, error) {
	// Corrections use the pinned archive, not newly discovered papers. All
	// cached claims still traverse the normal quote-verification gate.
	cfg.References.Discover = 0
	cfg.References.Resolve = false
	cfg.References.CheckSupport = false
	events := make(chan pipeline.Event, 256)
	runner := newFactcheckRunner(cfg, events)
	defer func() { _ = runner.Close() }()
	var proposal pipeline.FactcheckResult
	var err error
	go func() {
		proposal, err = runner.ProposeFactcheck(ctx, job, set.body, set.grounding.Derivations)
		close(events)
	}()
	for event := range events {
		if warning, ok := event.(pipeline.WarnEvent); ok {
			fmt.Fprintln(stderr, "draft factcheck: warning:", warning)
		}
	}
	return proposal, err
}
