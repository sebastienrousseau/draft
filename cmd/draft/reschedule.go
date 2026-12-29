// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/sebastienrousseau/draft/frontmatter"
	"github.com/sebastienrousseau/draft/internal/atomicfile"
)

// runReschedule implements `draft reschedule <set> --to YYYY-MM-DD` (P1.47).
// It moves an article set to a new publishing day, rewrites every date field
// in its frontmatter and final document, verifies provenance in a staging
// directory at the same depth before committing, and refuses an occupied day.
func runReschedule(argv []string, stdout, stderr io.Writer) int {
	setArg, toStr, code, ok := parseRescheduleArgs(argv, stderr)
	if !ok {
		return code
	}
	newDate, err := time.Parse("2006-01-02", toStr)
	if err != nil {
		fmt.Fprintf(stderr, "draft reschedule: invalid --to %q (want YYYY-MM-DD)\n", toStr)
		return 2
	}
	finalPath, err := rescheduleSet(setArg, newDate)
	if err != nil {
		fmt.Fprintln(stderr, "draft reschedule:", err)
		return 1
	}
	fmt.Fprintln(stdout, finalPath)
	return 0
}

func parseRescheduleArgs(argv []string, stderr io.Writer) (setArg, toStr string, code int, ok bool) {
	var flagsFirst, positional []string
	for i := 0; i < len(argv); i++ {
		if argv[i] == "--to" && i+1 < len(argv) {
			flagsFirst = append(flagsFirst, argv[i], argv[i+1])
			i++
			continue
		}
		if strings.HasPrefix(argv[i], "-") {
			flagsFirst = append(flagsFirst, argv[i])
			continue
		}
		positional = append(positional, argv[i])
	}
	fs := flag.NewFlagSet("draft reschedule", flag.ContinueOnError)
	fs.SetOutput(stderr)
	to := fs.String("to", "", "target date (YYYY-MM-DD)")
	if c, stop := parseFlags(fs, append(flagsFirst, positional...)); stop {
		return "", "", c, false
	}
	if fs.NArg() != 1 || strings.TrimSpace(*to) == "" {
		fmt.Fprintln(stderr, "usage: draft reschedule <set> --to YYYY-MM-DD")
		return "", "", 2, false
	}
	return fs.Arg(0), strings.TrimSpace(*to), 0, true
}

type reschedulePlan struct {
	oldDay, newDay, draftsRoot string
	oldStem, newStem           string
	oldDate, newDate           time.Time
}

func rescheduleSet(setArg string, newDate time.Time) (string, error) {
	plan, err := planReschedule(setArg, newDate)
	if err != nil {
		return "", err
	}
	if err := ensureUnoccupiedDay(plan.newDay); err != nil {
		return "", err
	}
	staging, err := os.MkdirTemp(plan.draftsRoot, ".reschedule-*")
	if err != nil {
		return "", err
	}
	defer func() { _ = os.RemoveAll(staging) }()

	stagedFinal, err := stageRescheduledSet(plan, staging)
	if err != nil {
		return "", err
	}
	if _, ok := evaluateSetRecord(stagedFinal, verifyOptions{}); !ok {
		return "", errors.New("rescheduled set failed provenance verification; original left untouched")
	}
	_ = os.Remove(plan.newDay)
	_ = os.Rename(staging, plan.newDay)
	_ = os.RemoveAll(plan.oldDay)
	return filepath.Join(plan.newDay, "final", plan.newStem+"-final.md"), nil
}

func planReschedule(setArg string, newDate time.Time) (reschedulePlan, error) {
	target := setArg
	if isDirectory(setArg) {
		sets, err := discoverSets(setArg)
		if err != nil || len(sets) != 1 {
			return reschedulePlan{}, fmt.Errorf("%s must contain exactly one article set", setArg)
		}
		target = sets[0]
	}
	bodyPath, _, err := locateSet(target)
	if err != nil {
		return reschedulePlan{}, err
	}
	oldStem := strings.TrimSuffix(filepath.Base(bodyPath), "-body.md")
	oldDay := filepath.Dir(filepath.Dir(bodyPath))
	draftsRoot := filepath.Dir(oldDay)
	oldDate, slug, err := splitDatedStem(oldStem, filepath.Base(oldDay))
	if err != nil {
		return reschedulePlan{}, err
	}
	newDateStr := newDate.Format("2006-01-02")
	newDay := filepath.Join(draftsRoot, newDateStr)
	if filepath.Clean(oldDay) == filepath.Clean(newDay) {
		return reschedulePlan{}, fmt.Errorf("set is already scheduled on %s", newDateStr)
	}
	return reschedulePlan{
		oldDay: oldDay, newDay: newDay, draftsRoot: draftsRoot,
		oldStem: oldStem, newStem: newDateStr + "-" + slug,
		oldDate: oldDate, newDate: newDate,
	}, nil
}

func splitDatedStem(stem, dayFolder string) (time.Time, string, error) {
	if len(stem) > 11 && stem[4] == '-' && stem[7] == '-' && stem[10] == '-' {
		if d, err := time.Parse("2006-01-02", stem[:10]); err == nil {
			return d, stem[11:], nil
		}
	}
	d, err := time.Parse("2006-01-02", dayFolder)
	if err != nil {
		return time.Time{}, "", fmt.Errorf("cannot determine original date from %s", stem)
	}
	return d, stem, nil
}

func ensureUnoccupiedDay(dayDir string) error {
	entries, err := os.ReadDir(dayDir)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if len(entries) > 0 {
		return fmt.Errorf("target day %s is already occupied", filepath.Base(dayDir))
	}
	return nil
}

func stageRescheduledSet(p reschedulePlan, staging string) (string, error) {
	bodyBytes, err := os.ReadFile(filepath.Join(p.oldDay, "source", p.oldStem+"-body.md"))
	if err != nil {
		return "", err
	}
	fmBytes, err := os.ReadFile(filepath.Join(p.oldDay, "yaml", p.oldStem+"-frontmatter.yaml"))
	if err != nil {
		return "", err
	}
	rewrittenFM := strings.TrimSpace(frontmatter.RewriteDates(string(fmBytes), p.oldDate, p.newDate))
	bodyTrim := strings.TrimSpace(string(bodyBytes))
	finalDoc := bodyTrim + "\n"
	if rewrittenFM != "" && rewrittenFM != "---\n---" {
		finalDoc = frontmatter.Combine(rewrittenFM, bodyTrim)
	}

	stagedFinal := filepath.Join(staging, "final", p.newStem+"-final.md")
	writes := map[string][]byte{
		filepath.Join(staging, "source", p.newStem+"-body.md"):        bodyBytes,
		filepath.Join(staging, "yaml", p.newStem+"-frontmatter.yaml"): []byte(rewrittenFM + "\n"),
		stagedFinal: []byte(finalDoc),
	}
	for _, sub := range []string{"provenance", "final", ""} {
		collectSiblingFiles(p, staging, sub, writes)
	}
	for dst := range writes {
		_ = os.MkdirAll(filepath.Dir(dst), 0o755)
	}
	return stagedFinal, atomicfile.WriteSet(writes, 0o644)
}

func collectSiblingFiles(p reschedulePlan, staging, sub string, writes map[string][]byte) {
	srcDir := filepath.Join(p.oldDay, sub)
	entries, err := os.ReadDir(srcDir)
	if err != nil {
		return
	}
	for _, e := range entries {
		if e.IsDir() || (sub == "final" && strings.HasSuffix(e.Name(), "-final.md")) {
			continue
		}
		data, err := os.ReadFile(filepath.Join(srcDir, e.Name()))
		if err != nil {
			continue
		}
		dstName := e.Name()
		if strings.HasPrefix(dstName, p.oldStem) {
			dstName = p.newStem + strings.TrimPrefix(dstName, p.oldStem)
		}
		writes[filepath.Join(staging, sub, dstName)] = data
	}
}
