// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/sebastienrousseau/draft/engine"
	"github.com/sebastienrousseau/draft/validate"
)

// exactWriter writes exactly the words each prompt asks for, and keeps the
// prompts. shortened is what it answers a shortening with.
type exactWriter struct {
	mu        sync.Mutex
	prompts   []string
	section   int
	shortened string
}

func (*exactWriter) Name() string { return "fake" }

func (w *exactWriter) Generate(_ context.Context, req engine.Request) (engine.Result, error) {
	w.mu.Lock()
	w.prompts = append(w.prompts, req.Prompt)
	w.mu.Unlock()
	budget := 0
	if m := budgetPattern.FindStringSubmatch(req.Prompt); m != nil {
		budget, _ = strconv.Atoi(m[1])
	}
	if budget > fakeBudgetCeiling {
		return engine.Result{}, fmt.Errorf("asked for %d words, more than any article", budget)
	}
	switch {
	case strings.Contains(req.Prompt, "is too long"):
		return engine.Result{Text: w.shortened}, nil
	case w.section > 0:
		return engine.Result{Text: words(w.section, "prose") + "."}, nil
	}
	return engine.Result{Text: words(budget, "prose") + "."}, nil
}

func (w *exactWriter) budgets(kind string) []int {
	var out []int
	for _, p := range w.prompts {
		if strings.Contains(p, kind) {
			m := budgetPattern.FindStringSubmatch(p)
			n, _ := strconv.Atoi(m[1])
			out = append(out, n)
		}
	}
	return out
}

// 24 claims make four sections of six. Of a 1,200-word aim the opening
// takes a sixth, 200, and the four sections share the other 1,000 by
// their claims; only the fourth is told it is the last.
func TestSectionBudgetsShareTheAim(t *testing.T) {
	if groups := sectionGroups(bandRecords(24)); len(groups) != 4 || len(groups[0]) != 6 {
		t.Fatalf("24 claims made %d groups, the first of %d", len(groups), len(groups[0]))
	}
	cfg := testConfig(t)
	w := &exactWriter{}
	r := NewRunner(cfg, []engine.Engine{w}, nil)
	if _, err := r.writeSections(context.Background(), bandRecords(24), "", cfg.Style, 1200); err != nil {
		t.Fatal(err)
	}
	if got := w.budgets("You are writing ONE section"); len(got) != 4 || got[0] != 250 || got[3] != 250 {
		t.Errorf("section budgets %v, want four of 250", got)
	}
	if got := w.budgets("You are writing the OPENING"); len(got) != 1 || got[0] != 200 {
		t.Errorf("opening budget %v, want 200", got)
	}
	for i, p := range w.prompts[:4] {
		if last := strings.Contains(p, "This is the last section"); last != (i == 3) {
			t.Errorf("section %d told it is last: %v", i+1, last)
		}
	}
}

// A section of exactly its budget is not shortened, and a shortening no
// shorter than the section is not taken.
func TestASectionIsShortenedOnlyWhenOverAndOnlyForLess(t *testing.T) {
	w := &exactWriter{section: 100}
	r := NewRunner(testConfig(t), []engine.Engine{w}, nil)
	text, err := r.writeSection(context.Background(), "write at most 100 words", "ledger", 100)
	if err != nil || len(w.prompts) != 1 || validate.WordCount(text) != 100 {
		t.Fatalf("a section at its budget: %d words, %d calls, %v", validate.WordCount(text), len(w.prompts), err)
	}
	w = &exactWriter{section: 120, shortened: words(120, "other") + "."}
	r = NewRunner(testConfig(t), []engine.Engine{w}, nil)
	text, err = r.writeSection(context.Background(), "write at most 100 words", "ledger", 100)
	if err != nil || len(w.prompts) != 2 || !strings.HasPrefix(text, "prose") {
		t.Fatalf("a shortening as long as the section was taken: %.20q, %d calls, %v", text, len(w.prompts), err)
	}
}
