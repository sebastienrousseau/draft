// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

//go:build !darwin && !linux

package sandbox

import "os/exec"

// Mechanism names what enforces --offline here, for messages and --doctor.
const Mechanism = "no sandbox"

// confine makes cmd fail to start, since there is nothing to confine it
// with.
func confine(cmd *exec.Cmd) {
	cmd.Err = ErrUnsupported
}
