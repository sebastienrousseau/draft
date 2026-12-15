// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

// Package perf retains native benchmark observations and renders their measured
// distribution. Recorded microbenchmarks never stand for model or network time.
package perf

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"strings"
	"time"
)

// Sample is one completed Go benchmark, without rounding its reported metrics.
type Sample struct {
	Iterations  int64   `json:"iterations"`
	Nanoseconds float64 `json:"nanoseconds"`
	Bytes       float64 `json:"bytes"`
	Allocations float64 `json:"allocations"`
}

// Benchmark groups repeats of the same package and native benchmark name.
type Benchmark struct {
	Package string   `json:"package"`
	Name    string   `json:"name"`
	Samples []Sample `json:"samples"`
}

// Record carries the raw-observation digest and the context needed to interpret it.
type Record struct {
	Schema     string      `json:"schema"`
	MeasuredAt string      `json:"measured_at"`
	GoVersion  string      `json:"go_version"`
	GOOS       string      `json:"goos"`
	GOARCH     string      `json:"goarch"`
	CPU        string      `json:"cpu"`
	Revision   string      `json:"revision"`
	Dirty      bool        `json:"dirty"`
	RawSHA256  string      `json:"raw_sha256"`
	Benchmarks []Benchmark `json:"benchmarks"`
}

// Read limits records and raw event streams before parsing any allocation-heavy JSON.
func Read(r io.Reader, limit int64) ([]byte, error) {
	data, err := io.ReadAll(io.LimitReader(r, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > limit {
		return nil, fmt.Errorf("performance input exceeds %d bytes", limit)
	}
	return data, nil
}

// Load rejects unknown fields, extra objects and internally invalid measurements.
func Load(input io.Reader) (Record, error) {
	data, err := Read(input, 1<<20)
	if err != nil {
		return Record{}, err
	}
	var record Record
	d := json.NewDecoder(strings.NewReader(string(data)))
	d.DisallowUnknownFields()
	if err := d.Decode(&record); err != nil {
		return record, err
	}
	if err := d.Decode(new(any)); err != io.EOF {
		return Record{}, fmt.Errorf("expected one measurement record")
	}
	return record, Validate(record)
}

// Validate requires a complete, attributable experiment and five or more repeats.
func Validate(r Record) error {
	if err := validateContext(r); err != nil {
		return err
	}
	if len(r.Benchmarks) == 0 {
		return fmt.Errorf("no native benchmark observations")
	}
	seen := map[string]bool{}
	for _, b := range r.Benchmarks {
		key := b.Package + "/" + b.Name
		if seen[key] {
			return fmt.Errorf("duplicate benchmark identity")
		}
		seen[key] = true
		if err := validateBenchmark(b); err != nil {
			return err
		}
	}
	return nil
}
func validateContext(r Record) error {
	if r.Schema != "draft.perf/v1" || !digest(r.Revision, 20) || !digest(r.RawSHA256, 32) {
		return fmt.Errorf("invalid measurement schema or source digest")
	}
	if _, err := time.Parse(time.RFC3339Nano, r.MeasuredAt); err != nil {
		return fmt.Errorf("invalid measurement date: %w", err)
	}
	for _, text := range []string{r.GoVersion, r.GOOS, r.GOARCH, r.CPU} {
		if !plain(text) {
			return fmt.Errorf("missing or unsafe measurement context")
		}
	}
	return nil
}
func validateBenchmark(b Benchmark) error {
	if !plain(b.Package) || !plain(b.Name) {
		return fmt.Errorf("invalid benchmark identity")
	}
	if len(b.Samples) < 5 {
		return fmt.Errorf("%s/%s needs at least five repeats", b.Package, b.Name)
	}
	for _, s := range b.Samples {
		if err := validateSample(s); err != nil {
			return err
		}
	}
	return nil
}

func validateSample(s Sample) error {
	if s.Iterations <= 0 || s.Nanoseconds <= 0 {
		return fmt.Errorf("benchmark needs positive iterations and elapsed time")
	}
	for _, v := range []float64{s.Nanoseconds, s.Bytes, s.Allocations} {
		if math.IsNaN(v) || math.IsInf(v, 0) || v < 0 {
			return fmt.Errorf("invalid benchmark metric")
		}
	}
	return nil
}
func digest(text string, size int) bool {
	b, err := hex.DecodeString(text)
	return err == nil && len(b) == size
}
func plain(s string) bool {
	return strings.TrimSpace(s) != "" && !strings.ContainsAny(s, "\r\n\t|`<>[]\\")
}
