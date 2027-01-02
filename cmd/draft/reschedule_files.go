// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/sebastienrousseau/draft/pipeline"
	"github.com/sebastienrousseau/draft/provenance"
)

// Seams for the steps a disk can refuse, so a test can refuse them.
var (
	rescheduleTempDir = os.MkdirTemp
	rescheduleRename  = os.Rename
	rescheduleRemove  = os.Remove
)

// setFolders are the folders of a day that hold a set's files. The day's own
// folder is last: only a kept ledger or a run's leftovers sit there.
var setFolders = []string{"source", "yaml", "final", "provenance", ""}

// setMoves maps each file of the set, relative to its day, to its name on the
// new day. A day can hold other articles, their translations and the user's
// own files; whatever is not in the map stays where it is.
func setMoves(p reschedulePlan) map[string]string {
	others := longerStems(p.oldDay, p.oldStem)
	ledger := keptLedger(p)
	moves := map[string]string{}
	for _, sub := range setFolders {
		// A folder that cannot be listed is left alone, not lost: only files
		// that were copied are ever removed.
		entries, _ := os.ReadDir(filepath.Join(p.oldDay, sub))
		for _, e := range entries {
			if e.IsDir() {
				continue
			}
			if name, ours := movedName(p, others, sub, e.Name()); ours {
				moves[filepath.Join(sub, e.Name())] = name
			} else if sub == "" && ledger(e.Name()) {
				// The manifest knows the ledger by this name.
				moves[e.Name()] = e.Name()
			}
		}
	}
	addTranslations(p, moves)
	return moves
}

// movedName is the path a file of the set takes on the new day, and whether
// the file is the set's at all.
func movedName(p reschedulePlan, others []string, sub, name string) (string, bool) {
	for _, stem := range others {
		if strings.HasPrefix(name, stem+"-") {
			return "", false
		}
	}
	// A correction's log and ledger keep their names, which the manifest
	// records. After one move they carry an earlier date than the set.
	if sub == "provenance" && strings.HasPrefix(undated(name), undated(p.oldStem)+"-factcheck") {
		return filepath.Join(sub, name), true
	}
	rest, ours := strings.CutPrefix(name, p.oldStem+"-")
	return filepath.Join(sub, p.newStem+"-"+rest), ours
}

// undated is a name without its leading publication date.
func undated(name string) string {
	_, slug, err := splitDatedStem(name, "")
	if err != nil {
		return name
	}
	return slug
}

// longerStems lists the day's other sets whose names start with this one's,
// as the "-2" of a repeated title does. Their files match its prefix too.
func longerStems(day, stem string) []string {
	var stems []string
	for sub, suffix := range map[string]string{"source": "-body.md", "final": "-final.md", "provenance": "-c2pa.json"} {
		entries, _ := os.ReadDir(filepath.Join(day, sub))
		for _, e := range entries {
			other, isSet := strings.CutSuffix(e.Name(), suffix)
			if isSet && strings.HasPrefix(other, stem+"-") {
				stems = append(stems, other)
			}
		}
	}
	return stems
}

// keptLedger recognises the claim ledger kept for this set, and its text
// view, by the name in the manifest or, before that was recorded, by digest.
func keptLedger(p reschedulePlan) func(name string) bool {
	// Without a readable manifest the staged set fails verification anyway.
	manifest, _ := os.ReadFile(filepath.Join(p.oldDay, "provenance", p.oldStem+"-c2pa.json"))
	g, _, _ := provenance.ParseManifest(manifest)
	return func(name string) bool {
		if !strings.HasSuffix(name, pipeline.LedgerJSONSuffix) && !strings.HasSuffix(name, pipeline.LedgerSuffix) {
			return false
		}
		if g.Ledger != "" {
			return ownsLedger(name, p.oldStem, g)
		}
		data, err := os.ReadFile(filepath.Join(p.oldDay, name))
		sum := sha256.Sum256(data)
		return err == nil && hex.EncodeToString(sum[:]) == g.LedgerSHA256
	}
}

// publishRescheduled puts the staged day in place and only then removes the
// originals of the files it copied. A failure before that leaves the set as
// it was; a failure after leaves it in both places, and says so.
func publishRescheduled(p reschedulePlan, staging string, moves map[string]string) error {
	if err := rescheduleRemove(p.newDay); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("cannot use the target day; original left untouched: %w", err)
	}
	// MkdirTemp makes a private folder, and this one is becoming a day.
	_ = os.Chmod(staging, 0o755)
	if err := rescheduleRename(staging, p.newDay); err != nil {
		return fmt.Errorf("cannot put the new day in place; original left untouched: %w", err)
	}
	var failed []error
	for from := range moves {
		if err := rescheduleRemove(filepath.Join(p.oldDay, from)); err != nil {
			failed = append(failed, err)
		}
	}
	if len(failed) > 0 {
		return fmt.Errorf("the article is now in %s, but its old copy could not be removed: %w", p.newDay, errors.Join(failed...))
	}
	return nil
}

// pruneDay removes the folders the move emptied and reports whether the day
// still holds anything. Finder's .DS_Store does not count as something.
func pruneDay(day string) (kept bool) {
	for _, sub := range slices.Concat(languageFolders(day), []string{translationsFolder}, setFolders) {
		dir := filepath.Join(day, sub)
		entries, _ := os.ReadDir(dir)
		if slices.ContainsFunc(entries, func(e os.DirEntry) bool { return e.Name() != ".DS_Store" }) {
			continue
		}
		_ = os.Remove(filepath.Join(dir, ".DS_Store"))
		_ = os.Remove(dir)
	}
	return isDirectory(day)
}
