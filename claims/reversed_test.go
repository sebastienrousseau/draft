// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package claims

import (
	"strings"
	"testing"
)

func TestAClaimMustAgreeWithItsQuoteAboutNot(t *testing.T) {
	const denied, asserted = "claim denies something its source sentence does not", "claim asserts what its quote denies"
	for _, c := range []struct{ name, claim, quote, source, want string }{
		{"the 2607.18538 article", "Opus 4.8, GPT-5.5 16, and GLM-5.2 13 do not break schemes at the easy version.",
			"Opus 4.8 21, GPT-5.5 16, and GLM-5.2 13", "It is not easy. At the easy version Mythos 5 breaks 38 schemes, Opus 4.8 21, GPT-5.5 16, and GLM-5.2 13, but the hard one is another matter. It does not help.", denied},
		{"denied before the quote", "The cache does not hold deleted keys.", "holds deleted keys for an hour", "The cache never holds deleted keys for an hour. It is small.", ""},
		{"denied after the quote", "The method has no proof of its safety.", "a proof of the safety of the method", "One wants a proof of the safety of the method, which is lacking.", ""},
		{"denied where the quote occurs again", "The pump does not run at night.", "the pump runs at night", "It is said the pump runs at night. It is false that the pump runs at night, unlike the fan.", ""},
		{"never", "The pump never cools the air.", "the pump cools the air", "In use the pump cools the air.", denied},
		{"a typeset apostrophe", "The pump doesn’t cool the air.", "the pump cools the air", "In use the pump cools the air.", denied},
		{"no more than", "The pump draws no more than 40 watts.", "the pump draws up to 40 watts", "In use the pump draws up to 40 watts.", ""},
		{"not only", "The pump not only cools but dries the air.", "the pump cools and dries the air", "In use the pump cools and dries the air.", ""},
		{"a numbered thing", "The pump is described in patent No. 5120.", "the pump is described in patent 5120", "Here the pump is described in patent 5120.", ""},
		{"a sign", "The order of g is not equal to p.", "where the order of g 6= p holds", "Take g where the order of g 6= p holds.", ""},
		{"the MCP servers claim", "Authentication requirements are mandatory for remote servers.",
			"no mandatory authentication requirements for remote servers", "There are no mandatory authentication requirements for remote servers.", asserted},
		{"denied last", "The method scales and it does scale.", "the method does not scale", "In short the method does not scale.", asserted},
		{"denied with a full stop", "The remote method is known to scale.", "a remote method that will not.", "This is a remote method that will not.", ""},
		{"another thing denied", "The pump cools the air.", "the pump cools the air but not the water in it", "Here the pump cools the air but not the water in it.", ""},
		{"the second denial is asserted", "The pump is loud and does cool the water.", "the pump is never idle and does not cool the water", "Here the pump is never idle and does not cool the water.", asserted},
		{"three words decide", "The pump cools the air in summer.", "the pump, not the air in winter, cools", "It is the pump, not the air in winter, cools.", asserted},
		{"a third word differs", "The pump cools the air.", "the pump cools rooms, not the air outside", "Here the pump cools rooms, not the air outside.", ""},
		{"no more than, turned", "The pump draws more than 40 watts.", "the pump draws no more than 40 watts", "Here the pump draws no more than 40 watts.", asserted},
		{"denied in other words", "The remote servers lack mandatory authentication requirements.",
			"no mandatory authentication requirements for remote servers", "There are no mandatory authentication requirements for remote servers.", ""},
		{"both deny", "The pump does not cool.", "the pump does not cool the air", "Here the pump does not cool the air.", ""},
		{"not only, kept", "The server authenticates the client and logs it.", "the server not only authenticates the client but logs it", "Here the server not only authenticates the client but logs it.", ""},
	} {
		if ok, got := Verify(Record{Claim: c.claim, SourceQuote: c.quote}, c.source); got != c.want || ok != (c.want == "") {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
}

// Sentences are kept apart: a denial next door is about something else.
func TestEachSentenceIsReadApart(t *testing.T) {
	got := sentencesOf("runs", "it runs. he runs far! no run. she runs")
	if strings.Join(got, "|") != "it runs|he runs far|she runs" {
		t.Errorf("%q", got)
	}
}

// The scan only saves the patterns work, so a claim that denies nothing must
// not reach them.
func TestOnlyAClaimWithADenialIsScanned(t *testing.T) {
	for text, want := range map[string]bool{
		"the pump cools the room": false, "none": true, "It is NOT so": true, "it isn't": true, "it isn’t": true, "in time": false, "n": false, "": false,
	} {
		if mayDeny(text) != want {
			t.Errorf("%q: want %v", text, want)
		}
	}
}
