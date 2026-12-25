// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"fmt"
	"io"
	"time"

	"github.com/sebastienrousseau/draft/config"
	"github.com/sebastienrousseau/draft/frontmatter"
)

func runFrontmatter(o options, stdout, stderr io.Writer) int {
	if o.reviewPath != "" {
		fmt.Fprintln(stderr, "draft: --frontmatter cannot be combined with --review")
		return 2
	}
	if len(o.args) > 0 {
		fmt.Fprintln(stderr, "draft: --frontmatter takes no source arguments")
		return 2
	}
	site := config.Load(o.flags).Site
	bodyPath, fmPath, finalPath, err := frontmatter.ProcessFileWithSite(o.frontmatterPath, time.Now(), site)
	if err != nil {
		fmt.Fprintln(stderr, "draft:", err)
		return 1
	}
	fmt.Fprintln(stdout, "Frontmatter regenerated successfully:")
	fmt.Fprintln(stdout, "  Body file:       ", bodyPath)
	fmt.Fprintln(stdout, "  Frontmatter file:", fmPath)
	fmt.Fprintln(stdout, "  Final article:   ", finalPath)
	return 0
}
