// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package contrast

import "testing"

// No text contradicts itself, says more than itself, or shares more than all
// of its words with another.
func FuzzATextAgreesWithItself(f *testing.F) {
	f.Add("Recall rose, but precision did not fall.", "Precision fell while recall rose.")
	f.Add("X outperforms Y; Y is not better than X.", "Y beats X.")
	f.Add("It may possibly help, never harm.", "")
	f.Add("ο χρόνος δεν αυξήθηκε\x80 higher lower higher", "not not no")
	f.Fuzz(func(t *testing.T, a, b string) {
		x, y := Read(a), Read(b)
		if Reverses(x, x) {
			t.Errorf("%q contradicts itself", a)
		}
		if more := Overstates(a, a); more != "" {
			t.Errorf("%q says more than itself: %s", a, more)
		}
		if c := x.Closeness(y); c < 0 || c > 100 {
			t.Errorf("closeness of %q to %q = %d", a, b, c)
		}
		Reverses(x, y)
		Overstates(a, b)
	})
}
