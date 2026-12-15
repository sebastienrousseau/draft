// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package perf

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"
)

type event struct {
	Time    string
	Action  string
	Package string
	Test    string
	Output  string
}
type observations struct {
	record Record
	groups map[string]*Benchmark
	passed map[string]bool
}

// Parse consumes go test -json observations. Any failed or incomplete package,
// mixed host context, malformed metrics or missing allocation column fails.
func Parse(input io.Reader, goVersion, revision string, dirty bool) (Record, error) {
	data, err := Read(input, 32<<20)
	if err != nil {
		return Record{}, err
	}
	sum := sha256.Sum256(data)
	o := observations{record: Record{Schema: "draft.perf/v1", GoVersion: goVersion, Revision: revision, Dirty: dirty, RawSHA256: hex.EncodeToString(sum[:])}, groups: map[string]*Benchmark{}, passed: map[string]bool{}}
	d := json.NewDecoder(strings.NewReader(string(data)))
	for {
		var e event
		err := d.Decode(&e)
		if err == io.EOF {
			break
		}
		if err != nil {
			return Record{}, err
		}
		if err := o.add(e); err != nil {
			return Record{}, err
		}
	}
	keys := make([]string, 0, len(o.groups))
	for key := range o.groups {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		b := o.groups[key]
		if !o.passed[b.Package] {
			return Record{}, fmt.Errorf("package %s did not complete", b.Package)
		}
		o.record.Benchmarks = append(o.record.Benchmarks, *b)
	}
	return o.record, Validate(o.record)
}
func (o *observations) add(e event) error {
	if o.record.MeasuredAt == "" {
		o.record.MeasuredAt = e.Time
	}
	switch e.Action {
	case "fail":
		return fmt.Errorf("native benchmark failed: %s", e.Package)
	case "pass":
		if e.Test == "" {
			o.passed[e.Package] = true
		}
	case "output":
		return o.output(e)
	}
	return nil
}
func (o *observations) output(e event) error {
	for _, line := range strings.Split(e.Output, "\n") {
		if err := o.header(line); err != nil {
			return err
		}
		fields := strings.Fields(line)
		if len(fields) < 2 || !strings.HasPrefix(fields[0], "Benchmark") {
			continue
		}
		sample, err := parseSample(fields)
		if err != nil {
			return fmt.Errorf("%s: %w", e.Package, err)
		}
		key := e.Package + "/" + fields[0]
		if o.groups[key] == nil {
			o.groups[key] = &Benchmark{Package: e.Package, Name: fields[0]}
		}
		o.groups[key].Samples = append(o.groups[key].Samples, sample)
	}
	return nil
}
func (o *observations) header(line string) error {
	fields := []struct {
		prefix string
		value  *string
	}{{"goos:", &o.record.GOOS}, {"goarch:", &o.record.GOARCH}, {"cpu:", &o.record.CPU}}
	for _, f := range fields {
		value, ok := strings.CutPrefix(line, f.prefix)
		if !ok {
			continue
		}
		value = strings.TrimSpace(value)
		if *f.value != "" && *f.value != value {
			return fmt.Errorf("mixed benchmark host context")
		}
		*f.value = value
	}
	return nil
}
func parseSample(fields []string) (Sample, error) {
	if len(fields) < 8 || len(fields)%2 != 0 {
		return Sample{}, fmt.Errorf("incomplete benchmark metrics")
	}
	iterations, err := strconv.ParseInt(fields[1], 10, 64)
	if err != nil {
		return Sample{}, err
	}
	values := map[string]float64{}
	for i := 2; i < len(fields); i += 2 {
		if _, exists := values[fields[i+1]]; exists {
			return Sample{}, fmt.Errorf("duplicate benchmark metric")
		}
		value, err := strconv.ParseFloat(fields[i], 64)
		if err != nil {
			return Sample{}, err
		}
		values[fields[i+1]] = value
	}
	for _, unit := range []string{"ns/op", "B/op", "allocs/op"} {
		if _, ok := values[unit]; !ok {
			return Sample{}, fmt.Errorf("missing %s", unit)
		}
	}
	sample := Sample{Iterations: iterations, Nanoseconds: values["ns/op"], Bytes: values["B/op"], Allocations: values["allocs/op"]}
	return sample, validateSample(sample)
}
