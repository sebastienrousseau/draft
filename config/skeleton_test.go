// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSkeletonComesFromTheFlagTheEnvironmentOrTheUsersFolder(t *testing.T) {
	t.Setenv("DRAFT_NO_CONFIG", "1")
	xdg := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", xdg)
	t.Setenv("DRAFT_SKELETON", "")
	if c := Load(Flags{}); c.Skeleton.Name != "article" || c.SkeletonErr != nil {
		t.Errorf("default %q %v", c.Skeleton.Name, c.SkeletonErr)
	}
	if c := Load(Flags{Skeleton: "related-work"}); c.Skeleton.Name != "related-work" {
		t.Errorf("flag %q", c.Skeleton.Name)
	}
	t.Setenv("DRAFT_SKELETON", "brief")
	if c := Load(Flags{}); c.Skeleton.Name != "brief" {
		t.Errorf("environment %q", c.Skeleton.Name)
	}
	dir := filepath.Join(xdg, "draft", "skeletons")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	own := `{"name":"brief","description":"mine","format":"f","template":"# T","task":"t","post_lead":false,"executive_summary":false,"min_sections":1}`
	if err := os.WriteFile(filepath.Join(dir, "brief.json"), []byte(own), 0o600); err != nil {
		t.Fatal(err)
	}
	if c := Load(Flags{}); c.Skeleton.Description != "mine" {
		t.Errorf("the user's brief did not replace the built-in: %q", c.Skeleton.Description)
	}
	if c := Load(Flags{Skeleton: "relatd-work"}); c.SkeletonErr == nil {
		t.Error("a misspelt skeleton loaded")
	}
	if got := expandSkeleton("~/x.json", "/home/u"); got != filepath.Join("/home/u", "x.json") {
		t.Errorf("expandSkeleton = %q", got)
	}
	if expandSkeleton("brief", "/home/u") != "brief" {
		t.Error("a name was expanded")
	}
}
