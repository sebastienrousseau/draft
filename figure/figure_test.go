// SPDX-FileCopyrightText: 2027 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package figure

import (
	"bytes"
	"math"
	"strings"
	"testing"

	"github.com/sebastienrousseau/draft/claims"
)

func TestSpecRejectsUnverifiedValue(t *testing.T) {
	rec := claims.Record{
		Claim:       "Accuracy reached 91.2% on the test split.",
		SourceQuote: "The model reaches 91.2% accuracy on the test split.",
	}
	id := claims.QuoteID(rec.SourceQuote)
	validJSON := `{"type":"bar","title":"Accuracy","unit":"%","baseline":"BM25","series":[{"label":"Ours","value":91.2,"claimID":"` + id + `"},{"label":"Delta","value":4.5,"derived":true}]}`
	spec, err := ParseSpec([]byte(validJSON))
	if err != nil {
		t.Fatalf("ParseSpec: %v", err)
	}
	if err := ValidateSpec(spec, []claims.Record{rec}, []string{"4.5"}); err != nil {
		t.Fatalf("valid spec rejected: %v", err)
	}
	if _, err := ParseSpec([]byte("{bad")); err == nil {
		t.Error("invalid JSON accepted")
	}
	badCases := []struct {
		name string
		spec Spec
	}{
		{"wrong type", Spec{Type: "pie", Title: "T", Baseline: "B", Series: []Point{{Label: "A", Value: 1, ClaimID: id}}}},
		{"empty title", Spec{Type: ChartBar, Baseline: "B", Series: []Point{{Label: "A", Value: 1, ClaimID: id}}}},
		{"empty baseline", Spec{Type: ChartBar, Title: "T", Series: []Point{{Label: "A", Value: 1, ClaimID: id}}}},
		{"empty series", Spec{Type: ChartBar, Title: "T", Baseline: "B"}},
		{"nonzero bar axis", Spec{Type: ChartBar, Title: "T", Baseline: "B", AxisMin: 50, Series: []Point{{Label: "A", Value: 91.2, ClaimID: id}}}},
		{"empty point label", Spec{Type: ChartBar, Title: "T", Baseline: "B", Series: []Point{{Value: 91.2, ClaimID: id}}}},
		{"nan value", Spec{Type: ChartLine, Title: "T", Baseline: "B", Series: []Point{{Label: "A", Value: math.NaN(), ClaimID: id}}}},
		{"unknown claim", Spec{Type: ChartBar, Title: "T", Baseline: "B", Series: []Point{{Label: "A", Value: 91.2, ClaimID: "c0000000000"}}}},
		{"unverified value", Spec{Type: ChartBar, Title: "T", Baseline: "B", Series: []Point{{Label: "A", Value: 99.9, ClaimID: id}}}},
		{"unverified derived", Spec{Type: ChartBar, Title: "T", Baseline: "B", Series: []Point{{Label: "A", Value: 9.9, Derived: true}}}},
	}
	for _, tc := range badCases {
		if err := ValidateSpec(tc.spec, []claims.Record{rec}, []string{"4.5"}); err == nil {
			t.Errorf("%s: expected error", tc.name)
		}
	}
}

func TestSVGIsDeterministic(t *testing.T) {
	if _, err := RenderSVG(Spec{Type: "pie"}); err == nil {
		t.Error("invalid spec rendered")
	}
	bar := Spec{
		Type:     ChartBar,
		Title:    "Latency & Throughput",
		Unit:     "%",
		Baseline: "BM25",
		Series: []Point{
			{Label: "B", Value: 80, ClaimID: "cbbbbbbbbbb"},
			{Label: "A", Value: -1, ClaimID: "caaaaaaaaaa"},
			{Label: "C", Value: 80, ClaimID: "cbbbbbbbbbb"},
		},
	}
	first, err := RenderSVG(bar)
	if err != nil {
		t.Fatalf("RenderSVG bar: %v", err)
	}
	second, err := RenderSVG(bar)
	if err != nil || !bytes.Equal(first, second) {
		t.Fatalf("SVG is not deterministic: err=%v", err)
	}
	for _, want := range []string{
		"<title>Latency &amp; Throughput</title>",
		"<desc>bar chart against baseline BM25</desc>",
		"<metadata><claims>caaaaaaaaaa,cbbbbbbbbbb</claims></metadata>",
		"<rect ",
	} {
		if !strings.Contains(string(first), want) {
			t.Errorf("bar SVG missing %q:\n%s", want, first)
		}
	}
	line := Spec{
		Type:        ChartLine,
		Title:       "Trend",
		Description: "Custom description",
		Baseline:    "v1",
		AxisMin:     0,
		Series:      []Point{{Label: "t1", Value: 10, ClaimID: "c1"}, {Label: "t2", Value: 20, ClaimID: "c2"}},
	}
	lineSVG, err := RenderSVG(line)
	if err != nil || !strings.Contains(string(lineSVG), "<polyline ") || !strings.Contains(string(lineSVG), "<desc>Custom description</desc>") {
		t.Fatalf("line SVG failed: err=%v\n%s", err, lineSVG)
	}
}
