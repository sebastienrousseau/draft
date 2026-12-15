// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package check

import (
	"fmt"
	"math"
)

// Reports are machine-readable evidence. Recompute their rates from counts
// before comparison so a corrupted value cannot manufacture a passing gate.
func validateReport(r SuiteReport) error {
	for name, task := range r.Tasks {
		if task.Cases <= 0 || metricTotal(task.Overall) != task.Cases {
			return fmt.Errorf("%s: inconsistent case count", name)
		}
		if err := validateMetrics(task.Overall); err != nil {
			return err
		}
		total := 0
		for source, m := range task.Sets {
			if err := validateMetrics(m); err != nil {
				return fmt.Errorf("%s/%s: %w", name, source, err)
			}
			total += metricTotal(m)
		}
		if total != task.Cases {
			return fmt.Errorf("source populations do not sum to task cases")
		}
	}
	return nil
}
func metricTotal(m Metrics) int {
	return m.TruePositive + m.FalsePositive + m.FalseNegative + m.TrueNegative
}
func validateMetrics(m Metrics) error {
	for _, count := range []int{m.TruePositive, m.FalsePositive, m.FalseNegative, m.TrueNegative, m.Abstentions} {
		if count < 0 {
			return fmt.Errorf("negative metric count")
		}
	}
	total := metricTotal(m)
	if m.Abstentions > total {
		return fmt.Errorf("abstentions exceed population")
	}
	for _, pair := range [][2]Estimate{
		{m.Precision, proportion(m.TruePositive, m.TruePositive+m.FalsePositive)},
		{m.Recall, proportion(m.TruePositive, m.TruePositive+m.FalseNegative)},
		{m.Coverage, proportion(total-m.Abstentions, total)},
	} {
		if !sameEstimate(pair[0], pair[1]) {
			return fmt.Errorf("estimate does not match confusion counts")
		}
	}
	return nil
}
func sameEstimate(a, b Estimate) bool {
	if !validEstimate(a) || a.Defined != b.Defined {
		return false
	}
	for _, pair := range [][2]float64{{a.Value, b.Value}, {a.Low, b.Low}, {a.High, b.High}} {
		if math.Abs(pair[0]-pair[1]) > 1e-12 {
			return false
		}
	}
	return true
}
