// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const recordedRuns = `{"schema":1,"source":"a.pdf","engine":"claude","ok":true,"duration_ms":480000,"usage":{"input_tokens":9000,"output_tokens":1000,"cost_usd":1.19}}
{"schema":1,"source":"b.pdf","engine":"claude","ok":true,"duration_ms":120000,"usage":{"input_tokens":4000,"output_tokens":1000,"cost_usd":0.23}}

{"schema":1,"source":"c.pdf","engine":"claude","ok":true,"duration_ms":300000,"usage":{"input_tokens":6000,"output_tokens":1000,"cost_usd":0.50}}
{"schema":1,"source":"d.pdf","engine":"claude","ok":false,"duration_ms":10000,"error":"failed"}
{"schema":1,"source":"e.pdf","engine":"ollama","ok":true,"duration_ms":3300000}
{"schema":1,"source":"f.pdf","ok":false}
`

func TestStatsAggregatesJobRecords(t *testing.T) {
	path := filepath.Join(t.TempDir(), "runs.json")
	if err := os.WriteFile(path, []byte(recordedRuns), 0o600); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	if code := run([]string{"--stats", "--json", path}, &out, &errOut); code != 0 {
		t.Fatalf("exit %d: %s", code, errOut.String())
	}
	var stats map[string]engineStats
	if err := json.Unmarshal(out.Bytes(), &stats); err != nil {
		t.Fatal(err)
	}
	claude := stats["claude"]
	if claude.Runs != 4 || claude.OK != 3 || claude.MedianMin != 5 || claude.P90Min != 8 || claude.Tokens != 7000 || claude.USD != 0.5 {
		t.Errorf("claude %+v", claude)
	}
	if o := stats["ollama"]; o.MedianMin != 55 || o.Tokens != 0 || o.USD != 0 {
		t.Errorf("ollama %+v", o)
	}
	if u := stats["unknown"]; u.Runs != 1 || u.OK != 0 || u.MedianMin != 0 {
		t.Errorf("unknown %+v", u)
	}
	out.Reset()
	if code := run([]string{"--stats", path}, &out, &errOut); code != 0 || !strings.Contains(out.String(), "claude           4    3       5.00     8.00       7000     0.50") {
		t.Errorf("table:\n%s", out.String())
	}
}

func TestStatsReportsWhatItCannotRead(t *testing.T) {
	var out, errOut bytes.Buffer
	if code := run([]string{"--stats"}, &out, &errOut); code != 2 {
		t.Errorf("no files: exit %d", code)
	}
	if code := run([]string{"--stats", filepath.Join(t.TempDir(), "none.json")}, &out, &errOut); code != 1 {
		t.Errorf("a missing file: exit %d", code)
	}
	bad := filepath.Join(t.TempDir(), "bad.json")
	if err := os.WriteFile(bad, []byte("{\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	errOut.Reset()
	if code := run([]string{"--stats", bad}, &out, &errOut); code != 1 || !strings.Contains(errOut.String(), "line 1") {
		t.Errorf("a bad record: exit %d %s", code, errOut.String())
	}
	if percentile(nil, 50) != 0 || percentile([]float64{3, 1, 2}, 0) != 1 || percentile([]float64{3, 1, 2}, 100) != 3 {
		t.Error("percentile")
	}
}
