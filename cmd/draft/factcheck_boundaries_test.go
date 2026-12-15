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

	"github.com/sebastienrousseau/draft/claims"
	"github.com/sebastienrousseau/draft/config"
	"github.com/sebastienrousseau/draft/internal/render"
	"github.com/sebastienrousseau/draft/pipeline"
	"github.com/sebastienrousseau/draft/provenance"
)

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
