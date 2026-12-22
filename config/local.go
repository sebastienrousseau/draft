// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package config

import "strings"

// resolveLocal reads the settings for a model on this machine other than
// Ollama's own: the api:local server and the memory budget.
func (c *Config) resolveLocal() {
	c.LocalURL = localBase(env("DRAFT_LOCAL_URL", LocalURL))
	c.LocalModel = env("DRAFT_LOCAL_MODEL", "")
	c.MemoryBudget = env("DRAFT_MEMORY_BUDGET", "")
	c.MemoryProcess = env("DRAFT_MEMORY_PROCESS", "")
}

// localBase is a local server's OpenAI base URL ending /v1, given with or
// without it: oMLX is documented as http://127.0.0.1:8000, mlx_lm.server
// and llama-server as their /v1 root.
func localBase(raw string) string {
	base := strings.TrimRight(strings.TrimSpace(raw), "/")
	if !strings.HasSuffix(base, "/v1") {
		base += "/v1"
	}
	return base
}

// IsLoopbackURL reports whether addr is a URL on this machine's loopback.
func IsLoopbackURL(addr string) bool { return loopbackURL(addr) }
