// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0
package check

import (
	"context"
	"testing"
)

func TestAuthoredCorpusRunsThroughNativeChecker(t *testing.T) {
	cases := Synthetic()
	if len(cases) != 2103 {
		t.Fatal(len(cases))
	}
	report, err := Run(context.Background(), cases, SyntheticOptions(), nil, "authored-registry/v2+verbatim/v1")
	if err != nil {
		t.Fatal(err)
	}
	for name, r := range report.Tasks {
		if r.Overall.Precision.Value != 1 || r.Overall.Recall.Value != 1 || r.Overall.Abstentions != 0 {
			t.Fatalf("%s: %+v", name, r.Overall)
		}
	}
}
