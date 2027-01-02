// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"context"
	"strings"
	"testing"

	"github.com/sebastienrousseau/draft/claims"
	"github.com/sebastienrousseau/draft/internal/pdf"
)

// The sentences are s41598-026-81521-x's and 2607.18538's. The first was a key
// point of a digest: it holds with two edge servers, and nothing said so.
func TestAChangeSaysWhen(t *testing.T) {
	for quote, want := range map[string]bool{
		"The proposed agent’s mean latency rises to about 15 s and its failure rate to about 23%, with a very wide spread across seeds.": false,
		"Tier-1 wins rise from 42 to 47 of 49 in the count of schemes broken.":                                                           false,
		"The failure rate of every method dropped to 3% over the five seeds.":                                                            false,
		"The failure rate rises to about 23% for at least one of the seeds, and energy as well as latency suffers.":                      false,
		"Under an eight-fold increase in failure intensity, its task failure rate rises to 18.8%.":                                       true,
		"When the failure intensity is multiplied by 8, the failure rate of the proposed agent rises from 5.3% to 18.8%.":                true,
		"The failure rate rises to 8.70% only at the last setting, where latency is ignored entirely.":                                   true,
		"With ten edge servers, the mean latency of the agent falls to 0.9 s.":                                                           true,
		"Varying the reward weights reduces device energy by 32% at the cost of a 42% increase in latency.":                              true,
		"The destination of each task falls to the scheduler, which knows 5 servers.":                                                    true,
	} {
		if got := !unsetChange(quote); got != want {
			t.Errorf("%q says when: %v", quote, got)
		}
		if got := quotable(claims.Record{SourceQuote: quote}); got != want {
			t.Errorf("%q can be quoted: %v", quote, got)
		}
	}
}

// Saying a sentence again must not lose when it holds, nor may a heading.
func TestALineKeepsWhenAChangeHappens(t *testing.T) {
	const quote = "Under heavy load, the failure rate of the pump rises to 18.8% in the trial."
	for line, want := range map[string]string{
		"The pump's failure rate rises to 18.8% in the trial.":                   "",
		"In the trial, the pump's failure rate rises to 18.8% under heavy load.": "In the trial, the pump's failure rate rises to 18.8% under heavy load.",
	} {
		if got, err := digestRunner(t, onlyAnswer(line)).restate(context.Background(), quote); err != nil || got != want {
			t.Errorf("%q: %q, %v", line, got, err)
		}
	}
	r := digestRunner(t, onlyAnswer("Failure rate rises to 18.8%"))
	if got, err := r.nameOf(context.Background(), "x", quote, "", func(string) bool { return true }); err != nil || got != "" {
		t.Errorf("headed %q, %v", got, err)
	}
	r = digestRunner(t, onlyAnswer("Under load the failure rate rises to 18.8%"))
	if got, err := r.nameOf(context.Background(), "x", quote, "", func(string) bool { return true }); err != nil || got == "" {
		t.Errorf("headed %q, %v", got, err)
	}
}

// What follows such a sentence shares its setting. With the first refused, a
// digest of s41598-026-81521-x gave the third and fourth in its place.
func TestAFigureSharesTheSettingBeforeIt(t *testing.T) {
	const body = "Greedy-PO attains the lowest latency (0.700 s). The two-edge-server topology is the most difficult case.\n" +
		"The proposed agent's mean latency rises to about 15 s and its failure\nrate to about 23%. At least one seed did not converge. " +
		"Standard DDPG shows a failure rate of about 23%. DQN and Greedy keep the failure rate at about 5%. " +
		"The queues are long for every method. When ten servers are used, the agent has a rate of 5%. Greedy has a rate of 2%."
	for quote, want := range map[string]bool{
		"Greedy-PO attains the lowest latency (0.700 s).":                  false,
		"Standard DDPG shows a failure rate of about 23%.":                 true,
		"DQN and Greedy keep the failure rate at about 5%.":                true,
		"The queues are long for every method.":                            false, // no figure to misread
		"When ten servers are used, the agent has a rate of 5%.":           false,
		"Greedy has a rate of 2%.":                                         false, // of the ten servers, which are named
		"A sentence that is not in the section has a failure rate of 23%.": false,
	} {
		if got := sharesUnsetChange(quote, body); got != want {
			t.Errorf("%q shares the change's setting: %v", quote, got)
		}
	}
	far := "The latency rises to about 15 s. " + strings.Repeat("The queues are long for every method. ", 25) + "Greedy has a rate of 2%."
	if sharesUnsetChange("Greedy has a rate of 2%.", far) {
		t.Error("a change a page back still sets the figure")
	}
	section := pdf.Section{Label: "s", Body: body}
	var records []claims.Record
	for _, q := range []string{"Standard DDPG shows a failure rate of about 23%.", "DQN and Greedy keep the failure rate at about 5%."} {
		records = append(records, claims.Record{Claim: q, SourceQuote: q, Section: "s"})
	}
	if kept, err := digestRunner(t, &quoter{}).digestible(records, []pdf.Section{section}); err == nil || !strings.Contains(err.Error(), "0") {
		t.Errorf("kept %v, %v", kept, err)
	}
	scoped := "In the 2-server configuration, tasks queue locally. Standard DDPG records a 23.4% drop."
	if !sharesUnsetChange("Standard DDPG records a 23.4% drop.", scoped) {
		t.Error("expected narrow topology lead-in to scope following figure sentence")
	}
}

// The first is PMC13869760's: its sentence begins "CAR-T cells directed against
// the B cell antigen", so what was quoted makes the target the treatment. The
// second is 2611.13214's, and describes the work of two papers it cites.
func TestAQuotationStandsForItsWholeSentence(t *testing.T) {
	for _, c := range []struct {
		name, before, quote string
		want                bool
	}{
		{"cut in the middle of a line", "Cells directed against the antigen ", "CD19 represent a promising treatment.", false},
		{"cut where a line ends", "Cells directed against the B cell antigen\n", "CD19 represent a promising treatment.", false},
		{"after a sentence", "All were treated.\n", "CD19 is a promising target.", true},
		{"after a closing quotation mark", "They called it “safe.” ", "CD19 is a promising target.", true},
		{"after a note's number", "All were treated.12 ", "CD19 is a promising target.", true},
		{"after a bracketed one", "All were treated.[12] ", "CD19 is a promising target.", true},
		{"after a heading", "Results\n\n", "CD19 is a promising target.", true},
		{"at the start", "", "CD19 is a promising target.", true},
		{"another paper's proposal", "In [12], [13], the authors add a sensing step. ", "The proposal is studied without any delay.", false},
		{"its own, two sentences after a citation", "The cloud is far away. Fox et al. add a sensing step. It saves energy. ", "The approach is studied without any delay.", true},
		{"another paper's, by name", "Fox et al. add a sensing step. ", "The approach is studied without any delay.", false},
		{"its own, beside a citation", "We extend the scheme of [12]. ", "The approach is studied without any delay.", true},
		{"its own", "We add a sensing step. ", "The proposal is studied without any delay.", true},
		{"a citation two sentences back", "Others did so [12]. We add a step. ", "The proposal is studied without any delay.", true},
		{"a thing no paper proposes", "Pumps are old [12]. ", "The river is studied without any delay.", true},
	} {
		if got := closesSentence(c.quote, c.before+c.quote+" More follows."); got != c.want {
			t.Errorf("%s: %v", c.name, got)
		}
	}
}
