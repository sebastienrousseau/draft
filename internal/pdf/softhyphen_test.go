// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pdf

import "testing"

// A soft hyphen alone stays: at the end of a line it is the only sign that a
// word goes on.
func TestASoftHyphenBehindAHyphenIsDropped(t *testing.T) {
	const page = "(Moye-\u00adRowley, 2003) exam\u00ad\nple"
	if got, want := NormaliseSpace(page), "(Moye-Rowley, 2003) exam\u00ad\nple"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
