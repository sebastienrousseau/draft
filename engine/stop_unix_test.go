// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

//go:build unix

package engine

import (
	"os/exec"
	"syscall"
	"testing"
	"time"
)

// A reaper that never reports the exit must not hold the caller forever:
// stopUnanswered still kills the server and gives up waiting after its
// bounded grace period.
func TestStopUnansweredGivesUpWaitingOnASilentReaper(t *testing.T) {
	cmd := exec.Command("sleep", "30")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	began := time.Now()
	stopUnanswered(cmd, make(chan struct{}))
	if waited := time.Since(began); waited < 2*time.Second {
		t.Errorf("returned after %s, before the grace period", waited)
	}
	err := cmd.Wait()
	exit, ok := err.(*exec.ExitError)
	if !ok {
		t.Fatalf("wait = %v, want the killed process's exit", err)
	}
	if ws, _ := exit.Sys().(syscall.WaitStatus); ws.Signal() != syscall.SIGKILL {
		t.Errorf("exit = %v, want SIGKILL", exit)
	}
}
