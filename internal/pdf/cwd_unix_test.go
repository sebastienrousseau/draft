// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

//go:build unix

package pdf

import (
	"context"
	"os"
	"strings"
	"testing"
)

// A relative path cannot be made absolute once the working directory cannot
// be found, and the reader must not hand it to a tool as it is.
func TestExtractReaderCannotResolveAPath(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root searches any directory")
	}
	dir := t.TempDir()
	t.Chdir(dir)
	if err := os.Chmod(dir, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0o700) })
	if _, err := ExtractReader(context.Background(), "paper.pdf", "", OCRServer{}); err == nil || !strings.Contains(err.Error(), "resolving paper.pdf") {
		t.Errorf("ExtractReader = %v", err)
	}
}
