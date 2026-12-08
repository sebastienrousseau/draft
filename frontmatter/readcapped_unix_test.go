// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

//go:build unix

package frontmatter

import (
	"strings"
	"testing"
)

// A file whose size Stat cannot tell (a device reports zero) is still held
// to the limit by the read itself.
func TestReadCappedHoldsTheLimitWhenStatCannotTell(t *testing.T) {
	_, err := readCapped("/dev/zero", 16)
	if err == nil || !strings.Contains(err.Error(), "exceeds the 16 byte limit") {
		t.Errorf("err = %v", err)
	}
}
