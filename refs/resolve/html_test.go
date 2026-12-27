// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package resolve

import "testing"

// Crossref writes some names as HTML: "Ocean &amp; Coast Letters".
func TestCrossrefNamesWrittenAsHTML(t *testing.T) {
	works, err := crossrefList([]byte(`{"message":{"items":[{"title":["Tides &amp; marshes"],"container-title":["Ocean &amp; Coast Letters"]}]}}`))
	if err != nil || len(works) != 1 || works[0].Title != "Tides & marshes" || works[0].Venue != "Ocean & Coast Letters" {
		t.Errorf("%+v, %v", works, err)
	}
}
