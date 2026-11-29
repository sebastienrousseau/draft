// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"os"
	"sort"
	"strings"
)

// engineStats is what the recorded runs of one engine cost.
type engineStats struct {
	Runs      int     `json:"runs"`
	OK        int     `json:"ok"`
	MedianMin float64 `json:"median_min"`
	P90Min    float64 `json:"p90_min"`
	Tokens    int     `json:"median_tokens"`
	USD       float64 `json:"median_usd"`
}

// runStats is `draft --stats runs/*.json`: what articles cost, per engine,
// read from the records `draft --json` wrote. Only successful runs count
// towards the times and costs, so a failure does not look cheap.
func runStats(files []string, jsonOut bool, stdout, stderr io.Writer) int {
	if len(files) == 0 {
		fmt.Fprintln(stderr, "usage: draft --stats [--json] runs.json [more.json...]")
		return 2
	}
	var records []jobRecord
	for _, f := range files {
		recs, err := readJobRecords(f)
		if err != nil {
			fmt.Fprintf(stderr, "draft: %s: %v\n", f, err)
			return 1
		}
		records = append(records, recs...)
	}
	stats := aggregate(records)
	if jsonOut {
		if err := json.NewEncoder(stdout).Encode(stats); err != nil {
			fmt.Fprintln(stderr, "draft:", err)
			return 1
		}
		return 0
	}
	writeStats(stdout, stats)
	return 0
}

// readJobRecords reads one JSON record per line, as `draft --json` writes.
func readJobRecords(path string) ([]jobRecord, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	var out []jobRecord
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64<<10), 8<<20)
	for n := 1; sc.Scan(); n++ {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		var r jobRecord
		if err := json.Unmarshal([]byte(line), &r); err != nil {
			return nil, fmt.Errorf("line %d: %w", n, err)
		}
		out = append(out, r)
	}
	return out, sc.Err()
}

// samples are one engine's successful runs, as numbers to summarise.
type samples struct{ minutes, tokens, usd []float64 }

func (s *samples) add(r jobRecord) {
	s.minutes = append(s.minutes, float64(r.DurationMS)/60000)
	if r.Usage != nil {
		s.tokens = append(s.tokens, float64(r.Usage.InputTokens+r.Usage.OutputTokens))
		s.usd = append(s.usd, r.Usage.CostUSD)
	}
}

// aggregate groups the records by engine.
func aggregate(records []jobRecord) map[string]engineStats {
	by := map[string]*samples{}
	out := map[string]engineStats{}
	for _, r := range records {
		e := engineOf(r)
		st := out[e]
		st.Runs++
		if by[e] == nil {
			by[e] = &samples{}
		}
		if r.OK {
			st.OK++
			by[e].add(r)
		}
		out[e] = st
	}
	for e, s := range by {
		out[e] = summarise(out[e], s)
	}
	return out
}

func engineOf(r jobRecord) string {
	if r.Engine == "" {
		return "unknown"
	}
	return r.Engine
}

func summarise(st engineStats, s *samples) engineStats {
	st.MedianMin, st.P90Min = round2(percentile(s.minutes, 50)), round2(percentile(s.minutes, 90))
	st.Tokens, st.USD = int(percentile(s.tokens, 50)), round2(percentile(s.usd, 50))
	return st
}

// percentile is the nearest-rank percentile of xs, 0 for none.
func percentile(xs []float64, p float64) float64 {
	if len(xs) == 0 {
		return 0
	}
	s := append([]float64(nil), xs...)
	sort.Float64s(s)
	rank := int(math.Ceil(p / 100 * float64(len(s))))
	return s[max(rank, 1)-1]
}

func round2(x float64) float64 { return math.Round(x*100) / 100 }

func writeStats(w io.Writer, stats map[string]engineStats) {
	engines := make([]string, 0, len(stats))
	for e := range stats {
		engines = append(engines, e)
	}
	sort.Strings(engines)
	fmt.Fprintf(w, "%-12s %5s %4s %10s %8s %10s %8s\n", "engine", "runs", "ok", "median min", "p90 min", "tokens", "usd")
	for _, e := range engines {
		s := stats[e]
		fmt.Fprintf(w, "%-12s %5d %4d %10.2f %8.2f %10d %8.2f\n", e, s.Runs, s.OK, s.MedianMin, s.P90Min, s.Tokens, s.USD)
	}
}
