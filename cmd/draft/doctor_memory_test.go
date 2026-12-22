// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"errors"
	"strings"
	"testing"
)

// An 8 GiB machine is the one draft has measured offline, so the doctor
// says what to expect there: the time a paper takes and how little memory a
// run leaves free.
func TestDoctorGivesMeasuredGuidanceOnEightGiB(t *testing.T) {
	var got []string
	row := func(status, label, detail string) { got = append(got, status+"|"+label+"|"+detail) }
	doctorMemory(func() (uint64, error) { return 8 << 30, nil }, row)
	if len(got) != 1 {
		t.Fatalf("rows = %q, want one", got)
	}
	for _, want := range []string{"--|memory|8 GiB", "38 to 55 min", "one request at a time", "docs/memory.md"} {
		if !strings.Contains(got[0], want) {
			t.Errorf("row %q lacks %q", got[0], want)
		}
	}
}

// Above 8 GiB nothing has been measured, and the doctor must not pretend
// otherwise.
func TestDoctorSaysLargerMachinesAreUnmeasured(t *testing.T) {
	var got string
	doctorMemory(func() (uint64, error) { return 16 << 30, nil }, func(status, label, detail string) { got = status + "|" + label + "|" + detail })
	if !strings.HasPrefix(got, "ok|memory|16 GiB") || !strings.Contains(got, "not measured above 8 GiB") {
		t.Errorf("row = %q", got)
	}
}

func TestDoctorReportsUnknownMemory(t *testing.T) {
	var got string
	doctorMemory(func() (uint64, error) { return 0, errors.New("no sysctl") }, func(status, label, detail string) { got = status + "|" + label + "|" + detail })
	if got != "--|memory|could not read the machine's memory: no sysctl" {
		t.Errorf("row = %q", got)
	}
}

// The doctor's report carries the memory row.
func TestDoctorReportIncludesMemory(t *testing.T) {
	var out strings.Builder
	p := healthyProbes()
	runDoctor(doctorCfg(t), p, &out)
	if !strings.Contains(out.String(), "memory") || !strings.Contains(out.String(), "8 GiB") {
		t.Errorf("report lacks the memory row:\n%s", out.String())
	}
}

func TestParseMeminfo(t *testing.T) {
	got, err := parseMeminfo("MemTotal:        8048284 kB\nMemFree: 1 kB\n")
	if err != nil || got != 8048284*1024 {
		t.Errorf("parseMeminfo = %d, %v", got, err)
	}
	if _, err := parseMeminfo("MemFree: 1 kB\n"); err == nil {
		t.Error("no MemTotal line, no error")
	}
	// /proc/meminfo may give the figure without its unit.
	if got, err := parseMeminfo("MemTotal: 4\n"); err != nil || got != 4096 {
		t.Errorf("MemTotal without a unit = %d, %v", got, err)
	}
	if _, err := parseMeminfo("MemTotal: lots kB\n"); err == nil {
		t.Error("unreadable MemTotal, no error")
	}
}

func TestPhysicalMemoryByPlatform(t *testing.T) {
	sysctl := func(name string, args ...string) ([]byte, error) {
		if name != "sysctl" || strings.Join(args, " ") != "-n hw.memsize" {
			t.Errorf("ran %s %v", name, args)
		}
		return []byte("8589934592\n"), nil
	}
	meminfo := func(path string) ([]byte, error) {
		if path != "/proc/meminfo" {
			t.Errorf("read %s", path)
		}
		return []byte("MemTotal: 4 kB\n"), nil
	}
	if got, err := physicalMemory("darwin", sysctl, nil); err != nil || got != 8<<30 {
		t.Errorf("darwin = %d, %v", got, err)
	}
	if got, err := physicalMemory("linux", nil, meminfo); err != nil || got != 4096 {
		t.Errorf("linux = %d, %v", got, err)
	}
	if _, err := physicalMemory("windows", nil, nil); err == nil || !strings.Contains(err.Error(), "windows") {
		t.Errorf("windows err = %v", err)
	}
	fail := errors.New("boom")
	if _, err := physicalMemory("darwin", func(string, ...string) ([]byte, error) { return nil, fail }, nil); !errors.Is(err, fail) {
		t.Errorf("darwin failure = %v", err)
	}
	if _, err := physicalMemory("linux", nil, func(string) ([]byte, error) { return nil, fail }); !errors.Is(err, fail) {
		t.Errorf("linux failure = %v", err)
	}
}

// The real probe answers on this machine without panicking; its value is
// the operating system's, so only its shape is checked.
func TestDefaultMemoryProbeRuns(t *testing.T) {
	if got, err := defaultProbes().memory(); err == nil && got == 0 {
		t.Error("memory probe returned 0 bytes without an error")
	}
	if out, err := commandOutput("go", "version"); err != nil || !strings.HasPrefix(string(out), "go version") {
		t.Errorf("commandOutput = %q, %v", out, err)
	}
}
