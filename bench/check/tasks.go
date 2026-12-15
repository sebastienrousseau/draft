// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package check

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	nativecheck "github.com/sebastienrousseau/draft/check"
	"slices"
	"strings"
)

// The evaluation tasks keep bibliographic errors distinct from nonexistence.
const (
	Fabrication    = "fabrication"
	ReferenceError = "reference_error"
	ContextSupport = "support"
)

// Prediction records product findings without access to the case's gold.
// Abstained means the checker could not adjudicate the reference; its failure
// to flag a positive still counts as a miss, never a removed denominator.
type Prediction struct {
	ID          string `json:"id"`
	Fabricated  bool   `json:"fabricated"`
	Incorrect   bool   `json:"incorrect"`
	Unsupported bool   `json:"unsupported"`
	Abstained   bool   `json:"abstained,omitempty"`
}

// Stratum retains counts by the original source's gold category.
// Support is binary attribution, not a three-way contradiction classifier.
type Stratum struct {
	Cases   int `json:"cases"`
	Flagged int `json:"flagged"`
}

// TaskReport adds the labelled population and any abstentions to its metrics.
type TaskReport struct {
	Report
	Cases  int                           `json:"cases"`
	Strata map[string]map[string]Stratum `json:"strata,omitempty"`
}

// SuiteReport identifies the exact cases, backend and task-specific scores.
// Backend is set by the runner; comparisons must use the same backend.
type SuiteReport struct {
	Schema      string                `json:"schema"`
	Fingerprint string                `json:"fingerprint"`
	Backend     string                `json:"backend"`
	Tasks       map[string]TaskReport `json:"tasks"`
}

func task(c Case) string {
	if c.Task == "" {
		return Fabrication
	}
	return c.Task
}

// EvaluateSuite scores every supplied case exactly once within its task.
// Duplicate, missing and unknown predictions fail instead of dropping cases.
func EvaluateSuite(cases []Case, predictions []Prediction) (SuiteReport, error) {
	if len(cases) == 0 || len(cases) != len(predictions) {
		return SuiteReport{}, fmt.Errorf("each case requires exactly one prediction")
	}
	byID := map[string]Prediction{}
	for _, p := range predictions {
		if _, ok := byID[p.ID]; ok {
			return SuiteReport{}, fmt.Errorf("duplicate prediction %q", p.ID)
		}
		byID[p.ID] = p
	}
	groups := map[string][]Case{}
	seen := map[string]bool{}
	for _, c := range cases {
		if err := validateCase(c); err != nil {
			return SuiteReport{}, err
		}
		if _, ok := byID[c.ID]; !ok || seen[c.ID] {
			return SuiteReport{}, fmt.Errorf("missing prediction %q", c.ID)
		}
		seen[c.ID] = true
		groups[task(c)] = append(groups[task(c)], c)
	}
	report := SuiteReport{Schema: "draft.bench-check/v1", Fingerprint: fingerprint(cases), Tasks: map[string]TaskReport{}}
	for name, group := range groups {
		report.Tasks[name] = scoreTask(group, byID)
	}
	return report, nil
}

func scoreTask(cases []Case, predictions map[string]Prediction) TaskReport {
	r := TaskReport{Cases: len(cases), Report: Report{Sets: map[string]Metrics{}}}
	var labels []nativecheck.Labelled
	groups := map[string][]nativecheck.Labelled{}
	flags := map[string]bool{}
	abstentions := map[string]int{}
	for _, c := range cases {
		p := predictions[c.ID]
		gold, flag := positive(c, p)
		label := nativecheck.Labelled{ID: c.ID, Fabricated: gold}
		labels = append(labels, label)
		groups[c.Source] = append(groups[c.Source], label)
		flags[c.ID] = flag
		if p.Abstained {
			r.Overall.Abstentions++
			abstentions[c.Source]++
		}
	}
	totalAbstentions := r.Overall.Abstentions
	r.Overall = measure(labels, flags)
	r.Overall.Abstentions = totalAbstentions
	r.Overall.Coverage = proportion(len(labels)-totalAbstentions, len(labels))
	for source, group := range groups {
		m := measure(group, flags)
		m.Abstentions = abstentions[source]
		m.Coverage = proportion(len(group)-m.Abstentions, len(group))
		r.Sets[source] = m
	}
	r.Finding = map[string]string{Fabrication: nativecheck.RefFabricated, ReferenceError: "REFERENCE-ERROR", ContextSupport: nativecheck.CiteUnsupported}[task(cases[0])]
	r.Strata = caseStrata(cases, predictions)
	return r
}

func positive(c Case, p Prediction) (bool, bool) {
	switch task(c) {
	case ReferenceError:
		return *c.Expected, p.Incorrect
	case ContextSupport:
		return c.Support != "attributable", p.Unsupported
	default:
		return c.Fabricated, p.Fabricated
	}
}

func caseStrata(cases []Case, predictions map[string]Prediction) map[string]map[string]Stratum {
	out := map[string]map[string]Stratum{}
	for _, c := range cases {
		if out[c.Source] == nil {
			out[c.Source] = map[string]Stratum{}
		}
		label := c.Stratum
		if task(c) == ContextSupport {
			label = c.Support
		}
		count := out[c.Source][label]
		count.Cases++
		_, flag := positive(c, predictions[c.ID])
		if flag {
			count.Flagged++
		}
		out[c.Source][label] = count
	}
	return out
}

func fingerprint(cases []Case) string {
	sorted := slices.Clone(cases)
	slices.SortFunc(sorted, func(a, b Case) int { return strings.Compare(a.ID, b.ID) })
	data, _ := json.Marshal(sorted) // Flat string/bool cases always encode.
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}
