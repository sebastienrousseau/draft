// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package validate

import "testing"

// A phrase whose last possible occurrence is inside a protected span (a
// quotation, say) is not found, even when nothing follows that span.
func TestAPhraseOnlyInsideAProtectedSpanAtTheEndIsNotFound(t *testing.T) {
	if at := indexOutsideProtected("x term", "term", [][]int{{2, 6}}); at != -1 {
		t.Errorf("index = %d, want -1", at)
	}
	if at := indexOutsideProtected("term x term", "term", [][]int{{0, 4}}); at != 7 {
		t.Errorf("index = %d, want the unprotected occurrence at 7", at)
	}
}
