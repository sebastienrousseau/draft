// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package support

import (
	"math"
	"strings"
	"testing"
)

func TestPassageScoreTiesKeepTheFirstSourceSpan(t *testing.T) {
	first := "first " + strings.Repeat("alpha ", 100)
	second := "other " + strings.Repeat("alpha ", 100)
	first, second = strings.TrimSpace(first), strings.TrimSpace(second)
	got := Passages(first+"\n\n"+second, "alpha", len(first))
	if len(got) != 1 || got[0] != first {
		t.Fatalf("tie selected %+v", got)
	}
}

func TestParagraphWindowsKeepExactFullWindows(t *testing.T) {
	for _, text := range []string{strings.Repeat("a", 400) + "\n\n" + strings.Repeat("b", 498), strings.Repeat("a", 800) + " " + strings.Repeat("b", 99)} {
		got := split(text)
		if len(got) != 1 || got[0] != text || len(got[0]) != 900 {
			t.Fatalf("split %d bytes into lengths %+v", len(text), got)
		}
	}
}

func TestParagraphThatWouldOverflowStartsAnotherWindow(t *testing.T) {
	first, second := strings.Repeat("a", 400), strings.Repeat("b", 500)
	got := split(first + "\n\n" + second)
	if len(got) != 2 || got[0] != first || got[1] != second {
		t.Fatalf("split %+v", got)
	}
}

func TestWindowCutAlwaysMakesProgress(t *testing.T) {
	for _, para := range []string{" " + strings.Repeat("x", 900), strings.Repeat(string([]byte{0x80}), 901)} {
		if cut := windowCut(para); cut <= 0 || cut > 900 {
			t.Fatalf("non-progressing window %d", cut)
		}
	}
}

func TestWindowCutUsesSentenceEndsBeyondTheMidpoint(t *testing.T) {
	atMidpoint := strings.Repeat("a", 450) + ". " + strings.Repeat("b", 300) + " " + strings.Repeat("c", 148)
	if got := windowCut(atMidpoint); got != 752 {
		t.Fatalf("midpoint cut %d, want later space752", got)
	}
	afterMidpoint := strings.Repeat("a", 451) + ". " + strings.Repeat("b", 448)
	if got := windowCut(afterMidpoint); got != 452 {
		t.Fatalf("sentence cut %d", got)
	}
}

func TestBM25NormalisesByTheAverageDocumentLength(t *testing.T) {
	got := rank([]string{"alpha", "alpha beta gamma delta"}, map[string]bool{"alpha": true})
	want := []float64{0.24163097888355428, 0.1463895711484307}
	for i := range want {
		if math.Abs(got[i]-want[i]) > 1e-12 {
			t.Fatalf("score%d=%g want%g", i, got[i], want[i])
		}
	}
}
