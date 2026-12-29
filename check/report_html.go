// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package check

import (
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"html"
	"io"
	"strings"
)

const checkHTMLStyle = `body{margin:0 auto;max-width:52rem;padding:2rem 1rem;font:1rem/1.5 system-ui,sans-serif}` +
	`section{margin:1.5rem 0}ul{list-style:none;padding:0}` +
	`li{margin:.75rem 0;padding:.5rem .75rem;border-left:4px solid #c90;background:#fafafa}` +
	`li.error{border-color:#c33}.meta{color:#555;font-size:.9rem}code{font-family:monospace}`

func checkStyleCSPHash() string {
	sum := sha256.Sum256([]byte(checkHTMLStyle))
	return "'sha256-" + base64.StdEncoding.EncodeToString(sum[:]) + "'"
}

// WriteHTML writes a self-contained, CSP-pinned HTML check report for one or
// more manuscripts (plan item P1.20).
func WriteHTML(w io.Writer, level string, reports ...Report) error {
	var b strings.Builder
	b.WriteString("<!DOCTYPE html>\n<html lang=\"en-GB\">\n<head>\n<meta charset=\"utf-8\">\n")
	b.WriteString("<meta name=\"viewport\" content=\"width=device-width, initial-scale=1\">\n")
	fmt.Fprintf(&b, "<meta http-equiv=\"Content-Security-Policy\" content=\"default-src 'none'; style-src %s; base-uri 'none'; form-action 'none'\">\n", checkStyleCSPHash())
	fmt.Fprintf(&b, "<title>draft check report</title>\n<style>%s</style>\n</head>\n<body>\n", checkHTMLStyle)
	b.WriteString("<h1>Manuscript check report</h1>\n")
	for _, rep := range reports {
		writeReportSection(&b, rep, level)
	}
	b.WriteString("</body>\n</html>\n")
	_, err := io.WriteString(w, b.String())
	return err
}

func writeReportSection(b *strings.Builder, rep Report, level string) {
	esc := html.EscapeString
	s := rep.Summary
	fmt.Fprintf(b, "<section>\n<h2>%s</h2>\n<p class=\"meta\">%s · %d references, %d cited, %d resolved, %d supported</p>\n",
		esc(rep.Source), esc(rep.verdict(level)), s.References, s.Cited, s.Resolved, s.Supported)
	if len(rep.Findings) > 0 {
		b.WriteString("<ul>\n")
		for _, f := range rep.Findings {
			writeFindingItem(b, f)
		}
		b.WriteString("</ul>\n")
	}
	for _, n := range rep.Notes {
		fmt.Fprintf(b, "<p class=\"meta\">Note: %s</p>\n", esc(n))
	}
	b.WriteString("</section>\n")
}

func writeFindingItem(b *strings.Builder, f Finding) {
	esc := html.EscapeString
	cls := "warn"
	if f.Severity == Error {
		cls = "error"
	}
	loc := ""
	if f.Page > 0 {
		loc = fmt.Sprintf(" (page %d, line %d)", f.Page, f.Line)
	} else if f.Line > 0 {
		loc = fmt.Sprintf(" (line %d)", f.Line)
	}
	fmt.Fprintf(b, "<li class=\"%s\"><strong>%s %s</strong>%s: %s",
		cls, esc(strings.ToUpper(f.Severity)), esc(f.Code), esc(loc), esc(f.Reason))
	for _, part := range [][2]string{{"Sentence", f.Sentence}, {"Reference", f.Reference}, {"Evidence", f.Evidence}} {
		if part[1] != "" {
			fmt.Fprintf(b, "<br><span class=\"meta\">%s: <code>%s</code></span>", part[0], esc(part[1]))
		}
	}
	b.WriteString("</li>\n")
}
