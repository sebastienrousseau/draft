// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package frontmatter

import (
	"regexp"
	"strings"
	"time"
)

var (
	rssDateFieldPat = regexp.MustCompile(`(?m)^((?:pub_date|item_pub_date|last_build_date):[ \t]+"?)[A-Z][a-z]{2}, \d{2} [A-Z][a-z]{2} \d{4} \d{2}:\d{2}:\d{2} [+-]\d{4}("?)$`)
	isoDateFieldPat = regexp.MustCompile(`(?m)^((?:date|lastmod|published_at|updated_at):[ \t]+"?)\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}(?:Z|[+-]\d{2}:\d{2})("?)$`)
	ymdDateFieldPat = regexp.MustCompile(`(?m)^((?:date|last_reviewed|site_last_updated|pubDate|updatedDate):[ \t]+"?)\d{4}-\d{2}-\d{2}("?)$`)
)

// RewriteDates updates every date-derived frontmatter field, RSS timestamp and
// date-prefixed URL path from oldDate to newDate while leaving curated
// non-date fields and the article body untouched (plan item P1.47).
func RewriteDates(fmYAML string, oldDate, newDate time.Time) string {
	oldYMD := oldDate.Format("2006-01-02")
	newYMD := newDate.Format("2006-01-02")
	oldSlash := oldDate.Format("2006/01/02")
	newSlash := newDate.Format("2006/01/02")
	oldHuman := oldDate.Format("January 2, 2006")
	newHuman := newDate.Format("January 2, 2006")
	newRSS := newDate.UTC().Format("Mon, 02 Jan 2006 15:04:05 +0000")
	newISO := newDate.UTC().Format("2006-01-02T15:04:05Z")

	out := fmYAML
	out = strings.ReplaceAll(out, oldHuman, newHuman)
	out = rssDateFieldPat.ReplaceAllString(out, "${1}"+newRSS+"${2}")
	out = isoDateFieldPat.ReplaceAllString(out, "${1}"+newISO+"${2}")
	out = ymdDateFieldPat.ReplaceAllString(out, "${1}"+newYMD+"${2}")
	out = strings.ReplaceAll(out, oldYMD+"-", newYMD+"-")
	out = strings.ReplaceAll(out, "/"+oldYMD+"/", "/"+newYMD+"/")
	out = strings.ReplaceAll(out, "/"+oldSlash+"/", "/"+newSlash+"/")
	return out
}
