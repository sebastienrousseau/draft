// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package check

import (
	"bytes"
	"strings"
	"testing"
)

// The HTML report says exactly what each finding holds: where it is only when
// that is known, and no empty label.
func TestHTMLReportShowsWhatEachFindingHolds(t *testing.T) {
	const reason = "fixture finding"
	for _, tc := range []struct {
		finding Finding
		want    string
	}{
		{Finding{Severity: Error, Page: 1, Line: 2}, `<li class="error"><strong>ERROR REF-X</strong> (page 1, line 2): fixture finding</li>`},
		{Finding{Severity: Warn, Line: 1}, `<li class="warn"><strong>WARN REF-X</strong> (line 1): fixture finding</li>`},
		{Finding{Severity: Warn}, `<li class="warn"><strong>WARN REF-X</strong>: fixture finding</li>`},
		{Finding{Severity: Warn, Reference: "[1] A"}, `<li class="warn"><strong>WARN REF-X</strong>: fixture finding<br><span class="meta">Reference: <code>[1] A</code></span></li>`},
	} {
		tc.finding.Code, tc.finding.Reason = "REF-X", reason
		var out bytes.Buffer
		if err := WriteHTML(&out, FailAny, Report{Source: "s", Findings: []Finding{tc.finding}}); err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(out.String(), "<ul>\n"+tc.want+"\n</ul>") {
			t.Errorf("want %s in\n%s", tc.want, out.String())
		}
	}
	var out bytes.Buffer
	if err := WriteHTML(&out, FailAny, Report{Source: "s"}); err != nil || strings.Contains(out.String(), "<ul>") {
		t.Errorf("a report with no findings has a list (%v):\n%s", err, out.String())
	}
}
