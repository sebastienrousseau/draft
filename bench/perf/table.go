// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package perf

import (
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"
)

// Generated table boundaries preserve every other byte of the authored README.
const (
	Begin = "<!-- BEGIN GENERATED PERFORMANCE -->"
	End   = "<!-- END GENERATED PERFORMANCE -->"
)

// Table renders medians and observed ranges, never an inferred whole-paper cost.
func Table(r Record) (string, error) {
	if err := Validate(r); err != nil {
		return "", err
	}
	var out strings.Builder
	dirty := ""
	if r.Dirty {
		dirty = " (working tree modified)"
	}
	fmt.Fprintf(&out, "Measured %s with %s on %s/%s.\nCPU: %s.\nSource: `%s`%s.\n\n", r.MeasuredAt[:10], r.GoVersion, r.GOOS, r.GOARCH, r.CPU, r.Revision, dirty)
	out.WriteString("Authored-fixture microbenchmarks, five or more repeats per row. Times exclude\nreader I/O, model calls and network requests. Ranges show the observed minimum\nand maximum; these measurements do not establish an end-to-end speedup.\n\n")
	rows := [][]string{{"Benchmark", "Median time (range)", "Bytes/op (median)", "Allocs/op (median)"}}
	for _, b := range r.Benchmarks {
		var times, bytes, allocs []float64
		for _, s := range b.Samples {
			times = append(times, s.Nanoseconds)
			bytes = append(bytes, s.Bytes)
			allocs = append(allocs, s.Allocations)
		}
		slices.Sort(times)
		slices.Sort(bytes)
		slices.Sort(allocs)
		label := strings.TrimPrefix(b.Package, "github.com/sebastienrousseau/draft/") + "/" + b.Name
		rows = append(rows, []string{label, timeRange(times), fmt.Sprintf("%.3g", median(bytes)), fmt.Sprintf("%.3g", median(allocs))})
	}
	out.WriteString(markdownTable(rows))
	return out.String(), nil
}
func median(values []float64) float64 {
	i := len(values) / 2
	if len(values)%2 != 0 {
		return values[i]
	}
	return (values[i-1] + values[i]) / 2
}
func timeRange(values []float64) string {
	unit, scale := "ns", 1.0
	switch {
	case median(values) >= 1e6:
		unit, scale = "ms", 1e6
	case median(values) >= 1e3:
		unit, scale = "µs", 1e3
	}
	return fmt.Sprintf("%.3g %s (%.3g–%.3g %s)", median(values)/scale, unit, values[0]/scale, values[len(values)-1]/scale, unit)
}
func markdownTable(rows [][]string) string {
	widths := tableWidths(rows)
	separators := make([]string, len(widths))
	for i, width := range widths {
		separators[i] = strings.Repeat("-", width)
	}
	lines := []string{tableRow(rows[0], widths), tableRow(separators, widths)}
	for _, row := range rows[1:] {
		lines = append(lines, tableRow(row, widths))
	}
	return strings.Join(lines, "\n") + "\n"
}
func tableWidths(rows [][]string) []int {
	widths := make([]int, len(rows[0]))
	for _, row := range rows {
		for i, cell := range row {
			widths[i] = max(widths[i], utf8.RuneCountInString(cell))
		}
	}
	return widths
}
func tableRow(row []string, widths []int) string {
	cells := make([]string, len(row))
	for i, cell := range row {
		cells[i] = fmt.Sprintf("%-*s", widths[i], cell)
	}
	return "| " + strings.Join(cells, " | ") + " |"
}

// Replace updates only the uniquely marked generated table in a README.
func Replace(readme string, r Record) (string, error) {
	if strings.Count(readme, Begin) != 1 || strings.Count(readme, End) != 1 {
		return "", fmt.Errorf("README needs exactly one performance marker pair")
	}
	start, end := strings.Index(readme, Begin)+len(Begin), strings.Index(readme, End)
	if start > end {
		return "", fmt.Errorf("performance markers are reversed")
	}
	table, err := Table(r)
	if err != nil {
		return "", err
	}
	return readme[:start] + "\n" + table + "\n" + readme[end:], nil
}
