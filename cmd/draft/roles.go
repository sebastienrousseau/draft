// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/sebastienrousseau/draft/internal/brand"
	"github.com/sebastienrousseau/draft/provenance"
)

// parseRoles reads --require-reviews: roles separated by commas, each a
// valid role, so a misspelt one is refused rather than never satisfied.
func parseRoles(list string) ([]string, error) {
	if list == "" {
		return nil, nil
	}
	var roles []string
	for _, r := range strings.Split(list, ",") {
		r = strings.TrimSpace(r)
		if err := provenance.ValidRole(r); err != nil {
			return nil, err
		}
		roles = append(roles, r)
	}
	return roles, nil
}

// verifyOpts is the --verify settings the command line gives.
func verifyOpts(o options) (verifyOptions, error) {
	roles, err := parseRoles(o.requireReviews)
	return verifyOptions{requireSignature: o.requireSignature, requireReviews: roles, trustList: o.trustList}, err
}

// runVerifyCLI is --verify as the command line asks for it: the human
// report, or the record with --json.
func runVerifyCLI(o options, stdout, stderr io.Writer) int {
	opts, err := verifyOpts(o)
	if err != nil {
		fmt.Fprintln(stderr, "draft: --require-reviews:", err)
		return 2
	}
	if o.reportKind != "" {
		return runVerifyReport(o, opts, stdout, stderr)
	}
	if isDirectory(o.verifyPath) {
		return runVerifyDir(o.verifyPath, opts, o.jsonOut, o.verbose, stdout, stderr)
	}
	if o.jsonOut {
		return runVerifyJSON(o.verifyPath, opts, stdout, stderr)
	}
	return runVerify(o.verifyPath, opts, stdout, stderr)
}

// reviewerName is the reviewer, with their role when they gave one.
func reviewerName(rv provenance.Review) string {
	if rv.Role == "" {
		return rv.Reviewer
	}
	return rv.Reviewer + " (" + rv.Role + ")"
}

// printRequiredRoles prints a REQUIRED REVIEWS section when roles were
// required, and reports whether the text was reviewed in every one.
func printRequiredRoles(w io.Writer, r provenance.CheckReport, roles []string) bool {
	if len(roles) == 0 {
		return true
	}
	missing := r.MissingRoles(roles)
	fmt.Fprintf(w, "\n%s\n", brand.Title.Render("REQUIRED REVIEWS"))
	for _, role := range roles {
		status, detail := "ok", "reviewed as "+role+" in this text"
		if slices.Contains(missing, role) {
			status, detail = "!!", fmt.Sprintf("no review in the role %q of this text", role)
		}
		fmt.Fprintf(w, "  %-3s %-20s %s\n", status, role, brand.Help.Render(detail))
	}
	return len(missing) == 0
}

// printReview prints the REVIEW section when a person has attested the
// article. A review of different text is a failure only when nothing else
// accounts for the article as it stands.
func printReview(w io.Writer, r provenance.CheckReport) {
	rv := r.Review
	if rv == nil {
		return
	}
	row := func(status, label, detail string) {
		fmt.Fprintf(w, "  %-3s %-20s %s\n", status, label, brand.Help.Render(detail))
	}
	fmt.Fprintf(w, "\n%s\n", brand.Title.Render("REVIEW"))
	// Every review in the assertion is of the same text, so one verdict
	// describes them all.
	status, what := "!!", ", but the article has changed since"
	switch {
	case r.ReviewMatches:
		status, what = "ok", ", who takes editorial responsibility"
	case r.DigestMatches:
		status, what = "--", ", of a different text from this one"
	}
	for _, e := range append([]provenance.Review{*rv}, rv.Earlier...) {
		row(status, "reviewed by", reviewerName(e)+" at "+e.When+what+accepted(e))
	}
	if r.ReviewMatches && rv.Edited {
		row("--", "grounding", "the figures below describe the text draft wrote, before the reviewer's edits")
	}
}

// accepted says how many sentences a review accepted one by one, when it
// applied a decisions file.
func accepted(rv provenance.Review) string {
	if len(rv.Accepted) == 0 {
		return ""
	}
	return fmt.Sprintf("; accepted %s one by one", sentenceCount(len(rv.Accepted)))
}

// sentenceCount is n sentences, in words that agree.
func sentenceCount(n int) string {
	if n == 1 {
		return "1 sentence"
	}
	return fmt.Sprintf("%d sentences", n)
}
