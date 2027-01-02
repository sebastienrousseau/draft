// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/sebastienrousseau/draft/config"
	"github.com/sebastienrousseau/draft/internal/render"
	"github.com/sebastienrousseau/draft/pipeline"
	"github.com/sebastienrousseau/draft/render/latex"
)

// noFormats is the --format that leaves the article as Markdown only.
const noFormats = "none"

// defaultFormats are the renditions a new draft gets when --format is not
// given: a PDF, which opens anywhere and is easier to read through than
// Markdown under its frontmatter.
func defaultFormats() []render.Format { return []render.Format{render.PDF} }

// parseFormatFlag reads --format and returns the internal render formats plus
// whether LaTeX output was requested. A review edits an article that already
// exists, and renders nothing, so asking for both is a mistake to report
// rather than a flag to ignore.
func parseFormatFlag(o options) ([]render.Format, bool, error) {
	switch strings.TrimSpace(o.format) {
	case noFormats:
		return nil, false, nil
	case "":
		if o.reviewPath != "" {
			return nil, false, nil
		}
		return defaultFormats(), false, nil
	}
	rest, latexOut := splitFormatTokens(o.format)
	formats, err := render.ParseFormats(strings.Join(rest, ","))
	if err == nil && (len(formats) > 0 || latexOut) && o.reviewPath != "" {
		err = errors.New("renders a new draft; it does not apply to --review")
	}
	return formats, latexOut, err
}

func splitFormatTokens(raw string) ([]string, bool) {
	var rest []string
	var latexOut bool
	for _, part := range strings.Split(raw, ",") {
		switch name := strings.TrimSpace(part); name {
		case "":
		case "latex", "tex":
			latexOut = true
		default:
			rest = append(rest, name)
		}
	}
	return rest, latexOut
}

// jobsFor builds the jobs the arguments ask for, each with the --format
// renditions, or returns the exit code to stop on: 2 for a bad --format or
// --venue, checked before any source is looked for, and 1 for a source not found.
func jobsFor(cfg config.Config, o options, stderr io.Writer) ([]pipeline.Job, int) {
	formats, latexOut, err := parseFormatFlag(o)
	if err != nil {
		fmt.Fprintln(stderr, "draft: --format:", err)
		return nil, 2
	}
	if o.venue != "" {
		if _, err := latex.VenueByName(o.venue); err != nil {
			fmt.Fprintln(stderr, "draft: --venue:", err)
			return nil, 2
		}
	}
	jobs, err := buildJobs(cfg, o.args, o.reviewPath)
	if err != nil {
		fmt.Fprintln(stderr, "draft:", err)
		return nil, 1
	}
	applyFormats(jobs, formats)
	for i := range jobs {
		if latexOut {
			jobs[i].Formats = append(jobs[i].Formats, "latex")
		}
		jobs[i].Venue = o.venue
		jobs[i].Anonymous = o.anonymous
	}
	return jobs, 0
}

// applyFormats asks every job for the same renditions.
func applyFormats(jobs []pipeline.Job, formats []render.Format) {
	for i := range jobs {
		for _, f := range formats {
			jobs[i].Formats = append(jobs[i].Formats, string(f))
		}
	}
}
