// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"strings"
	"testing"
)

func TestExplicitHelpSucceedsWithoutRunningAJob(t *testing.T) {
	for _, command := range []string{"", "check", "run", "factcheck", "review", "serve"} {
		for _, help := range []string{"--help", "-h"} {
			args := []string{help}
			if command != "" {
				args = []string{command, help}
			}
			var out, diagnostics strings.Builder
			if code := run(args, &out, &diagnostics); code != 0 {
				t.Errorf("%v exit %d, want successful help", args, code)
			}
			if diagnostics.Len()+out.Len() == 0 {
				t.Errorf("%v produced no help", args)
			}
		}
	}
}
