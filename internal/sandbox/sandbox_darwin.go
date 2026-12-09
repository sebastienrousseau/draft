// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package sandbox

import "os/exec"

// Mechanism names what enforces --offline here, for messages and --doctor.
const Mechanism = "sandbox-exec"

// sandboxExec is named by its full path so a sandbox-exec earlier on PATH
// cannot stand in for the system's.
const sandboxExec = "/usr/bin/sandbox-exec"

// profile denies every network operation, loopback and the DNS resolver's
// socket included: a helper has no use for any of them, and loopback can
// reach a local proxy as easily as Ollama. Python's multiprocessing and
// the readers still run under it (checked on 2026-12-09).
const profile = "(version 1)(allow default)(deny network*)"

// confine runs cmd under sandbox-exec, which applies the profile and then
// replaces itself with the command, so the process draft signals and waits
// for is still the helper. A command whose lookup failed keeps cmd.Err,
// which Start reports before it looks at Path.
func confine(cmd *exec.Cmd) {
	cmd.Args = append([]string{sandboxExec, "-p", profile, cmd.Path}, cmd.Args[1:]...)
	cmd.Path = sandboxExec
}
