// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package validate

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/sebastienrousseau/draft/claims"
	"github.com/sebastienrousseau/draft/provenance"
)

var (
	copularCompPat = regexp.MustCompile(`(?i)\b(\d+(?:\.\d+)?)\s*(%|(?:ms|s)\b)?[^.]{0,35}?\b(?:is|was|are|were|remains?)\s+(?:still\s+)?(higher|greater|larger|lower|smaller|fewer)\s+than\b[^.]{0,40}?\b(\d+(?:\.\d+)?)\s*(%|(?:ms|s)\b)?`)
	metricCompPat  = regexp.MustCompile(`(?i)\b(\d+(?:\.\d+)?)\s*(%|(?:ms|s)\b)[^.]{0,45}?\b(worse|better|faster|slower)\s+than\b[^.]{0,45}?\b(\d+(?:\.\d+)?)\s*(%|(?:ms|s)\b)`)
	lowGoodMetric  = regexp.MustCompile(`(?i)\b(?:failure|error|fault|drop|loss|miss|reject\w*)[ -]?(?:rates?|counts?)?\b|\bfailures\b|\berrors\b`)
	timeMetric     = regexp.MustCompile(`(?i)\b(?:latenc\w+|runtime|delay|duration)\b`)
	compDenyPat    = regexp.MustCompile(`(?i)\b(?:not|never|no|hardly|barely|neither)\b`)
)

// comparisonDirections catches sentences that compare two grounded figures in
// the wrong numeric or metric direction (finding F93: calling a 28.7% failure
// rate worse than 35.4%, or calling 28.7% higher than 35.4%).
func comparisonDirections(article string, records []claims.Record) []string {
	low := strings.ToLower(article)
	if !strings.Contains(low, " than ") || len(records) == 0 {
		return nil
	}
	var errs []string
	for _, s := range provenance.Sentences(tagPat.ReplaceAllString(article, "")) {
		if compDenyPat.MatchString(s) {
			continue
		}
		if msg := copularDirectionFault(s, records); msg != "" {
			errs = append(errs, msg)
			continue
		}
		if msg := metricDirectionFault(s, records); msg != "" {
			errs = append(errs, msg)
		}
	}
	return errs
}

func copularDirectionFault(s string, records []claims.Record) string {
	m := copularCompPat.FindStringSubmatch(s)
	if m == nil || !strings.EqualFold(m[2], m[5]) || !sameClaimHoldsBoth(m[1], m[4], records) {
		return ""
	}
	a, b := parseCompFloat(m[1]), parseCompFloat(m[4])
	dir := strings.ToLower(m[3])
	wantUp := dir == "higher" || dir == "greater" || dir == "larger"
	if (wantUp && a < b) || (!wantUp && a > b) {
		return fmt.Sprintf("inverts comparison direction (%s%s %s than %s%s): %q", m[1], m[2], dir, m[4], m[5], snippet(s, 90))
	}
	return ""
}

func metricDirectionFault(s string, records []claims.Record) string {
	m := metricCompPat.FindStringSubmatch(s)
	if m == nil || !strings.EqualFold(m[2], m[5]) || !sameClaimHoldsBoth(m[1], m[4], records) {
		return ""
	}
	a, b := parseCompFloat(m[1]), parseCompFloat(m[4])
	adj, unit := strings.ToLower(m[3]), strings.ToLower(m[2])
	if msg := timeComparisonFault(s, m, a, b, adj, unit); msg != "" {
		return msg
	}
	return errorComparisonFault(s, m, a, b, adj, unit)
}

func timeComparisonFault(s string, m []string, a, b float64, adj, unit string) string {
	if (unit != "s" && unit != "ms") || !timeMetric.MatchString(s) {
		return ""
	}
	if wrongLowerIsBetter(a, b, adj == "faster" || adj == "better") {
		return fmt.Sprintf("inverts latency comparison (%s %s %s than %s %s): %q", m[1], m[2], adj, m[4], m[5], snippet(s, 90))
	}
	return ""
}

func errorComparisonFault(s string, m []string, a, b float64, adj, unit string) string {
	if unit != "%" || !lowGoodMetric.MatchString(s) || (adj != "worse" && adj != "better") {
		return ""
	}
	if wrongLowerIsBetter(a, b, adj == "better") {
		return fmt.Sprintf("inverts failure/error comparison (%s%% %s than %s%%): %q", m[1], adj, m[4], snippet(s, 90))
	}
	return ""
}

func wrongLowerIsBetter(a, b float64, claimLower bool) bool {
	return (claimLower && a > b) || (!claimLower && a < b)
}

func sameClaimHoldsBoth(a, b string, records []claims.Record) bool {
	if a == b {
		return false
	}
	for _, r := range records {
		nums := claims.Numbers(r.Claim + " " + r.SourceQuote)
		if nums[a] && nums[b] {
			return true
		}
	}
	return false
}

func parseCompFloat(s string) float64 {
	v, _ := strconv.ParseFloat(s, 64)
	return v
}
