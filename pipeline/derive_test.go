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

	"github.com/sebastienrousseau/draft/claims"
	"github.com/sebastienrousseau/draft/data"
	"github.com/sebastienrousseau/draft/engine"
	"github.com/sebastienrousseau/draft/provenance"
)

// cellID is the value ID of the data claim for row's column.
func cellID(row, col, value string) string {
	return claims.ValueID(claims.Record{Claim: "For " + row + ", " + col + " is " + value + ".", Kind: claims.KindData})
}

var (
	oursID = cellID("ours", "accuracy", "0.82")
	baseID = cellID("base", "accuracy", "0.74")
)

// runDeriving runs one job over a results file with the writer answering
// write, strict about numbers, and returns what it saved and warned.
func runDeriving(t *testing.T, retries int, write func(int) (string, bool)) (DoneEvent, string, []string, *fakeEngine) {
	t.Helper()
	src := filepath.Join(t.TempDir(), "results.csv")
	if err := os.WriteFile(src, []byte("model,accuracy\nours,0.82\nbase,0.74\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg := testConfig(t)
	cfg.StrictNumbers, cfg.WriteRetries = true, retries
	events := make(chan Event, 512)
	var done DoneEvent
	var errText string
	var warns []string
	finished := make(chan struct{})
	go func() {
		for e := range events {
			switch ev := e.(type) {
			case DoneEvent:
				done = ev
			case ErrEvent:
				errText = string(ev)
			case WarnEvent:
				warns = append(warns, string(ev))
			}
		}
		close(finished)
	}()
	eng := &fakeEngine{name: "fake", extractResponse: "NONE", writer: write}
	NewRunner(cfg, []engine.Engine{eng}, events).Run(context.Background(), Job{Sources: []string{src}})
	close(events)
	<-finished
	return done, errText, warns, eng
}

func derivingArticle(result string) func(int) (string, bool) {
	return func(int) (string, bool) {
		return validArticle(" Ours beat the base by [= sub " + oursID + " " + baseID + " = " + result + "] points."), false
	}
}

func TestAWriterDeclaredDerivationIsRecomputedRenderedAndRecorded(t *testing.T) {
	done, errText, _, eng := runDeriving(t, 0, derivingArticle("0.08"))
	if errText != "" {
		t.Fatalf("run failed: %s", errText)
	}
	for _, want := range []string{"VALUE: [" + oursID + "] 0.82", "VALUE: [" + baseID + "] 0.74", "[= OP A B = RESULT]"} {
		if !strings.Contains(eng.lastWritePrompt, want) {
			t.Errorf("write prompt lacks %q", want)
		}
	}
	body, err := os.ReadFile(bodyPath(done.OutputPath))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(body), "Ours beat the base by 0.08 points.") || strings.Contains(string(body), "[=") {
		t.Errorf("marker not rendered:\n%s", string(body)[len(body)-200:])
	}
	var man struct {
		Assertions []struct {
			Label string          `json:"label"`
			Data  json.RawMessage `json:"data"`
		} `json:"assertions"`
	}
	readJSON(t, done.ManifestPath, &man)
	var g provenance.Grounding
	for _, a := range man.Assertions {
		if a.Label == provenance.GroundingLabel {
			_ = json.Unmarshal(a.Data, &g)
		}
	}
	want := data.Derivation{Op: "sub", A: oursID, B: baseID, AValue: "0.82", BValue: "0.74", Result: "0.08"}
	if len(g.Derivations) != 1 || g.Derivations[0] != want {
		t.Errorf("derivations = %+v", g.Derivations)
	}
	var att provenance.Attribution
	readJSON(t, done.AttributionPath, &att)
	for _, s := range att.Sentences {
		for _, n := range s.UngroundedNumbers {
			if n == "0.08" {
				t.Errorf("the derived number is reported ungrounded: %+v", s)
			}
		}
	}
}

func TestAWrongDerivationSendsTheArticleBack(t *testing.T) {
	write := func(call int) (string, bool) {
		if call == 1 {
			return derivingArticle("0.09")(call)
		}
		return derivingArticle("0.08")(call)
	}
	_, errText, warns, eng := runDeriving(t, 1, write)
	if errText != "" {
		t.Fatalf("run failed: %s", errText)
	}
	if eng.writeCalls != 2 || !strings.Contains(strings.Join(warns, "\n"), "= 0.08, not 0.09 (from 0.82 and 0.74)") {
		t.Errorf("write calls %d, warnings %q", eng.writeCalls, warns)
	}
}

func TestADerivationFromAnUnknownValueFails(t *testing.T) {
	write := func(int) (string, bool) {
		return validArticle(" Ours beat the base by [= sub d0000000000 " + baseID + " = 0.08] points."), false
	}
	_, errText, _, _ := runDeriving(t, 0, write)
	if !strings.Contains(errText, "derives a number from d0000000000, which no CLAIM's VALUE gives") {
		t.Fatalf("err = %q", errText)
	}
}

func TestABareDerivedFigureIsUngrounded(t *testing.T) {
	write := func(int) (string, bool) { return validArticle(" Ours beat the base by 0.08 points."), false }
	_, errText, _, _ := runDeriving(t, 0, write)
	if !strings.Contains(errText, "numbers not found in any claim: 0.08") {
		t.Fatalf("err = %q", errText)
	}
}

func TestDerivationsAreResolvedInTheText(t *testing.T) {
	shown := map[string]string{"d0000000001": "3", "d0000000002": "2"}
	md, derived, errs := resolveDerivations("A [= add d0000000001 d0000000002 = 5] and [=ratio d0000000001 d0000000002=1.4] and [= pct d0000000001 d0000000009 = 50].", shown)
	if md != "A 5 and [=ratio d0000000001 d0000000002=1.4] and [= pct d0000000001 d0000000009 = 50]." {
		t.Errorf("md = %q", md)
	}
	if len(derived) != 1 || derived[0].Result != "5" || len(errs) != 2 {
		t.Fatalf("derived %+v, errs %q", derived, errs)
	}
	if !strings.Contains(errs[0], "a derived number is wrong: ratio") || !strings.Contains(errs[1], "from d0000000009") {
		t.Errorf("errs = %q", errs)
	}
	if _, _, errs := resolveDerivations("[= sub d0000000009 d0000000001 = 1]", shown); len(errs) != 1 || !strings.Contains(errs[0], "d0000000009") {
		t.Errorf("unknown A: %q", errs)
	}
	if got := stripDerivations("x [= add d0000000001 d0000000002 = 5] y"); got != "x  y" {
		t.Errorf("strip = %q", got)
	}
}

func TestADerivedNumberCountsAsGrounded(t *testing.T) {
	att := provenance.Attribution{
		SentencesWithUngroundedNumbers: 2,
		Sentences: []provenance.Sentence{
			{UngroundedNumbers: []string{"0.08"}},
			{UngroundedNumbers: []string{"0.08", "12"}},
			{},
		},
	}
	acceptDerived(&att, nil)
	if att.SentencesWithUngroundedNumbers != 2 {
		t.Fatal("no derivations must change nothing")
	}
	acceptDerived(&att, []data.Derivation{{Result: "-0.08"}})
	if att.SentencesWithUngroundedNumbers != 1 || att.Sentences[0].UngroundedNumbers != nil || len(att.Sentences[1].UngroundedNumbers) != 1 {
		t.Fatalf("att = %+v", att)
	}
}

func TestARepeatedDerivationIsRecordedOnce(t *testing.T) {
	shown := map[string]string{"d0000000001": "3", "d0000000002": "2"}
	md, derived, errs := resolveDerivations("[= add d0000000001 d0000000002 = 5] then [= add d0000000001 d0000000002 = 5] and [= add d0000000001 d0000000002 = 5.0]", shown)
	if md != "5 then 5 and 5.0" || errs != nil {
		t.Fatalf("md %q, errs %q", md, errs)
	}
	// The manifest attests computations, not positions: the same one at the
	// same precision once, another precision on its own.
	if len(derived) != 2 || derived[1].Result != "5.0" {
		t.Fatalf("derived = %+v", derived)
	}
}
