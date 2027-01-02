// SPDX-FileCopyrightText: 2027 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package figure

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/sebastienrousseau/draft/claims"
)

// ValidateSpec verifies that every point in spec traces to a verified claim
// in records or a checked derivation in derived, that one baseline is named,
// and that bar charts start their value axis at zero.
func ValidateSpec(spec Spec, records []claims.Record, derived []string) error {
	if err := validateHeader(spec); err != nil {
		return err
	}
	byID := make(map[string]claims.Record, len(records))
	for _, rec := range records {
		byID[claims.QuoteID(rec.SourceQuote)] = rec
	}
	for i, pt := range spec.Series {
		if err := validatePoint(i, pt, byID, derived); err != nil {
			return err
		}
	}
	return nil
}

func validateHeader(spec Spec) error {
	if spec.Type != ChartBar && spec.Type != ChartLine {
		return fmt.Errorf("figure: unsupported chart type %q", spec.Type)
	}
	if strings.TrimSpace(spec.Title) == "" {
		return fmt.Errorf("figure: chart title is required")
	}
	if strings.TrimSpace(spec.Baseline) == "" {
		return fmt.Errorf("figure: chart must name one baseline")
	}
	if len(spec.Series) == 0 {
		return fmt.Errorf("figure: chart has no data points")
	}
	if spec.Type == ChartBar && spec.AxisMin != 0 {
		return fmt.Errorf("figure: bar chart axis must start at zero, got %g", spec.AxisMin)
	}
	return nil
}

func validatePoint(idx int, pt Point, byID map[string]claims.Record, derived []string) error {
	if strings.TrimSpace(pt.Label) == "" {
		return fmt.Errorf("figure: point %d has an empty label", idx)
	}
	if math.IsNaN(pt.Value) || math.IsInf(pt.Value, 0) {
		return fmt.Errorf("figure: point %q has a non-finite value", pt.Label)
	}
	formatted := strconv.FormatFloat(pt.Value, 'f', -1, 64)
	if pt.Derived {
		if !slices.Contains(derived, formatted) {
			return fmt.Errorf("figure: derived point %q (%s) is not in verified derivations", pt.Label, formatted)
		}
		return nil
	}
	rec, ok := byID[pt.ClaimID]
	if !ok {
		return fmt.Errorf("figure: point %q references unknown claim %q", pt.Label, pt.ClaimID)
	}
	if !strings.Contains(rec.SourceQuote, formatted) {
		return fmt.Errorf("figure: value %s for %q does not occur in claim %s quote", formatted, pt.Label, pt.ClaimID)
	}
	return nil
}
