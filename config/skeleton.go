// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package config

import (
	"errors"
	"path/filepath"
	"slices"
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
	if c.writes() == EngineRules && !flags.Review {
		return skeleton.Abstract
	}
	if c.Offline && !flags.Review {
		return skeleton.Digest
	}
	return skeleton.Default
}

// writes is the engine that writes the article.
func (c *Config) writes() string {
	if c.WriteEngine != "" {
		return c.WriteEngine
	}
	return c.Engine
}

// RulesError says why a run cannot use EngineRules, or is nil. Without a model
// a run quotes its source's abstract and writes nothing, so that engine and
// the abstract's shape go together, and it has no answer for a run that edits
// or has a model write.
func (c Config) RulesError() error {
	quotes, shaped := c.writes() == EngineRules, c.Skeleton.Name == skeleton.Abstract
	used := quotes || slices.Contains([]string{c.ExtractEngine, c.EditEngine}, EngineRules)
	if quotes && shaped || !used && !shaped {
		return nil
	}
	return errors.New("the rules engine has no model: it quotes a source's abstract and makes nothing else, so use --engine rules and leave --skeleton out, or choose another --engine and another shape")
}

// expandSkeleton expands "~" in a skeleton given as a path.
func expandSkeleton(name, home string) string {
	if strings.HasSuffix(name, ".json") {
		return expandHome(name, home)
	}
	return name
}
