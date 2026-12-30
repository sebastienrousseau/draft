// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package config

import (
	"log"
	"os"
	"testing"
)

// TestMain hides the config file of whoever runs the tests: one that sets an
// output folder or a house style would change the defaults under test.
//
// Name asked for by go test.
func TestMain(m *testing.M) { os.Exit(isolated(m)) }

func isolated(m *testing.M) int {
	dir, err := os.MkdirTemp("", "draft-config-")
	if err != nil {
		log.Fatal(err)
	}
	defer func() { _ = os.RemoveAll(dir) }()
	if err := os.Setenv("XDG_CONFIG_HOME", dir); err != nil {
		log.Fatal(err)
	}
	return m.Run()
}
