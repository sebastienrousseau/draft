// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0
package perf

import (
	"encoding/json"
	"errors"
	"math"
	"strings"
	"testing"
)

type brokenReader struct{}

func (brokenReader) Read([]byte) (int, error) { return 0, errors.New("read failed") }
func validRecord(t *testing.T) Record {
	t.Helper()
	r, err := Parse(strings.NewReader(benchmarkEvents()), "go1.27.5", strings.Repeat("a", 40), false)
	if err != nil {
		t.Fatal(err)
	}
	return r
}
func TestMeasurementsRejectIncompleteOrAlteredExperiments(t *testing.T) {
	for _, change := range []func(*Record){
		func(r *Record) { r.Schema = "other" }, func(r *Record) { r.Revision = "bad" }, func(r *Record) { r.MeasuredAt = "bad" },
		func(r *Record) { r.CPU = "" }, func(r *Record) { r.GoVersion = "<unsafe>" }, func(r *Record) { r.Benchmarks = nil },
		func(r *Record) { r.Benchmarks = append(r.Benchmarks, r.Benchmarks[0]) }, func(r *Record) { r.Benchmarks[0].Name = "" },
		func(r *Record) { r.Benchmarks[0].Samples = r.Benchmarks[0].Samples[:4] }, func(r *Record) { r.Benchmarks[0].Samples[0].Iterations = 0 },
		func(r *Record) { r.Benchmarks[0].Samples[0].Nanoseconds = 0 }, func(r *Record) { r.Benchmarks[0].Samples[0].Nanoseconds = math.NaN() },
		func(r *Record) { r.Benchmarks[0].Samples[0].Bytes = math.Inf(1) }, func(r *Record) { r.Benchmarks[0].Samples[0].Allocations = -1 },
	} {
		r := validRecord(t)
		change(&r)
		if err := Validate(r); err == nil {
			t.Fatalf("invalid record accepted: %+v", r)
		}
	}
	raw, _ := json.Marshal(validRecord(t))
	if _, err := Load(strings.NewReader(string(raw))); err != nil {
		t.Fatal(err)
	}
	for _, input := range []string{"{", "{} {}", `{"unknown":true}`} {
		if _, err := Load(strings.NewReader(input)); err == nil {
			t.Fatal(input)
		}
	}
	if _, err := Load(brokenReader{}); err == nil {
		t.Fatal("read failure")
	}
	if _, err := Read(strings.NewReader("12345"), 4); err == nil {
		t.Fatal("byte limit")
	}
}
func TestNativeEventParsingFailsInsteadOfDroppingSamples(t *testing.T) {
	input := benchmarkEvents()
	for _, bad := range []string{
		"{", "", strings.ReplaceAll(input, `"Action":"pass"`, `"Action":"ignored"`),
		strings.ReplaceAll(input, "1000 100 ns/op", "bad 100 ns/op"),
		strings.ReplaceAll(input, "1000 100 ns/op", "1000 NaN ns/op"),
		strings.ReplaceAll(input, "32 B/op 2 allocs/op", "32 B/op"),
		strings.ReplaceAll(input, "32 B/op 2 allocs/op", "32 B/op 2 allocs/op extra"),
		strings.ReplaceAll(input, "32 B/op 2 allocs/op", "32 B/op 2 B/op"),
		strings.ReplaceAll(input, "32 B/op 2 allocs/op", "bad B/op 2 allocs/op"),
		strings.ReplaceAll(input, "32 B/op 2 allocs/op", "32 B/op 2 other/op"),
		input + "{\"Action\":\"output\",\"Output\":\"cpu: Other CPU\\n\"}\n",
	} {
		if _, err := Parse(strings.NewReader(bad), "go1.27.5", strings.Repeat("a", 40), false); err == nil {
			t.Fatal("bad observation accepted", bad)
		}
	}
	if _, err := Parse(brokenReader{}, "go1.27.5", strings.Repeat("a", 40), false); err == nil {
		t.Fatal("reader failure")
	}
	if _, err := Parse(strings.NewReader(input), "go1.27.5", "bad", false); err == nil {
		t.Fatal("invalid source identity")
	}
}
func TestTablePreservesScopeRangesAndMarkerBoundaries(t *testing.T) {
	r := validRecord(t)
	if _, err := Table(Record{}); err == nil {
		t.Fatal("empty measurements")
	}
	for _, readme := range []string{"none", Begin + End + End, End + Begin} {
		if _, err := Replace(readme, r); err == nil {
			t.Fatal("ambiguous markers", readme)
		}
	}
	if _, err := Replace(Begin+End, Record{}); err == nil {
		t.Fatal("invalid measurements")
	}
	for _, scale := range []float64{1e4, 1e1} {
		r := validRecord(t)
		for i := range r.Benchmarks[0].Samples {
			r.Benchmarks[0].Samples[i].Nanoseconds *= scale
		}
		table, err := Table(r)
		if err != nil || (!strings.Contains(table, "ms") && !strings.Contains(table, "µs")) {
			t.Fatal(table, err)
		}
	}
	if got := median([]float64{1, 2, 3, 4, 5, 6}); got != 3.5 {
		t.Fatal(got)
	}
}
