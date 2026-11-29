// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package config

import (
	"path/filepath"
	"strings"
)

// skeletonDir is where the user's own skeletons live, beside the config
// file: ~/.config/draft/skeletons, or under XDG_CONFIG_HOME.
func skeletonDir() string {
	if p := userConfigPath(); p != "" {
		return filepath.Join(filepath.Dir(p), "skeletons")
	}
	return ""
}

// expandSkeleton expands "~" in a skeleton given as a path.
func expandSkeleton(name, home string) string {
	if strings.HasSuffix(name, ".json") {
		return expandHome(name, home)
	}
	return name
}
