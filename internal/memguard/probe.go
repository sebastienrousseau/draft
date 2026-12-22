// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package memguard

import (
	"bufio"
	"errors"
	"regexp"
	"strconv"
	"strings"
)

// DefaultPattern finds the processes that hold an Ollama model, as pgrep -f
// matches their command lines: Ollama 0.40 runs an MLX model in "ollama
// runner --model ..." and a GGUF one in its bundled "llama-server --model
// ..." (seen 2026-12-22 for qwen3.5:4b and lfm2.5-thinking:1.2b).
const DefaultPattern = "(ollama runner|llama-server) --model"

// Probe reads memory from the operating system through Run (a helper
// command) and Read (a file), so each platform's path is testable anywhere.
// Pattern finds the model server's processes, as pgrep -f matches them.
type Probe struct {
	GOOS    string
	Run     func(name string, args ...string) ([]byte, error)
	Read    func(path string) ([]byte, error)
	Pattern string
}

// Total is the machine's physical memory.
func (p Probe) Total() (int64, error) {
	switch p.GOOS {
	case "darwin":
		out, err := p.Run("sysctl", "-n", "hw.memsize")
		if err != nil {
			return 0, err
		}
		return strconv.ParseInt(strings.TrimSpace(string(out)), 10, 64)
	case "linux":
		return p.meminfo("MemTotal:")
	}
	return 0, errors.New("not known on " + p.GOOS)
}

// Sample is the model server's memory and the swap in use now.
func (p Probe) Sample() (Usage, error) {
	if p.GOOS != "darwin" && p.GOOS != "linux" {
		return Usage{}, errors.New("not known on " + p.GOOS)
	}
	process, err := p.processMemory()
	if err != nil {
		return Usage{}, err
	}
	swap, err := p.swapUsed()
	return Usage{Process: process, Swap: swap}, err
}

// processMemory sums the footprint of every process Pattern matches; none
// running (pgrep's "no match") is zero, as when no model is loaded yet.
// macOS's phys_footprint counts MLX memory, which RSS leaves out.
func (p Probe) processMemory() (int64, error) {
	out, _ := p.Run("pgrep", "-f", p.Pattern)
	var total int64
	for _, pid := range strings.Fields(string(out)) {
		n, err := p.pidMemory(pid)
		if err != nil {
			return 0, err
		}
		total += n
	}
	return total, nil
}

func (p Probe) pidMemory(pid string) (int64, error) {
	if p.GOOS == "linux" {
		b, err := p.Read("/proc/" + pid + "/status")
		if err != nil {
			return 0, err
		}
		return field(string(b), "VmRSS:")
	}
	out, err := p.Run("footprint", "-p", pid)
	if err != nil {
		return 0, err
	}
	fp, err := footprint(string(out))
	if err != nil {
		return 0, err
	}
	out, err = p.Run("ps", "-o", "rss=", "-p", pid)
	if err != nil {
		return 0, err
	}
	kib, err := strconv.ParseInt(strings.TrimSpace(string(out)), 10, 64)
	if err != nil {
		return 0, errors.New("no resident size in ps's output")
	}
	// Each runner hides its memory from one measure: MLX's Metal memory is
	// in phys_footprint and not RSS (4,061 MB against 116 MB), llama.cpp's
	// memory-mapped weights are in RSS and not phys_footprint (788 MB
	// against 236 MB). The larger is the model's.
	return max(fp, kib*1024), nil
}

var footprintPat = regexp.MustCompile(`(?m)^\s*phys_footprint:\s*([\d.]+)\s*([KMG]B)`)

// footprint reads the phys_footprint line of footprint(1).
func footprint(s string) (int64, error) {
	m := footprintPat.FindStringSubmatch(s)
	if m == nil {
		return 0, errors.New("no phys_footprint in footprint's output")
	}
	n, _ := strconv.ParseFloat(m[1], 64) // the pattern admits only a number
	unit := map[string]float64{"KB": 1 << 10, "MB": 1 << 20, "GB": 1 << 30}[m[2]]
	return int64(n * unit), nil
}

var swapPat = regexp.MustCompile(`used = ([\d.]+)M`)

func (p Probe) swapUsed() (int64, error) {
	if p.GOOS == "linux" {
		total, err := p.meminfo("SwapTotal:")
		if err != nil {
			return 0, err
		}
		free, err := p.meminfo("SwapFree:")
		return total - free, err
	}
	out, err := p.Run("sysctl", "vm.swapusage")
	if err != nil {
		return 0, err
	}
	m := swapPat.FindStringSubmatch(string(out))
	if m == nil {
		return 0, errors.New("no swap figure in vm.swapusage")
	}
	mib, _ := strconv.ParseFloat(m[1], 64) // the pattern admits only a number
	return int64(mib * (1 << 20)), nil
}

func (p Probe) meminfo(name string) (int64, error) {
	b, err := p.Read("/proc/meminfo")
	if err != nil {
		return 0, err
	}
	return field(string(b), name)
}

// field reads a "Name: N kB" line, as /proc gives them, in bytes.
func field(s, name string) (int64, error) {
	sc := bufio.NewScanner(strings.NewReader(s))
	for sc.Scan() {
		f := strings.Fields(sc.Text())
		if len(f) >= 2 && f[0] == name {
			kib, err := strconv.ParseInt(f[1], 10, 64)
			return kib * 1024, err
		}
	}
	return 0, errors.New("no " + strings.TrimSuffix(name, ":") + " line")
}
