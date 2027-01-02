// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package memguard

import (
	"errors"
	"testing"
)

func TestMalformedMemoryFiguresAreAnError(t *testing.T) {
	const vmOut = `Mach Virtual Memory Statistics: (page size of 16384 bytes)
Pages free:                               12000.
Pages active:                            180000.
Pages inactive:                           48000.
Pages speculative:                         4000.
`
	darwin := Probe{
		GOOS: "darwin",
		Run:  func(string, ...string) ([]byte, error) { return []byte(vmOut), nil },
	}
	got, err := darwin.Free()
	if err != nil || got != (12000+48000+4000)*16384 {
		t.Fatalf("darwin Free() = %d, %v", got, err)
	}

	badDarwin := Probe{
		GOOS: "darwin",
		Run:  func(string, ...string) ([]byte, error) { return []byte("empty"), nil },
	}
	if _, err := badDarwin.Free(); err == nil {
		t.Error("expected error for malformed vm_stat output")
	}

	errDarwin := Probe{
		GOOS: "darwin",
		Run:  func(string, ...string) ([]byte, error) { return nil, errors.New("vm_stat failed") },
	}
	if _, err := errDarwin.Free(); err == nil {
		t.Error("expected error when vm_stat fails")
	}

	linux := Probe{
		GOOS: "linux",
		Read: func(string) ([]byte, error) {
			return []byte("MemTotal: 8000000 kB\nMemFree: 500000 kB\nMemAvailable: 2048000 kB\n"), nil
		},
	}
	if got, err := linux.Free(); err != nil || got != 2048000*1024 {
		t.Fatalf("linux Free() = %d, %v", got, err)
	}

	linuxFallback := Probe{
		GOOS: "linux",
		Read: func(string) ([]byte, error) {
			return []byte("MemTotal: 8000000 kB\nMemFree: 512000 kB\n"), nil
		},
	}
	if got, err := linuxFallback.Free(); err != nil || got != 512000*1024 {
		t.Fatalf("linux MemFree fallback = %d, %v", got, err)
	}

	win := Probe{GOOS: "windows"}
	if _, err := win.Free(); err == nil {
		t.Error("expected error on unsupported OS")
	}
}
