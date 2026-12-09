// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

//go:build !darwin && !linux

package sandbox

import (
	"errors"
	"os/exec"
	"testing"
)

func TestUnsupportedPlatformRefuses(t *testing.T) {
	cmd := exec.Command("true")
	confine(cmd)
	if err := cmd.Run(); !errors.Is(err, ErrUnsupported) {
		t.Fatalf("confined Run = %v, want ErrUnsupported", err)
	}
	if err := Check(); !errors.Is(err, ErrUnsupported) {
		t.Fatalf("Check = %v, want ErrUnsupported", err)
	}
}
