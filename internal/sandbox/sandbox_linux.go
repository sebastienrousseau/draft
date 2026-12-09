// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package sandbox

import (
	"os"
	"os/exec"
	"syscall"
)

// Mechanism names what enforces --offline here, for messages and --doctor.
const Mechanism = "a Linux network namespace"

// confine starts cmd in a new user namespace, which lets an unprivileged
// process create the new network namespace it also starts in. That
// namespace has only its own loopback, which is down, so the helper can
// reach nothing, not even the host's loopback. The user and group map to
// themselves, so files the helper writes belong to the user as before.
// Where a distribution forbids unprivileged user namespaces, Start fails,
// and Check reports it before a run begins.
func confine(cmd *exec.Cmd) {
	if cmd.SysProcAttr == nil {
		cmd.SysProcAttr = &syscall.SysProcAttr{}
	}
	a := cmd.SysProcAttr
	a.Cloneflags |= syscall.CLONE_NEWUSER | syscall.CLONE_NEWNET
	a.UidMappings = []syscall.SysProcIDMap{{ContainerID: os.Getuid(), HostID: os.Getuid(), Size: 1}}
	a.GidMappings = []syscall.SysProcIDMap{{ContainerID: os.Getgid(), HostID: os.Getgid(), Size: 1}}
	a.GidMappingsEnableSetgroups = false
}
