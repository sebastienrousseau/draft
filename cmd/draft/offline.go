// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/sebastienrousseau/draft/config"
	"github.com/sebastienrousseau/draft/internal/memguard"
	"github.com/sebastienrousseau/draft/internal/sandbox"
)

// offlineCheck is sandbox.Check; a variable so a test can stand in for a
// machine that cannot enforce --offline.
var offlineCheck = sandbox.Check

// checkOffline refuses, before any work, an offline run that would use the
// network or that this machine cannot confine: --offline is a guarantee,
// so a run that cannot keep it does not start.
func checkOffline(cfg config.Config, stderr io.Writer) int {
	if !cfg.Offline {
		return 0
	}
	if err := cfg.OfflineConflicts(); err != nil {
		for line := range strings.SplitSeq(err.Error(), "\n") {
			fmt.Fprintln(stderr, "draft: --offline:", line)
		}
		return 2
	}
	if err := offlineCheck(); err != nil {
		fmt.Fprintf(stderr, "draft: --offline cannot be enforced on this machine (%v)\n", err)
		return 2
	}
	return 0
}

// jobContext is cancelled by Ctrl+C or SIGTERM, so an in-flight helper or
// Ollama request is stopped rather than orphaned, and is marked offline
// for an offline run, so every helper the run starts is confined. With a
// DRAFT_MEMORY_BUDGET the memory guard also stops it, reporting to stderr.
func jobContext(cfg config.Config, stderr io.Writer) (context.Context, context.CancelFunc) {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	if cfg.Offline {
		ctx = sandbox.Offline(ctx)
	}
	return guardMemory(ctx, stop, cfg, stderr, liveProbe(cfg), unloadOllama, memguard.DefaultInterval)
}

// offersEngineChoice reports whether the TUI opens on its engine picker.
// A choice there replaces the configured engine, so an offline run, which
// must use Ollama, is not offered one.
func offersEngineChoice(o options, cfg config.Config) bool {
	return o.flags.Engine == "" && !cfg.Offline
}

// doctorOffline reports whether --offline can be enforced here.
func doctorOffline(p probes, row func(status, label, detail string)) {
	if err := p.offline(); err != nil {
		row("--", "offline", "--offline cannot be enforced: "+err.Error())
		return
	}
	row("ok", "offline", "--offline enforced by "+sandbox.Mechanism)
}
