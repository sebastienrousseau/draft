// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"context"
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/sebastienrousseau/draft/config"
	"github.com/sebastienrousseau/draft/internal/memguard"
	"github.com/sebastienrousseau/draft/internal/sandbox"
)

// eightGiB is the largest machine size the offline measurements cover: a
// machine reporting a little under it (firmware reserves some) still counts.
const eightGiB = 8 << 30

// doctorMemory reports the machine's memory and what P1.55 measured a local
// run to need on it. It never blocks a run: the measurement is guidance, and
// only the 8 GiB case has one (docs/memory.md).
func doctorMemory(memory func() (uint64, error), row func(status, label, detail string)) {
	total, err := memory()
	if err != nil {
		row("--", "memory", "could not read the machine's memory: "+err.Error())
		return
	}
	size := fmt.Sprintf("%d GiB", (total+(1<<29))>>30)
	if total <= eightGiB {
		row("--", "memory", size+": a local run took 38 to 55 min a paper and left 3 to 8% free; "+
			"keep one request at a time and close other apps (docs/memory.md)")
		return
	}
	row("ok", "memory", size+"; local runs are not measured above 8 GiB (docs/memory.md)")
}

// doctorMemoryProfile reports the recommended local memory profile for this
// machine (P1.50) and warns when free RAM is below 1.5 GiB before a local run
// (P1.57).
func doctorMemoryProfile(cfg config.Config, p probes, row func(status, label, detail string)) {
	doctorProfileRow(cfg, p.memory, row)
	doctorFreeMemoryRow(p.freeMemory, row)
}

func doctorProfileRow(cfg config.Config, memory func() (uint64, error), row func(status, label, detail string)) {
	if memory == nil {
		return
	}
	total, err := memory()
	if err != nil || total == 0 {
		return
	}
	prof := config.ProfileForMemory(total, profileBudgetBytes(cfg.MemoryBudget, int64(total)))
	detail := prof.Name + " (" + prof.WriteModel
	if prof.Digest != "" {
		detail += " @" + prof.Digest
	}
	row("ok", "profile", detail+")")
}

func profileBudgetBytes(raw string, total int64) uint64 {
	if strings.TrimSpace(raw) == "" {
		return 0
	}
	b, err := memguard.ParseBudget(raw, total)
	if err != nil {
		return 0
	}
	return uint64(b) // ParseBudget gives no error only for a size above zero
}

func doctorFreeMemoryRow(freeMemory func() (uint64, error), row func(status, label, detail string)) {
	if freeMemory == nil {
		return
	}
	if free, err := freeMemory(); err == nil && free > 0 && free < config.MinFreeLocalRAM {
		row("--", "free memory", fmt.Sprintf("%s free (< 1.5 GiB): close apps or use --profile tight before a local run", memguard.GiB(int64(free))))
	}
}

// commandOutput runs a helper the way every helper runs: through
// sandbox.Command, so it is confined whenever the run is offline.
func commandOutput(name string, args ...string) ([]byte, error) {
	return sandbox.Command(context.Background(), systemTool(name), args...).Output()
}

// systemTools is where macOS keeps sysctl. cron does not look there.
const systemTools = "/usr/sbin"

// systemTool is name, or its full path when only systemTools holds it.
func systemTool(name string) string {
	if _, err := exec.LookPath(name); err != nil {
		if full, err := exec.LookPath(filepath.Join(systemTools, name)); err == nil {
			return full
		}
	}
	return name
}
