// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package memguard

import (
	"errors"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"testing"
)

// commands answers each helper command from a table, keyed by its line.
func commands(t *testing.T, table map[string]string) func(string, ...string) ([]byte, error) {
	return func(name string, args ...string) ([]byte, error) {
		line := strings.Join(append([]string{name}, args...), " ")
		out, ok := table[line]
		if !ok {
			return nil, errors.New("exit status 1: " + line)
		}
		return []byte(out), nil
	}
}

func files(table map[string]string) func(string) ([]byte, error) {
	return func(path string) ([]byte, error) {
		if s, ok := table[path]; ok {
			return []byte(s), nil
		}
		return nil, os.ErrNotExist
	}
}

func TestTotalByPlatform(t *testing.T) {
	darwin := Probe{GOOS: "darwin", Run: commands(t, map[string]string{"sysctl -n hw.memsize": "8589934592\n"})}
	if got, err := darwin.Total(); err != nil || got != 8*gib {
		t.Errorf("darwin = %d, %v", got, err)
	}
	linux := Probe{GOOS: "linux", Read: files(map[string]string{"/proc/meminfo": "MemTotal:        8048284 kB\nMemFree: 1 kB\n"})}
	if got, err := linux.Total(); err != nil || got != 8048284*1024 {
		t.Errorf("linux = %d, %v", got, err)
	}
	if _, err := (Probe{GOOS: "windows"}).Total(); err == nil || !strings.Contains(err.Error(), "windows") {
		t.Errorf("windows err = %v", err)
	}
	if _, err := (Probe{GOOS: "darwin", Run: commands(t, nil)}).Total(); err == nil {
		t.Error("a failing sysctl gave a total")
	}
	if _, err := (Probe{GOOS: "linux", Read: files(nil)}).Total(); err == nil {
		t.Error("an unreadable meminfo gave a total")
	}
}

func TestFieldReadsProcLines(t *testing.T) {
	if got, err := field("MemTotal: 4\n", "MemTotal:"); err != nil || got != 4096 {
		t.Errorf("a figure without its unit = %d, %v", got, err)
	}
	if _, err := field("MemFree: 1 kB\n", "MemTotal:"); err == nil {
		t.Error("no MemTotal line, no error")
	}
	if _, err := field("MemTotal: lots kB\n", "MemTotal:"); err == nil {
		t.Error("an unreadable figure, no error")
	}
}

func TestDarwinSampleSumsTheRunnersAndReadsSwap(t *testing.T) {
	p := Probe{GOOS: "darwin", Pattern: DefaultPattern, Run: commands(t, map[string]string{
		"pgrep -f " + DefaultPattern: "101\n102\n",
		"footprint -p 101":           "ollama [101]: 64-bit\n\tphys_footprint: 3192 MB\n\tphys_footprint_peak: 3300 MB\n",
		"ps -o rss= -p 101":          "  118864\n",
		"footprint -p 102":           "\tphys_footprint: 236 MB\n",
		"ps -o rss= -p 102":          "787728\n",
		"sysctl vm.swapusage":        "vm.swapusage: total = 3072.00M  used = 2118.50M  free = 953.50M  (encrypted)\n",
	})}
	u, err := p.Sample()
	if err != nil {
		t.Fatal(err)
	}
	// The MLX runner counts by footprint, the llama.cpp one by RSS.
	if u.Process != 3192<<20+787728<<10 || u.Swap != int64(2118.5*(1<<20)) {
		t.Errorf("sample %+v", u)
	}
}

func TestNoRunnerIsNoMemory(t *testing.T) {
	p := Probe{GOOS: "darwin", Pattern: DefaultPattern, Run: commands(t, map[string]string{"sysctl vm.swapusage": "used = 0.00M"})}
	if u, err := p.Sample(); err != nil || u.Process != 0 {
		t.Errorf("sample %+v, %v", u, err)
	}
}

func TestLinuxSampleReadsProc(t *testing.T) {
	p := Probe{GOOS: "linux", Pattern: DefaultPattern,
		Run: commands(t, map[string]string{"pgrep -f " + DefaultPattern: "7\n"}),
		Read: files(map[string]string{
			"/proc/7/status": "Name: ollama\nVmRSS:   2048 kB\n",
			"/proc/meminfo":  "SwapTotal: 4096 kB\nSwapFree: 1024 kB\n",
		})}
	if u, err := p.Sample(); err != nil || u.Process != 2048*1024 || u.Swap != 3072*1024 {
		t.Errorf("sample %+v, %v", u, err)
	}
}

func TestASampleThatCannotReadFails(t *testing.T) {
	for name, p := range map[string]Probe{
		"windows":         {GOOS: "windows"},
		"footprint fails": {GOOS: "darwin", Pattern: "x", Run: commands(t, map[string]string{"pgrep -f x": "1"})},
		"footprint junk":  {GOOS: "darwin", Pattern: "x", Run: commands(t, map[string]string{"pgrep -f x": "1", "footprint -p 1": "nothing"})},
		"ps fails":        {GOOS: "darwin", Pattern: "x", Run: commands(t, map[string]string{"pgrep -f x": "1", "footprint -p 1": "phys_footprint: 1 MB"})},
		"ps junk":         {GOOS: "darwin", Pattern: "x", Run: commands(t, map[string]string{"pgrep -f x": "1", "footprint -p 1": "phys_footprint: 1 MB", "ps -o rss= -p 1": "?"})},
		"swap fails":      {GOOS: "darwin", Pattern: "x", Run: commands(t, nil)},
		"swap junk":       {GOOS: "darwin", Pattern: "x", Run: commands(t, map[string]string{"sysctl vm.swapusage": "?"})},
		"status unread":   {GOOS: "linux", Pattern: "x", Run: commands(t, map[string]string{"pgrep -f x": "1"}), Read: files(nil)},
		"no swap total":   {GOOS: "linux", Pattern: "x", Run: commands(t, nil), Read: files(map[string]string{"/proc/meminfo": "SwapFree: 1 kB\n"})},
	} {
		if _, err := p.Sample(); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
}

// The real probe answers on this machine.
func TestTheRealProbeMeasuresThisMachine(t *testing.T) {
	if runtime.GOOS != "darwin" && runtime.GOOS != "linux" {
		t.Skip("memory is read on macOS and Linux only")
	}
	run := func(name string, args ...string) ([]byte, error) { return exec.Command(name, args...).Output() }
	p := Probe{GOOS: runtime.GOOS, Run: run, Read: os.ReadFile, Pattern: "no-such-process-for-memguard"}
	if total, err := p.Total(); err != nil || total < gib {
		t.Errorf("total %d, %v", total, err)
	}
	if u, err := p.Sample(); err != nil || u.Process != 0 || u.Swap < 0 {
		t.Errorf("sample %+v, %v", u, err)
	}
}
