// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package check

import (
	"context"
	"path/filepath"
	"testing"
)

// A temporary directory that cannot be written to fails the read before the
// reader runs, rather than handing it a path to nothing.
func TestReadPDFFailsWithoutATemporaryDirectory(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "gone")
	for _, v := range []string{"TMPDIR", "TMP", "TEMP"} {
		t.Setenv(v, missing)
	}
	called := false
	_, err := ReadPDF(context.Background(), []byte("%PDF-1.4 body"), func(context.Context, string) (string, error) {
		called = true
		return "", nil
	})
	if err == nil || called {
		t.Errorf("err = %v, reader called = %v", err, called)
	}
}
