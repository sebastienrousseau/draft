// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"fmt"
	"io"
	"path/filepath"
	"strings"

	"github.com/sebastienrousseau/draft/provenance"
)

func runVerifyReport(o options, opts verifyOptions, stdout, stderr io.Writer) int {
	kind := strings.ToLower(strings.TrimSpace(o.reportKind))
	htmlOut, ok := parseArt50Format(kind, o.format, stderr)
	if !ok {
		return 2
	}
	targets, labels, ok := resolveReportSets(o.verifyPath, stderr)
	if !ok {
		return 1
	}
	rows, allOK := collectArt50Rows(targets, labels, opts)
	var err error
	if htmlOut {
		err = provenance.WriteArt50HTML(stdout, rows)
	} else {
		err = provenance.WriteArt50CSV(stdout, rows)
	}
	if err != nil {
		fmt.Fprintln(stderr, "draft:", err)
		return 1
	}
	if !allOK {
		return 1
	}
	return 0
}

func parseArt50Format(kind, format string, stderr io.Writer) (htmlOut, ok bool) {
	switch kind {
	case "art50":
	case "art50-html":
		return true, true
	default:
		fmt.Fprintf(stderr, "draft: --report: unknown report %q (want art50)\n", kind)
		return false, false
	}
	switch strings.ToLower(strings.TrimSpace(format)) {
	case "", "csv":
		return false, true
	case "html":
		return true, true
	default:
		fmt.Fprintf(stderr, "draft: --report art50: unknown --format %q (want csv or html)\n", format)
		return false, false
	}
}

func resolveReportSets(target string, stderr io.Writer) (sets, labels []string, ok bool) {
	if !isDirectory(target) {
		return []string{target}, []string{filepath.Base(target)}, true
	}
	found, err := discoverSets(target)
	if err != nil || len(found) == 0 {
		fmt.Fprintf(stderr, "draft: no article sets found under %s\n", target)
		return nil, nil, false
	}
	rels := make([]string, 0, len(found))
	for _, p := range found {
		rel, _ := filepath.Rel(target, p)
		rels = append(rels, rel)
	}
	return found, rels, true
}

func collectArt50Rows(sets, labels []string, opts verifyOptions) ([]provenance.Art50Row, bool) {
	rows := make([]provenance.Art50Row, 0, len(sets))
	allOK := true
	for i, setPath := range sets {
		row := evaluateArt50Set(setPath, labels[i], opts)
		if !row.MarkingPresent || !row.Verified {
			allOK = false
		}
		rows = append(rows, row)
	}
	return rows, allOK
}

func evaluateArt50Set(path, label string, opts verifyOptions) provenance.Art50Row {
	report, bodyPath, manifestPath, err := loadSet(path)
	if err != nil {
		rec := provenance.VerificationRecord{Kind: provenance.RecordKind, Error: err.Error()}
		return provenance.BuildArt50Row(label, provenance.CheckReport{}, nil, rec)
	}
	var sig *provenance.SignatureState
	if len(report.Problems) == 0 {
		sig = signatureFor(bodyPath, manifestPath, report.Grounding.Signed, opts)
	}
	rec := provenance.NewVerificationRecord(report, sig)
	rec.RequireRoles(report, opts.requireReviews)
	return provenance.BuildArt50Row(label, report, sig, rec)
}
