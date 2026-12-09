// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package sandbox

import (
	"os/exec"
	"syscall"
	"testing"
)

// proc.Bound sets SysProcAttr before a helper is confined; confining must
// add to it, not replace it.
func TestConfineKeepsExistingAttributes(t *testing.T) {
	cmd := exec.Command("true")
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	confine(cmd)
	a := cmd.SysProcAttr
	if !a.Setpgid || a.Cloneflags&syscall.CLONE_NEWNET == 0 || a.Cloneflags&syscall.CLONE_NEWUSER == 0 {
		t.Errorf("SysProcAttr = %+v", a)
	}
}
