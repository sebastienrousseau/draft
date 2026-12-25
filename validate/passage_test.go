// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package validate

import "testing"

func TestKeepsToPassage(t *testing.T) {
	const passage = "Remote servers have no mandatory authentication, and 40 percent of them log keys."
	for heading, want := range map[string]bool{
		"Authenticating the Remote Servers": true,
		"What Servers Log":                  true,
		"40 percent log keys":               true,
		"A Crisis of Remote Servers":        false,
		"Remote Servers at Risk":            false,
		"Logs of keys":                      false, // too short to be a form of "log"
		"Serve the keys":                    true,
		"The Authority of Servers":          false, // four letters of "authentication"
	} {
		if got := KeepsToPassage(heading, passage); got != want {
			t.Errorf("%q: %v", heading, got)
		}
	}
}
