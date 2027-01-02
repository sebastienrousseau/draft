// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/sebastienrousseau/draft/config"
	"github.com/sebastienrousseau/draft/provenance"
)

func isDirectory(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

// discoverSets walks root in lexical order and returns one representative file
// per article set (final/<stem>-final.md when present, else source/<stem>-body.md).
func discoverSets(root string) ([]string, error) {
	var sets []string
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil || d.IsDir() {
			return walkErr
		}
		if filepath.Base(filepath.Dir(p)) != "provenance" || !strings.HasSuffix(d.Name(), "-c2pa.json") {
			return nil
		}
		stem := strings.TrimSuffix(d.Name(), "-c2pa.json")
		dayRoot := filepath.Dir(filepath.Dir(p))
		finalPath := filepath.Join(dayRoot, "final", stem+"-final.md")
		if _, err := os.Stat(finalPath); err == nil {
			sets = append(sets, finalPath)
		} else {
			sets = append(sets, filepath.Join(dayRoot, "source", stem+"-body.md"))
		}
		return nil
	})
	slices.Sort(sets)
	return sets, err
}

func runVerifyDir(dir string, opts verifyOptions, jsonOut, verbose bool, stdout, stderr io.Writer) int {
	sets, err := discoverSets(dir)
	if err != nil || len(sets) == 0 {
		fmt.Fprintf(stderr, "draft: no article sets found under %s\n", dir)
		return 1
	}
	if jsonOut {
		return runVerifyDirJSON(sets, opts, stdout)
	}
	passed := 0
	for _, setPath := range sets {
		if verifyOneInDir(dir, setPath, opts, verbose, stdout, stderr) {
			passed++
		}
	}
	fmt.Fprintf(stdout, "verified %d/%d set(s)\n", passed, len(sets))
	if passed < len(sets) {
		return 1
	}
	return 0
}

func verifyOneInDir(root, setPath string, opts verifyOptions, verbose bool, stdout, stderr io.Writer) bool {
	if verbose {
		return runVerify(setPath, opts, stdout, stderr) == 0
	}
	rec, ok := evaluateSetRecord(setPath, opts)
	rel, _ := filepath.Rel(root, setPath)
	if ok {
		fmt.Fprintf(stdout, "PASS  %s\n", rel)
		return true
	}
	reason := rec.Error
	if reason == "" {
		reason = "article, source, signature or required review check failed"
	}
	fmt.Fprintf(stdout, "FAIL  %s (%s)\n", rel, reason)
	return false
}

func runVerifyDirJSON(sets []string, opts verifyOptions, stdout io.Writer) int {
	records := make([]provenance.VerificationRecord, 0, len(sets))
	allOK := true
	for _, setPath := range sets {
		rec, ok := evaluateSetRecord(setPath, opts)
		if !ok {
			allOK = false
		}
		records = append(records, rec)
	}
	b, _ := json.MarshalIndent(records, "", "  ")
	fmt.Fprintln(stdout, string(b))
	if !allOK {
		return 1
	}
	return 0
}

func evaluateSetRecord(path string, opts verifyOptions) (provenance.VerificationRecord, bool) {
	report, bodyPath, manifestPath, err := loadSet(path)
	if err != nil {
		return provenance.VerificationRecord{Kind: provenance.RecordKind, Error: err.Error()}, false
	}
	var sig *provenance.SignatureState
	if len(report.Problems) == 0 {
		sig = signatureFor(bodyPath, manifestPath, report.Grounding.Signed, opts)
	}
	rec := provenance.NewVerificationRecord(report, sig)
	rec.RequireRoles(report, opts.requireReviews)
	return rec, rec.Verified
}

func expandAttestTargets(primary string, extra []string) ([]string, error) {
	inputs := append([]string{primary}, extra...)
	var out []string
	for _, in := range inputs {
		if isDirectory(in) {
			found, err := discoverSets(in)
			if err != nil || len(found) == 0 {
				return nil, fmt.Errorf("no article sets found under %s", in)
			}
			out = append(out, found...)
			continue
		}
		out = append(out, in)
	}
	return out, nil
}

func runAttestTargets(cfg config.Config, o options, targets []string, stdout, stderr io.Writer) int {
	for _, target := range targets {
		one := o
		one.attestPath = target
		rv, signed, manifestPath, err := attest(cfg, one)
		if err != nil {
			fmt.Fprintln(stderr, "draft: attest:", err)
			return 1
		}
		fmt.Fprint(stdout, reviewReport(rv, signed, manifestPath))
	}
	return 0
}
