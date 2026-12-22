// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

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

// physicalMemory reads the machine's memory from the operating system,
// through run and read so each platform's path is testable anywhere.
func physicalMemory(goos string, run func(string, ...string) ([]byte, error), read func(string) ([]byte, error)) (uint64, error) {
	switch goos {
	case "darwin":
		out, err := run("sysctl", "-n", "hw.memsize")
		if err != nil {
			return 0, err
		}
		return strconv.ParseUint(strings.TrimSpace(string(out)), 10, 64)
	case "linux":
		b, err := read("/proc/meminfo")
		if err != nil {
			return 0, err
		}
		return parseMeminfo(string(b))
	}
	return 0, errors.New("not known on " + goos)
}

// parseMeminfo reads MemTotal, which /proc/meminfo gives in KiB.
func parseMeminfo(s string) (uint64, error) {
	sc := bufio.NewScanner(strings.NewReader(s))
	for sc.Scan() {
		f := strings.Fields(sc.Text())
		if len(f) >= 2 && f[0] == "MemTotal:" {
			kib, err := strconv.ParseUint(f[1], 10, 64)
			return kib * 1024, err
		}
	}
	return 0, errors.New("no MemTotal in /proc/meminfo")
}

// commandOutput runs a helper the way every helper runs: through
// sandbox.Command, so it is confined whenever the run is offline.
func commandOutput(name string, args ...string) ([]byte, error) {
	return sandbox.Command(context.Background(), name, args...).Output()
}
