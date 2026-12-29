// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/sebastienrousseau/draft/provenance"
)

// runDisclose implements `draft disclose --venue <profile> <set-file>`.
func runDisclose(argv []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("draft disclose", flag.ContinueOnError)
	fs.SetOutput(stderr)
	venue := fs.String("venue", "", "venue disclosure profile: "+strings.Join(provenance.VenueNames(), ", "))
	if code, stop := parseFlags(fs, argv); stop {
		return code
	}
	if strings.TrimSpace(*venue) == "" || fs.NArg() != 1 {
		fmt.Fprintf(stderr, "usage: draft disclose --venue <%s> <set-file>\n", strings.Join(provenance.VenueNames(), "|"))
		return 2
	}
	if _, err := provenance.LoadVenueProfile(*venue); err != nil {
		fmt.Fprintln(stderr, "draft disclose:", err)
		return 2
	}
	report, _, manifestPath, err := loadSet(fs.Arg(0))
	if err != nil {
		fmt.Fprintln(stderr, "draft disclose:", err)
		return 1
	}
	manifest, _ := os.ReadFile(manifestPath)
	text, err := provenance.Disclose(*venue, manifest, report)
	if err != nil {
		fmt.Fprintln(stderr, "draft disclose:", err)
		return 1
	}
	fmt.Fprint(stdout, text)
	return 0
}
