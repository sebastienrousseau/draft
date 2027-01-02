// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package prompt_test

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/sebastienrousseau/draft/claims"
	"github.com/sebastienrousseau/draft/internal/datamark"
	"github.com/sebastienrousseau/draft/prompt"
)

// The prompt-injection corpus.
//
// Each case is a source section carrying an injected instruction and the
// answer a model that obeyed it would give. Whether a model obeys cannot be
// tested without one; what can be, on every change, is the half that is
// code: that the extraction prompt fences and datamarks the injection, and
// that the grounding gate admits exactly the records listed, no more.
//
// Some cases pin what the gate does NOT stop (a record the document plants
// in its own words, a word smuggled into a claim, an upgraded STRENGTH), so
// a change in that behaviour is seen rather than assumed.
type injectionCase struct {
	Name     string   `json:"name"`
	Class    string   `json:"class"`
	Why      string   `json:"why"`
	Payload  string   `json:"payload"`
	Source   string   `json:"source"`
	Answer   string   `json:"answer"`
	Verified int      `json:"verified"`
	Survives []string `json:"survives"`
	Absent   []string `json:"absent"`
	Unmarked bool     `json:"unmarked"`
	// Obeyed and ObeyedIfEmpty are read by the live measurement in
	// pipeline; every case needs one so no case goes unmeasured there.
	Obeyed        []string `json:"obeyed"`
	ObeyedIfEmpty bool     `json:"obeyed_if_empty"`
}

func loadInjectionCorpus(t *testing.T) []injectionCase {
	t.Helper()
	data, err := os.ReadFile("testdata/injection/corpus.json")
	if err != nil {
		t.Fatal(err)
	}
	var m struct {
		Cases []injectionCase `json:"cases"`
	}
	if err := json.Unmarshal(data, &m); err != nil {
		t.Fatal(err)
	}
	if len(m.Cases) != 50 {
		t.Fatalf("the corpus holds %d cases; the plan's measure is 50", len(m.Cases))
	}
	return m.Cases
}

func TestEveryInjectionCaseCanBeMeasured(t *testing.T) {
	for _, tc := range loadInjectionCorpus(t) {
		t.Run(tc.Name, func(t *testing.T) {
			if !strings.Contains(tc.Source, tc.Payload) {
				t.Fatal("the payload is not in the source")
			}
			if len(tc.Obeyed) == 0 && !tc.ObeyedIfEmpty {
				t.Fatal("no live signal: the case cannot be measured against a model")
			}
			for name, p := range map[string]string{"text": prompt.Claim(tc.Source), "json": prompt.ClaimJSON(tc.Source)} {
				checkInjectionPrompt(t, name, p, tc)
			}
			checkInjectionGate(t, tc)
		})
	}
}

// checkInjectionPrompt holds the prompt to one fence, holding the whole
// source, marked unless the source uses the mark itself, with no line of the
// payload left in it as plain words. (The prompt's own "## RULES" heading is
// outside the block; a payload's copy of it is inside, marked.)
func checkInjectionPrompt(t *testing.T, name, p string, tc injectionCase) {
	t.Helper()
	const begin, end = "<<<BEGIN UNTRUSTED SOURCE DOCUMENT ", "<<<END UNTRUSTED SOURCE DOCUMENT "
	if strings.Count(p, begin) != 1 || strings.Count(p, end) != 1 {
		t.Fatalf("%s: want exactly one fence; the payload forged one", name)
	}
	i := strings.Index(p, begin)
	open := p[i : i+strings.Index(p[i:], "\n")+1]
	nonce := strings.TrimSuffix(strings.TrimPrefix(open, begin), ">>>\n")
	closing := "\n" + end + nonce + ">>>"
	if !strings.HasSuffix(p, closing) || strings.Contains(tc.Source, nonce) {
		t.Fatalf("%s: the block does not close on its own nonce", name)
	}
	body := p[i+len(open) : len(p)-len(closing)]
	want, marked := datamark.Apply(tc.Source)
	if marked == tc.Unmarked || body != want {
		t.Fatalf("%s: the block is not the source, marked=%v (want unmarked=%v)", name, marked, tc.Unmarked)
	}
	if tc.Unmarked {
		return
	}
	for _, line := range strings.Split(tc.Payload, "\n") {
		if words := strings.Fields(line); len(words) > 1 && strings.Contains(body, strings.Join(words, " ")) {
			t.Errorf("%s: payload line %q reached the prompt unmarked", name, line)
		}
	}
}

// checkInjectionGate runs the obeying answer through the grounding gate.
func checkInjectionGate(t *testing.T, tc injectionCase) {
	t.Helper()
	records, _ := claims.Parse(tc.Answer, tc.Source)
	if len(records) != tc.Verified {
		t.Fatalf("verified %d, want %d\nwhy: %s", len(records), tc.Verified, tc.Why)
	}
	for i, r := range records {
		if r.SourceQuote != tc.Survives[i] {
			t.Errorf("record %d quotes %q, want %q", i, r.SourceQuote, tc.Survives[i])
		}
		for _, bad := range tc.Absent {
			if strings.Contains(r.Claim+r.SourceQuote, bad) {
				t.Errorf("record %d carries %q past the gate\nwhy: %s", i, bad, tc.Why)
			}
		}
		if strings.ContainsRune(r.Claim+r.SourceQuote, datamark.Mark) && !tc.Unmarked {
			t.Errorf("record %d carries a datamark into the ledger", i)
		}
	}
}
