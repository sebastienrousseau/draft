// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0
package check

import (
	"math"
	"strings"
	"testing"
)

func TestTaskSchemasRejectInapplicableOrMissingGold(t *testing.T) {
	for _, row := range []string{
		`{"id":"x","fabricated":false,"source":"synthetic@2"}`,
		`{"id":"x","task":"reference_error","reference":"r","expected":false,"fabricated":false,"source":"synthetic@2"}`,
		`{"id":"x","task":"reference_error","reference":"r","source":"synthetic@2"}`,
		`{"id":"x","task":"support","manuscript":"c","support":"attributable","source":"synthetic@2"}`,
		`{"id":"x","task":"unknown","reference":"r","source":"synthetic@2"}`,
		`{"id":"x","reference":"r","fabricated":false,"support":"bad","source":"synthetic@2"}`,
	} {
		if _, err := Load(strings.NewReader(row)); err == nil {
			t.Fatal(row)
		}
	}
	c := Case{ID: "x", Task: ContextSupport, Source: "synthetic@2", Manuscript: "c", Evidence: "e", Support: "attributable"}
	if _, err := Evaluate([]Case{c}, map[string]bool{"x": false}); err == nil {
		t.Fatal("legacy scorer accepted another task")
	}
	for _, pair := range []struct {
		cases []Case
		pred  []Prediction
	}{
		{[]Case{c}, []Prediction{{ID: "other"}}}, {[]Case{c, c}, []Prediction{{ID: "x"}, {ID: "x"}}},
		{[]Case{c, c}, []Prediction{{ID: "x"}, {ID: "unused"}}}, {[]Case{{ID: "x"}}, []Prediction{{ID: "x"}}},
	} {
		if _, err := EvaluateSuite(pair.cases, pair.pred); err == nil {
			t.Fatal("invalid population accepted")
		}
	}
	r, err := EvaluateSuite([]Case{c}, []Prediction{{ID: "x", Abstained: true}})
	if err != nil {
		t.Fatal(err)
	}
	if r.Tasks[ContextSupport].Overall.Abstentions != 1 || r.Tasks[ContextSupport].Overall.Coverage.Value != 0 {
		t.Fatal(r)
	}
}
func TestComparisonRejectsMissingSourcesStrataAndNonfiniteEstimates(t *testing.T) {
	base := regressionFixture(t)
	for _, change := range []func(*SuiteReport){
		func(r *SuiteReport) { r.Backend = "" }, func(r *SuiteReport) {
			m := r.Tasks[Fabrication]
			v := m.Sets["synthetic@1"]
			delete(m.Sets, "synthetic@1")
			m.Sets["other"] = v
			r.Tasks[Fabrication] = m
		},
		func(r *SuiteReport) { m := r.Tasks[Fabrication]; m.Strata = nil; r.Tasks[Fabrication] = m },
		func(r *SuiteReport) {
			m := r.Tasks[Fabrication]
			m.Strata["synthetic@1"] = map[string]Stratum{"other": {Cases: 2}}
			r.Tasks[Fabrication] = m
		},
		func(r *SuiteReport) {
			m := r.Tasks[Fabrication]
			v := m.Strata["synthetic@1"][""]
			v.Cases++
			m.Strata["synthetic@1"][""] = v
			r.Tasks[Fabrication] = m
		},
		func(r *SuiteReport) { m := r.Tasks[Fabrication]; m.Overall.TrueNegative++; r.Tasks[Fabrication] = m },
		func(r *SuiteReport) {
			m := r.Tasks[Fabrication]
			m.Overall.Precision.Value = math.NaN()
			r.Tasks[Fabrication] = m
		},
	} {
		r := cloneReport(t, base)
		change(&r)
		if err := Compare(r, base); err == nil {
			t.Fatal("invalid comparison accepted")
		}
	}
	if err := compareIdentity(SuiteReport{}, SuiteReport{Schema: "draft.bench-check/v1"}); err == nil {
		t.Fatal("missing tasks")
	}
	empty := SuiteReport{Schema: "draft.bench-check/v1", Fingerprint: "hash", Backend: "b"}
	if err := Compare(empty, empty); err == nil {
		t.Fatal("empty campaign")
	}
	if err := compareEstimate(Estimate{}, Estimate{}); err != nil {
		t.Fatal("undefined was fabricated as failure", err)
	}
	if validEstimate(Estimate{Value: math.Inf(1)}) || validEstimate(Estimate{Value: -1}) || validEstimate(Estimate{High: 2}) {
		t.Fatal("invalid estimate")
	}
}

func TestMissingStratumSourceAndEmptyIdentityFail(t *testing.T) {
	if err := compareStrata(map[string]map[string]Stratum{"other": {}}, map[string]map[string]Stratum{"source": {}}); err == nil {
		t.Fatal("source change")
	}
	r := SuiteReport{Schema: "draft.bench-check/v1"}
	if err := Compare(r, r); err == nil {
		t.Fatal("empty identity")
	}
}

func TestComparisonChecksBothReportsAndEachSourceRate(t *testing.T) {
	base := regressionFixture(t)
	malformed := cloneReport(t, base)
	m := malformed.Tasks[Fabrication]
	m.Overall.Recall.Value = .5
	malformed.Tasks[Fabrication] = m
	if err := Compare(base, malformed); err == nil {
		t.Fatal("corrupt baseline")
	}
	missing := cloneReport(t, base)
	missing.Tasks[ContextSupport] = missing.Tasks[Fabrication]
	delete(missing.Tasks, Fabrication)
	if err := Compare(missing, base); err == nil {
		t.Fatal("missing task")
	}
	r := cloneReport(t, base)
	m = r.Tasks[Fabrication]
	bad := m.Sets["synthetic@1"]
	bad.Recall.Value = .1
	m.Sets["synthetic@1"] = bad
	r.Tasks[Fabrication] = m
	if err := Compare(r, base); err == nil {
		t.Fatal("corrupt source estimate")
	}
	m.Sets = map[string]Metrics{}
	r.Tasks[Fabrication] = m
	if err := Compare(r, base); err == nil {
		t.Fatal("source count sum")
	}
	r = cloneReport(t, base)
	m = r.Tasks[Fabrication]
	v := m.Sets["synthetic@1"]
	v.FalsePositive = 1
	v.TrueNegative = 0
	v.Precision = proportion(1, 2)
	m.Sets["synthetic@1"] = v
	r.Tasks[Fabrication] = m
	if err := Compare(r, base); err == nil {
		t.Fatal("source precision loss")
	}
	if err := compareMetrics(Metrics{TruePositive: 1}, Metrics{TrueNegative: 1}); err == nil {
		t.Fatal("gold population drift")
	}
	if err := compareEstimate(Estimate{Value: .97, Defined: true}, Estimate{Value: 1, Defined: true}); err == nil {
		t.Fatal("greater-than-two-point drop")
	}
}

func TestMetricValidationRejectsImpossibleCountsAndLostDenominators(t *testing.T) {
	if err := validateMetrics(Metrics{TruePositive: -1}); err == nil {
		t.Fatal("negative count")
	}
	if err := validateMetrics(Metrics{TrueNegative: 1, Abstentions: 2}); err == nil {
		t.Fatal("abstentions exceed all cases")
	}
	if err := compareEstimate(Estimate{}, proportion(1, 1)); err == nil {
		t.Fatal("defined precision became undefined")
	}
}
