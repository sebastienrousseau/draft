// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package data

import (
	"strings"
	"testing"
)

func TestFirstLongDataRowDoesNotGainALeadingBlankBlock(t *testing.T) {
	table := Table{Columns: []string{"Value"}, Rows: [][]string{{strings.Repeat("x", 2001)}}}
	if text := table.Markdown(); !strings.HasPrefix(text, "| Value |\n") {
		t.Fatalf("unexpected prefix %q", text[:20])
	}
}

func TestExactlyFullDataBlockKeepsItsHeaderOnce(t *testing.T) {
	table := Table{Columns: []string{"Value"}, Rows: [][]string{{"ab"}, {strings.Repeat("x", 1970)}}}
	text := table.Markdown()
	if len(text) != 1999 || strings.Count(text, "| Value |") != 1 || strings.Contains(text, "\n\n") {
		t.Fatalf("length%d headers%d", len(text), strings.Count(text, "| Value |"))
	}
}
