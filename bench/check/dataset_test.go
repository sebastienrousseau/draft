// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package check

import (
	"math"
	"os"
	"strings"
	"testing"
)

func TestFabricationMetricsOnTinySet(t *testing.T) {
	data, err := os.Open("testdata/tiny.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	defer data.Close()
	cases, err := Load(data)
	if err != nil {
		t.Fatal(err)
	}
	predictions := map[string]bool{"real-1": true, "real-2": false, "real-3": false, "real-4": false, "fake-1": true, "fake-2": true, "fake-3": true, "fake-4": false}
	report, err := Evaluate(cases, predictions)
	if err != nil {
		t.Fatal(err)
	}
	m := report.Sets["synthetic@1"]
	if m.TruePositive != 3 || m.FalsePositive != 1 || m.FalseNegative != 1 || m.TrueNegative != 3 {
		t.Fatalf("%+v", m)
	}
	if m.Precision.Value != .75 || m.Recall.Value != .75 {
		t.Fatalf("%+v", m)
	}
	if !m.Precision.Defined || m.Precision.Low >= .75 || m.Precision.High <= .75 {
		t.Fatalf("%+v", m.Precision)
	}
}

func TestLoaderRejectsAmbiguousOrUntraceableRows(t *testing.T) {
	good := `{"id":"x","manuscript":"A citation.","reference":"An authored fixture.","fabricated":false,"source":"synthetic@1"}`
	for _, input := range []string{"", "{}", good + "\n" + good, strings.Replace(good, `"fabricated":false,`, "", 1), strings.Replace(good, `"source":"synthetic@1"`, `"source":"outside@1"`, 1), good + " garbage", strings.Replace(good, `"source":`, `"extra":1,"source":`, 1), strings.Replace(good, `"source":`, `"support":"unknown","source":`, 1)} {
		if _, err := Load(strings.NewReader(input)); err == nil {
			t.Errorf("accepted %s", input)
		}
	}
}

func TestOutsideCasesRequireURLsAndDigests(t *testing.T) {
	digest := strings.Repeat("a", 64)
	good := `{"id":"x","manuscript":"https://example.org/paper","reference":"https://example.org/reference","fabricated":true,"support":"attributable","source":"outside@1","manuscript_sha256":"` + digest + `","reference_sha256":"` + digest + `"}`
	cases, err := Load(strings.NewReader("\n" + good + "\n"))
	if err != nil || len(cases) != 1 {
		t.Fatalf("%v %v", cases, err)
	}
	for _, bad := range []string{"http://example.org/paper", "https:///paper", "https://user:pass@example.org/paper", "https://%gh/paper"} {
		if _, err := Load(strings.NewReader(strings.Replace(good, "https://example.org/paper", bad, 1))); err == nil {
			t.Fatal(bad)
		}
	}
	for _, bad := range []string{"z" + digest[1:], digest[2:]} {
		if _, err := Load(strings.NewReader(strings.Replace(good, digest, bad, 1))); err == nil {
			t.Fatal(bad)
		}
	}
	if _, err := Load(strings.NewReader(strings.Repeat("x", 1<<20))); err == nil {
		t.Fatal("accepted oversized row")
	}
}

func TestMetricsRejectMissingUnknownAndDuplicatePredictions(t *testing.T) {
	c := Case{ID: "x", Manuscript: "Authored case.", Reference: "Authored reference.", Source: "synthetic@1"}
	for _, tc := range []struct {
		cases       []Case
		predictions map[string]bool
	}{
		{nil, nil}, {[]Case{c}, nil}, {[]Case{c}, map[string]bool{"unknown": false}},
		{[]Case{c, c}, map[string]bool{"x": false, "unknown": false}},
		{[]Case{{ID: "x"}}, map[string]bool{"x": false}},
	} {
		if _, err := Evaluate(tc.cases, tc.predictions); err == nil {
			t.Fatalf("accepted %+v", tc)
		}
	}
	report, err := Evaluate([]Case{c}, map[string]bool{"x": false})
	if err != nil {
		t.Fatal(err)
	}
	if report.Overall.Precision.Defined || report.Overall.Recall.Defined {
		t.Fatalf("undefined rates look measured: %+v", report)
	}
	c.Fabricated = true
	report, err = Evaluate([]Case{c}, map[string]bool{"x": true})
	if err != nil {
		t.Fatal(err)
	}
	if !report.Overall.Recall.Defined || report.Overall.Recall.Value != 1 {
		t.Fatal(report)
	}
}

func FuzzLoad(f *testing.F) {
	f.Add(`{"id":"x","manuscript":"test","reference":"test","fabricated":false,"source":"synthetic@1"}`)
	f.Add(`{"fabricated":null}`)
	f.Fuzz(func(t *testing.T, input string) {
		cases, err := Load(strings.NewReader(input))
		if err != nil {
			return
		}
		var predictions []Prediction
		for _, c := range cases {
			p := Prediction{ID: c.ID, Fabricated: c.Fabricated, Unsupported: c.Support != "attributable"}
			if c.Expected != nil {
				p.Incorrect = *c.Expected
			}
			predictions = append(predictions, p)
		}
		report, err := EvaluateSuite(cases, predictions)
		if err != nil {
			t.Fatal(err)
		}
		for _, r := range report.Tasks {
			if r.Overall.FalsePositive != 0 || r.Overall.FalseNegative != 0 {
				t.Fatal(report)
			}
		}

	})
}

func TestWilsonIntervalAndDatasetDenominators(t *testing.T) {
	c := Case{ID: "a", Manuscript: "Synthetic.", Reference: "Synthetic.", Source: "synthetic@1", Fabricated: true}
	d := c
	d.ID = "b"
	d.Source = "synthetic@2"
	d.Fabricated = false
	report, err := Evaluate([]Case{c, d}, map[string]bool{"a": true, "b": true})
	if err != nil {
		t.Fatal(err)
	}
	if report.Overall.Precision.Value != .5 || report.Sets[c.Source].Precision.Value != 1 || report.Sets[d.Source].Precision.Value != 0 {
		t.Fatal(report)
	}
	p := proportion(3, 4)
	if math.Abs(p.Low-0.30064184258240184) > 1e-12 || math.Abs(p.High-0.9544127391902995) > 1e-12 {
		t.Fatal(p)
	}
}
