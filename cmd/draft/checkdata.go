// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"
)

// dataText is a data file's content with one cell to a line, so that a
// comma between two cells is not read as part of a number. A file that is
// not CSV, TSV or JSON is text already.
//
// It does not use data.Render, which wants a header and rows of one width:
// here only the numbers matter, not the column each one sits under.
func dataText(path string, b []byte) (string, error) {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".csv":
		return cells(path, b, separator(b))
	case ".tsv":
		return cells(path, b, '\t')
	case ".json":
		var out bytes.Buffer
		if err := json.Indent(&out, b, "", " "); err != nil {
			return "", fmt.Errorf("%s: %w", path, err)
		}
		return out.String(), nil
	}
	return string(b), nil
}

// separator is the semicolon when a CSV's first line has one and no comma:
// spreadsheets write that where the comma is the decimal mark.
func separator(b []byte) rune {
	first, _, _ := bytes.Cut(b, []byte("\n"))
	if bytes.ContainsRune(first, ';') && !bytes.ContainsRune(first, ',') {
		return ';'
	}
	return ','
}

func cells(path string, b []byte, comma rune) (string, error) {
	r := csv.NewReader(bytes.NewReader(b))
	r.Comma = comma
	r.FieldsPerRecord = -1
	records, err := r.ReadAll()
	if err != nil {
		return "", fmt.Errorf("%s: %w", path, err)
	}
	var out strings.Builder
	for _, record := range records {
		out.WriteString(strings.Join(record, "\n") + "\n")
	}
	return out.String(), nil
}
