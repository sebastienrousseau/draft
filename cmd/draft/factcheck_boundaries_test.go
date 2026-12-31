// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/sebastienrousseau/draft/claims"
	"github.com/sebastienrousseau/draft/config"
	"github.com/sebastienrousseau/draft/internal/render"
	"github.com/sebastienrousseau/draft/pipeline"
	"github.com/sebastienrousseau/draft/provenance"
)

func TestCorrectionLogAcceptsExactlyOneMiB(t *testing.T) {
	set, work, proposal := correctionBuilder(t)
	original := correctionTime
	t.Cleanup(func() { correctionTime = original })
	correctionTime = func() time.Time { return time.Unix(0, 0).UTC() }
	files, logPath, err := set.correctedFiles(work, config.Config{}, proposal, nil)
	if err != nil {
		t.Fatal(err)
	}
	proposal.Model = strings.Repeat("x", (1<<20)-len(files[logPath]))
	files, logPath, err = set.correctedFiles(work, config.Config{}, proposal, nil)
	if err != nil || len(files[logPath]) != 1<<20 {
		t.Fatalf("exactly one MiB refused: %d bytes, %v", len(files[logPath]), err)
	}
	proposal.Model += "x"
	if _, _, err := set.correctedFiles(work, config.Config{}, proposal, nil); err == nil {
		t.Fatal("one byte over the log bound accepted")
	}
}

func TestCorrectionInputAcceptsExactlyOneMiB(t *testing.T) {
	set, _, _ := correctionBuilder(t)
	final := set.before[set.finalPath]
	final.data = append(final.data, bytes.Repeat([]byte(" "), (1<<20)-len(final.data))...)
	set.before[set.finalPath] = final
	if err := set.originalText(); err != nil {
		t.Fatalf("exactly one MiB input refused: %v", err)
	}
	final.data = append(final.data, ' ')
	set.before[set.finalPath] = final
	if err := set.originalText(); err == nil {
		t.Fatal("one byte over the final input bound accepted")
	}
}

func TestCorrectionPreviousLogAcceptsExactlyOneMiB(t *testing.T) {
	set, _, _ := correctionBuilder(t)
	name := "previous-correction.json"
	path := filepath.Join(filepath.Dir(set.manifestPath), name)
	contents := []byte(`{"schema":1}`)
	contents = append(contents, bytes.Repeat([]byte(" "), (1<<20)-len(contents))...)
	writeFile(t, path, string(contents))
	set.grounding.CorrectionLog = &provenance.Source{Path: name, SHA256: correctionHash(contents)}
	if sum, found := set.resolveCorrectionLog(name); !found || sum != correctionHash(contents) {
		t.Fatal("exactly one MiB previous log refused")
	}
	writeFile(t, path, string(contents)+" ")
	if _, found := set.resolveCorrectionLog(name); found {
		t.Fatal("one byte over the previous-log bound accepted")
	}
}

func TestCorrectionSnapshotsAcceptTheMaximumSourceCount(t *testing.T) {
	set, work, _ := correctionBuilder(t)
	ref := set.grounding.Sources[0]
	set.grounding.Sources = make([]provenance.Source, config.MaxBatchSources)
	for i := range set.grounding.Sources {
		set.grounding.Sources[i] = ref
	}
	job, pinned, err := set.pinSources(work)
	if err != nil || len(job.Sources) != config.MaxBatchSources || len(pinned) != config.MaxBatchSources {
		t.Fatalf("maximum source count refused: %d snapshots, %v", len(pinned), err)
	}
	for _, path := range job.Sources {
		data, err := os.ReadFile(path)
		if err != nil || correctionHash(data) != ref.SHA256 {
			t.Fatalf("source snapshot differs: %s, %v", path, err)
		}
	}
	set.grounding.Sources = append(set.grounding.Sources, ref)
	if _, _, err := set.pinSources(t.TempDir()); err == nil {
		t.Fatal("one source over the maximum accepted")
	}
}

func TestCorrectionSourceSnapshotsEnforceTheCombinedBudget(t *testing.T) {
	set, _, _ := correctionBuilder(t)
	limit := correctionSnapshotLimit
	t.Cleanup(func() { correctionSnapshotLimit = limit })
	correctionSnapshotLimit = 8
	a, b := filepath.Join(t.TempDir(), "a.txt"), filepath.Join(t.TempDir(), "b.txt")
	writeFile(t, a, "base")
	writeFile(t, b, "data")
	set.grounding.Sources = []provenance.Source{{Path: a, SHA256: correctionHash([]byte("base"))}, {Path: b, SHA256: correctionHash([]byte("data"))}}
	if _, _, err := set.pinSources(t.TempDir()); err != nil {
		t.Fatalf("exact combined source budget refused: %v", err)
	}
	if err := set.unchangedSources(); err != nil {
		t.Fatalf("exact combined source recheck refused: %v", err)
	}
	writeFile(t, b, "data+")
	set.grounding.Sources[1].SHA256 = correctionHash([]byte("data+"))
	if _, _, err := set.pinSources(t.TempDir()); err == nil {
		t.Fatal("source snapshots exceeded the combined budget")
	}
	if err := set.unchangedSources(); err == nil {
		t.Fatal("source recheck exceeded the combined budget")
	}
}

func correctionBuilder(t *testing.T) (*correctionSet, string, pipeline.FactcheckResult) {
	t.Helper()
	article, _ := factcheckFixture(t, correctionAnswer)
	set, err := loadCorrectionSet(article)
	if err != nil {
		t.Fatal(err)
	}
	work, err := os.MkdirTemp(filepath.Dir(set.manifestPath), ".draft-factcheck-*")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(work) })
	return set, work, pipeline.FactcheckResult{Body: "The score was 0.82.\n"}
}

func TestCorrectionBuilderRefusesBadBodiesLedgersLogsAndRenderers(t *testing.T) {
	set, work, proposal := correctionBuilder(t)
	proposal.Body = "no terminal newline"
	if _, err := set.publish(context.Background(), config.Config{}, work, proposal, nil); err == nil {
		t.Fatal("noncanonical correction published")
	}
	proposal.Body = "The score was 0.82.\n"
	original := renderCorrectionLedger
	t.Cleanup(func() { renderCorrectionLedger = original })
	renderCorrectionLedger = func(claims.Ledger) ([]byte, error) { return nil, errors.New("canonical ledger unavailable") }
	if _, _, err := set.correctedFiles(work, config.Config{}, proposal, nil); err == nil {
		t.Fatal("ledger serialization failure ignored")
	}
	renderCorrectionLedger = original
	set.manifest = []byte(`{"extra":"` + strings.Repeat("x", (1<<20)-30) + `"}`)
	if _, _, err := set.correctedFiles(work, config.Config{}, proposal, nil); err == nil || !strings.Contains(err.Error(), "log exceeds") {
		t.Fatalf("oversized log accepted: %v", err)
	}
	set.manifest = []byte(`{}`)
	set.formats = []render.Format{"unknown"}
	if _, _, err := set.correctedFiles(work, config.Config{}, proposal, nil); err == nil {
		t.Fatal("renderer error ignored")
	}
}

func TestCorrectionSourceStagingFailuresRefuseTheJob(t *testing.T) {
	set, work, _ := correctionBuilder(t)
	if err := os.Mkdir(filepath.Join(work, "000"), 0700); err != nil {
		t.Fatal(err)
	}
	if _, _, err := set.pinSources(work); err == nil {
		t.Fatal("existing source slot overwritten")
	}
	if err := os.Remove(filepath.Join(work, "000")); err != nil {
		t.Fatal(err)
	}
	old := writePinnedCorrectionSource
	t.Cleanup(func() { writePinnedCorrectionSource = old })
	writePinnedCorrectionSource = func(string, []byte, os.FileMode) error { return errors.New("snapshot full") }
	if _, _, err := set.pinSources(work); err == nil {
		t.Fatal("source write failure ignored")
	}
	writePinnedCorrectionSource = old
	if err := os.Remove(filepath.Join(work, "000")); err != nil {
		t.Fatal(err)
	}
	set.manifestPath = "manifest.json"
	if _, _, err := set.pinSources(work); err == nil {
		t.Fatal("inconsistent absolute/relative source roots accepted")
	}
}

func TestFactcheckGuardCatchesChangesWhileLoading(t *testing.T) {
	article, _ := factcheckFixture(t, correctionAnswer)
	_, manifest, err := locateSet(article)
	if err != nil {
		t.Fatal(err)
	}
	original := batchOpenSource
	t.Cleanup(func() { batchOpenSource = original })
	opens := 0
	batchOpenSource = func(path string) (io.ReadCloser, error) {
		if path == manifest {
			opens++
			if opens == 2 {
				writeFile(t, manifest, "{}")
			}
		}
		return original(path)
	}
	if _, err := loadCorrectionSet(article); err == nil || !strings.Contains(err.Error(), "changed while loading") {
		t.Fatalf("manifest race accepted: %v", err)
	}
}

func TestFactcheckSetCaptureFailureAndLockRefuseTheCLI(t *testing.T) {
	article, _ := factcheckFixture(t, correctionAnswer)
	body, _, err := locateSet(article)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(body); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(body, 0700); err != nil {
		t.Fatal(err)
	}
	if _, err := loadCorrectionSet(article); err == nil {
		t.Fatal("nonregular body accepted")
	}
	if err := os.Remove(body); err != nil {
		t.Fatal(err)
	}
	writeFile(t, body, "The score was 0.70.\n")
	set, err := loadCorrectionSet(article)
	if err != nil {
		t.Fatal(err)
	}
	w, err := reserveCorrection(set)
	if err != nil {
		t.Fatal(err)
	}
	defer w.close()
	var out bytes.Buffer
	if code := run([]string{"factcheck", article}, &out, &out); code != 1 {
		t.Fatal("CLI ignored existing reservation")
	}
}

func TestCorrectionSigningRefusesInvalidManifestOrLostWorkspace(t *testing.T) {
	set, work, p := correctionBuilder(t)
	files, _, err := set.correctedFiles(work, config.Config{}, p, nil)
	if err != nil {
		t.Fatal(err)
	}
	cfg := config.Config{SignCert: "cert", SignKey: "key"}
	valid := files[set.manifestPath]
	files[set.manifestPath] = []byte("{")
	if err := set.signCorrection(context.Background(), cfg, work, files); err == nil {
		t.Fatal("bad manifest signed")
	}
	files[set.manifestPath] = valid
	if err := set.signCorrection(context.Background(), cfg, filepath.Join(work, "missing"), files); err == nil {
		t.Fatal("staging failure ignored")
	}
}

func TestStagedCorrectionVerificationRefusesMissingOrChangedInputs(t *testing.T) {
	for _, scenario := range []string{"manifest", "body", "log", "missing source", "changed source", "nonregular source"} {
		t.Run(scenario, func(t *testing.T) {
			set, work, proposal := correctionBuilder(t)
			job, sources, err := set.pinSources(work)
			if err != nil {
				t.Fatal(err)
			}
			files, log, err := set.correctedFiles(work, config.Config{}, proposal, sources)
			if err != nil {
				t.Fatal(err)
			}
			switch scenario {
			case "manifest":
				files[set.manifestPath] = []byte("{")
			case "body":
				files[set.bodyPath] = []byte("unrecorded edit")
			case "log":
				delete(files, log)
			case "missing source":
				if err := os.Remove(job.Sources[0]); err != nil {
					t.Fatal(err)
				}
			case "changed source":
				writeFile(t, job.Sources[0], "unrecorded source")
			case "nonregular source":
				if err := os.Remove(job.Sources[0]); err != nil {
					t.Fatal(err)
				}
				if err := os.Mkdir(job.Sources[0], 0700); err != nil {
					t.Fatal(err)
				}
			}
			if err := set.validateCorrectedFiles(files); err == nil {
				t.Fatal("invalid staged evidence accepted")
			}
		})
	}
	set, work, proposal := correctionBuilder(t)
	if _, err := set.publish(context.Background(), config.Config{}, work, proposal, []provenance.Source{{Path: "missing.txt", SHA256: strings.Repeat("a", 64)}}); err == nil {
		t.Fatal("publication ignored staged verification failure")
	}
}

// A corrected file keeps the day its article was written.
func TestACorrectionKeepsWhenTheArticleWasWritten(t *testing.T) {
	now, made := time.Unix(1e9, 0).UTC(), time.Date(2026, 12, 1, 8, 0, 0, 0, time.UTC)
	for manifest, want := range map[string]time.Time{
		`{"assertions":[{"label":"x"},{"label":"c2pa.actions","data":{"actions":[{"when":"2026-12-01T08:00:00Z"}]}}]}`: made,
		`{"assertions":[{"label":"x","data":{"actions":[{"when":"2026-12-01T08:00:00Z"}]}}]}`:                          now,
		`{"assertions":[{"label":"c2pa.actions","data":{"actions":[]}}]}`:                                              now,
	} {
		if got := createdAt([]byte(manifest), now); !got.Equal(want) {
			t.Errorf("%s: %v, want %v", manifest, got, want)
		}
	}
}
