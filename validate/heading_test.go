// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package validate

import (
	"strings"
	"testing"

	"github.com/sebastienrousseau/draft/rules"
)

func TestARepeatedSectionHeadingIsFound(t *testing.T) {
	for md, want := range map[string]string{
		"## A\n\nOne.\n\n## B\n\nTwo.\n\n## a \n\nThree.":  "a",
		"## A\n\nOne.\n\n## B\n\nTwo.":                     "",
		"## A\n\n### Costs\n\nx\n\n## B\n\n### Costs\n\ny": "",
		"": "",
	} {
		if got := RepeatedHeading(md); got != want {
			t.Errorf("%q: %q, want %q", md, got, want)
		}
	}
	errs := strings.Join(ErrorsWithStyle("# T\n\n## Twice\n\nOne.\n\n## Twice\n\nTwo.", rules.DefaultStyle()), "\n")
	if !strings.Contains(errs, `two sections are headed "Twice"`) {
		t.Errorf("the article's errors do not name the heading:\n%s", errs)
	}
}
