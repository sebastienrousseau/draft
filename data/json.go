// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package data

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
)

// ErrShape is JSON that is not one of the table shapes ParseJSON reads.
var ErrShape = errors.New("want an array of objects, an array of arrays (the first the header) or an object of objects")

// keyColumn heads the column of row keys when rows are an object's keys.
const keyColumn = "key"

// field is one member of a JSON object, in the order the file gives it.
type field struct {
	key   string
	value json.RawMessage
}

// ParseJSON reads a JSON results file as a table. Three shapes are read:
// an array of objects (one row each, columns in the order keys first
// appear), an array of arrays (the first the header) and an object of
// objects (the outer keys name the rows). A number keeps the text the file
// writes it with, so 0.10 stays 0.10; a nested value is kept as compact
// JSON; null is an empty cell.
func ParseJSON(b []byte) (Table, error) {
	b = bytes.TrimSpace(bytes.TrimPrefix(b, bom))
	if !json.Valid(b) {
		return Table{}, errors.New("not valid JSON")
	}
	var t Table
	var err error
	switch {
	case bytes.HasPrefix(b, []byte("[")):
		t, err = parseArray(b)
	case bytes.HasPrefix(b, []byte("{")):
		t, err = parseObjectOfObjects(b)
	default:
		return Table{}, ErrShape
	}
	if err != nil {
		return Table{}, err
	}
	if len(t.Rows) == 0 {
		return Table{}, ErrEmpty
	}
	return pad(t), nil
}

// parseArray, parseObjectOfObjects, objectFields and text are given JSON
// ParseJSON has already checked is valid, so decoding it cannot fail
// except on its shape.

func parseArray(b []byte) (Table, error) {
	var items []json.RawMessage
	_ = json.Unmarshal(b, &items)
	if len(items) > 0 && bytes.HasPrefix(items[0], []byte("[")) {
		return parseArrayOfArrays(items)
	}
	var objects [][]field
	for _, it := range items {
		fs, err := objectFields(it)
		if err != nil {
			return Table{}, err
		}
		objects = append(objects, fs)
	}
	return fromObjects(objects, nil), nil
}

func parseArrayOfArrays(items []json.RawMessage) (Table, error) {
	var t Table
	for i, it := range items {
		var cells []json.RawMessage
		if err := json.Unmarshal(it, &cells); err != nil {
			return Table{}, ErrShape
		}
		texts := make([]string, len(cells))
		for j, c := range cells {
			texts[j] = text(c)
		}
		if i == 0 {
			t.Columns = texts
			continue
		}
		if len(texts) > len(t.Columns) {
			return Table{}, fmt.Errorf("row %d has %d cells and the header %d", i, len(texts), len(t.Columns))
		}
		t.Rows = append(t.Rows, texts)
	}
	return t, nil
}

func parseObjectOfObjects(b []byte) (Table, error) {
	outer, _ := objectFields(b) // b opens with "{", so it is an object
	keys := make([]string, len(outer))
	objects := make([][]field, len(outer))
	var err error
	for i, f := range outer {
		if objects[i], err = objectFields(f.value); err != nil {
			return Table{}, err
		}
		keys[i] = f.key
	}
	return fromObjects(objects, keys), nil
}

// fromObjects builds a table from objects, one row each, with columns in
// the order their keys first appear. With keys, each row opens with its
// key under keyColumn.
func fromObjects(objects [][]field, keys []string) Table {
	var t Table
	index := map[string]int{}
	if keys != nil {
		t.Columns = []string{keyColumn}
	}
	for _, fs := range objects {
		for _, f := range fs {
			if _, ok := index[f.key]; !ok {
				index[f.key] = len(t.Columns)
				t.Columns = append(t.Columns, f.key)
			}
		}
	}
	for i, fs := range objects {
		r := make([]string, len(t.Columns))
		if keys != nil {
			r[0] = keys[i]
		}
		for _, f := range fs {
			r[index[f.key]] = text(f.value)
		}
		t.Rows = append(t.Rows, r)
	}
	return t
}

// objectFields reads a JSON object's members in order, which a map would
// lose. Anything but an object is ErrShape.
func objectFields(b []byte) ([]field, error) {
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.UseNumber()
	if tok, err := dec.Token(); err != nil || tok != json.Delim('{') {
		return nil, ErrShape
	}
	var out []field
	for dec.More() {
		tok, _ := dec.Token()
		var v json.RawMessage
		_ = dec.Decode(&v)
		out = append(out, field{key: tok.(string), value: v})
	}
	return out, nil
}

// text is a JSON value as cell text: a string unquoted, a number as
// written, null empty, anything else compact JSON. Null needs no case of its
// own: encoding/json unmarshals null into a string as a no-op with no
// error, which leaves s empty.
func text(v json.RawMessage) string {
	var s string
	if err := json.Unmarshal(v, &s); err == nil {
		return s
	}
	var buf bytes.Buffer
	_ = json.Compact(&buf, v)
	return buf.String()
}
