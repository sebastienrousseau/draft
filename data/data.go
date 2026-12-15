// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

// Package data reads results files, CSV, TSV and JSON, as sources. A file
// is rendered as Markdown tables, one header row per block, so each number
// in it reaches the claim ledger the way a table cell does: as a claim
// naming its row and column, quoting the row it sits in, held to the same
// verbatim gate as every other claim (claims.TableClaims). The rendering is
// a pure function of the file's bytes, so a quote that verifies against it
// verifies against the file.
package data

import (
	"errors"
	"strings"
)

// Table is a data file parsed: column names, then rows of cell text. The
// first column names the row.
type Table struct {
	Columns []string
	Rows    [][]string
}

// ErrEmpty is a file with no data rows.
var ErrEmpty = errors.New("no data rows")

// blockChars bounds one rendered block. The section splitter cuts a long
// source at the last blank line before its limit, and only when that
// line is past half the limit; blocks no longer than this keep every cut
// between two blocks, so no block loses its header row.
const blockChars = 2000

// Markdown renders t as Markdown tables of at most blockChars each (a
// single row longer than that gets a block of its own), separated by blank
// lines, each opening with the header row.
func (t Table) Markdown() string {
	header := row(t.Columns) + "\n" + separator(len(t.Columns)) + "\n"
	var b strings.Builder
	block := 0
	for _, cells := range t.Rows {
		line := row(cells) + "\n"
		if block > 0 && block+len(line) > blockChars {
			b.WriteString("\n")
			block = 0
		}
		if block == 0 {
			b.WriteString(header)
			block = len(header)
		}
		b.WriteString(line)
		block += len(line)
	}
	return strings.TrimSuffix(b.String(), "\n")
}

func row(cells []string) string {
	out := make([]string, len(cells))
	for i, c := range cells {
		out[i] = cell(c)
	}
	return "| " + strings.Join(out, " | ") + " |"
}

func separator(n int) string {
	return "|" + strings.Repeat(" --- |", n)
}

// cell is a value as one table cell: its whitespace runs, line breaks
// included, collapsed to single spaces, and its pipes, which would split
// the row, written as broken bars.
func cell(s string) string {
	return strings.ReplaceAll(strings.Join(strings.Fields(s), " "), "|", "¦")
}

// pad gives every row as many cells as there are columns, so a short row
// renders as a table row rather than shifting its cells left.
func pad(t Table) Table {
	for i, r := range t.Rows {
		missing := max(0, len(t.Columns)-len(r))
		t.Rows[i] = append(r, make([]string, missing)...)
	}
	return t
}
