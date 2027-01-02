// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sebastienrousseau/draft/config"
)

func TestEveryCommandsHelpSaysHowToCallIt(t *testing.T) {
	for _, command := range []string{"check", "disclose", "factcheck", "queue add", "queue list", "queue run", "reschedule", "review", "run", "serve"} {
		var out, errs bytes.Buffer
		if code := run(append(strings.Fields(command), "-h"), &out, &errs); code != 0 {
			t.Errorf("draft %s -h = %d", command, code)
		}
		if first, _, _ := strings.Cut(errs.String(), "\n"); !strings.HasPrefix(first, "usage: draft "+command) {
			t.Errorf("draft %s -h opens with %q", command, first)
		}
	}
}

// A run asks the server and not the PATH, so a server that answers is a
// backend: the Ollama app, a container and OLLAMA_HOST need no command.
func TestAnOllamaThatAnswersIsReadyWithoutItsCommand(t *testing.T) {
	p := defaultProbes()
	p.lookPath = func(string) (string, error) { return "", errors.New("not found") }
	p.providerOK = func(string) bool { return false }
	p.ollamaUp = func(string) bool { return true }
	p.ollamaModels = func(string) ([]string, error) { return nil, errors.New("not listed") }
	var rows []string
	ready := doctorBackends(config.Config{OllamaHost: "http://h"}, p, func(status, label, detail string) { rows = append(rows, status+" "+label+" "+detail) })
	if !ready || !strings.Contains(strings.Join(rows, "\n"), "ok ollama responding at http://h") {
		t.Errorf("ready = %v, rows %q", ready, rows)
	}
}

// cron on macOS looks in /usr/bin and /bin only, and sysctl is elsewhere.
func TestAToolOutsideThePathIsFoundWhereTheSystemKeepsIt(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	if got := systemTool("no-such-tool"); got != "no-such-tool" {
		t.Errorf("systemTool = %q", got)
	}
	if _, err := os.Stat("/usr/sbin/sysctl"); err != nil {
		t.Skip("this system keeps no sysctl in /usr/sbin")
	}
	if got := systemTool("sysctl"); got != "/usr/sbin/sysctl" {
		t.Errorf("sysctl off the PATH = %q", got)
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "sysctl"), []byte("#!/bin/sh\n"), 0o700); err != nil { //nolint:gosec // a test's own tool
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)
	if got := systemTool("sysctl"); got != "sysctl" {
		t.Errorf("sysctl on the PATH = %q", got)
	}
}
