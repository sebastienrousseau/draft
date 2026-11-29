// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

// Package support decides whether a cited work says what the citing claim
// says it does.
//
// A reference that resolves names a real work; it does not show that the
// work supports the sentence that cites it. Support asks a model to quote
// the cited work, then holds the answer to the rule every claim meets: the
// quote must occur in the cited text, and every number the claim states
// must occur in the quote (claims.Verify). The model only proposes; a
// citation is supported when its quote verifies, and never on the model's
// word alone.
//
// How much of the work was read is recorded with every verdict, because an
// abstract that does not mention a result is weaker evidence than a full
// text that does not: only a full text that fails to support a claim makes
// the citation unsupported.
package support

import (
	"strings"

	"github.com/sebastienrousseau/draft/claims"
)

// The tiers of cited text a check can read, strongest first.
const (
	// FullText is the work itself.
	FullText = "full_text"
	// Abstract is the work's abstract only.
	Abstract = "abstract"
	// Metadata is the record alone: there is nothing to check against.
	Metadata = "metadata"
)

// The verdicts a check can reach.
const (
	// Supported: a quote from the cited text verifies and carries the claim.
	Supported = "supported"
	// Unsupported: the full text was read and no quote from it verifies.
	Unsupported = "unsupported"
	// Unconfirmed: only the abstract was read, and no quote from it
	// verifies. The work may still say it, further in.
	Unconfirmed = "unconfirmed"
	// Unchecked: no text was read, or the model could not be asked.
	Unchecked = "unchecked"
)

// Result is what checking one citation found.
type Result struct {
	Tier    string `json:"tier"`
	Verdict string `json:"verdict"`
	// Claim is the citing claim the verdict is for.
	Claim string `json:"claim,omitempty"`
	// Quote is the verified span of the cited text, when Supported.
	Quote string `json:"quote,omitempty"`
	// Proposed is the quote the model gave, verified or not, so a reader
	// can see why a citation was not supported: the model found nothing,
	// or quoted words the work does not contain.
	Proposed string `json:"proposed,omitempty"`
	// Said is the model's own verdict, before the quote was checked.
	Said string `json:"said,omitempty"`
	// Digest is the SHA-256 of the cited text that was read.
	Digest string `json:"digest,omitempty"`
}

// Decide reads a model's answer about claim against the passages of the
// cited text it was shown. The citation is supported only when the answer
// says so and its quote verifies within one of those passages; anything
// else, an answer that cannot be read included, is not support.
func Decide(tier, answer, claim string, passages []string) Result {
	res := Result{Tier: tier, Claim: claim, Verdict: failed(tier)}
	verdict, quote := readAnswer(answer)
	res.Proposed, res.Said = quote, verdict
	if verdict != Supported {
		return res
	}
	rec := claims.Record{Claim: claim, SourceQuote: quote}
	for _, p := range passages {
		if ok, _ := claims.Verify(rec, p); ok {
			res.Verdict, res.Quote = Supported, strings.TrimSpace(quote)
			return res
		}
	}
	return res
}

// Join is passages as a prompt shows them, set apart so none reads as
// continuing another.
func Join(passages []string) string {
	return strings.Join(passages, "\n\n[…]\n\n")
}

// failed is the verdict when no quote verifies: unsupported only when the
// whole work was read.
func failed(tier string) string {
	if tier == FullText {
		return Unsupported
	}
	if tier == Abstract {
		return Unconfirmed
	}
	return Unchecked
}

// readAnswer reads "VERDICT: SUPPORTED" and "QUOTE: ..." lines. The verdict
// is Supported only on that exact word, so "NOT SUPPORTED" or
// "UNSUPPORTED" never reads as support.
func readAnswer(answer string) (verdict, quote string) {
	for _, line := range strings.Split(answer, "\n") {
		key, value, ok := strings.Cut(strings.TrimSpace(line), ":")
		if !ok {
			continue
		}
		key, value = strings.ToUpper(strings.Trim(key, "*# ")), strings.TrimSpace(value)
		if key == "VERDICT" && strings.EqualFold(strings.Trim(value, "*. "), "supported") {
			verdict = Supported
		}
		if key == "QUOTE" && quote == "" {
			quote = strings.Trim(strings.Trim(value, "* "), `"“”`)
		}
	}
	return verdict, quote
}
