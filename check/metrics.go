// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package check

// Labelled is a reference whose truth is known: Fabricated when it was made
// up, as the evaluation set marks it.
type Labelled struct {
	ID         string `json:"id"`
	Fabricated bool   `json:"fabricated"`
}

// Metrics are how well REF-FABRICATED separates made-up references from
// real ones on a labelled set (plan WP-E3.4).
type Metrics struct {
	TruePositives  int     `json:"true_positives"`
	FalsePositives int     `json:"false_positives"`
	FalseNegatives int     `json:"false_negatives"`
	Precision      float64 `json:"precision"`
	Recall         float64 `json:"recall"`
}

// FabricationMetrics scores the references flagged as fabricated against
// the labels. A reference with no label is not counted.
func FabricationMetrics(labels []Labelled, flagged map[string]bool) Metrics {
	var m Metrics
	for _, l := range labels {
		got := flagged[l.ID]
		if got && l.Fabricated {
			m.TruePositives++
		}
		if got && !l.Fabricated {
			m.FalsePositives++
		}
		if !got && l.Fabricated {
			m.FalseNegatives++
		}
	}
	m.Precision = ratio(m.TruePositives, m.TruePositives+m.FalsePositives)
	m.Recall = ratio(m.TruePositives, m.TruePositives+m.FalseNegatives)
	return m
}

func ratio(a, b int) float64 {
	if b == 0 {
		return 0
	}
	return float64(a) / float64(b)
}
