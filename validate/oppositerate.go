// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package validate

import (
	"regexp"
	"strings"

	"github.com/sebastienrousseau/draft/claims"
	"github.com/sebastienrousseau/draft/provenance"
)

// ratePat is a rate one of a pair of opposites names. The figure of one is
// never the figure of the other: they add up to the whole.
var ratePat = regexp.MustCompile(`(?i)\b(success|failure|acceptance|rejection)[ -]rates?\b`)

var oppositeRate = map[string]string{"success": "failure", "failure": "success", "acceptance": "rejection", "rejection": "acceptance"}

// oppositeRates is an error for each sentence that gives a claim's figure
// for one rate as the opposite rate. On 2026-12-25 a claim's failure rates of
// 23.3% and 20.1% became "23.3% and 20.1% success rates": every number was
// in the ledger, and beside its own subject, so no other check saw it.
func oppositeRates(article string, records []claims.Record) []string {
	if !namesARate(article) {
		return nil
	}
	var errs []string
	for _, s := range provenance.Sentences(tagPat.ReplaceAllString(article, "")) {
		stated := ratesIn(s)
		if len(stated) != 1 {
			continue // none, or both, which may set one against the other
		}
		for rate := range stated {
			if turnsRound(s, rate, records) {
				errs = append(errs, "states as "+rate+" rates what the CLAIMS give as "+oppositeRate[rate]+" rates: \""+snippet(s, 90)+"\"")
			}
		}
	}
	return errs
}

// namesARate reports whether article may name one of the rates. ratePat over
// a whole article took longer than the rest of its checks together, and most
// articles hold none of these words.
func namesARate(article string) bool {
	lower := strings.ToLower(article)
	if !strings.Contains(lower, "rate") {
		return false
	}
	for word := range oppositeRate {
		if strings.Contains(lower, word) {
			return true
		}
	}
	return false
}

// turnsRound says whether a claim about the sentence's subject gives one of
// its percentages as the opposite of rate, and no claim gives it as rate.
func turnsRound(sentence, rate string, records []claims.Record) bool {
	turned := false
	figures, about := valuesOf(percentPat, sentence), writerTokens(sentence)
	for _, rec := range records {
		text := rec.Claim + "\n" + rec.SourceQuote
		if !sharesValue(figures, valuesOf(percentPat, text)) {
			continue
		}
		stated := ratesIn(text)
		if stated[rate] {
			return false
		}
		turned = turned || stated[oppositeRate[rate]] && sharedTokens(about, writerTokens(text)) >= sameSubject
	}
	return turned
}

func sharesValue(a, b map[float64]bool) bool {
	for v := range a {
		if b[v] {
			return true
		}
	}
	return false
}

func ratesIn(text string) map[string]bool {
	out := map[string]bool{}
	for _, m := range ratePat.FindAllStringSubmatch(text, -1) {
		out[strings.ToLower(m[1])] = true
	}
	return out
}
