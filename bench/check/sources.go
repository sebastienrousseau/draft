// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package check

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"slices"
	"strings"
)

// Resource pins the complete upstream bytes; selectors never change the hash.
type Resource struct {
	URL    string `json:"url"`
	SHA256 string `json:"sha256"`
}

// Source records a reviewed data licence, immutable revision and task scope.
// Blocked entries are evidence of missing permission, never downloaded.
type Source struct {
	Name        string   `json:"name"`
	Revision    string   `json:"revision"`
	Format      string   `json:"format"`
	Licence     string   `json:"licence"`
	Attribution string   `json:"attribution"`
	Scope       string   `json:"scope"`
	Blocked     string   `json:"blocked,omitempty"`
	Data        Resource `json:"data"`
	Permission  Resource `json:"permission"`
}

// LoadSources requires explicit pinned permission for every usable source.
func LoadSources(r io.Reader) ([]Source, error) {
	var sources []Source
	d := json.NewDecoder(io.LimitReader(r, 1<<20))
	d.DisallowUnknownFields()
	if err := d.Decode(&sources); err != nil {
		return nil, err
	}
	if err := d.Decode(new(any)); err != io.EOF {
		return nil, fmt.Errorf("expected one source catalogue")
	}
	if len(sources) == 0 {
		return nil, fmt.Errorf("source catalogue is empty")
	}
	seen := map[string]bool{}
	for _, s := range sources {
		if err := validateSource(s); err != nil {
			return nil, err
		}
		if seen[s.Name] {
			return nil, fmt.Errorf("duplicate source %s", s.Name)
		}
		seen[s.Name] = true
	}
	return sources, nil
}
func validateSource(s Source) error {
	revision, err := hex.DecodeString(s.Revision)
	if err != nil || len(revision) != 20 || s.Name == "" || s.Scope == "" {
		return fmt.Errorf("source identity and scope required")
	}
	if s.Blocked != "" {
		return nil
	}
	if !sourcePermission(s) {
		return fmt.Errorf("source %s lacks pinned data or permission", s.Name)
	}
	if !strings.Contains(s.Data.URL, s.Revision) || !strings.Contains(s.Permission.URL, s.Revision) {
		return fmt.Errorf("source %s URLs must pin its revision", s.Name)
	}
	return nil
}

// Prepare verifies both permission and data, then adapts without redistributing
// upstream text. The same verified cache later materialises predictor inputs.
func Prepare(ctx context.Context, s Source, read Materialiser) ([]Case, error) {
	if err := validateSource(s); err != nil {
		return nil, err
	}
	if s.Blocked != "" {
		return nil, fmt.Errorf("source %s blocked: %s", s.Name, s.Blocked)
	}
	if read == nil {
		return nil, fmt.Errorf("source preparation requires verified inputs")
	}
	if _, err := read(ctx, s.Permission.URL, s.Permission.SHA256); err != nil {
		return nil, err
	}
	data, err := read(ctx, s.Data.URL, s.Data.SHA256)
	if err != nil {
		return nil, err
	}
	return Adapt(s, data)
}

// Adapt retains source labels as task-specific gold. It never exposes original
// citations, seed identifiers or correction metadata to the native predictor.
func Adapt(s Source, data string) ([]Case, error) {
	var cases []Case
	var err error
	switch s.Format {
	case "citeme":
		cases, err = adaptCiteMe(s, []byte(data))
	case "citecheck-2026":
		cases, err = adaptCiteCheck(s, []byte(data))
	case "citetracer":
		cases, err = adaptCiteTracer(s, []byte(data))
	case "citecheck-support":
		cases, err = adaptSupport(s, []byte(data))
	default:
		return nil, fmt.Errorf("unknown source format %q", s.Format)
	}
	if err != nil {
		return nil, err
	}
	if len(cases) == 0 {
		return nil, fmt.Errorf("source contains no eligible cases")
	}
	seen := map[string]bool{}
	for _, c := range cases {
		if err := validateCase(c); err != nil {
			return nil, err
		}
		if seen[c.ID] {
			return nil, fmt.Errorf("duplicate adapted ID %s", c.ID)
		}
		seen[c.ID] = true
	}
	return cases, nil
}

// Select takes the first IDs per source, task and original gold stratum. This
// deterministic sample is selected before predictions, never by their outcome.
// Zero selects every eligible case; a negative limit is an error.
func Select(cases []Case, perStratum int) ([]Case, error) {
	if perStratum < 0 {
		return nil, fmt.Errorf("sample limit cannot be negative")
	}
	sorted := slices.Clone(cases)
	slices.SortFunc(sorted, func(a, b Case) int { return strings.Compare(a.ID, b.ID) })
	counts := map[string]int{}
	var out []Case
	for _, c := range sorted {
		label := c.Stratum
		if task(c) == ContextSupport {
			label = c.Support
		}
		key := c.Source + "/" + task(c) + "/" + label
		if perStratum > 0 && counts[key] >= perStratum {
			continue
		}
		counts[key]++
		out = append(out, c)
	}
	return out, nil
}

func externalCase(s Source, id, kind, stratum, pointer string) Case {
	return Case{ID: s.Name + "/" + id + "/" + kind, Task: kind, Source: s.Name + "@" + s.Revision, Stratum: stratum, Reference: s.Data.URL + "#" + pointer, ReferenceSHA256: s.Data.SHA256}
}
func expected(c Case, gold bool) Case { c.Expected = &gold; return c }

func sourcePermission(s Source) bool {
	return s.Licence != "" && s.Attribution != "" && traceable(s.Permission.URL, s.Permission.SHA256) && traceable(s.Data.URL, s.Data.SHA256)
}
