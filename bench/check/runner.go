// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package check

import (
	"context"
	"fmt"
	"strings"

	nativecheck "github.com/sebastienrousseau/draft/check"
	"github.com/sebastienrousseau/draft/refs"
	"github.com/sebastienrousseau/draft/refs/support"
)

// Input is a materialised checker request. Gold labels deliberately do not
// belong here: prediction code cannot consult them, even accidentally.
type Input struct {
	ID         string
	Task       string
	Manuscript string
	Reference  string
	Evidence   string
}

// VerbatimProposer supplies the claim itself as a candidate supporting quote.
// This deterministic baseline measures the product's lexical gate, not an LLM's
// semantic accuracy. The actual support verifier must accept or reject it.
type VerbatimProposer struct{}

// Support proposes a quote without consulting the source or any gold label.
func (VerbatimProposer) Support(_ context.Context, claim string, _ []string) (string, error) {
	return "VERDICT: SUPPORTED\nQUOTE: " + claim, nil
}

// CheckInput obtains predictions from the product checker and quote verifier.
// Support is judged against the complete context supplied by the dataset; this
// is not a claim that the context is a whole scholarly publication.
func CheckInput(ctx context.Context, in Input, options nativecheck.Options) (Prediction, error) {
	if err := ctx.Err(); err != nil {
		return Prediction{}, err
	}
	if in.Task == ContextSupport {
		return checkSupport(ctx, in, options.Supporter)
	}
	if in.Task != "" && in.Task != Fabrication && in.Task != ReferenceError {
		return Prediction{}, fmt.Errorf("unknown task %q", in.Task)
	}
	return checkReference(ctx, in, options)
}

func checkReference(ctx context.Context, in Input, options nativecheck.Options) (Prediction, error) {
	if len(options.Lookups) == 0 {
		return Prediction{}, fmt.Errorf("reference checking requires a lookup")
	}
	list := refs.Parse("\\bibitem{benchmark} "+in.Reference, in.ID)
	if len(list) != 1 {
		return Prediction{}, fmt.Errorf("case %s must contain one reference", in.ID)
	}
	list[0].Label = "1"
	options.Bib = list
	options.Supporter = nil
	options.Texts = nil
	body := in.Manuscript
	if body == "" {
		body = "A cited work [1]."
	}
	var doiError error
	if exists := options.DOIExists; exists != nil {
		options.DOIExists = func(ctx context.Context, doi string) (bool, error) {
			ok, err := exists(ctx, doi)
			if err != nil {
				doiError = err
			}
			return ok, err
		}
	}
	report := nativecheck.Check(ctx, in.ID, body, options)
	if doiError != nil {
		return Prediction{}, fmt.Errorf("case %s: DOI service: %w", in.ID, doiError)
	}
	if report.Unavailable {
		return Prediction{}, fmt.Errorf("case %s: a reference service was unavailable: %s", in.ID, strings.Join(report.Notes, "; "))
	}
	return referencePrediction(in.ID, report), nil
}

func referencePrediction(id string, report nativecheck.Report) Prediction {
	p := Prediction{ID: id}
	for _, finding := range report.Findings {
		switch finding.Code {
		case nativecheck.RefFabricated:
			p.Fabricated = true
			p.Incorrect = true
		case nativecheck.RefMismatch, nativecheck.RefDetails, nativecheck.RefNotInJournal:
			p.Incorrect = true
		case nativecheck.RefUnverifiable, nativecheck.RefAmbiguous:
			p.Abstained = true
		}
	}
	return p
}

func checkSupport(ctx context.Context, in Input, proposer nativecheck.Supporter) (Prediction, error) {
	if proposer == nil {
		return Prediction{}, fmt.Errorf("support checking requires a proposal backend")
	}
	claim := strings.TrimSpace(refs.StripMarkers(in.Manuscript))
	if claim == "" || strings.TrimSpace(in.Evidence) == "" {
		return Prediction{}, fmt.Errorf("support checking requires claim and evidence")
	}
	passages := []string{in.Evidence}
	answer, err := proposer.Support(ctx, claim, passages)
	if err != nil {
		return Prediction{}, fmt.Errorf("case %s: support backend: %w", in.ID, err)
	}
	result := support.Decide(support.FullText, answer, claim, passages)
	return Prediction{ID: in.ID, Unsupported: result.Verdict != support.Supported}, nil
}

// Materialiser resolves a case's pinned source URLs into input text. Synthetic
// cases are already inline. It must verify each digest before returning bytes.
type Materialiser func(context.Context, string, string) (string, error)

// Run evaluates every case, failing on unavailable services rather than
// publishing an incomplete population as if it were a complete measurement.
func Run(ctx context.Context, cases []Case, options nativecheck.Options, read Materialiser, backend string) (SuiteReport, error) {
	var predictions []Prediction
	for _, c := range cases {
		if err := validateCase(c); err != nil {
			return SuiteReport{}, err
		}
		in, err := materialise(ctx, c, read)
		if err != nil {
			return SuiteReport{}, err
		}
		p, err := CheckInput(ctx, in, options)
		if err != nil {
			return SuiteReport{}, err
		}
		predictions = append(predictions, p)
	}
	report, err := EvaluateSuite(cases, predictions)
	report.Backend = backend
	return report, err
}

func materialise(ctx context.Context, c Case, read Materialiser) (Input, error) {
	in := Input{ID: c.ID, Task: task(c)}
	name, _, _ := strings.Cut(c.Source, "@")
	fields := []struct {
		value, digest string
		target        *string
	}{
		{c.Manuscript, c.ManuscriptSHA256, &in.Manuscript}, {c.Reference, c.ReferenceSHA256, &in.Reference}, {c.Evidence, c.EvidenceSHA256, &in.Evidence},
	}
	for _, f := range fields {
		if name == "synthetic" || f.value == "" {
			*f.target = f.value
			continue
		}
		if read == nil {
			return Input{}, fmt.Errorf("outside case %s requires a materialiser", c.ID)
		}
		text, err := read(ctx, f.value, f.digest)
		if err != nil {
			return Input{}, fmt.Errorf("case %s: %w", c.ID, err)
		}
		*f.target = text
	}
	return in, nil
}
