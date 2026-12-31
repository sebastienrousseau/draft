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
)

// noFormats is the --format that leaves the article as Markdown only.
const noFormats = "none"

// defaultFormats are the renditions a new draft gets when --format is not
// given: a PDF, which opens anywhere and is easier to read through than
// Markdown under its frontmatter.
func defaultFormats() []render.Format { return []render.Format{render.PDF} }

// parseFormatFlag reads --format. A review edits an article that already
// exists, and renders nothing, so asking for both is a mistake to report
// rather than a flag to ignore.
func parseFormatFlag(o options) ([]render.Format, error) {
	switch strings.TrimSpace(o.format) {
	case noFormats:
		return nil, nil
	case "":
		if o.reviewPath != "" {
			return nil, nil
		}
		return defaultFormats(), nil
	}
	formats, err := render.ParseFormats(o.format)
	if err == nil && len(formats) > 0 && o.reviewPath != "" {
		err = errors.New("renders a new draft; it does not apply to --review")
	}
	return formats, err
}

// jobsFor builds the jobs the arguments ask for, each with the --format
// renditions, or returns the exit code to stop on: 2 for a bad --format,
// checked before any source is looked for, and 1 for a source not found.
func jobsFor(cfg config.Config, o options, stderr io.Writer) ([]pipeline.Job, int) {
	formats, err := parseFormatFlag(o)
	if err != nil {
		fmt.Fprintln(stderr, "draft: --format:", err)
		return nil, 2
	}
	jobs, err := buildJobs(cfg, o.args, o.reviewPath)
	if err != nil {
		fmt.Fprintln(stderr, "draft:", err)
		return nil, 1
	}
	applyFormats(jobs, formats)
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
