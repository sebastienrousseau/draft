// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package check

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestTaskGoldDoesNotInventFabricationLabels(t *testing.T) {
	input := `{"id":"r","task":"reference_error","reference":"Authored reference.","expected":false,"source":"synthetic@2"}`
	cases, err := Load(strings.NewReader(input))
	if err != nil {
		t.Fatal(err)
	}
	b, err := json.Marshal(cases[0])
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(b), "fabricated") {
		t.Fatalf("reference error invented fabrication gold: %s", b)
	}
}

func TestContextSupportScoresAllGoldWithoutDroppingMissingPredictions(t *testing.T) {
	input := `{"id":"a","task":"support","manuscript":"The router used 7 tokens.","evidence":"The router used 7 tokens.","support":"attributable","source":"synthetic@2"}
{"id":"b","task":"support","manuscript":"The router used 9 tokens.","evidence":"The router used 7 tokens.","support":"contradictory","source":"synthetic@2"}`
	cases, err := Load(strings.NewReader(input))
	if err != nil {
		t.Fatal(err)
	}
	report, err := EvaluateSuite(cases, []Prediction{{ID: "a"}, {ID: "b", Unsupported: true}})
	if err != nil {
		t.Fatal(err)
	}
	metric := report.Tasks["support"].Overall
	if metric.TruePositive != 1 || metric.TrueNegative != 1 || metric.Precision.Value != 1 || metric.Recall.Value != 1 {
		t.Fatalf("wrong support scores: %+v", metric)
	}
	if _, err := EvaluateSuite(cases, []Prediction{{ID: "a"}}); err == nil {
		t.Fatal("missing prediction changed denominator")
	}
}
