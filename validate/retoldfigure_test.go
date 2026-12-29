// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package validate

import "testing"

func TestRetoldFigures(t *testing.T) {
	retold := `# MCP Landscape

## Discovery

The crawl validated 7,973 servers across registries. Those 7,973 servers formed the corpus.

## Security

Among the 7,973 servers, authentication varied widely. Auditing 7,973 endpoints exposed gaps.

## Operations

Maintaining 7,973 deployments requires automated checks.

## References

[1] Paper 7,973 in 2026.
`
	if errs := retoldFigures(retold); !containsSubstring(errs, "repeats figure 7973") {
		t.Errorf("expected retold figure error, got %v", errs)
	}

	// Years, named RFCs, tables, and figures appearing only twice pass cleanly.
	clean := `# MCP Landscape

## Discovery

In 2026, RFC 9773 reviewed 7,973 servers.

## Security

In 2026, RFC 9773 checked 7,973 endpoints.
| Metric | Count |
| --- | --- |
| Servers | 7,973 |
| Audited | 7,973 |

## Operations

In 2026, RFC 9773 closed in 2026. In 2026, results held in 2026.
`
	if errs := retoldFigures(clean); len(errs) != 0 {
		t.Errorf("expected no error on clean article, got %v", errs)
	}
	if errs := retoldFigures("Single section body with 7,973 repeated."); errs != nil {
		t.Errorf("expected nil without >=3 sections, got %v", errs)
	}
}
