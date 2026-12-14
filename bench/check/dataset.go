// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

// Package check loads citation evaluation cases and measures fabrication
// findings. It never resolves references or treats its own fixtures as an
// estimate of accuracy on outside datasets.
package check

import (
	"bufio"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	"strings"
)

// Case is one labelled citation. Source is a dataset name and version.
// For outside sets Manuscript and Reference hold HTTPS URLs, with the
// corresponding SHA-256 digests, never redistributed source text.
// Authored synthetic@<version> cases may contain text instead.
type Case struct {
	ID               string `json:"id"`
	Manuscript       string `json:"manuscript"`
	Reference        string `json:"reference"`
	Fabricated       bool   `json:"fabricated"`
	Support          string `json:"support,omitempty"`
	Source           string `json:"source"`
	ManuscriptSHA256 string `json:"manuscript_sha256,omitempty"`
	ReferenceSHA256  string `json:"reference_sha256,omitempty"`
}

// Load reads JSONL cases, rejecting missing gold labels, duplicate identifiers,
// unknown fields, invalid support labels and untraceable outside inputs.
// A row is limited to 1 MiB; blank lines are ignored.
func Load(input io.Reader) ([]Case, error) {
	scanner := bufio.NewScanner(input)
	scanner.Buffer(make([]byte, 4096), 1<<20)
	var cases []Case
	seen := map[string]bool{}
	for scanner.Scan() {
		if strings.TrimSpace(scanner.Text()) == "" {
			continue
		}
		c, err := decodeCase(scanner.Text())
		if err != nil {
			return nil, fmt.Errorf("case %d: %w", len(cases)+1, err)
		}
		if seen[c.ID] {
			return nil, fmt.Errorf("duplicate case ID %q", c.ID)
		}
		seen[c.ID] = true
		cases = append(cases, c)
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	if len(cases) == 0 {
		return nil, fmt.Errorf("dataset contains no cases")
	}
	return cases, nil
}

func decodeCase(line string) (Case, error) {
	var row struct {
		Case
		Gold *bool `json:"fabricated"`
	}
	decoder := json.NewDecoder(strings.NewReader(line))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&row); err != nil {
		return Case{}, err
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		return Case{}, fmt.Errorf("expected one JSON object per line")
	}
	if row.Gold == nil {
		return Case{}, fmt.Errorf("fabricated must be an explicit boolean gold label")
	}
	row.Fabricated = *row.Gold
	return row.Case, validateCase(row.Case)
}

func validateCase(c Case) error {
	name, version, _ := strings.Cut(c.Source, "@")
	if c.ID == "" || c.Manuscript == "" || c.Reference == "" || name == "" || version == "" {
		return fmt.Errorf("id, manuscript, reference and versioned source are required")
	}
	switch c.Support {
	case "", "attributable", "extrapolatory", "contradictory":
	default:
		return fmt.Errorf("unknown support label %q", c.Support)
	}
	if name == "synthetic" {
		return nil
	}
	if !traceable(c.Manuscript, c.ManuscriptSHA256) || !traceable(c.Reference, c.ReferenceSHA256) {
		return fmt.Errorf("outside cases require HTTPS URLs and SHA-256 digests, without source text")
	}
	return nil
}

func traceable(location, digest string) bool {
	u, err := url.Parse(location)
	if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil {
		return false
	}
	decoded, err := hex.DecodeString(digest)
	return err == nil && len(decoded) == 32
}
