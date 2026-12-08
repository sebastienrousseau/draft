// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package config

import (
	"os"
	"testing"
)

// Turning the cache off empties its directory, which is what every reader of
// CacheDir takes to mean "do not cache", from the flag or the environment.
func TestNoCacheEmptiesTheCacheDirectory(t *testing.T) {
	t.Setenv("DRAFT_NO_CONFIG", "1")
	t.Setenv("DRAFT_NO_CACHE", "")
	if c := Load(Flags{}); c.CacheDir == "" {
		t.Fatal("premise broken: the cache is on by default")
	}
	if c := Load(Flags{NoCache: true}); c.CacheDir != "" {
		t.Errorf("--no-cache left CacheDir = %q", c.CacheDir)
	}
	t.Setenv("DRAFT_NO_CACHE", "1")
	if c := Load(Flags{}); c.CacheDir != "" {
		t.Errorf("DRAFT_NO_CACHE left CacheDir = %q", c.CacheDir)
	}
}

// With no config file location there is no folder beside it, so only the
// built-in skeletons are offered.
func TestNoSkeletonFolderWithoutAConfigLocation(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", "")
	orig := userHomeDir
	t.Cleanup(func() { userHomeDir = orig })
	userHomeDir = func() (string, error) { return "", os.ErrNotExist }
	if got := skeletonDir(); got != "" {
		t.Errorf("skeletonDir = %q, want empty", got)
	}
}

// A header whose bracket never closes still opens its section, rather than
// letting its keys fall into the one before.
func TestAnUnclosedSectionHeaderStillOpensTheSection(t *testing.T) {
	fc := parseFileConfig([]byte("engine = codex\n[site\nname = Example\n"), noWarn)
	if fc["site.name"] != "Example" || fc["name"] != "" || fc["engine"] != "codex" {
		t.Errorf("parsed %v", fc)
	}
}
