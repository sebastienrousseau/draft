// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sebastienrousseau/draft/data"
	"github.com/sebastienrousseau/draft/engine"
	"github.com/sebastienrousseau/draft/factcheck"
	"github.com/sebastienrousseau/draft/prompt"
)

func TestFactcheckProposalReverifiesSourcesWithoutPublishing(t *testing.T) {
	cfg := testConfig(t)
	body := "The system reached a score of 0.70 on the test set."
	e := factcheck.Edit{Old: body, New: strings.Replace(body, "0.70", "0.82", 1), Category: "number", SourceSupport: "reached a score of 0.82 on the test set"}
	raw, err := json.Marshal([]factcheck.Edit{e})
	if err != nil {
		t.Fatal(err)
	}
	eng := &fakeEngine{name: "fixture", editResponse: string(raw)}
	r := NewRunner(cfg, []engine.Engine{eng}, nil)
	result, err := r.ProposeFactcheck(context.Background(), Job{Sources: []string{writeSource(t)}}, body, nil)
	if err != nil {
		t.Fatal(err)
	}
	if result.Body != e.New || len(result.Changes) != 1 || len(result.Records) == 0 || result.Engine != eng.Name() || !result.Usage.Reported {
		t.Fatalf("incorrect proposal: %+v", result)
	}
	if eng.extractCalls == 0 || !strings.Contains(eng.lastEditPrompt, e.SourceSupport) {
		t.Fatal("editor did not use a freshly verified ledger")
	}
	if err := filepath.WalkDir(cfg.DraftsDir, func(path string, entry os.DirEntry, err error) error {
		if err == nil && !entry.IsDir() && (strings.Contains(path, "-final.") || strings.Contains(path, "-body.")) {
			t.Errorf("proposal published an article: %s", path)
		}
		return err
	}); err != nil {
		t.Fatal(err)
	}
}

func TestFactcheckProposalRejectsInventedNumbers(t *testing.T) {
	cfg := testConfig(t)
	eng := &fakeEngine{name: "fixture", editResponse: `[{"old":"score 0.70","new":"score 9400","category":"number","source_support":"reached a score of 0.82 on the test set"}]`}
	r := NewRunner(cfg, []engine.Engine{eng}, nil)
	if _, err := r.ProposeFactcheck(context.Background(), Job{Sources: []string{writeSource(t)}}, "score 0.70", nil); err == nil {
		t.Fatal("unverified number escaped the proposal gate")
	}
}

func TestFactcheckProposalFailsClosedBeforeReturningAnyChange(t *testing.T) {
	for _, name := range []string{"oversize", "no sources", "missing source", "no claims", "bad derivation", "edit error", "bad JSON", "new violation", "cancelled"} {
		t.Run(name, func(t *testing.T) {
			cfg := testConfig(t)
			eng := &fakeEngine{name: "fixture"}
			job := Job{Sources: []string{writeSource(t)}}
			body := "The score was 0.70."
			var derived []data.Derivation
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			switch name {
			case "oversize":
				body = strings.Repeat("x", prompt.MaxDraftChars+1)
			case "no sources":
				job.Sources = nil
			case "missing source":
				job.Sources = []string{filepath.Join(t.TempDir(), "absent.txt")}
			case "no claims":
				eng.extractResponse = "no claims"
			case "bad derivation":
				derived = []data.Derivation{{A: "unknown"}}
			case "edit error":
				eng.failEdit = true
			case "bad JSON":
				eng.editResponse = "not JSON"
			case "new violation":
				eng.editResponse = `[{"old":"The score was 0.70.","new":"Delve into the score of 0.82.","category":"number","source_support":"reached a score of 0.82 on the test set"}]`
			case "cancelled":
				cancel()
			}
			r := NewRunner(cfg, []engine.Engine{eng}, nil)
			result, err := r.ProposeFactcheck(ctx, job, body, derived)
			if err == nil || result.Body != "" || len(result.Changes) != 0 {
				t.Fatalf("failed proposal returned a change: %+v %v", result, err)
			}
		})
	}
}

func TestFactcheckCannotCreatePrivateWorkspace(t *testing.T) {
	t.Setenv("TMPDIR", filepath.Join(t.TempDir(), "absent"))
	r := NewRunner(testConfig(t), nil, nil)
	if _, err := r.ProposeFactcheck(context.Background(), Job{}, "body", nil); err == nil {
		t.Fatal("workspace failure ignored")
	}
}

type factcheckEngine struct {
	name string
	edit func() (engine.Result, error)
}

func (e *factcheckEngine) Name() string { return e.name }

func (e *factcheckEngine) Generate(_ context.Context, req engine.Request) (engine.Result, error) {
	if req.Kind == engine.KindEdit {
		return e.edit()
	}
	return engine.Result{Text: extractionResponse}, nil
}

func TestFactcheckRejectsTruncatedAnswers(t *testing.T) {
	eng := &factcheckEngine{name: "fixture", edit: func() (engine.Result, error) {
		return engine.Result{Text: "[]", Truncated: true}, nil
	}}
	r := NewRunner(testConfig(t), []engine.Engine{eng}, nil)
	if _, err := r.ProposeFactcheck(context.Background(), Job{Sources: []string{writeSource(t)}}, "unchanged", nil); err == nil || !strings.Contains(err.Error(), "truncated") {
		t.Fatalf("truncated verdict accepted: %v", err)
	}
}

func TestFactcheckAcceptsTheFullArticleContextWithoutClipping(t *testing.T) {
	eng := &fakeEngine{name: "fixture"}
	r := NewRunner(testConfig(t), []engine.Engine{eng}, nil)
	body := strings.Repeat("x", prompt.MaxDraftChars)
	result, err := r.ProposeFactcheck(context.Background(), Job{Sources: []string{writeSource(t)}}, body, nil)
	if err != nil || result.Body != body || !strings.Contains(eng.lastEditPrompt, body) {
		t.Fatalf("maximum-sized article was refused or clipped: %v", err)
	}
}

func TestFactcheckRecordsActualAlternateAndEditModel(t *testing.T) {
	for _, alternate := range []bool{false, true} {
		cfg := testConfig(t)
		cfg.EditModel = "editing-model"
		cfg.OllamaModel = "writing-model"
		eng := &factcheckEngine{name: "ollama", edit: func() (engine.Result, error) {
			return engine.Result{Text: "[]"}, nil
		}}
		engines := []engine.Engine{eng}
		if alternate {
			first := &factcheckEngine{name: "refuses", edit: func() (engine.Result, error) {
				return engine.Result{}, engine.ErrRefused
			}}
			engines = append([]engine.Engine{first}, eng)
		}
		r := NewRunner(cfg, engines, nil)
		body := "The system reached a score of 0.82 on the test set.\n\n"
		result, err := r.ProposeFactcheck(context.Background(), Job{Sources: []string{writeSource(t)}}, body, nil)
		if err != nil || result.Engine != "ollama" || result.Model != cfg.EditModel || result.Body != body || len(result.Changes) != 0 {
			t.Fatalf("incorrect identity or modified no-op: %+v %v", result, err)
		}
	}
}
