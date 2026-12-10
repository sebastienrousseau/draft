// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/sebastienrousseau/draft/claims"
	"github.com/sebastienrousseau/draft/internal/render"
	"github.com/sebastienrousseau/draft/provenance"
)

const reviewUsage = "usage: draft review --html FILE > review.html"

func isReview(argv []string) bool {
	return len(argv) > 0 && strings.TrimSpace(argv[0]) == "review"
}

// runReview is `draft review --html`: a page for reviewing an article
// sentence by sentence, whose decisions draft --attest --decisions applies.
func runReview(argv []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("draft review", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	html := fs.Bool("html", false, "write a self-contained review page on stdout")
	if err := fs.Parse(argv); err != nil || !*html || fs.NArg() != 1 {
		fmt.Fprintln(stderr, reviewUsage)
		return 2
	}
	page, err := reviewPage(fs.Arg(0))
	if err != nil {
		fmt.Fprintln(stderr, "draft review:", err)
		return 1
	}
	_, _ = stdout.Write(page)
	return 0
}

// reviewPage builds the review page for the set path belongs to, over the
// exact text --attest hashes, so the decisions it saves name that text.
func reviewPage(path string) ([]byte, error) {
	bodyPath, manifestPath, err := locateSet(path)
	if err != nil {
		return nil, err
	}
	body, err := readBodyOrFinal(bodyPath, path)
	if err != nil {
		return nil, err
	}
	text := body + "\n"
	attPath := strings.TrimSuffix(manifestPath, "-c2pa.json") + "-attribution.json"
	att, note := reviewAttribution(attPath, text)
	stem := strings.TrimSuffix(filepath.Base(attPath), "-attribution.json")
	return render.ReviewPage(render.ReviewInput{Stem: stem, ArticleSHA256: att.ArticleSHA256, Attribution: att, Note: note}), nil
}

// reviewAttribution is the attribution of text: the one draft wrote when it
// is for this text, else text matched again against the claims it lists,
// with a note saying so.
func reviewAttribution(path, text string) (provenance.Attribution, string) {
	b, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return provenance.Attribute(text, nil), "No attribution file was found beside the manifest, so no sentence shows its claims."
	}
	var saved provenance.Attribution
	if err == nil {
		err = json.Unmarshal(b, &saved)
	}
	if err != nil {
		return provenance.Attribute(text, nil), "The attribution file could not be read, so no sentence shows its claims: " + err.Error()
	}
	att := provenance.Attribute(text, records(saved.Claims))
	if saved.ArticleSHA256 == att.ArticleSHA256 {
		return saved, ""
	}
	return att, "The text was edited after draft attributed it, so its sentences were matched again against the same verified claims."
}

// records turns attributed claims back into ledger records, enough for
// provenance.Attribute to match sentences against them.
func records(cs []provenance.Claim) []claims.Record {
	out := make([]claims.Record, 0, len(cs))
	for _, c := range cs {
		out = append(out, claims.Record{Claim: c.Claim, SourceQuote: c.Quote, Type: c.Type, Strength: c.Strength})
	}
	return out
}
