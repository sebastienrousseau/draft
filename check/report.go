// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package check

import (
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"strings"
)

// The --fail-on levels.
const (
	FailFabricated  = "fabricated"
	FailUnsupported = "unsupported" // every error, and CITE-UNSUPPORTED
	FailAny         = "any"
)

// The exit codes of `draft check`.
const (
	ExitClean       = 0
	ExitFindings    = 1
	ExitUsage       = 2
	ExitUnavailable = 3
)

// Rules describes every finding code, as the SARIF report and the docs name it.
var Rules = map[string]string{
	RefFabricated:   "A reference whose own identifier is false: a DOI no registration agency issued, or an arXiv id with no paper",
	RefMismatch:     "A reference whose DOI or arXiv id names a different work",
	RefDetails:      "A reference whose title, authors or year differ from the record of the work",
	RefNotInJournal: "A reference to a journal whose record for that year has no work with its title",
	RefAmbiguous:    "A reference two records match",
	RefRetracted:    "A reference to a retracted work",
	RefUnverifiable: "A reference no lookup has a record of, without a false identifier",
	RefUncited:      "A reference-list entry no citation names",
	CiteDangling:    "A citation that names no entry of the reference list",
	CiteUnsupported: "A citation whose work's full text had no passage the model found to state the sentence; check by hand",
	CiteWeak:        "A citation whose work's abstract does not state the sentence; its full text was not read",
	NumUnsourced:    "A number in no cited work, or not in the data file",
	HedgeUpgrade:    "A sentence that states as settled what the cited work hedges",
	QuoteUnsourced:  "A quotation not found in the cited work",
	Injection:       "Invisible characters, text a page holds but does not show, or text addressed to a model reading the manuscript",
}

// ValidFailOn reports whether level is a --fail-on level.
func ValidFailOn(level string) bool {
	return level == FailFabricated || level == FailUnsupported || level == FailAny
}

// fails reports whether f is at or above the --fail-on level.
func fails(f Finding, level string) bool {
	if level == FailAny {
		return true
	}
	if level == FailUnsupported {
		return f.Severity == Error || f.Code == CiteUnsupported
	}
	return f.Code == RefFabricated || f.Code == RefMismatch
}

// Exit is the exit code for the report at a --fail-on level: findings at or
// above it come first; then a check that could not ask about every
// reference is never clean.
func (rep Report) Exit(level string) int {
	for _, f := range rep.Findings {
		if fails(f, level) {
			return ExitFindings
		}
	}
	if rep.Unavailable {
		return ExitUnavailable
	}
	return ExitClean
}

// WriteJSON writes the report as draft.check-report/v1.
func (rep Report) WriteJSON(w io.Writer) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(rep)
}

// WriteText writes the report for a person: a verdict, then the findings
// by severity.
func (rep Report) WriteText(w io.Writer, level string) error {
	var b strings.Builder
	fmt.Fprintf(&b, "%s: %s\n", rep.Source, rep.verdict(level))
	s := rep.Summary
	fmt.Fprintf(&b, "  %d references, %d cited; %d resolved, %d unavailable, %d unchecked; %d citations supported\n",
		s.References, s.Cited, s.Resolved, s.Unavailable, s.Unchecked, s.Supported)
	for _, f := range rep.Findings {
		fmt.Fprintf(&b, "\n  %s %s", strings.ToUpper(f.Severity), f.Code)
		if f.Page > 0 {
			fmt.Fprintf(&b, " (page %d, line %d)", f.Page, f.Line)
		} else if f.Line > 0 {
			fmt.Fprintf(&b, " (line %d)", f.Line)
		}
		fmt.Fprintf(&b, ": %s\n", f.Reason)
		for _, part := range [][2]string{{"sentence", f.Sentence}, {"reference", f.Reference}, {"evidence", f.Evidence}} {
			if part[1] != "" {
				fmt.Fprintf(&b, "    %s: %s\n", part[0], part[1])
			}
		}
	}
	for _, n := range rep.Notes {
		fmt.Fprintf(&b, "\n  note: %s\n", n)
	}
	_, err := io.WriteString(w, b.String())
	return err
}

func (rep Report) verdict(level string) string {
	switch rep.Exit(level) {
	case ExitFindings:
		return fmt.Sprintf("%d error(s), %d warning(s)", rep.Summary.Errors, rep.Summary.Warnings)
	case ExitUnavailable:
		return "incomplete: some references could not be looked up; run again, or with --offline to check against local sources only"
	}
	if rep.Summary.Errors > 0 {
		// An error the level lets pass is still listed below the verdict,
		// where "clean" would contradict it.
		return fmt.Sprintf("passes --fail-on %s, with %d error(s), %d warning(s)", level, rep.Summary.Errors, rep.Summary.Warnings)
	}
	if rep.Summary.Warnings > 0 {
		return fmt.Sprintf("no errors at --fail-on %s, %d warning(s)", level, rep.Summary.Warnings)
	}
	if rep.Summary.Unchecked > 0 {
		// Offline with nothing to check against, all are: "clean" said that
		// a paper was in order of which not one reference was looked at.
		return fmt.Sprintf("nothing wrong found, but %d of %d references were not checked", rep.Summary.Unchecked, rep.Summary.References)
	}
	return "clean"
}

// sarif is the part of SARIF 2.1.0 the report fills.
type sarif struct {
	Schema  string     `json:"$schema"`
	Version string     `json:"version"`
	Runs    []sarifRun `json:"runs"`
}

type sarifRun struct {
	Tool    sarifTool     `json:"tool"`
	Results []sarifResult `json:"results"`
}

type sarifTool struct {
	Driver sarifDriver `json:"driver"`
}

type sarifDriver struct {
	Name           string      `json:"name"`
	Version        string      `json:"version,omitempty"`
	InformationURI string      `json:"informationUri"`
	Rules          []sarifRule `json:"rules"`
}

type sarifRule struct {
	ID               string       `json:"id"`
	ShortDescription sarifMessage `json:"shortDescription"`
}

type sarifMessage struct {
	Text string `json:"text"`
}

type sarifResult struct {
	RuleID    string          `json:"ruleId"`
	Level     string          `json:"level"`
	Message   sarifMessage    `json:"message"`
	Locations []sarifLocation `json:"locations"`
}

type sarifLocation struct {
	Physical sarifPhysical `json:"physicalLocation"`
}

type sarifPhysical struct {
	Artifact sarifArtifact `json:"artifactLocation"`
	Region   *sarifRegion  `json:"region,omitempty"`
}

type sarifArtifact struct {
	URI string `json:"uri"`
}

type sarifRegion struct {
	StartLine int `json:"startLine"`
}

// SARIFSchema is the schema the SARIF report names.
const SARIFSchema = "https://json.schemastore.org/sarif-2.1.0.json"

// WriteSARIF writes the reports as one SARIF 2.1.0 log, a run per
// manuscript, so GitHub code scanning can show the findings on a pull
// request.
func WriteSARIF(w io.Writer, version string, reports ...Report) error {
	codes := make([]string, 0, len(Rules))
	for c := range Rules {
		codes = append(codes, c)
	}
	sort.Strings(codes)
	driver := sarifDriver{Name: "draft check", Version: version, InformationURI: "https://draftlib.com"}
	for _, c := range codes {
		driver.Rules = append(driver.Rules, sarifRule{ID: c, ShortDescription: sarifMessage{Rules[c]}})
	}
	log := sarif{Schema: SARIFSchema, Version: "2.1.0", Runs: []sarifRun{}}
	for _, rep := range reports {
		results := make([]sarifResult, 0, len(rep.Findings))
		for _, f := range rep.Findings {
			results = append(results, sarifResultOf(rep.Source, f))
		}
		log.Runs = append(log.Runs, sarifRun{Tool: sarifTool{driver}, Results: results})
	}
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(log)
}

func sarifResultOf(source string, f Finding) sarifResult {
	level := "warning"
	if f.Severity == Error {
		level = "error"
	}
	msg := f.Reason
	for _, part := range []string{f.Reference, f.Evidence} {
		if part != "" {
			msg += ": " + part
		}
	}
	loc := sarifPhysical{Artifact: sarifArtifact{URI: source}}
	if f.Line > 0 {
		loc.Region = &sarifRegion{StartLine: f.Line}
	}
	return sarifResult{RuleID: f.Code, Level: level, Message: sarifMessage{msg}, Locations: []sarifLocation{{loc}}}
}
