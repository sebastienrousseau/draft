// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package resolve

import (
	"strings"
	"testing"
)

// Records keep both surnames, or the particle, where an entry gives one.
func TestAnAuthorWithTwoSurnames(t *testing.T) {
	const entry = "Lemes, S. D., Cruz, J. A., Renzo, A. D., & MACHADO, V. (2020). Coastal tides and marshes. Ocean Letters, 24(2), 294-296."
	for name, want := range map[string]bool{"Santos Cruz": true, "Di Renzo": true, "de Almeida Machado": true, "Santos Costa": false, "de la Paz": false, "Voss": false} {
		w := Work{Title: "Coastal tides and marshes", Authors: []string{"Lemes", name}, Year: 2020}
		if got := !strings.Contains(strings.Join(Differences(ref(entry), w), ""), "leaves out"); got != want {
			t.Errorf("%s: named %v", name, got)
		}
	}
}

// When no author is named in full, the list is written in a way draft cannot
// read, and one surname in it does not make the others left out.
func TestAnUnreadableListOfAuthors(t *testing.T) {
	w := Work{Title: "Coastal tides and marshes", Authors: []string{"Voss Marin", "Kavya GM", "Sharma KK"}, Year: 2023}
	if d := Differences(ref("Voss, S., GM, K. and KK, S. (2023) 'Coastal tides and marshes', Ocean Letters, 7(1), pp. 1-5."), w); len(d) > 0 {
		t.Error(d)
	}
}

// "van" is in many entries and names nobody; a surname of four letters does.
func TestAParticleIsNoSurname(t *testing.T) {
	in := []string{"van", "ruiz", "tides"}
	for name, want := range map[string]bool{"van Dijk": false, "Ruiz Marin": true} {
		if got := oneSurname(in, words(name)); got != want {
			t.Errorf("%s: %v", name, got)
		}
	}
}
