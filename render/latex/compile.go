// SPDX-FileCopyrightText: 2027 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package latex

import (
	"context"
	"fmt"

	"github.com/sebastienrousseau/draft/internal/sandbox"
)

// CompilerArgs builds the command-line arguments for compiling texFile into
// outDir. Shell escape is always disabled so untrusted paper text can never
// execute commands during PDF generation, and latexmk reads no latexmkrc,
// which is a program.
func CompilerArgs(tool, texFile, outDir string) ([]string, error) {
	switch tool {
	case "latexmk":
		return []string{"-norc", "-pdf", "-interaction=nonstopmode", "-no-shell-escape", "-outdir=" + outDir, texFile}, nil
	case "tectonic":
		return []string{"--untrusted", "--outdir", outDir, texFile}, nil
	default:
		return nil, fmt.Errorf("latex: unsupported compiler %q (want latexmk or tectonic)", tool)
	}
}

// CompilePDF compiles texFile into outDir using tool with shell escape
// forbidden and sandbox confinement applied under --offline.
func CompilePDF(ctx context.Context, tool, texFile, outDir string) error {
	args, err := CompilerArgs(tool, texFile, outDir)
	if err != nil {
		return err
	}
	cmd := sandbox.Command(ctx, tool, args...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("latex: %s failed: %w (%s)", tool, err, string(out))
	}
	return nil
}
