// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package c2pa

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// A credential that fails for its signature alone, over a data hash that
// covers the whole article, must say so without a dangling coverage clause:
// the reason is appended only when there is one.
func TestSignFailureWithoutACoverageReason(t *testing.T) {
	fakeTool(t)
	t.Setenv("FAKE_VERIFY_JSON", `{"active_manifest":"m","manifests":{"m":{"assertion_store":{"c2pa.hash.data":{"alg":"sha256"}}}},"validation_state":"Invalid","validation_results":{"activeManifest":{"success":[{"code":"assertion.dataHash.match"}],"failure":[{"code":"claimSignature.mismatch"}]}}}`)
	_, err := Sign(context.Background(), writeArticle(t), []byte(`{}`), Signer{CertPath: "c", KeyPath: "k"})
	if err == nil {
		t.Fatal("a credential with a bad signature was returned")
	}
	if want := `(state "Invalid", failures: claimSignature.mismatch)`; !strings.HasSuffix(err.Error(), want) {
		t.Errorf("Sign = %v, want it to end %s", err, want)
	}
}

// Both calls stage their files in a fresh temporary directory, and neither
// may carry on when it cannot have one.
func TestNoTemporaryDirectory(t *testing.T) {
	fakeTool(t)
	article := writeArticle(t)
	t.Setenv("TMPDIR", filepath.Join(t.TempDir(), "missing"))
	if _, err := Sign(context.Background(), article, []byte(`{}`), Signer{CertPath: "c", KeyPath: "k"}); err == nil || !strings.Contains(err.Error(), "c2pa: temp dir") {
		t.Errorf("Sign = %v", err)
	}
	if _, err := Verify(context.Background(), article, []byte("x"), ""); err == nil || !strings.Contains(err.Error(), "c2pa: temp dir") {
		t.Errorf("Verify = %v", err)
	}
}

// A temporary directory whose path sits just under the system's limit can
// be made, but nothing can be written inside it, which is the one way to
// see the write that follows fail without root or a full disk.
func TestCannotStageInTheTemporaryDirectory(t *testing.T) {
	fakeTool(t)
	article := writeArticle(t)
	setLongTMPDIR(t, "draft-c2pa-")
	if _, err := Sign(context.Background(), article, []byte(`{}`), Signer{CertPath: "c", KeyPath: "k"}); err == nil || !strings.Contains(err.Error(), "c2pa: writing manifest") {
		t.Errorf("Sign = %v", err)
	}
	setLongTMPDIR(t, "draft-c2pa-verify-")
	if _, err := Verify(context.Background(), article, []byte("x"), ""); err == nil || !strings.Contains(err.Error(), "c2pa: writing credential") {
		t.Errorf("Verify = %v", err)
	}
}

// setLongTMPDIR points TMPDIR at a directory long enough that
// os.MkdirTemp(prefix+"*") still fits the platform's path limit, with room
// for the up to ten digits it appends, while any file inside it does not.
func setLongTMPDIR(t *testing.T, prefix string) {
	t.Helper()
	limits := map[string]int{"linux": 4096, "darwin": 1024}
	pathMax, ok := limits[runtime.GOOS]
	if !ok {
		t.Skip("no known path limit on " + runtime.GOOS)
	}
	// The limit applies to the path with its symbolic links resolved (on
	// macOS the temporary directory sits under /var, a link to
	// /private/var). The file names written inside are at least 13 bytes,
	// which leaves slack of a few bytes below want.
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	want := pathMax - 2 - len(prefix) - 10
	for len(dir) < want-3 {
		dir = filepath.Join(dir, strings.Repeat("d", min(200, want-len(dir)-1)))
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("TMPDIR", dir)
}
