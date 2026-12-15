// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"github.com/sebastienrousseau/draft/bench/perf"
	"os"
	"reflect"
)

func observations(o settings) (perf.Record, []byte, error) {
	if o.record != "" {
		raw, err := read(o.record, 32<<20)
		if err != nil {
			return perf.Record{}, nil, err
		}
		r, err := perf.Parse(bytes.NewReader(raw), o.goVersion, o.revision, o.dirty)
		return r, raw, err
	}
	data, err := read(o.report, 1<<20)
	if err != nil {
		return perf.Record{}, nil, err
	}
	r, err := perf.Load(bytes.NewReader(data))
	if err != nil {
		return r, nil, err
	}
	raw, err := read(o.raw, 32<<20)
	if err != nil {
		return r, nil, err
	}
	actual, err := perf.Parse(bytes.NewReader(raw), r.GoVersion, r.Revision, r.Dirty)
	if err != nil {
		return r, nil, err
	}
	if !reflect.DeepEqual(actual, r) {
		return r, nil, fmt.Errorf("measurement record differs from raw native observations")
	}
	return r, raw, nil
}
func read(path string, limit int64) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	return perf.Read(f, limit)
}
func encode(r perf.Record) []byte {
	data, _ := json.MarshalIndent(r, "", "  ") // Validated records contain only JSON-encodable scalars.
	return append(data, '\n')
}
