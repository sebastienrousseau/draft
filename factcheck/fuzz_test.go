// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package factcheck

import "testing"

// FuzzCorrections checks the public all-or-nothing contract with untrusted
// model responses and article bytes, including malformed and ambiguous edits.
func FuzzCorrections(f *testing.F) {
	f.Add("[]", "untouched\n\n")
	f.Add("null", "body")
	f.Add("[] {}", "body")
	f.Add(`[{"old":"score 0.70","new":"score 0.82","category":"number","source_support":"The system reached a score of 0.82 on the held-out test set."}]`, "score 0.70")
	f.Add(`[{"old":"score 0.70","new":"score 9400","category":"number","source_support":"The system reached a score of 0.82 on the held-out test set."}]`, "score 0.70 score 0.70")
	f.Fuzz(func(t *testing.T, response, body string) {
		edits, err := Parse(response)
		if err != nil {
			return
		}
		if len(response) > 1<<20 || len(edits) > 64 {
			t.Fatal("unbounded response accepted")
		}
		out, changes, err := Apply(body, edits, evidence(), nil)
		if err != nil {
			if out != body || len(changes) != 0 {
				t.Fatal("rejected corrections modified the article")
			}
			return
		}
		if len(changes) != len(edits) || len(edits) == 0 && out != body {
			t.Fatal("accepted correction set was incomplete or a no-op changed bytes")
		}
	})
}
