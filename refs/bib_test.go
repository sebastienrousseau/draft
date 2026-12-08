// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package refs

import "testing"

// The venue in an entry's reference text is the first of journal,
// booktitle, publisher and howpublished that the entry gives.
func TestFromBibTeXTakesTheFirstVenueGiven(t *testing.T) {
	list := FromBibTeX(mustParseBib(t, `@inproceedings{a, author={Ada Lovelace}, title={Notes}, booktitle={Proc. Engines}, publisher={Taylor}, year={1843}}`), "refs.bib")
	if got, want := list[0].Raw, "Ada Lovelace. Notes. Proc. Engines, 1843."; got != want {
		t.Errorf("Raw = %q, want %q", got, want)
	}
}
