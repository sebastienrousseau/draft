// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package contrast

import "testing"

type pair struct{ name, said, source string }

func TestASentenceThatSaysTheOppositeIsFound(t *testing.T) {
	for _, p := range []pair{
		{"a contrary verb", "Aggregating reorderings increased the communication between nodes.", "They reduced the communication between nodes by aggregating reorderings."},
		{"a contrary adjective", "The scheduler finds circuits with more qubit reorderings.", "The scheduler finds circuits with fewer qubit reorderings."},
		{"a denied verb", "Pruning does not improve recall on noisy queries.", "Pruning improves recall on noisy queries."},
		{"a denial taken away", "Remote servers enforce client authentication.", "Remote servers do not enforce client authentication."},
		{"a failure to", "The parser fails to recover deeply nested tables.", "The parser recovers deeply nested tables."},
		{"a lack", "The archive lacks signed build manifests.", "The archive holds signed build manifests."},
		{"a contraction", "Remote servers don’t enforce client authentication.", "Remote servers enforce client authentication."},
		{"two things changed over", "The baseline outperforms the proposed method.", "The proposed method outperforms the baseline."},
		{"a contrary comparison", "Interpolation runs slower than quadrature.", "Interpolation runs faster than quadrature."},
		{"a verb in y", "Noise amplified drift in the sensor.", "Noise suppressed drift in the sensor."},
	} {
		if !Reverses(Read(p.said), Read(p.source)) {
			t.Errorf("%s: %q is not found against %q", p.name, p.said, p.source)
		}
	}
}

func TestASentenceThatAgreesIsLeftAlone(t *testing.T) {
	for _, p := range []pair{
		{"other words", "Merging reorderings lowered the communication between nodes.", "They reduced the communication between nodes by aggregating reorderings."},
		{"a double denial", "Pruning never fails to improve recall on noisy queries.", "Pruning improves recall on noisy queries."},
		{"another amount", "In training on images RMSNorm needs less memory.", "In training on images RMSNorm needs more time."},
		{"a denial of something else", "Keys it did not hold were refused.", "The gateway refused keys."},
		{"a comparison told from the other side", "The baseline runs slower than the proposed method.", "The proposed method runs faster than the baseline."},
		{"two comparisons", "The proposed method outperforms the baseline and the baseline outperforms chance.", "The baseline outperforms the proposed method."},
		{"no comparison", "The proposed method was tried.", "The baseline outperforms the proposed method, by far."},
		{"a denial in other words", "The benefit of joint training on that axis remains unquantified.", "The study does not quantify the benefit of joint training on that axis."},
		{"a part left out", "The preview frame shows the anchor object.", "The preview frame shows the anchor object without occluding it with the held tool."},
		{"nearly the same words", "The check made before the first handshake call changed nothing.", "The check made before the first handshake call, changed nothing."},
		{"both sides said", "Recall improves with depth.", "Recall improves with depth on clean queries and worsens with depth on noisy queries."},
		{"nothing in common", "Bees prefer clover.", "Servers reject expired tokens."},
		{"nothing", "", ""},
	} {
		if Reverses(Read(p.said), Read(p.source)) {
			t.Errorf("%s: %q is reported against %q", p.name, p.said, p.source)
		}
	}
}

func TestSayingMoreThanTheSourceIsNamed(t *testing.T) {
	for _, tc := range []struct{ want, said, source string }{
		{"never", "The filter never misses an alarm.", "The filter found the alarm in the trial."},
		{"proof", "This proves that caching helps.", "The runs suggest caching helps."},
		{"proof", "Pruning did not help, and this proves harm.", "Pruning helped little."},
		{"the only one", "Fewer tiles are the only way to obtain lazy reorderings.", "Fewer tiles lead to lazy reorderings."},
		{"necessity", "Tube parameterizations must be used.", "Tube parameterizations can be adopted."},
		{"completeness", "The method eliminates communication between nodes.", "The method reduces communication between nodes."},
		{"a large degree", "The method drastically cuts simulation time.", "The method cuts simulation time."},
		{"every case", "Evolution outperforms RL on every benchmark.", "Evolution outperforms RL on AIME."},
		{"every case", "Evolution always outperforms RL.", "Evolution outperforms RL on AIME."},
		{"a cause", "Poor sleep causes headaches.", "Poor sleep was associated with headaches."},
	} {
		if got := Overstates(tc.said, tc.source); got != tc.want {
			t.Errorf("%q against %q: %q, want %q", tc.said, tc.source, got, tc.want)
		}
	}
}

func TestSayingNoMoreThanTheSourceIsLeftAlone(t *testing.T) {
	for _, p := range []pair{
		{"the source goes as far", "The method drastically cuts simulation time.", "The method cuts simulation time by a large factor."},
		{"it is denied", "Reconstruction does not by itself guarantee success.", "Reconstruction alone may give success."},
		{"it is denied once", "The bound guarantees speed, and does not guarantee recall.", "The bound helps speed."},
		{"the word means turned out", "SVD strategies prove more dependable.", "SVD strategies are more reliable."},
		{"context of the claim", "Under load the check runs before every handshake call.", "Under load the check runs."},
		{"a cause in both", "Poor sleep causes headaches.", "Poor sleep is related to headaches, and leads to them."},
		{"a link in both", "Poor sleep is linked to headaches it may be caused by.", "Poor sleep was associated with headaches."},
	} {
		if got := Overstates(p.said, p.source); got != "" {
			t.Errorf("%s: %q is reported as %q", p.name, p.said, got)
		}
	}
}

func TestClosenessIsTheShareOfItsOwnWords(t *testing.T) {
	said, other := Read("Bees prefer white clover."), Read("Most bees visit clover in the spring meadow.")
	if got := said.Closeness(other); got != 50 {
		t.Errorf("closeness is %d, want 50", got)
	}
	if got := Read("").Closeness(other); got != 0 {
		t.Errorf("an empty text's closeness is %d", got)
	}
}

func TestEveryOppositeHasOneSense(t *testing.T) {
	for word, want := range map[string]bool{"increasing": true, "amplified": true, "reducing": false, "refused": false} {
		if got, ok := senses[word]; !ok || got.up != want {
			t.Errorf("%s: %+v, %v", word, got, ok)
		}
	}
}

func TestADenialCountsForTheWordsItCovers(t *testing.T) {
	for before, want := range map[string]bool{
		"":                           false,
		"not":                        true,
		"does not in any of the":     true,
		"does not in any one of the": false,
		"did not say that it is":     false,
		"never does not":             false,
	} {
		if got := denied(wordPat.FindAllString(before, -1)); got != want {
			t.Errorf("after %q: denied %v, want %v", before, got, want)
		}
	}
}

func TestADeniedOppositeIsOnTheOtherSide(t *testing.T) {
	if got := readCues("recall improves"); len(got) != 1 || !got[0].up {
		t.Errorf("cues: %+v", got)
	}
	if got := readCues("recall never improves"); len(got) != 1 || got[0].up {
		t.Errorf("cues: %+v", got)
	}
}

func TestAStemKeepsFourLetters(t *testing.T) {
	for word, want := range map[string]string{
		"rating": "rating", "grading": "grad", "gate": "gate", "scale": "scal", "nested": "nest", "used": "used",
	} {
		if got := stem(word); got != want {
			t.Errorf("stem(%q) = %q, want %q", word, got, want)
		}
	}
}

func TestSubjectsLeaveOutOppositesAndSingleLetters(t *testing.T) {
	if got := subjects([]string{"x", "ox", "higher", "the", "not", "depth"}); len(got) != 2 || got[0] != "ox" || got[1] != "depth" {
		t.Errorf("subjects: %q", got)
	}
}

func TestAContraryPassageMustBeTheCloserByTwo(t *testing.T) {
	for _, tc := range []struct {
		same, opposite int
		want           bool
	}{{0, 2, true}, {0, 1, false}, {1, 2, false}, {1, 3, true}, {2, 3, false}, {3, 2, false}} {
		if got := (&tally{same: tc.same, opposite: tc.opposite}).contrary(2); got != tc.want {
			t.Errorf("%+v: %v", tc, got)
		}
	}
}

func TestAPartNeedsThreeWordsOfItsOwn(t *testing.T) {
	if got := readParts("ox no signed manifests, no signed build manifests"); len(got) != 1 || !got[0].denied || len(got[0].about) != 3 {
		t.Errorf("parts: %+v", got)
	}
}

func TestAComparisonIsReadOnceWithItsOwnSides(t *testing.T) {
	v := readVersus("on images, pruning beats the baseline, by far")
	if v == nil || !v.up || len(v.left) != 1 || !v.left["prun"] || len(v.right) != 1 || !v.right["baselin"] {
		t.Errorf("comparison: %+v", v)
	}
	if v := readVersus("pruning is slower than; quantisation"); v == nil || v.up || len(v.right) != 0 {
		t.Errorf("a comparison without a second side: %+v", v)
	}
}

func TestComparedThingsMayShareNoMoreWordsCrosswise(t *testing.T) {
	side := func(words ...string) map[string]bool { return setOf(words) }
	source := &versus{left: side("a", "b"), right: side("c", "d"), up: true}
	for _, tc := range []struct {
		said versus
		want bool
	}{
		{versus{left: side("c"), right: side("a", "b"), up: true}, true},
		{versus{left: side("a"), right: side("c"), up: false}, true},
		{versus{left: side("a"), right: side("c"), up: true}, false},
		{versus{left: side("c"), right: side("x"), up: true}, false},
		{versus{left: side("c", "a"), right: side("b"), up: true}, true},
		{versus{left: side("c", "a", "b"), right: side("b"), up: true}, false},
		{versus{left: side("c", "b"), right: side("a", "d"), up: true}, false},
	} {
		if got := tc.said.compares(source, true); got != tc.want {
			t.Errorf("%+v: %v, want %v", tc.said, got, tc.want)
		}
	}
}

func TestAmountsOfDifferentThingsAreNotCompared(t *testing.T) {
	of := func(amount bool, after ...string) cue { return cue{amount: amount, after: after} }
	for _, tc := range []struct {
		a, b cue
		want bool
	}{
		{of(true, "memory"), of(true, "time"), true},
		{of(true, "memory", "time"), of(true, "x", "y", "time"), false},
		{of(true, "memory", "x", "time"), of(true, "time"), true},
		{of(true, "memory"), of(true, "x", "y", "z", "memory"), true},
		{of(true), of(true, "time"), false},
		{of(true, "memory"), of(true), false},
		{of(false, "memory"), of(true, "time"), false},
		{of(true, "memory"), of(false, "time"), false},
	} {
		if got := tc.a.ofOther(tc.b); got != tc.want {
			t.Errorf("%+v and %+v: %v, want %v", tc.a, tc.b, got, tc.want)
		}
	}
}

func TestSubjectsBesideBothWordsCountTwice(t *testing.T) {
	a := cue{before: []string{"far", "p", "q"}, after: []string{"r", "s", "far"}}
	b := cue{before: []string{"q", "p", "o"}, after: []string{"s", "r", "u"}}
	if got := a.beside(b); got != 4 {
		t.Errorf("%d subjects beside both, want 4", got)
	}
}

func TestHedgesAreCounted(t *testing.T) {
	for text, want := range map[string]int{
		"The setting appears consistent with the definition.": 1, "The setting is consistent with the definition.": 0,
		"It may be about three.": 2, "Mayor Canning disappeared.": 0, "They return mostly as naive cells.": 1, "": 0,
	} {
		if got := Hedges(text); got != want {
			t.Errorf("%q: %d, want %d", text, got, want)
		}
	}
}

// Six articles of 2026-12-30 told such a claim rightly and were warned about it.
func TestATextWithBothOppositesIsNotTurnedRound(t *testing.T) {
	source := Read("CbC is the worst solution for small system bandwidth and becomes the best approach when the bandwidth is large.")
	if Reverses(Read("CbC moves from worst to best as total system bandwidth grows from small to large."), source) {
		t.Error("a claim told in another order is taken for its opposite")
	}
	if !Reverses(Read("CbC is the best solution for small system bandwidth."), Read("CbC is the worst solution for small system bandwidth.")) {
		t.Error("one opposite alone is missed")
	}
}
