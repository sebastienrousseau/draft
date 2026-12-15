// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package check

import (
	"fmt"
	"math"

	nativecheck "github.com/sebastienrousseau/draft/check"
)

// Estimate reports a proportion with a 95% Wilson score interval. Undefined
// denominators stay explicitly undefined; they are never reported as perfect.
type Estimate struct {
	Value   float64 `json:"value"`
	Low     float64 `json:"low"`
	High    float64 `json:"high"`
	Defined bool    `json:"defined"`
}

// Metrics counts the confusion matrix and its precision and recall.
type Metrics struct {
	Abstentions   int      `json:"abstentions"`
	Coverage      Estimate `json:"coverage"`
	TruePositive  int      `json:"true_positive"`
	FalsePositive int      `json:"false_positive"`
	FalseNegative int      `json:"false_negative"`
	TrueNegative  int      `json:"true_negative"`
	Precision     Estimate `json:"precision"`
	Recall        Estimate `json:"recall"`
}

// Report contains the finding code, aggregate counts and counts per dataset.
// Support labels are retained by the loader but are not scored here yet.
type Report struct {
	Finding string             `json:"finding"`
	Overall Metrics            `json:"overall"`
	Sets    map[string]Metrics `json:"sets"`
}

// Evaluate scores REF-FABRICATED predictions keyed by case ID. Every case
// needs an explicit prediction, including negative findings. Missing cases
// and unknown or duplicated IDs fail instead of changing a denominator.
func Evaluate(cases []Case, predictions map[string]bool) (Report, error) {
	r := Report{Finding: nativecheck.RefFabricated, Sets: map[string]Metrics{}}
	if len(cases) == 0 || len(predictions) != len(cases) {
		return Report{}, fmt.Errorf("each case requires exactly one prediction")
	}
	seen := map[string]bool{}
	var labels []nativecheck.Labelled
	groups := map[string][]nativecheck.Labelled{}
	for _, c := range cases {
		_, ok := predictions[c.ID]
		if !ok || seen[c.ID] {
			return Report{}, fmt.Errorf("missing or duplicated case %q", c.ID)
		}
		if task(c) != Fabrication {
			return Report{}, fmt.Errorf("fabrication scorer received task %q", c.Task)
		}
		if err := validateCase(c); err != nil {
			return Report{}, err
		}
		seen[c.ID] = true
		label := nativecheck.Labelled{ID: c.ID, Fabricated: c.Fabricated}
		labels = append(labels, label)
		groups[c.Source] = append(groups[c.Source], label)
	}
	r.Overall = measure(labels, predictions)
	for name, subset := range groups {
		r.Sets[name] = measure(subset, predictions)
	}
	return r, nil
}

// The product checker owns the definition of a fabrication finding. Reuse
// its confusion counts so benchmark and product scoring cannot drift.
func measure(labels []nativecheck.Labelled, predictions map[string]bool) Metrics {
	m := nativecheck.FabricationMetrics(labels, predictions)
	return Metrics{Coverage: proportion(len(labels), len(labels)), TruePositive: m.TruePositives, FalsePositive: m.FalsePositives, FalseNegative: m.FalseNegatives,
		TrueNegative: len(labels) - m.TruePositives - m.FalsePositives - m.FalseNegatives,
		Precision:    proportion(m.TruePositives, m.TruePositives+m.FalsePositives),
		Recall:       proportion(m.TruePositives, m.TruePositives+m.FalseNegatives)}
}

func proportion(successes, total int) Estimate {
	if total == 0 {
		return Estimate{}
	}
	const z = 1.959963984540054
	n, p := float64(total), float64(successes)/float64(total)
	denominator := 1 + z*z/n
	centre := (p + z*z/(2*n)) / denominator
	half := z * math.Sqrt(p*(1-p)/n+z*z/(4*n*n)) / denominator
	return Estimate{Value: p, Low: math.Max(0, centre-half), High: math.Min(1, centre+half), Defined: true}
}
