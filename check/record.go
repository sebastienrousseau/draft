// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package check

import (
	"encoding/json"

	"github.com/sebastienrousseau/draft/internal/atomicfile"
	"github.com/sebastienrousseau/draft/provenance"
)

// ManuscriptRecord carries the manuscript-check extension fields inside a
// portable draft.verification-record/v1 envelope (plan item P1.20).
type ManuscriptRecord struct {
	Source      string    `json:"source"`
	SHA256      string    `json:"sha256,omitempty"`
	FailOn      string    `json:"fail_on"`
	Summary     Summary   `json:"summary"`
	Unavailable bool      `json:"unavailable,omitempty"`
	Findings    []Finding `json:"findings"`
}

// CheckRecord extends draft.verification-record/v1 for `draft check --record`.
type CheckRecord struct {
	Kind       string           `json:"kind"`
	Verified   bool             `json:"verified"`
	Generator  string           `json:"generator"`
	Manuscript ManuscriptRecord `json:"manuscript"`
}

// Record converts rep into a portable CheckRecord at the given --fail-on level.
func (rep Report) Record(sourceSHA256, failOn string) CheckRecord {
	findings := rep.Findings
	if findings == nil {
		findings = []Finding{}
	}
	return CheckRecord{
		Kind:      provenance.RecordKind,
		Verified:  rep.Exit(failOn) == ExitClean,
		Generator: rep.Generator,
		Manuscript: ManuscriptRecord{
			Source:      rep.Source,
			SHA256:      sourceSHA256,
			FailOn:      failOn,
			Summary:     rep.Summary,
			Unavailable: rep.Unavailable,
			Findings:    findings,
		},
	}
}

// WriteRecord atomically writes rep.Record(sourceSHA256, failOn) to path.
func (rep Report) WriteRecord(path, sourceSHA256, failOn string) error {
	rec := rep.Record(sourceSHA256, failOn)
	data, _ := json.MarshalIndent(rec, "", "  ")
	return atomicfile.Write(path, append(data, '\n'), 0o600)
}
