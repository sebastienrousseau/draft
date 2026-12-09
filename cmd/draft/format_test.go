// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"fmt"
	"strings"
	"testing"

	"github.com/sebastienrousseau/draft/pipeline"
)

func TestFormatFlagIsCheckedBeforeAnythingRuns(t *testing.T) {
	for _, args := range [][]string{
		{"--format", "rtf", "/no/such/file.pdf"},
		{"--format", "pdf", "--review", "/no/such/draft.md", "/no/such/file.pdf"},
	} {
		var out, errb strings.Builder
		if code := run(args, &out, &errb); code != 2 || !strings.Contains(errb.String(), "draft: --format:") {
			t.Errorf("%v: exit %d, stderr %q", args, code, errb.String())
		}
	}
}

func TestFormatsReachEveryJob(t *testing.T) {
	jobs := []pipeline.Job{{Sources: []string{"a"}}, {Sources: []string{"b"}}}
	formats, err := parseFormatFlag(options{format: "pdf,html"})
	if err != nil {
		t.Fatal(err)
	}
	applyFormats(jobs, formats)
	if got := fmt.Sprint(jobs[0].Formats, jobs[1].Formats); got != "[pdf html] [pdf html]" {
		t.Errorf("got %s", got)
	}
}
