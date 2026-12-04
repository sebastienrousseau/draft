// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package data

import (
	"bytes"
	"encoding/csv"
	"fmt"
)

// bom is the UTF-8 byte-order mark spreadsheet exports open with.
var bom = []byte("\xef\xbb\xbf")

// ParseCSV reads delimited text whose first record is the header: comma
// for CSV, tab for TSV. Every record must have the header's width, as
// encoding/csv requires, so a misaligned file is an error rather than a
// table whose numbers sit under the wrong column.
func ParseCSV(b []byte, comma rune) (Table, error) {
	r := csv.NewReader(bytes.NewReader(bytes.TrimPrefix(b, bom)))
	r.Comma = comma
	records, err := r.ReadAll()
	if err != nil {
		return Table{}, err
	}
	if len(records) < 2 {
		return Table{}, ErrEmpty
	}
	return Table{Columns: records[0], Rows: records[1:]}, nil
}

// Render reads a data file's bytes by its extension (".csv", ".tsv" or
// ".json") and renders it as Markdown tables.
func Render(ext string, b []byte) (string, error) {
	var t Table
	var err error
	switch ext {
	case ".csv":
		t, err = ParseCSV(b, ',')
	case ".tsv":
		t, err = ParseCSV(b, '\t')
	case ".json":
		t, err = ParseJSON(b)
	default:
		return "", fmt.Errorf("%q is not a data format", ext)
	}
	if err != nil {
		return "", err
	}
	return t.Markdown(), nil
}

// IsDataExt reports whether ext names a format Render reads.
func IsDataExt(ext string) bool {
	return ext == ".csv" || ext == ".tsv" || ext == ".json"
}
