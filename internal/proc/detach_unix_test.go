// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

//go:build unix

package proc

import (
	"os/exec"
	"syscall"
	"testing"
)

// A detached process leads a group of its own, so Ctrl-C at the terminal,
// delivered to draft's group, does not reach it; and it is not bounded, so
// it may outlive the call that started it.
func TestDetachedProcessLeadsItsOwnGroup(t *testing.T) {
	cmd := exec.Command("sleep", "30")
	Detach(cmd)
	if cmd.WaitDelay != 0 || cmd.Cancel != nil {
		t.Errorf("Detach bounded the command: WaitDelay %s, Cancel set %v", cmd.WaitDelay, cmd.Cancel != nil)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = Kill(cmd)
		_ = cmd.Wait()
	})
	pgid, err := syscall.Getpgid(cmd.Process.Pid)
	if err != nil {
		t.Fatal(err)
	}
	if pgid != cmd.Process.Pid || pgid == syscall.Getpgrp() {
		t.Errorf("process group = %d, want its own (%d), not ours (%d)", pgid, cmd.Process.Pid, syscall.Getpgrp())
	}
}
