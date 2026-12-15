// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0
package perf

import (
	"fmt"
	"strings"
	"testing"
)

func benchmarkEvents() string {
	var s strings.Builder
	fmt.Fprintln(&s, `{"Time":"2026-12-15T11:00:00Z","Action":"start","Package":"example.org/claims"}`)
	for _, line := range []string{"goos: darwin\n", "goarch: arm64\n", "cpu: Fixture CPU\n"} {
		fmt.Fprintf(&s, "{\"Time\":\"2026-12-15T11:00:01Z\",\"Action\":\"output\",\"Package\":\"example.org/claims\",\"Output\":%q}\n", line)
	}
	for _, ns := range []int{100, 200, 300, 400, 500} {
		fmt.Fprintf(&s, "{\"Time\":\"2026-12-15T11:00:02Z\",\"Action\":\"output\",\"Package\":\"example.org/claims\",\"Output\":\"BenchmarkParse-6 1000 %d ns/op 32 B/op 2 allocs/op\\n\"}\n", ns)
	}
	fmt.Fprintln(&s, `{"Time":"2026-12-15T11:00:03Z","Action":"pass","Package":"example.org/claims"}`)
	return s.String()
}
func TestRecordComesFromCompletedNativeObservations(t *testing.T) {
	r, err := Parse(strings.NewReader(benchmarkEvents()), "go1.27.5", strings.Repeat("a", 40), true)
	if err != nil {
		t.Fatal(err)
	}
	table, err := Table(r)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(table, "300 ns") || !strings.Contains(table, "100–500 ns") || !strings.Contains(table, "Fixture CPU") || !strings.Contains(table, "working tree modified") {
		t.Fatal(table)
	}
	updated, err := Replace("before\n"+Begin+"\nold\n"+End+"\nafter\n", r)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(updated, "before\n") || !strings.HasSuffix(updated, "\nafter\n") || strings.Contains(updated, "\nold\n") {
		t.Fatal(updated)
	}
	if _, err := Parse(strings.NewReader(strings.ReplaceAll(benchmarkEvents(), `"Action":"pass"`, `"Action":"fail"`)), "go1.27.5", strings.Repeat("a", 40), false); err == nil {
		t.Fatal("failed benchmark accepted")
	}
}
