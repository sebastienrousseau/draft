// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

//go:build unix

package c2pa

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A relative path is resolved against the working directory, so one that
// cannot be found leaves nothing to resolve it against; Sign must say which
// path it could not place rather than sign with a guess.
func TestSignCannotResolveARelativePath(t *testing.T) {
	abs := filepath.Join(t.TempDir(), "c.pem")
	for _, tc := range []struct {
		name string
		s    Signer
		want string
	}{
		{"certificate", Signer{CertPath: "c.pem", KeyPath: abs}, "resolving certificate path"},
		{"key", Signer{CertPath: abs, KeyPath: "k.pem"}, "resolving key path"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			inUnsearchableDir(t)
			_, err := Sign(context.Background(), abs, []byte(`{}`), tc.s)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("Sign = %v, want %q", err, tc.want)
			}
		})
	}
}

// inUnsearchableDir moves into a directory nobody may search, so the
// working directory cannot be found. Root searches any directory.
func inUnsearchableDir(t *testing.T) {
	t.Helper()
	if os.Geteuid() == 0 {
		t.Skip("root searches any directory")
	}
	dir := t.TempDir()
	t.Chdir(dir)
	if err := os.Chmod(dir, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0o700) })
}

// A relative trust list with no working directory to place it is refused,
// not passed on to be read from wherever c2patool runs.
func TestTrustListCannotResolveARelativePath(t *testing.T) {
	article := writeArticle(t)
	inUnsearchableDir(t)
	if _, err := Verify(context.Background(), article, []byte("x"), "list.pem"); !errors.Is(err, ErrTrustList) {
		t.Errorf("Verify = %v", err)
	}
}
