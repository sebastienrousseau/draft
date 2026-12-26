// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package validate

import (
	"strings"
	"testing"

	"github.com/sebastienrousseau/draft/claims"
)

// The claims and the sentence of the s41598-026-81521-x article that passed
// on 2026-12-25.
func TestARateIsNotTurnedIntoItsOpposite(t *testing.T) {
	failing := []claims.Record{
		{Claim: "Under reduced uplink conditions, the proposed agent's failure rate is 23.3%.", SourceQuote: "the proposed agent (23.3%)"},
		{Claim: "DQN's failure rate under reduced uplink conditions is 20.1%.", SourceQuote: "DQN (20.1%) both outperform the Greedy heuristic (24.3%)."},
	}
	both := append([]claims.Record{{Claim: "The proposed agent's success rate under uplink load is 23.3%.", SourceQuote: "a success rate of 23.3%"}}, failing...)
	const turned = "Under reduced uplink conditions, the proposed agent and DQN beat Greedy, achieving 23.3% and 20.1% success rates."
	for name, c := range map[string]struct {
		text    string
		records []claims.Record
		want    bool
	}{
		"turned round":         {turned, failing, true},
		"in the HTML lead":     {"<p>" + turned + "</p>", failing, true},
		"as the claim has it":  {strings.Replace(turned, "success", "failure", 1), failing, false},
		"a claim says so too":  {turned, both, false},
		"both rates named":     {strings.Replace(turned, "DQN beat", "DQN, whose failure rates are high, beat", 1), failing, false},
		"no rate named":        {strings.Replace(turned, "success rates", "scores", 1), failing, false},
		"its own figure":       {"Under reduced uplink conditions, the proposed agent has a 76.7% success rate.", failing, false},
		"about something else": {"Kidney transplants reached success rates of 23.3%.", failing, false},
		"another pair turned":  {"Editors reported an acceptance rate of 80% for conference papers.", []claims.Record{{Claim: "Editors reported a rejection rate of 80% for conference papers."}}, true},
	} {
		errs, _ := FaithfulnessWithOptions(c.text, c.records, Options{})
		if got := strings.Contains(strings.Join(errs, "\n"), "states as "); got != c.want {
			t.Errorf("%s: %v", name, errs)
		}
	}
}
