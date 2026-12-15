// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0
package main

import (
	"bytes"
	"context"
	"encoding/json"
	bench "github.com/sebastienrousseau/draft/bench/check"
	"testing"
)

func TestCLIProducesActualNativeMeasurements(t *testing.T) {
	var out, errors bytes.Buffer
	if code := run(context.Background(), []string{"run"}, &out, &errors); code != 0 {
		t.Fatalf("%d %s", code, errors.String())
	}
	var report bench.SuiteReport
	if err := json.Unmarshal(out.Bytes(), &report); err != nil {
		t.Fatal(err)
	}
	if report.Tasks[bench.Fabrication].Cases != 1000 || report.Backend == "" {
		t.Fatalf("%+v", report)
	}
}
