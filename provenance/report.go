// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package provenance

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/csv"
	"fmt"
	"html"
	"io"
	"strconv"
	"strings"
)

// Art50OfficialJournalNote cites the Official Journal basis for Article 50
// provenance evidence and explicitly disclaims any legal conclusion.
const Art50OfficialJournalNote = "Regulation (EU) 2024/1689 (Artificial Intelligence Act), Article 50 and Article 113, Official Journal of the European Union, OJ L, 2024/1689, 12.7.2024 (entry into force 1 August 2024; Article 50 applies from 2 August 2026 under Article 113; Regulation (EU) 2026/1744 gives systems placed on the market before that date until 2 December 2026 to meet Article 50(2)). Factual provenance inventory only; this report states no legal conclusion."

const art50CSS = `body{font-family:system-ui,-apple-system,sans-serif;max-width:1120px;margin:2rem auto;padding:0 1rem;color:#111827;line-height:1.5}
h1{font-size:1.5rem;margin-bottom:.25rem}
.notice{color:#374151;font-size:.9rem;background:#f9fafb;border:1px solid #e5e7eb;border-radius:6px;padding:.75rem 1rem;margin:1rem 0 1.5rem}
table{width:100%;border-collapse:collapse;font-size:.875rem}
th,td{text-align:left;padding:.5rem .6rem;border-bottom:1px solid #e5e7eb;vertical-align:top}
th{background:#f9fafb;font-weight:600}
.flag{color:#991b1b;font-weight:600}
.ok{color:#065f46;font-weight:600}
code{font-family:ui-monospace,SFMono-Regular,Menlo,monospace;font-size:.82em;background:#f3f4f6;padding:.1rem .3rem;border-radius:4px}`

// Art50Row is the factual per-article provenance evidence row for Art. 50.
type Art50Row struct {
	Article           string
	MarkingPresent    bool
	DigitalSourceType string
	OversightLevel    string
	Reviewer          string
	ReviewedAt        string
	SignaturePresent  bool
	SignatureState    string
	Verified          bool
	EvidenceNote      string
}

// BuildArt50Row summarizes one article set's factual marking, oversight,
// reviewer, signature and verification evidence without legal conclusions.
func BuildArt50Row(article string, r CheckReport, sig *SignatureState, rec VerificationRecord) Art50Row {
	marked := rec.Error == "" && len(r.Problems) == 0 && AIGenerated(r.SourceType) && r.Oversight != ""
	rev, when := formatArt50Review(r.Review)
	sigPresent := sig != nil && sig.Present
	return Art50Row{
		Article:           article,
		MarkingPresent:    marked,
		DigitalSourceType: r.SourceType,
		OversightLevel:    r.Oversight,
		Reviewer:          rev,
		ReviewedAt:        when,
		SignaturePresent:  sigPresent,
		SignatureState:    art50SignatureLabel(sig),
		Verified:          rec.Verified,
		EvidenceNote:      art50EvidenceNote(marked, rec),
	}
}

func formatArt50Review(rv *Review) (who, when string) {
	if rv == nil {
		return "", ""
	}
	all := append([]Review{*rv}, rv.Earlier...)
	names := make([]string, 0, len(all))
	for _, e := range all {
		if e.Role != "" {
			names = append(names, e.Reviewer+" ("+e.Role+")")
		} else {
			names = append(names, e.Reviewer)
		}
	}
	return strings.Join(names, "; "), rv.When
}

func art50SignatureLabel(sig *SignatureState) string {
	if sig == nil {
		return "none"
	}
	if !sig.Present {
		return "missing"
	}
	if !sig.Checked {
		return "present_unchecked"
	}
	if !sig.Valid {
		return "invalid"
	}
	if sig.Trusted {
		return "valid_trusted"
	}
	return "valid_untrusted"
}

func art50EvidenceNote(marked bool, rec VerificationRecord) string {
	if rec.Error != "" {
		return "error: " + rec.Error
	}
	if RuleMade(rec.Disclosure.DigitalSourceType) {
		return "no model used: sentences of the source chosen by rules"
	}
	if !marked {
		return "unmarked: missing C2PA AI disclosure or IPTC trainedAlgorithmicMedia"
	}
	if !rec.Verified {
		return "unverified: article, source, signature or required review check failed"
	}
	return "marked and verified"
}

// WriteArt50CSV writes rows as RFC 4180 CSV.
func WriteArt50CSV(w io.Writer, rows []Art50Row) error {
	records := [][]string{{
		"article", "marking_present", "digital_source_type", "oversight_level",
		"reviewer", "reviewed_at", "signature_present", "signature_state",
		"verified", "evidence_note",
	}}
	for _, r := range rows {
		records = append(records, []string{
			r.Article,
			strconv.FormatBool(r.MarkingPresent),
			r.DigitalSourceType,
			r.OversightLevel,
			r.Reviewer,
			r.ReviewedAt,
			strconv.FormatBool(r.SignaturePresent),
			r.SignatureState,
			strconv.FormatBool(r.Verified),
			r.EvidenceNote,
		})
	}
	return csv.NewWriter(w).WriteAll(records)
}

// WriteArt50HTML writes a self-contained, CSP-pinned HTML inventory of rows.
func WriteArt50HTML(w io.Writer, rows []Art50Row) error {
	sum := sha256.Sum256([]byte(art50CSS))
	cspHash := base64.StdEncoding.EncodeToString(sum[:])

	var b strings.Builder
	b.WriteString("<!DOCTYPE html>\n<html lang=\"en\">\n<head>\n<meta charset=\"utf-8\">\n")
	b.WriteString("<meta http-equiv=\"Content-Security-Policy\" content=\"default-src 'none'; style-src 'sha256-" + cspHash + "'\">\n")
	b.WriteString("<meta name=\"viewport\" content=\"width=device-width, initial-scale=1\">\n")
	b.WriteString("<title>draft Article 50 provenance inventory</title>\n")
	b.WriteString("<style>" + art50CSS + "</style>\n</head>\n<body>\n")
	b.WriteString("<h1>Article 50 Provenance Inventory</h1>\n")
	b.WriteString("<p class=\"notice\">" + html.EscapeString(Art50OfficialJournalNote) + "</p>\n")
	b.WriteString("<table>\n<thead><tr><th>Article</th><th>Marking</th><th>Oversight</th><th>Reviewer</th><th>Reviewed At</th><th>Signature</th><th>Verified</th><th>Evidence Note</th></tr></thead>\n<tbody>\n")
	for _, r := range rows {
		writeArt50HTMLRow(&b, r)
	}
	b.WriteString("</tbody>\n</table>\n</body>\n</html>\n")
	_, err := io.WriteString(w, b.String())
	return err
}

func writeArt50HTMLRow(b *strings.Builder, r Art50Row) {
	markClass, markText := "flag", "missing"
	if r.MarkingPresent {
		markClass, markText = "ok", "present"
	}
	verClass, verText := "flag", "false"
	if r.Verified {
		verClass, verText = "ok", "true"
	}
	fmt.Fprintf(b,
		"<tr><td><code>%s</code></td><td class=\"%s\">%s</td><td>%s</td><td>%s</td><td>%s</td><td>%s</td><td class=\"%s\">%s</td><td>%s</td></tr>\n",
		html.EscapeString(r.Article),
		markClass, markText,
		html.EscapeString(r.OversightLevel),
		html.EscapeString(r.Reviewer),
		html.EscapeString(r.ReviewedAt),
		html.EscapeString(r.SignatureState),
		verClass, verText,
		html.EscapeString(r.EvidenceNote),
	)
}
