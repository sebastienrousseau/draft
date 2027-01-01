// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package picks

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/sebastienrousseau/draft/claims"
)

func TestSentencesOffersOnlyWholeStatements(t *testing.T) {
	for _, tc := range []struct {
		name, body string
		want       []string
	}{
		{"wrapped lines are one sentence", "The scan found 7,973 live\nservers in one week. It covered every\npublic range we could reach.", []string{
			"The scan found 7,973 live servers in one week.",
			"The scan found 7,973 live servers in one week. It covered every public range we could reach.",
		}},
		{"headings, rows, tags and captions are not", "# The heading of a long section here.\n| a | b | c | d | e | f.\n<p>the text of a tag goes here.</p>\nFigure 3. The time each of the servers took.\nTable 4 Settings of every one of the servers.\n\nThe servers answered in under two seconds.", []string{
			"The servers answered in under two seconds.",
		}},
		{"labels of a figure are not", "Attacker\n\nAuthorization Server\n\nVictim Flaw Dynamic Client Registration Endpoint Open.", nil},
		{"list items stand alone", "- The first model needs eight gigabytes.\n- The second model needs only four.\n2) The third one needs no memory.", []string{
			"The first model needs eight gigabytes.", "The second model needs only four.", "The third one needs no memory.",
		}},
		{"an abbreviation ends nothing", "The method of Smith et al. (2024) was faster than ours. We used Fig. 3 of that paper as the base.", []string{
			"The method of Smith et al. (2024) was faster than ours.", "We used Fig. 3 of that paper as the base.",
		}},
		{"a decimal ends nothing", "The mean latency was 0.7 seconds on average.", []string{"The mean latency was 0.7 seconds on average."}},
		{"a closing quote ends one", "The authors call this \"a soft failure mode.\" The rest of the paper ignores it.", []string{
			"The authors call this \"a soft failure mode.\"", "The rest of the paper ignores it.",
		}},
		{"a page break ends a paragraph", "The first page ends without a stop\fThe second page starts with its own sentence.", []string{"The second page starts with its own sentence."}},
		{"a cut sentence is left out", "and so the servers were never patched at all.", nil},
		{"a dependent sentence needs a whole one before it", "Short one. This raises the cost of every call made.", []string{"This raises the cost of every call made."}},
		{"a table's finding is not a caption", "Table 2 shows that the accuracy fell by a tenth.", []string{"Table 2 shows that the accuracy fell by a tenth."}},
		{"a numbered heading does not join its text", "2. Background\n2.1. Model Context Protocol (MCP)\nThe protocol connects applications to outside tools.", []string{"The protocol connects applications to outside tools."}},
		{"nor does a short plain one", "Comparative evaluation\nThe first of the two methods was faster on every task.", []string{"The first of the two methods was faster on every task."}},
		{"a wrapped line is no heading", "The scan of public servers was run with\nShodan and it took one week in all.", []string{"The scan of public servers was run with Shodan and it took one week in all."}},
		{"nor is a short one that goes on in lower case", "The method\nwas faster than the others on every single task.", []string{"The method was faster than the others on every single task."}},
		{"nor a numbered item that wraps at a name", "1. The scan was run with\nShodan over the course of a week.", []string{"The scan was run with Shodan over the course of a week."}},
		{"a line that looks numbered inside a sentence stays in it", "Every one of the servers ran at\n1.2 GHz\nIntel had set as the limit.", []string{"Every one of the servers ran at 1.2 GHz Intel had set as the limit."}},
		{"nor is an article a heading's letter", "The scheme is old.\nA Key Encapsulation Mechanism\nKEM for short, agrees on one shared key.", []string{"A Key Encapsulation Mechanism KEM for short, agrees on one shared key."}},
		{"a numbered heading may be twelve words long", "2. Remote Model Context Protocol Servers Keep Their Access Tokens Without Checks\nThe protocol connects applications to outside tools.", []string{"The protocol connects applications to outside tools."}},
		{"and have a short word in lower case", "2. Securing the Model Protocol\nThe protocol connects applications to outside tools.", []string{"The protocol connects applications to outside tools."}},
		{"but not a long one", "1. Servers respond slowly\nShodan found over the course of a week.", []string{"Servers respond slowly Shodan found over the course of a week."}},
		{"a plain heading is under three fifths of its text", "Shared keys between two agents\nThe agents share a key that all of them must hold.", []string{"Shared keys between two agents The agents share a key that all of them must hold."}},
		{"half the words in lower case are prose", "Model Context Protocol servers were slow.", []string{"Model Context Protocol servers were slow."}},
		{"signposts are not findings", "In this section, we measure how the servers are deployed. Section 4.1 reports the results of the first tier. " +
			"The rest of this paper is organised as follows below. The threat to symmetric keys is discussed in Section 3.1. " +
			"The servers fail, as is discussed in Section 9, one time in ten.", []string{"The servers fail, as is discussed in Section 9, one time in ten."}},
		{"nothing", "", nil},
	} {
		if got := Sentences(tc.body); !slices.Equal(got, tc.want) {
			t.Errorf("%s:\n got %q\nwant %q", tc.name, got, tc.want)
		}
	}
}

// read is the claims in an answer as claims.Parse finds them, against a source
// that holds every sentence.
func read(answer string, sentences []string) []claims.Record {
	records, _ := claims.Parse(Claims(answer, sentences), strings.Join(sentences, " "))
	return records
}

func TestClaimsCopiesThePickedSentences(t *testing.T) {
	ss := []string{"The first says a thing.", "The second may be so.", "We plan to test the third.", "The last is certain."}
	got := read(`{"facts":["1 metric","2 result","3 method","4 limitation"]}`, ss)
	var want []claims.Record
	for i, c := range [][2]string{{"metric", "demonstrated"}, {"result", "hedged"}, {"method", "speculation-or-future-work"}, {"limitation", "demonstrated"}} {
		want = append(want, claims.Record{Claim: ss[i], SourceQuote: ss[i], Type: c[0], Strength: c[1]})
	}
	if !slices.Equal(got, want) {
		t.Errorf("got %+v\nwant %+v", got, want)
	}
}

// A small model that loses its place repeats a run of numbers until it is
// stopped: 190 picks from 40 sentences on 2026-12-26.
func TestClaimsStopsWhereTheNumbersStopClimbing(t *testing.T) {
	ss := []string{"The first says a thing.", "The second says another.", "The third says a last one."}
	for answer, want := range map[string]int{
		`{"facts":["1 result","3 result","2 result","3 result"]}`: 2,
		`{"facts":["2 result","2 result","3 result"]}`:            1,
		`{"facts":["0 result","1 result"]}`:                       0,
		`{"facts":["1 result","9 result","2 result"]}`:            1,
		`{"facts":["1 result","2 res`:                             1,
		`{"facts":[]}`:                                            0,
		`I cannot help with that.`:                                0,
		``:                                                        0,
	} {
		if got := len(read(answer, ss)); got != want {
			t.Errorf("%s: %d claims, want %d", answer, got, want)
		}
	}
}

// A sentence that is itself a quotation is still found in its source.
func TestASentenceInQuotationMarksIsKept(t *testing.T) {
	ss := []string{`"Keys are never checked", the authors say of "remote servers"`}
	if got := read(`{"facts":["1 result"]}`, ss); len(got) != 1 || got[0].Claim != ss[0] {
		t.Errorf("%+v", got)
	}
}

func TestAnswerTokensGrowsWithTheSentences(t *testing.T) {
	if AnswerTokens(0) != 64 || AnswerTokens(10) != 144 {
		t.Errorf("AnswerTokens(0), (10) = %d, %d, want 64, 144", AnswerTokens(0), AnswerTokens(10))
	}
}

func TestSchemaIsAnObjectOfFacts(t *testing.T) {
	b, err := json.Marshal(Schema())
	if err != nil || !strings.Contains(string(b), `"required":["facts"]`) || !strings.Contains(string(b), `"type":"object"`) {
		t.Errorf("Schema() = %s, %v", b, err)
	}
}

// Whatever a model answers and whatever the source holds, a claim that
// leaves the gate is a run of that source: picking adds no way round it.
func FuzzPicksStayInTheSource(f *testing.F) {
	f.Add("The scan found 7,973 live servers. This is a rise of a tenth on last year.", `{"facts":["1 metric","2 result"]}`)
	f.Add("- A list item of six short words\n\n\fThe page (of Smith et al.) says so itself.", `{"facts":["1 x","2 limitation"]}`)
	f.Fuzz(func(t *testing.T, body, answer string) {
		ss := Sentences(body)
		folded := strings.Join(strings.Fields(body), " ")
		records, _ := claims.Parse(Claims(answer, ss), body)
		chosen, _ := claims.Parse(Claims(Choose(ss), ss), body)
		for _, r := range append(records, chosen...) {
			if strings.Trim(r.Claim, `"`) != r.SourceQuote {
				t.Errorf("the claim is not its quote: %q, %q", r.Claim, r.SourceQuote)
			}
			if ok, why := claims.Verify(r, body); !ok {
				t.Errorf("a claim past the gate does not verify: %s: %q in %q", why, r.Claim, folded)
			}
		}
	})
}

// MDPI runs an abstract's parts on in one paragraph, each after its label
// (PMC13909017, 2027-01-01).
func TestALabelInsideAnAbstractIsNoPartOfItsSentence(t *testing.T) {
	got := Sentences("Methods: We asked all of the nine towns. Results: The loss of water fell by 3% in May. Results were the same in June.")
	want := []string{"We asked all of the nine towns.", "The loss of water fell by 3% in May.", "Results were the same in June."}
	if !slices.Equal(got, want) {
		t.Errorf("%q", got)
	}
}
