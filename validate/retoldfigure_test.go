// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package validate

import (
	"strings"
	"testing"
)

func TestAFigureToldTooOftenIsRefused(t *testing.T) {
	retold := `# MCP Landscape

## Discovery

The crawl validated 7,973 servers across registries. Those 7,973 servers formed the corpus.

## Security

Among the 7,973 servers, authentication varied widely. Auditing 7,973 endpoints exposed gaps. Few of the 7,973 used OAuth.

## Operations

Maintaining 7,973 deployments requires automated checks. The 7,973 will grow.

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

// A release number names a thing and is not a result, however often it is told,
// and a key result may be told in each section of an article (F131).
func TestRetoldFiguresLeavesNamesAndKeyResults(t *testing.T) {
	section := func(sentence string, times int) string {
		var b strings.Builder
		for _, h := range []string{"Setup", "Results", "Limits"} {
			b.WriteString("\n## " + h + "\n\n" + strings.Repeat(sentence+" ", times) + "\n")
		}
		return "# T\n" + b.String()
	}
	for _, s := range []string{
		"The service ran on Python 3.12 throughout.", "It speaks HTTP/1.1 only.", "Llama 3.1 was the model.",
		"Clients use OAuth 2.1 here.", "We pinned version 4.2 of the tool.", "The build is 1.24.3 for all.",
	} {
		if errs := retoldFigures(section(s, 3)); len(errs) != 0 {
			t.Errorf("%q counted as a result: %v", s, errs)
		}
	}
	const result = "Training raised the score by 9.6 points."
	if errs := retoldFigures(section(result, 2)); len(errs) != 0 {
		t.Errorf("six mentions of a key result refused: %v", errs)
	}
	if errs := retoldFigures(section(result, 3)); len(errs) != 1 {
		t.Errorf("nine mentions passed: %v", errs)
	}
	if errs := retoldFigures(section("Overall 41.5% of servers failed.", 3)); len(errs) != 1 {
		t.Errorf("a share after a capitalised word is a result: %v", errs)
	}
}
