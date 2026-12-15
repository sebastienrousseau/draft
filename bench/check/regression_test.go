// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package check

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
)

func regressionFixture(t *testing.T) SuiteReport {
	t.Helper()
	cases, err := Load(strings.NewReader(`{"id":"a","reference":"Real.","fabricated":false,"source":"synthetic@1"}
{"id":"b","reference":"Fake.","fabricated":true,"source":"synthetic@1"}`))
	if err != nil {
		t.Fatal(err)
	}
	r, err := EvaluateSuite(cases, []Prediction{{ID: "a"}, {ID: "b", Fabricated: true}})
	if err != nil {
		t.Fatal(err)
	}
	r.Backend = "fixture/v1"
	return r
}
func cloneReport(t *testing.T, r SuiteReport) SuiteReport {
	t.Helper()
	data, err := json.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	var out SuiteReport
	if err = json.Unmarshal(data, &out); err != nil {
		t.Fatal(err)
	}
	return out
}
func TestRegressionUsesPercentagePointsAndFixedPopulation(t *testing.T) {
	base := regressionFixture(t)
	if err := Compare(base, base); err != nil {
		t.Fatal(err)
	}
	for _, mutate := range []func(*SuiteReport){
		func(r *SuiteReport) { r.Fingerprint = "other" },
		func(r *SuiteReport) { r.Backend = "other" },
		func(r *SuiteReport) { r.Schema = "other" },
		func(r *SuiteReport) { delete(r.Tasks, Fabrication) },
		func(r *SuiteReport) {
			m := r.Tasks[Fabrication]
			m.Overall.Recall.Value = .97
			r.Tasks[Fabrication] = m
		},
		func(r *SuiteReport) {
			m := r.Tasks[Fabrication]
			v := m.Sets["synthetic@1"]
			v.Coverage.Value = .97
			m.Sets["synthetic@1"] = v
			r.Tasks[Fabrication] = m
		},
		func(r *SuiteReport) {
			m := r.Tasks[Fabrication]
			m.Overall.Recall = Estimate{}
			r.Tasks[Fabrication] = m
		},
		func(r *SuiteReport) { m := r.Tasks[Fabrication]; m.Cases++; r.Tasks[Fabrication] = m },
	} {
		current := cloneReport(t, base)
		mutate(&current)
		if err := Compare(current, base); err == nil {
			t.Fatal("regression or population drift accepted")
		}
	}
	if err := compareEstimate(Estimate{Value: .98, Defined: true}, Estimate{Value: 1, Defined: true}); err != nil {
		t.Fatalf("exact two-point boundary: %v", err)
	}

}

// The negative control changes a real checker dependency, never saved scores:
// falsely treating every absent DOI as registered must lose fabrication recall
// and adjudication coverage, and the nightly comparison must reject the run.
func TestRegressionRejectsNativeDOIAdjudicationLoss(t *testing.T) {
	cases := Synthetic()
	options := SyntheticOptions()
	baseline, err := Run(context.Background(), cases, options, nil, "negative-control")
	if err != nil {
		t.Fatal(err)
	}
	options.DOIExists = func(context.Context, string) (bool, error) { return true, nil }
	current, err := Run(context.Background(), cases, options, nil, "negative-control")
	if err != nil {
		t.Fatal(err)
	}
	if current.Tasks[Fabrication].Overall.Recall.Value != 0 || current.Tasks[Fabrication].Overall.Abstentions != 500 {
		t.Fatal(current.Tasks[Fabrication])
	}
	if err := Compare(current, baseline); err == nil {
		t.Fatal("native checker regression passed")
	}
}

func TestComparisonRejectsInternallyCorruptMeasuredReports(t *testing.T) {
	base := regressionFixture(t)
	for _, change := range []func(*SuiteReport){
		func(r *SuiteReport) { m := r.Tasks[Fabrication]; m.Overall.TruePositive = -1; r.Tasks[Fabrication] = m },
		func(r *SuiteReport) {
			m := r.Tasks[Fabrication]
			m.Overall.Recall.Value = .99
			r.Tasks[Fabrication] = m
		},
		func(r *SuiteReport) { m := r.Tasks[Fabrication]; m.Cases = 0; r.Tasks[Fabrication] = m },
		func(r *SuiteReport) { m := r.Tasks[Fabrication]; m.Overall.Abstentions = 3; r.Tasks[Fabrication] = m },
	} {
		r := cloneReport(t, base)
		change(&r)
		if err := Compare(r, r); err == nil {
			t.Fatal("self-comparison accepted corrupt report")
		}
	}
}
