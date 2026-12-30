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
	runDoctor(doctorConfig(t), p, &out)
	if !strings.Contains(out.String(), "memory") || !strings.Contains(out.String(), "8 GiB") {
		t.Errorf("report lacks the memory row:\n%s", out.String())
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
	if _, err := defaultProbes().freeMemory(); err != nil {
		t.Logf("freeMemory returned error (acceptable in restricted container): %v", err)
	}
}

func TestDoctorReportsProfileLowFreeRAMAndOlmOCRWarning(t *testing.T) {
	cfg := doctorConfig(t)
	cfg.MemoryBudget = "1/3"
	p := healthyProbes()
	p.freeMemory = func() (uint64, error) { return 900 << 20, nil }
	var rows []string
	doctorMemoryProfile(cfg, p, func(status, label, detail string) {
		rows = append(rows, status+"|"+label+"|"+detail)
	})
	joined := strings.Join(rows, "\n")
	for _, want := range []string{"ok|profile|tight (qwen3.5:2b-q4_K_M)", "--|free memory|", "< 1.5 GiB"} {
		if !strings.Contains(joined, want) {
			t.Errorf("rows lack %q:\n%s", want, joined)
		}
	}

	// 8gb profile includes the reference digest.
	cfg.MemoryBudget = ""
	rows = nil
	doctorMemoryProfile(cfg, p, func(status, label, detail string) {
		rows = append(rows, status+"|"+label+"|"+detail)
	})
	if !strings.Contains(strings.Join(rows, "\n"), "@7f3251fa6878") {
		t.Errorf("8gb profile row lacks digest: %v", rows)
	}
	noRow := func(_, _, _ string) { t.Error("a memory probe with no answer emitted a row") }
	doctorProfileRow(cfg, nil, noRow)
	doctorProfileRow(cfg, func() (uint64, error) { return 0, errors.New("no sysctl") }, noRow)
	if got := profileBudgetBytes("not-a-budget", 8<<30); got != 0 {
		t.Errorf("invalid budget bytes = %d, want 0", got)
	}
}
