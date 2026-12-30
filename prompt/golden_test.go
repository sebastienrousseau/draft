// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package prompt

import (
	"os"
	"strings"
	"testing"

	"github.com/sebastienrousseau/draft/rules"
	"github.com/sebastienrousseau/draft/skeleton"
)

// The golden files were written by the prompts as they were before
// skeletons existed (v0.0.56), with the nonce pinned, plus the four Reader
// View lines the article skeleton's limits added in v0.0.61 and the two
// grounding rules of v0.0.64: report the source's own results, and do not
// describe the source from a selection of its claims. The "article"
// skeleton must reproduce them byte for byte, so no draft changes shape
// without the goldens, and their diff, saying so.
func TestTheArticleSkeletonReproducesThePromptsByteForByte(t *testing.T) {
	old := randomHex
	randomHex = func(int) string { return "NONCE" }
	t.Cleanup(func() { randomHex = old })
	st := rules.DefaultStyle()
	for name, got := range map[string]string{
		"writing-article.golden":  WritingWithStyle("TEMPLATES", "LEDGER", st),
		"writing-default.golden":  Writing("TEMPLATES", "LEDGER", 2250, 3000),
		"continue-article.golden": ContinueWriting("PARTIAL", "LEDGER"),
		"review-article.golden":   Review("DRAFT", "LEDGER"),
	} {
		want, err := os.ReadFile("testdata/" + name)
		if err != nil {
			t.Fatal(err)
		}
		if got != string(want) {
			t.Errorf("%s differs from the prompt before skeletons", name)
		}
	}
	if WritingWithSkeleton("TEMPLATES", "LEDGER", st, skeleton.Article()) != WritingWithStyle("TEMPLATES", "LEDGER", st) {
		t.Error("the article skeleton is not the default")
	}
}

func TestASkeletonShapesTheWritingPrompt(t *testing.T) {
	sk, err := skeleton.Load("related-work", "")
	if err != nil {
		t.Fatal(err)
	}
	st := rules.DefaultStyle()
	st.MinWords, st.MaxWords = 600, 1500
	p := WritingWithSkeleton("T", "L", st, sk)
	for _, want := range []string{sk.Format, sk.Template, "Write a 600-1500 word related-work section"} {
		if !strings.Contains(p, want) {
			t.Errorf("prompt lacks %q", want)
		}
	}
	if strings.Contains(p, "Executive Summary blockquote") {
		t.Error("the related-work prompt asks for an Executive Summary")
	}
}
