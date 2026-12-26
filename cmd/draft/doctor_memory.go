// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"context"
	"fmt"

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

// commandOutput runs a helper the way every helper runs: through
// sandbox.Command, so it is confined whenever the run is offline.
func commandOutput(name string, args ...string) ([]byte, error) {
	return sandbox.Command(context.Background(), name, args...).Output()
}
