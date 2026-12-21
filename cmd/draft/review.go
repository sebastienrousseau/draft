// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/sebastienrousseau/draft/claims"
	"github.com/sebastienrousseau/draft/config"
	"github.com/sebastienrousseau/draft/internal/render"
	"github.com/sebastienrousseau/draft/internal/sandbox"
	reviewtui "github.com/sebastienrousseau/draft/internal/tui/review"
	"github.com/sebastienrousseau/draft/provenance"
)

const reviewUsage = "usage: draft review --html FILE > review.html, or draft review --tui --reviewed-by NAME [--role ROLE] FILE"

func isReview(argv []string) bool {
	return len(argv) > 0 && strings.TrimSpace(argv[0]) == "review"
}

// runReview is `draft review`: with --html a page for reviewing an article
// sentence by sentence, whose decisions draft --attest --decisions applies;
// with --tui the same review in the terminal, signed off in place.
func runReview(argv []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("draft review", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() { fmt.Fprintln(stderr, reviewUsage) }
	html := fs.Bool("html", false, "write a self-contained review page on stdout")
	tui := fs.Bool("tui", false, "review in the terminal and sign off there")
	var o options
	fs.StringVar(&o.reviewedBy, "reviewed-by", "", "with --tui: the person taking editorial responsibility")
	fs.StringVar(&o.role, "role", "", "with --tui: the role the reviewer answers for")
	if code, stop := parseFlags(fs, argv); stop {
		return code
	}
	if *html == *tui || fs.NArg() != 1 {
		fmt.Fprintln(stderr, reviewUsage)
		return 2
	}
	o.attestPath = fs.Arg(0)
	if *tui {
		return runReviewTUI(o, stdout, stderr)
	}
	in, err := reviewText(o.attestPath)
	if err != nil {
		fmt.Fprintln(stderr, "draft review:", err)
		return 1
	}
	_, _ = stdout.Write(render.ReviewPage(in))
	return 0
}

// runReviewTUI runs the terminal review. Sign-off goes through attest with
// the decisions made, exactly as --attest --decisions would apply a file,
// so a flagged sentence refuses it the same way.
func runReviewTUI(o options, stdout, stderr io.Writer) int {
	if code := checkReviewer(o, "draft review --tui", stderr); code != 0 {
		return code
	}
	bodyPath, _, err := locateSet(o.attestPath)
	if err != nil {
		fmt.Fprintln(stderr, "draft review:", err)
		return 1
	}
	// The editor opens the file whose text is reviewed: the body, or the
	// final article when the body is gone, as readBodyOrFinal reads them.
	editPath := bodyPath
	if _, err := os.Stat(bodyPath); err != nil {
		editPath = o.attestPath
	}
	cfg := config.Load(config.Flags{})
	m, err := reviewtui.New(reviewtui.Config{
		Load: func() (reviewtui.Text, error) {
			in, err := reviewText(o.attestPath)
			return reviewtui.Text(in), err
		},
		SignOff: func(d provenance.Decisions) (string, error) {
			o.decisions, _ = json.Marshal(d)
			rv, signed, manifestPath, err := attest(cfg, o)
			if err != nil {
				return "", err
			}
			return reviewReport(rv, signed, manifestPath), nil
		},
		Edit: editorFor(editPath),
	})
	if err != nil {
		fmt.Fprintln(stderr, "draft review:", err)
		return 1
	}
	final, err := runTeaProgram(m)
	if err != nil {
		fmt.Fprintln(stderr, "draft review:", err)
		return 1
	}
	signed := final.(reviewtui.Model).Signed()
	if signed == "" {
		fmt.Fprintln(stderr, "draft review: no review was recorded")
		return 1
	}
	fmt.Fprint(stdout, signed)
	return 0
}

// editorFor runs the user's editor, $VISUAL before $EDITOR, with its own
// arguments, on path; nil when neither is set.
func editorFor(path string) func() *exec.Cmd {
	editor := strings.Fields(os.Getenv("VISUAL"))
	if len(editor) == 0 {
		editor = strings.Fields(os.Getenv("EDITOR"))
	}
	if len(editor) == 0 {
		return nil
	}
	// Built like every process draft starts; review has no offline mode, so
	// the context leaves the user's editor unconfined.
	return func() *exec.Cmd { return sandbox.Command(context.Background(), editor[0], append(editor[1:], path)...) }
}

// reviewText is the text of the set path belongs to, the exact text --attest
// hashes, so the decisions made on it name that text.
func reviewText(path string) (render.ReviewInput, error) {
	bodyPath, manifestPath, err := locateSet(path)
	if err != nil {
		return render.ReviewInput{}, err
	}
	body, err := readBodyOrFinal(bodyPath, path)
	if err != nil {
		return render.ReviewInput{}, err
	}
	text := body + "\n"
	attPath := strings.TrimSuffix(manifestPath, "-c2pa.json") + "-attribution.json"
	att, note := reviewAttribution(attPath, text)
	stem := strings.TrimSuffix(filepath.Base(attPath), "-attribution.json")
	return render.ReviewInput{Stem: stem, ArticleSHA256: att.ArticleSHA256, Attribution: att, Note: note}, nil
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
