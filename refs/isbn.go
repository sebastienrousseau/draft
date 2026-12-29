// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package refs

import (
	"regexp"
	"strings"
)

var isbnCandidatePat = regexp.MustCompile(`(?i)\bISBN(?:-1[03])?[:\s]+([0-9][0-9\s-]{8,16}[0-9Xx])\b|\b(97[89]-[0-9][0-9-]{8,13}[0-9])\b`)

// firstISBN extracts the first valid ISBN-10 or ISBN-13 in text, keeping the
// exact span as written in the entry so every parsed field stays a verbatim
// substring of Raw.
func firstISBN(text string) string {
	for _, m := range isbnCandidatePat.FindAllStringSubmatch(text, -1) {
		cand := strings.TrimSpace(firstNonEmpty(m[1], m[2]))
		if validISBN(cand) {
			return cand
		}
	}
	return ""
}

// validISBN checks the ISO 2108 checksum of an ISBN-10 or ISBN-13 candidate.
func validISBN(raw string) bool {
	compact := stripISBNPunct(raw)
	if len(compact) == 10 {
		return validISBN10(compact)
	}
	if len(compact) == 13 {
		return validISBN13(compact)
	}
	return false
}

func stripISBNPunct(s string) string {
	var b strings.Builder
	for i := range len(s) {
		c := s[i]
		if c != '-' && c != ' ' {
			b.WriteByte(c)
		}
	}
	return b.String()
}

func validISBN10(s string) bool {
	sum := 0
	for i := range 9 {
		d, ok := asciiDigit(s[i])
		if !ok {
			return false
		}
		sum += (10 - i) * d
	}
	last := s[9]
	if last == 'X' || last == 'x' {
		sum += 10
	} else {
		d, ok := asciiDigit(last)
		if !ok {
			return false
		}
		sum += d
	}
	return sum%11 == 0
}

func validISBN13(s string) bool {
	if !strings.HasPrefix(s, "978") && !strings.HasPrefix(s, "979") {
		return false
	}
	sum := 0
	for i := range 13 {
		d, ok := asciiDigit(s[i])
		if !ok {
			return false
		}
		weight := 1
		if i%2 == 1 {
			weight = 3
		}
		sum += weight * d
	}
	return sum%10 == 0
}

func asciiDigit(c byte) (int, bool) {
	if c < '0' || c > '9' {
		return 0, false
	}
	return int(c - '0'), true
}
