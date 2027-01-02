// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"slices"
	"testing"

	"github.com/sebastienrousseau/draft/provenance"
)

func TestOnlySentencesWithNoClaimAreListedInOrder(t *testing.T) {
	events := make(chan Event, 8)
	r := NewRunner(testConfig(t), nil, events)
	r.listUnsupported(provenance.Attribution{Sentences: []provenance.Sentence{
		{Text: "PKCE stands for something else."},
		{Text: "81 of 119 servers delegate.", Claims: []string{"c1"}},
		{Text: "That matters most."},
		{Text: "PMC13869760.pdf"},
		{Text: "and W.B."},
	}})
	close(events)
	var got []string
	for e := range events {
		got = append(got, string(e.(UnsupportedEvent)))
	}
	if want := []string{"PKCE stands for something else.", "That matters most."}; !slices.Equal(got, want) {
		t.Errorf("listed %q, want %q", got, want)
	}
}
