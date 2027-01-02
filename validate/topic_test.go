// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package validate

import (
	"strings"
	"testing"
)

func TestTheTopicsOfATextAreFound(t *testing.T) {
	const attack = "The original verifier is presented at the token endpoint, so that an intercepted authorization code cannot be redeemed without it."
	for _, c := range []struct{ name, answer, passage, want string }{
		{"a phrase of the passage", "Intercepted authorization code.", attack, "intercepted authorization code"},
		{"printed as the source has it", "scalability in number of edge servers", "Experiments cover scalability in the number of edge servers, and load.", "scalability in the number of edge servers"},
		{"words the source keeps apart", "verifier endpoint", attack, ""},
		{"words on both sides of a comma", "token endpoint so", attack, "token endpoint"},
		{"a word it lacks", "stolen authorization code", attack, "authorization code"},
		{"an opening article", "the token endpoint", attack, "token endpoint"},
		{"cut before its noun", "authentication security in real-world", "We study authentication security in real-world remote servers.", "authentication security"},
		{"cut at its last part", "execution of tasks by tiers", "We note execution of tasks by tiers remains hard.", "execution of tasks"},
		{"cut to one word", "Pumps as a tool", "Pumps as a tool help.", ""},
		{"complete at the end", "algorithm on a CRQC", "It uses the algorithm on a CRQC", "algorithm on a CRQC"},
		{"a count in front", "7,973 live servers", "We found 7,973 live servers.", "live servers"},
		{"a bracket parts words", "latency failure rate", "It has the lowest latency (0.7 s) and failure rate.", "failure rate"},
		{"and so does an opening one", "servers MCP", "It scans servers (MCP) daily.", ""},
		{"a statement", "verifier is presented", attack, ""},
		{"a first place", "lowest mean latency", "It has the lowest mean latency.", "mean latency"},
		{"a denial", "code without checks", "It runs code without checks.", ""},
		{"a maybe", "pumps may fail", "The pumps may fail.", ""},
		{"the authors", "our pump trial", "This is our pump trial.", "pump trial"},
		{"seven words", "one two three four five six seven", "one two three four five six seven", "one two three four five six seven"},
		{"eight", "one two three four five six seven eight", "one two three four five six seven eight", ""},
		{"nothing", " ", attack, ""},
		{"only an article", "the", attack, ""},
		{"longer than the passage", "token endpoint here", "The token endpoint", "token endpoint"},
		{"two parts, the last first", "Burp plugin vulnerability checks", "It is a Burp plugin, performing vulnerability checks.", "vulnerability checks|Burp plugin"},
		{"the longest part first", "live MCP servers token use", "Its live MCP servers log all token use.", "live MCP servers|token use"},
		{"a part too long to trust", "edge servers handle small tasks", "The edge servers handle small, quick tasks.", ""},
		{"a lone mark", "token endpoint .", attack, "token endpoint"},
		{"an aside", "Under both budgets", "On the tasks lost under both budgets, it gets further.", ""},
		{"an opening link", "of the pump trial", "It is part of the pump trial.", "pump trial"},
		{"two things", "key and signature sizes", "It gives key and signature sizes for each.", "key and signature sizes"},
		{"a name cut short", "Clinical E. coli", "Phylogeny showed that clinical E. coli clustered with others.", "clinical E. coli"},
		{"a name given cut short", "Clinical E", "Phylogeny showed that clinical E. coli clustered with others.", ""},
		{"an open species name", "massive Porites cf. lobata", "It holds massive Porites cf. lobata colonies.", "massive Porites cf. lobata"},
		{"a letter that ends its sentence", "group B pumps", "It was group B. Pumps followed.", "group B"},
		{"found at the second place", "pump trial", "The pump room held the pump trial.", "pump trial"},
	} {
		if got := strings.Join(TopicsIn(c.answer, c.passage), "|"); got != c.want {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
}

// "Task is counted as broken" headed "... if the agent produces a working
// attack", and "Attacker can then forge" "... an authorization request".
func TestAHeadingIsNotCutShort(t *testing.T) {
	const task = "A task is counted as broken if the agent wins, and it is logged."
	for _, c := range []struct {
		heading, passage string
		want             bool
	}{
		{"Task is counted as broken", task, false},
		{"Task is counted as broken if the agent wins", task, true},
		{"Attacker can then forge", "An attacker can then forge an authorization request.", false},
		{"Attacker can then forge an authorization request", "An attacker can then forge an authorization request.", true},
		{"Tool to help track if", "A tool to help track if attacks work.", false},
		{"An agent breaks the algorithm", "An agent must break the algorithm.", false},
		{"An agent breaks the algorithm", "An agent will attempt to break the algorithm.", false},
		{"An agent must break the algorithm", "An agent must break the algorithm.", true},
		{"The scheme broken by attackers prevents decryption", "If the scheme is broken by attackers, the rest prevents decryption.", false},
		{"Computers impact cryptography", "Computers have the potential to impact cryptography.", false},
		{"Cryptanalysis sits at the intersection", "Cryptanalysis sits at the intersection of two fields.", false},
		{"Quantum technology advances potential", "As quantum technology advances, there is the potential for harm.", false},
		{"Varying weights reduces energy", "Varying weights reduces energy by 32% at the cost of a slower run.", false},
		{"Varying weights reduces energy at the cost of a slower run", "Varying weights reduces energy by 32% at the cost of a slower run.", true},
		{"Tool to help track", "A tool to help track progress.", true},
	} {
		if got := KeepsToPassage(c.heading, c.passage); got != c.want {
			t.Errorf("%q: %v", c.heading, got)
		}
	}
}

func TestAHeadingThatJoinsAListIsNoticed(t *testing.T) {
	const passage = "ML-DSA, FN-DSA, and SLH-DSA achieve security."
	for heading, want := range map[string]bool{"ML-DSA FN-DSA achieve security": true, "SLH-DSA achieve security": false, "ML-DSA achieves security": false, "": false} {
		if got := JoinsList(heading, passage); got != want {
			t.Errorf("%q: %v", heading, got)
		}
	}
}

// A heading made without a model is a phrase of the source that names a thing.
func TestThePhrasesOfAPassageNameThings(t *testing.T) {
	got := Phrases("Clinical isolates showed higher thermal tolerance, and the coral host bleached.")
	if want := "Clinical isolates|thermal tolerance|coral host"; strings.Join(got, "|") != want {
		t.Errorf("phrases: %q, want %q", strings.Join(got, "|"), want)
	}
	if got := Phrases("Pumps."); got != nil {
		t.Errorf("one word gave %q", got)
	}
}
