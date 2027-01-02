// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"os"
	"strings"

	"github.com/sebastienrousseau/draft/provenance"
)

// renditionSuffixes are the set files in other formats, each checked
// against its own digest as well as the article's.
var renditionSuffixes = []string{"-final.html", "-final.docx", "-final.pdf", "-final.tex"}

// checkRendition checks path against the manifest's record of it when it is
// a rendition, and does nothing otherwise.
func checkRendition(report *provenance.CheckReport, path string) error {
	for _, suf := range renditionSuffixes {
		if strings.HasSuffix(path, suf) {
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			report.CheckRendition(path, data)
			return nil
		}
	}
	return nil
}

// printRendition reports the rendition checked, if one was.
func printRendition(row func(status, label, detail string), r provenance.CheckReport) {
	rd := r.Rendition
	switch {
	case rd == nil:
	case !rd.Recorded:
		row("!!", "rendition", rd.Path+" is not a rendition this manifest records")
	case rd.Matches:
		row("ok", rd.Format, "matches the one draft wrote")
	default:
		row("!!", rd.Format, "differs from the one draft wrote")
	}
}
