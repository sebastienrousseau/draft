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
	moved, err := rescheduleSet(setArg, newDate)
	if err != nil {
		fmt.Fprintln(stderr, "draft reschedule:", err)
		return 1
	}
	if moved.othersIn != "" {
		fmt.Fprintf(stderr, "draft reschedule: files that are not part of this article were left in %s\n", moved.othersIn)
	}
	fmt.Fprintln(stdout, moved.final)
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

// rescheduled is where a moved set now is, and the day it came from if that
// still holds files that are not the set's.
type rescheduled struct{ final, othersIn string }

func rescheduleSet(setArg string, newDate time.Time) (rescheduled, error) {
	plan, err := planReschedule(setArg, newDate)
	if err != nil {
		return rescheduled{}, err
	}
	if err := ensureUnoccupiedDay(plan.newDay); err != nil {
		return rescheduled{}, err
	}
	staging, err := rescheduleTempDir(plan.draftsRoot, ".reschedule-*")
	if err != nil {
		return rescheduled{}, err
	}
	defer func() { _ = os.RemoveAll(staging) }()

	moves := setMoves(plan)
	stagedFinal, err := stageRescheduledSet(plan, staging, moves)
	if err != nil {
		return rescheduled{}, err
	}
	if _, ok := evaluateSetRecord(stagedFinal, verifyOptions{}); !ok {
		return rescheduled{}, errors.New("rescheduled set failed provenance verification; original left untouched")
	}
	if err := publishRescheduled(plan, staging, moves); err != nil {
		return rescheduled{}, err
	}
	moved := rescheduled{final: filepath.Join(plan.newDay, "final", plan.newStem+"-final.md")}
	if pruneDay(plan.oldDay) {
		moved.othersIn = plan.oldDay
	}
	return moved, nil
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
	info, err := os.Stat(dayDir)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	// Asked first, because reading a file as a folder says "does not exist"
	// on Windows, and the file would then be removed to make room.
	if err == nil && !info.IsDir() {
		return fmt.Errorf("target day %s is not a folder", dayDir)
	}
	// A folder that cannot be read may hold something.
	entries, err := os.ReadDir(dayDir)
	if err != nil || len(entries) > 0 {
		return fmt.Errorf("target day %s is already occupied", filepath.Base(dayDir))
	}
	return nil
}

// stageRescheduledSet writes the set as it will be on the new day into the
// staging folder. Every file must be read in full: a file left out here
// would be missing from the new day.
func stageRescheduledSet(p reschedulePlan, staging string, moves map[string]string) (string, error) {
	body := filepath.Join("source", p.oldStem+"-body.md")
	matter := filepath.Join("yaml", p.oldStem+"-frontmatter.yaml")
	for _, need := range []string{body, matter} {
		if _, ok := moves[need]; !ok {
			return "", fmt.Errorf("the set has no %s", need)
		}
	}
	paths := make([]string, 0, len(moves))
	for from := range moves {
		paths = append(paths, filepath.Join(p.oldDay, from))
	}
	files, err := captureCorrectionFiles(paths)
	if err != nil {
		return "", err
	}

	writes := stagedFiles{}
	for from, to := range moves {
		f := files[filepath.Join(p.oldDay, from)]
		writes.add(filepath.Join(staging, to), f.mode, redateTranslation(p, from, f.data))
	}
	// The two files that carry dates replace the copies just added.
	oldMatter, bodyFile := files[filepath.Join(p.oldDay, matter)], files[filepath.Join(p.oldDay, body)]
	newMatter, finalDoc := redate(p, string(oldMatter.data), string(bodyFile.data))
	final := filepath.Join(staging, "final", p.newStem+"-final.md")
	writes.add(filepath.Join(staging, moves[matter]), oldMatter.mode, []byte(newMatter))
	writes.add(final, bodyFile.mode, []byte(finalDoc))
	return final, writes.write()
}

// redate returns the set's frontmatter with its dates moved to the new day,
// and the final document rebuilt from it.
func redate(p reschedulePlan, matter, body string) (newMatter, final string) {
	newMatter = strings.TrimSpace(frontmatter.RewriteDates(matter, p.oldDate, p.newDate))
	body = strings.TrimSpace(body)
	final = body + "\n"
	if newMatter != "" && newMatter != "---\n---" {
		final = frontmatter.Combine(newMatter, body)
	}
	return newMatter + "\n", final
}

// stagedFiles is what to write, by path, keeping each file's permission so a
// private correction log stays private.
type stagedFiles map[string]correctionFile

func (s stagedFiles) add(path string, mode os.FileMode, data []byte) {
	s[path] = correctionFile{data: data, mode: mode}
}

func (s stagedFiles) write() error {
	byMode := map[os.FileMode]map[string][]byte{}
	for path, f := range s {
		_ = os.MkdirAll(filepath.Dir(path), 0o755)
		if byMode[f.mode] == nil {
			byMode[f.mode] = map[string][]byte{}
		}
		byMode[f.mode][path] = f.data
	}
	for mode, files := range byMode {
		if err := atomicfile.WriteSet(files, mode); err != nil {
			return err
		}
	}
	return nil
}
