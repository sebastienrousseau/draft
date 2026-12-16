// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sebastienrousseau/draft/config"
	"github.com/sebastienrousseau/draft/engine"
	"github.com/sebastienrousseau/draft/pipeline"
	"github.com/sebastienrousseau/draft/provenance"
)

type correctionEngine struct {
	answer string
	onEdit func()
}

func (e correctionEngine) Name() string { return "fixture" }
func (e correctionEngine) Generate(_ context.Context, req engine.Request) (engine.Result, error) {
	if req.Kind == engine.KindExtract {
		return engine.Result{Text: "CLAIM: The score was 0.82 on the test set\nSOURCE_QUOTE: \"reached a score of 0.82 on the test set\"\nTYPE: metric\nSTRENGTH: demonstrated\n---\n"}, nil
	}
	if e.onEdit != nil {
		e.onEdit()
	}
	return engine.Result{Text: e.answer}, nil
}

func factcheckFixture(t *testing.T, answer string) (string, string) {
	t.Helper()
	day, stem := writeSet(t, "The score was 0.70.", false)
	src := filepath.Join(t.TempDir(), "paper.txt")
	text := []byte("The system reached a score of 0.82 on the test set.")
	if err := os.WriteFile(src, text, 0600); err != nil {
		t.Fatal(err)
	}
	ref := provenance.Source{Path: src, SHA256: correctionHash(text)}
	m := provenance.NewManifest(provenance.ManifestInput{Body: "The score was 0.70.\n", Sources: []provenance.Source{ref}})
	mb, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(day, "provenance", stem+"-c2pa.json"), mb, 0600); err != nil {
		t.Fatal(err)
	}
	original := newFactcheckRunner
	t.Cleanup(func() { newFactcheckRunner = original })
	newFactcheckRunner = func(cfg config.Config, events chan<- pipeline.Event) *pipeline.Runner {
		return pipeline.NewRunner(cfg, []engine.Engine{correctionEngine{answer: answer}}, events)
	}
	t.Setenv("DRAFT_NO_CONFIG", "1")
	t.Setenv("DRAFT_ENGINE", "auto")
	t.Setenv("DRAFT_C2PA_CERT", "")
	t.Setenv("DRAFT_C2PA_KEY", "")
	return filepath.Join(day, "final", stem+"-final.md"), src
}

const correctionAnswer = `[{"old":"The score was 0.70.","new":"The score was 0.82.","category":"number","source_support":"reached a score of 0.82 on the test set"}]`

func TestFactcheckCLIProducesAVerifiableCorrectionWithoutHumanReview(t *testing.T) {
	article, src := factcheckFixture(t, correctionAnswer)
	var stdout, stderr bytes.Buffer
	if code := run([]string{"factcheck", article}, &stdout, &stderr); code != 0 {
		t.Fatalf("factcheck exit %d: %s / %s", code, stdout.String(), stderr.String())
	}
	final, err := os.ReadFile(article)
	if err != nil || !strings.Contains(string(final), "0.82") || !strings.Contains(string(final), "title: x") {
		t.Fatalf("body or curated metadata lost: %s %v", final, err)
	}
	if err := os.Remove(src); err != nil {
		t.Fatal(err)
	}
	stdout.Reset()
	if code := run([]string{"--json", "--verify", article}, &stdout, &stderr); code != 0 {
		t.Fatalf("correction is not verifiable after original source removal: %s %s", stdout.String(), stderr.String())
	}
	var rec provenance.VerificationRecord
	if err := json.Unmarshal(stdout.Bytes(), &rec); err != nil {
		t.Fatal(err)
	}
	if rec.CorrectionLog == nil || !rec.CorrectionLog.Matches || rec.Review != nil || rec.Disclosure.HumanOversightLevel != "prompt_guided" {
		t.Fatalf("correction lost evidence or fabricated human review: %+v", rec)
	}
}

func correctionTree(t *testing.T, root string) map[string]string {
	t.Helper()
	files := map[string]string{}
	err := filepath.WalkDir(root, func(path string, entry os.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		b, err := os.ReadFile(path)
		files[path] = string(b)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return files
}

func TestFactcheckCLINoopAndRejectedProposalsLeaveBytesUnchanged(t *testing.T) {
	for _, answer := range []string{"[]", "not JSON", strings.Replace(correctionAnswer, `0.82.`, `9400.`, 1)} {
		article, _ := factcheckFixture(t, answer)
		root := filepath.Dir(filepath.Dir(article))
		before := correctionTree(t, root)
		var out bytes.Buffer
		code := run([]string{"factcheck", article}, &out, &out)
		if (code == 0) != (answer == "[]") {
			t.Fatalf("wrong verdict for %s: %d %s", answer, code, out.String())
		}
		after := correctionTree(t, root)
		if len(after) != len(before) {
			t.Fatal("no-op or rejected correction added files")
		}
		for path, contents := range before {
			if after[path] != contents {
				t.Fatalf("original changed: %s", path)
			}
		}
	}
}
