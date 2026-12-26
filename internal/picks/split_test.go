// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package picks

import (
	"strings"
	"testing"
)

// A block with no full stop, such as a table read as text, must not cost the
// square of its length: joining what has been read at every word did, and the
// fuzzer stalled on it.
func TestSplitDoesNotJoinAtEveryWord(t *testing.T) {
	block := strings.Repeat("word ", 2000)
	if n := testing.AllocsPerRun(5, func() { split(block) }); n > 20 {
		t.Errorf("%v allocations for one sentence of 2,000 words", n)
	}
}
