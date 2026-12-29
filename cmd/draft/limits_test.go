// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/sebastienrousseau/draft/config"
	"github.com/sebastienrousseau/draft/engine"
	"github.com/sebastienrousseau/draft/internal/filelock"
	"github.com/sebastienrousseau/draft/pipeline"
)

// The advice on memory is given only below the limit, and only when the
// memory was read: a wrong warning sends people to change a machine that is
// fine.
func TestMemoryAdviceIsGivenOnlyBelowTheLimit(t *testing.T) {
	reads := func(n uint64, err error) func() (uint64, error) {
		return func() (uint64, error) { return n, err }
	}
	failed := errors.New("no sysctl")
	rowsOf := func(show func(row func(_, _, _ string))) int {
		n := 0
		show(func(_, _, _ string) { n++ })
		return n
	}
	for _, c := range []struct {
		name   string
		remote bool
		memory func() (uint64, error)
		want   int
	}{
		{"below", false, reads(config.OlmOCRRecommendedRAM-1, nil), 1},
		{"at the limit", false, reads(config.OlmOCRRecommendedRAM, nil), 0},
		{"unknown", false, reads(0, nil), 0},
		{"unreadable", false, reads(1<<30, failed), 0},
		{"no probe", false, nil, 0},
		{"read elsewhere", true, reads(1<<30, nil), 0},
	} {
		cfg := config.Config{OCR: config.OCR{Remote: c.remote}}
		if got := rowsOf(func(row func(_, _, _ string)) { doctorOCRMemory(cfg, c.memory, row) }); got != c.want {
			t.Errorf("olmOCR, %s: %d rows, want %d", c.name, got, c.want)
		}
	}
	for _, c := range []struct {
		name string
		free func() (uint64, error)
		want int
	}{
		{"below", reads(config.MinFreeLocalRAM-1, nil), 1},
		{"at the limit", reads(config.MinFreeLocalRAM, nil), 0},
		{"unknown", reads(0, nil), 0},
		{"unreadable", reads(1<<20, failed), 0},
		{"no probe", nil, 0},
	} {
		if got := rowsOf(func(row func(_, _, _ string)) { doctorFreeMemoryRow(c.free, row) }); got != c.want {
			t.Errorf("free memory, %s: %d rows, want %d", c.name, got, c.want)
		}
	}
}

// 100 is a floor a person may ask for: write only on a full battery.
func TestAFullBatteryIsAFloorThatCanBeAsked(t *testing.T) {
	for percent, ok := range map[int]bool{-1: false, 0: true, 100: true, 101: false} {
		if err := checkBudget(config.Config{CacheDir: "c"}, options{minBattery: percent, headless: true}); (err == nil) != ok {
			t.Errorf("--min-battery %d: %v", percent, err)
		}
	}
	queue := filepath.Join(t.TempDir(), "queue.json")
	const refusal = "invalid --budget or --min-battery"
	if code, e := runTheQueue(queue, "--min-battery", "101"); code != 2 || !strings.Contains(e, refusal) {
		t.Errorf("queue run --min-battery 101: exit %d, %s", code, e)
	}
	if _, e := runTheQueue(queue, "--min-battery", "100"); strings.Contains(e, refusal) {
		t.Errorf("queue run --min-battery 100 was refused: %s", e)
	}
}

func TestQueuedItemsAreNumberedOnFromTheHighest(t *testing.T) {
	q := &queueFile{Items: []queueItem{{ID: 7, Sources: []string{"a"}}, {ID: 3, Sources: []string{"b"}}}}
	if added := q.add([]queueTarget{{sources: []string{"c"}}, {sources: []string{"d"}}}); added != 2 {
		t.Fatalf("added %d, want 2", added)
	}
	var ids []int
	for _, it := range q.Items {
		ids = append(ids, it.ID)
	}
	if !slices.Equal(ids, []int{7, 3, 8, 9}) {
		t.Errorf("ids = %v", ids)
	}
}

// A folder of papers is one merged article; a folder of one paper has nothing
// to merge.
func TestAFolderIsMergedOnlyWhenItHoldsSeveral(t *testing.T) {
	dir := t.TempDir()
	for n, name := range []string{"one.txt", "two.txt"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("text"), 0o600); err != nil {
			t.Fatal(err)
		}
		sources, merge, err := resolveQueueDir(dir)
		if err != nil || len(sources) != n+1 || merge != (n > 0) {
			t.Errorf("%d papers: %d sources, merge %v, %v", n+1, len(sources), merge, err)
		}
	}
}

func TestRescheduleReadsItsDateWhereverItStands(t *testing.T) {
	for _, argv := range [][]string{
		{"--to", "2026-12-30", "paper"},
		{"paper", "--to", "2026-12-30"},
		{"--to=2026-12-30", "paper"},
		{"paper", "--to=2026-12-30"},
	} {
		var errOut bytes.Buffer
		if set, to, code, ok := parseRescheduleArgs(argv, &errOut); set != "paper" || to != "2026-12-30" || code != 0 || !ok {
			t.Errorf("%q = %q %q %d %v\n%s", argv, set, to, code, ok, errOut.String())
		}
	}
	for _, argv := range [][]string{{"paper", "--to"}, {"--to"}, {"paper"}, {"--to", "2026-12-30"}, {"paper", "--to", " "}} {
		var errOut bytes.Buffer
		if _, _, code, ok := parseRescheduleArgs(argv, &errOut); code != 2 || ok || errOut.Len() == 0 {
			t.Errorf("%q: code %d, ok %v, said %q", argv, code, ok, errOut.String())
		}
	}
}

// The signature is judged only for a set whose manifest says what it covers.
func TestTheSignatureIsJudgedOnlyForASoundSet(t *testing.T) {
	root := t.TempDir()
	opts := verifyOptions{requireSignature: true}
	sound := evaluateArt50Set(writeTestSet(t, filepath.Join(root, "2026-12-28"), "sound", "First sentence.", true), "sound", opts)
	bare := writeTestSet(t, filepath.Join(root, "2026-12-29"), "bare", "First sentence.", true)
	manifest := filepath.Join(root, "2026-12-29", "provenance", "bare-c2pa.json")
	raw, err := os.ReadFile(manifest)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(manifest, bytes.Replace(raw, []byte("article_sha256"), []byte("no_digest"), 1), 0o600); err != nil {
		t.Fatal(err)
	}
	unsound := evaluateArt50Set(bare, "bare", opts)
	for path, want := range map[string]bool{filepath.Join(root, "2026-12-28", "final", "sound-final.md"): true, bare: false} {
		if rec, _ := evaluateSetRecord(path, opts); (rec.Signature != nil) != want {
			t.Errorf("%s: signature judged %v, want %v", path, rec.Signature != nil, want)
		}
	}
	if sound.SignatureState != "missing" || unsound.SignatureState != "none" {
		t.Errorf("sound set %q, set with no digest %q", sound.SignatureState, unsound.SignatureState)
	}
}

func TestAChangeWaitsForAnotherProcess(t *testing.T) {
	path := filepath.Join(t.TempDir(), "queue.json")
	unlock, err := filelock.Lock(path+".lock", time.Second)
	if err != nil {
		t.Fatal(err)
	}
	time.AfterFunc(200*time.Millisecond, unlock)
	if _, err := changeQueue(path, func(*queueFile) {}); err != nil {
		t.Errorf("a change made during another: %v", err)
	}
}

// The online version of an article is written anew: the offline one is not
// resumed, and is kept.
func TestOnlyAnUpgradeIsWrittenAnew(t *testing.T) {
	_, papers := queueOf(t, 1, func(engine.Request) error { return nil })
	inner := newQueueRunner
	var forced []bool
	newQueueRunner = func(cfg config.Config, events chan<- pipeline.Event) *pipeline.Runner {
		forced = append(forced, cfg.ForceNew)
		return inner(cfg, events)
	}
	for _, status := range []string{queuePending, queueOfflineDone} {
		if _, err := writeQueued(t.Context(), config.Load(config.Flags{}), &queueItem{Sources: papers, Status: status}); err != nil {
			t.Fatal(err)
		}
	}
	if !slices.Equal(forced, []bool{false, true}) {
		t.Errorf("written anew = %v, want only the upgrade", forced)
	}
}

// Every flag's description starts in one column.
func TestFlagHelpIsAligned(t *testing.T) {
	var out bytes.Buffer
	if code := run([]string{"--help"}, &out, &out); code != 0 {
		t.Fatalf("exit %d", code)
	}
	plain := regexp.MustCompile("\x1b\\[[0-9;]*m").ReplaceAllString(out.String(), "")
	for _, f := range flagHelp {
		if want := fmt.Sprintf("\n  %-22s %s\n", f[0], f[1]); !strings.Contains(plain, want) {
			t.Errorf("no line %q", want)
		}
	}
}

func TestADateInANameNeedsAnArticleAfterIt(t *testing.T) {
	for stem, want := range map[string]string{
		"2026-12-29-x": "2026-12-29 x",
		"2026-12-29-":  "2026-12-30 2026-12-29-",
		"paper":        "2026-12-30 paper",
	} {
		day, slug, err := splitDatedStem(stem, "2026-12-30")
		if got := day.Format("2006-01-02") + " " + slug; err != nil || got != want {
			t.Errorf("%s = %q, %v; want %q", stem, got, err, want)
		}
	}
}
