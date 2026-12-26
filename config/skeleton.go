// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package config

import (
	"path/filepath"
	"strings"

	"github.com/sebastienrousseau/draft/skeleton"
)

// skeletonDir is where the user's own skeletons live, beside the config
// file: ~/.config/draft/skeletons, or under XDG_CONFIG_HOME.
func skeletonDir() string {
	if p := userConfigPath(); p != "" {
		return filepath.Join(filepath.Dir(p), "skeletons")
	}
	return ""
}

// defaultSkeleton is the shape of a run that names none. Offline it is the
// quoting digest: every article qwen3.5:4b wrote held false statements in the
// sentences linking its claims, and no check tells those from true ones
// (2026-12-25 and 26). A digest leaves such sentences out. A review keeps the
// article's rules, since what it enhances was written as one.
func (c *Config) defaultSkeleton(flags Flags) string {
	if c.Offline && !flags.Review {
		return skeleton.Digest
	}
	return skeleton.Default
}

// expandSkeleton expands "~" in a skeleton given as a path.
func expandSkeleton(name, home string) string {
	if strings.HasSuffix(name, ".json") {
		return expandHome(name, home)
	}
	return name
}
