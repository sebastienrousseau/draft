// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

// Package check runs pinned citation evaluation cases through the product
// checker. Authored fixtures measure contracts, not external accuracy.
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
	Stratum          string `json:"stratum,omitempty"`
	ID               string `json:"id"`
	Task             string `json:"task,omitempty"`
	Expected         *bool  `json:"expected,omitempty"`
	Evidence         string `json:"evidence,omitempty"`
	EvidenceSHA256   string `json:"evidence_sha256,omitempty"`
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
	if task(row.Case) == Fabrication && row.Gold == nil {
		return Case{}, fmt.Errorf("fabricated must be an explicit boolean gold label")
	}
	if row.Gold != nil {
		if task(row.Case) != Fabrication {
			return Case{}, fmt.Errorf("fabricated gold is only valid for fabrication cases")
		}
		row.Fabricated = *row.Gold
	}
	return row.Case, validateCase(row.Case)
}

// MarshalJSON preserves explicit false gold and omits inapplicable fabrication labels.
func (c Case) MarshalJSON() ([]byte, error) {
	type plain Case
	var gold *bool
	if task(c) == Fabrication {
		gold = &c.Fabricated
	}
	return json.Marshal(struct {
		plain
		Gold *bool `json:"fabricated,omitempty"`
	}{plain(c), gold})
}

func validateCase(c Case) error {
	name, version, _ := strings.Cut(c.Source, "@")
	if c.ID == "" || name == "" || version == "" {
		return fmt.Errorf("id and versioned source are required")
	}
	if !validSupport(c.Support) {
		return fmt.Errorf("unknown support label %q", c.Support)
	}
	if err := validateTask(c); err != nil {
		return err
	}
	if name == "synthetic" {
		return nil
	}
	return validateLocations(c)
}

func validSupport(label string) bool {
	switch label {
	case "", "attributable", "extrapolatory", "contradictory", "unsupported":
		return true
	default:
		return false
	}
}

func validateTask(c Case) error {
	switch task(c) {
	case Fabrication:
		if c.Reference == "" {
			return fmt.Errorf("fabrication cases require a reference")
		}
	case ReferenceError:
		if c.Reference == "" || c.Expected == nil {
			return fmt.Errorf("reference-error cases require a reference and explicit expected gold")
		}
	case ContextSupport:
		if c.Manuscript == "" || c.Evidence == "" || c.Support == "" {
			return fmt.Errorf("support cases require a claim, evidence and support gold")
		}
	default:
		return fmt.Errorf("unknown task %q", c.Task)
	}
	return nil
}

func validateLocations(c Case) error {
	for _, input := range [][2]string{{c.Manuscript, c.ManuscriptSHA256}, {c.Reference, c.ReferenceSHA256}, {c.Evidence, c.EvidenceSHA256}} {
		if input[0] != "" && !traceable(input[0], input[1]) {
			return fmt.Errorf("outside cases require HTTPS URLs and SHA-256 digests, without source text")
		}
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
