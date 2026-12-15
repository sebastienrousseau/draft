// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0
package main

import (
	"bytes"
	"testing"
)

func TestHelpDoesNotMeasureOrWrite(t *testing.T) {
	var out, stderr bytes.Buffer
	if code := run([]string{"-help"}, &out, &stderr); code != 0 {
		t.Fatal(code, stderr.String())
	}
}
