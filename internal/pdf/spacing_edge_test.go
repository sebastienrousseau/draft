// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pdf

import "testing"

// Reading order may hold a line twice with its spaces in other places. The
// first one is kept, and a line that has as many spaces of its own keeps them.
func TestSpacesAreOnlyTakenFromALineWithMoreOfThem(t *testing.T) {
	const read = "ab cd\nabc d\n"
	for drawn, want := range map[string]string{
		"abcd":    "ab cd",
		"a bcd":   "a bcd",
		"7 abcd":  "7 ab cd",
		"7 a bcd": "7 a bcd",
	} {
		if got := respace(drawn, read); got != want {
			t.Errorf("respace(%q) = %q, want %q", drawn, got, want)
		}
	}
}
