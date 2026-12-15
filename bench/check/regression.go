// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package check

import (
	"fmt"
	"math"
)

// Compare rejects a drop greater than two percentage points in precision,
// recall or adjudication coverage, overall and per source. Inputs, task
// populations and backend must match: a different experiment needs its own
// measured baseline, never an automatic re-baseline of a failing campaign.
func Compare(current, baseline SuiteReport) error {
	for _, r := range []SuiteReport{current, baseline} {
		if err := validateReport(r); err != nil {
			return err
		}
	}
	if err := compareIdentity(current, baseline); err != nil {
		return err
	}
	for name, old := range baseline.Tasks {
		now, ok := current.Tasks[name]
		if !ok || !sameTask(now, old) {
			return fmt.Errorf("%s: task population changed", name)
		}
		if err := compareTask(now, old); err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
	}
	return nil
}

func compareTask(now, old TaskReport) error {
	if err := compareMetrics(now.Overall, old.Overall); err != nil {
		return fmt.Errorf("overall: %w", err)
	}
	for source, before := range old.Sets {
		after, ok := now.Sets[source]
		if !ok {
			return fmt.Errorf("source %s missing", source)
		}
		if err := compareMetrics(after, before); err != nil {
			return fmt.Errorf("%s: %w", source, err)
		}
	}
	return compareStrata(now.Strata, old.Strata)
}

func compareStrata(now, old map[string]map[string]Stratum) error {
	if len(now) != len(old) {
		return fmt.Errorf("strata changed")
	}
	for source, before := range old {
		after, ok := now[source]
		if !ok || len(after) != len(before) {
			return fmt.Errorf("source strata changed")
		}
		for label, count := range before {
			actual, ok := after[label]
			if !ok || count.Cases != actual.Cases {
				return fmt.Errorf("stratum %s/%s population changed", source, label)
			}
		}
	}
	return nil
}

func compareMetrics(now, old Metrics) error {
	if population(now) != population(old) {
		return fmt.Errorf("gold population changed")
	}
	for _, pair := range []struct {
		name     string
		now, old Estimate
	}{{"precision", now.Precision, old.Precision}, {"recall", now.Recall, old.Recall}, {"coverage", now.Coverage, old.Coverage}} {
		if err := compareEstimate(pair.now, pair.old); err != nil {
			return fmt.Errorf("%s: %w", pair.name, err)
		}
	}
	return nil
}

func population(m Metrics) [2]int {
	return [2]int{m.TruePositive + m.FalseNegative, m.TrueNegative + m.FalsePositive}
}

func compareEstimate(now, old Estimate) error {
	if old.Defined && !now.Defined {
		return fmt.Errorf("previously measured denominator became undefined")
	}
	if old.Defined && old.Value-now.Value > 0.02+1e-12 {
		return fmt.Errorf("drop %.4f exceeds 0.02", old.Value-now.Value)
	}
	return nil
}

func compareIdentity(now, old SuiteReport) error {
	if old.Schema != "draft.bench-check/v1" || now.Schema != old.Schema || now.Fingerprint != old.Fingerprint || now.Backend != old.Backend {
		return fmt.Errorf("benchmark schema, inputs or backend changed")
	}
	if now.Fingerprint == "" || now.Backend == "" {
		return fmt.Errorf("benchmark identity missing")
	}
	if len(old.Tasks) == 0 || len(now.Tasks) != len(old.Tasks) {
		return fmt.Errorf("benchmark task population missing")
	}
	return nil
}
func sameTask(now, old TaskReport) bool {
	return now.Cases == old.Cases && now.Cases > 0 && now.Finding == old.Finding && len(now.Sets) == len(old.Sets)
}
func validEstimate(v Estimate) bool {
	for _, n := range []float64{v.Value, v.Low, v.High} {
		if math.IsNaN(n) || math.IsInf(n, 0) || n < 0 || n > 1 {
			return false
		}
	}
	return true
}
