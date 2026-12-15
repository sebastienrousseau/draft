// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package check

import (
	"encoding/json"
	"fmt"
	"strings"
)

type citeMeRow struct {
	Refs []struct {
		ID    string `json:"ref_id"`
		Text  string `json:"text"`
		Class string `json:"class"`
	} `json:"refs"`
}

func adaptCiteMe(s Source, data []byte) ([]Case, error) {
	rows, err := decodeLines(data)
	if err != nil {
		return nil, err
	}
	var out []Case
	for i, raw := range rows {
		encoded, _ := json.Marshal(raw)
		var row citeMeRow
		if err := json.Unmarshal(encoded, &row); err != nil {
			return nil, err
		}
		if len(row.Refs) == 0 {
			return nil, fmt.Errorf("CiteMe row has no references")
		}
		for j, r := range row.Refs {
			if err := validateCiteMe(r.ID, r.Text, r.Class); err != nil {
				return nil, err
			}
			pointer := fmt.Sprintf("jsonl=/%d/refs/%d/text", i, j)
			c := externalCase(s, r.ID, Fabrication, r.Class, pointer)
			c.Fabricated = r.Class == "FABRICATED"
			out = append(out, c)
			c = externalCase(s, r.ID, ReferenceError, r.Class, pointer)
			out = append(out, expected(c, r.Class != "EXISTS_CORRECT"))
		}
	}
	return out, nil
}

func adaptCiteCheck(s Source, data []byte) ([]Case, error) {
	var document struct {
		Collections []struct {
			Citations []struct {
				Text  string `json:"corrupted_citation"`
				Label string `json:"ground_truth_label"`
			} `json:"citations"`
		} `json:"collections"`
	}
	if err := json.Unmarshal(data, &document); err != nil {
		return nil, err
	}
	var out []Case
	for i, g := range document.Collections {
		for j, r := range g.Citations {
			if strings.TrimSpace(r.Text) == "" {
				return nil, fmt.Errorf("CiteCheck citation is empty")
			}
			if r.Label != "valid" && r.Label != "hallucinated_minor" && r.Label != "hallucinated_major" {
				return nil, fmt.Errorf("unknown CiteCheck label %q", r.Label)
			}
			id := fmt.Sprintf("%03d-%03d", i, j)
			pointer := fmt.Sprintf("json=/collections/%d/citations/%d/corrupted_citation", i, j)
			c := externalCase(s, id, ReferenceError, r.Label, pointer)
			out = append(out, expected(c, r.Label != "valid"))
		}
	}
	return out, nil
}

func adaptCiteTracer(s Source, data []byte) ([]Case, error) {
	var rows []map[string]any
	if err := json.Unmarshal(data, &rows); err != nil {
		return nil, err
	}
	var out []Case
	for i, r := range rows {
		id, _ := r["citation_id"].(string)
		label, _, ok := strings.Cut(id, "-")
		if !ok {
			return nil, fmt.Errorf("CiteTracer citation has no stratum")
		}
		switch label {
		case "P1", "P2", "P3":
			continue // Ambiguous gold is excluded explicitly in source scope.
		case "R1", "R2", "R3", "H1", "H2", "H3", "H4", "H5", "H6":
		default:
			return nil, fmt.Errorf("unknown CiteTracer label %q", label)
		}
		if _, err := renderRecord(r); err != nil {
			return nil, err
		}
		c := externalCase(s, id, ReferenceError, label, fmt.Sprintf("record=/%d", i))
		out = append(out, expected(c, strings.HasPrefix(label, "H")))
	}
	return out, nil
}

func validateCiteMe(id, text, label string) error {
	if id == "" || strings.TrimSpace(text) == "" {
		return fmt.Errorf("CiteMe reference is incomplete")
	}
	switch label {
	case "EXISTS_CORRECT", "EXISTS_CORRUPTED", "FABRICATED":
		return nil
	default:
		return fmt.Errorf("unknown CiteMe class %q", label)
	}
}
