// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package check

import (
	"bytes"
	"strings"
	"testing"
)

func TestTextReportUsesOnlyPositiveLocations(t *testing.T) {
	for _, tc := range []struct {
		page, line int
		location   string
	}{
		{1, 1, " (page 1, line 1)"}, {0, 1, " (line 1)"}, {0, 0, ""}, {-1, -1, ""},
	} {
		report := Report{Source: "fixture", Findings: []Finding{{Code: RefFabricated, Severity: Error, Page: tc.page, Line: tc.line, Reason: "fixture finding"}}}
		var out bytes.Buffer
		if err := report.WriteText(&out, FailFabricated); err != nil {
			t.Fatal(err)
		}
		want := "ERROR REF-FABRICATED" + tc.location + ": fixture finding"
		if !strings.Contains(out.String(), want) {
			t.Errorf("location %d/%d: want %q in %s", tc.page, tc.line, want, out.String())
		}
	}
}
