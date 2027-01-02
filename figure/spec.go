// SPDX-FileCopyrightText: 2027 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

// Package figure validates chart specifications against verified numeric
// claims, renders deterministic pure-Go SVG charts (plan item P2.17), and
// keeps source figures and verbatim captions under licence rules (P2.18).
package figure

import (
	"encoding/json"
	"fmt"
)

// ChartType names the geometry of a chart.
type ChartType string

// Supported chart geometries.
const (
	ChartBar  ChartType = "bar"
	ChartLine ChartType = "line"
)

// Point is one data point bound to a verified claim or a checked derivation.
type Point struct {
	Label   string  `json:"label"`
	Value   float64 `json:"value"`
	ClaimID string  `json:"claimID,omitempty"`
	Derived bool    `json:"derived,omitempty"`
}

// Spec is the JSON chart specification proposed in place of plotting code.
type Spec struct {
	Type        ChartType `json:"type"`
	Title       string    `json:"title"`
	Description string    `json:"description,omitempty"`
	Unit        string    `json:"unit,omitempty"`
	Baseline    string    `json:"baseline"`
	AxisMin     float64   `json:"axisMin,omitempty"`
	Series      []Point   `json:"series"`
}

// ParseSpec decodes a JSON chart specification.
func ParseSpec(data []byte) (Spec, error) {
	var spec Spec
	if err := json.Unmarshal(data, &spec); err != nil {
		return Spec{}, fmt.Errorf("figure: invalid chart spec: %w", err)
	}
	return spec, nil
}
