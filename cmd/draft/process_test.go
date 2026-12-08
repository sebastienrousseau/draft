// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

// captureFile swaps *target for a pipe while f runs and returns what was
// written to it: main and the default fetch log write to the process's own
// streams, not to a writer a test can pass in.
func captureFile(t *testing.T, target **os.File, f func()) string {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	orig := *target
	*target = w
	defer func() { *target = orig }()
	f()
	_ = w.Close()
	b, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// main hands os.Args to run and exits with its code. go test makes a test's
// os.Exit(0) panic rather than end the process, which is what lets the
// exit be observed here.
func TestMainExitsWithRunsCode(t *testing.T) {
	if f := flag.Lookup("test.paniconexit0"); f == nil || f.Value.String() != "true" {
		t.Skip("os.Exit(0) would end the test binary: run under go test")
	}
	origArgs := os.Args
	t.Cleanup(func() { os.Args = origArgs })
	os.Args = []string{"draft", "--version"}
	var exited any
	out := captureFile(t, &os.Stdout, func() {
		defer func() { exited = recover() }()
		main()
	})
	if !strings.Contains(fmt.Sprint(exited), "os.Exit(0)") || !strings.Contains(out, version) {
		t.Errorf("exit %v, stdout %q", exited, out)
	}
}

// quitModel ends its program as soon as it starts.
type quitModel struct{}

func (quitModel) Init() tea.Cmd                         { return tea.Quit }
func (m quitModel) Update(tea.Msg) (tea.Model, tea.Cmd) { return m, nil }
func (quitModel) View() tea.View                        { return tea.NewView("") }

func TestRunTeaProgramRunsTheModel(t *testing.T) {
	m, err := runTeaProgram(quitModel{}, tea.WithInput(nil), tea.WithOutput(io.Discard), tea.WithoutSignalHandler())
	if _, ok := m.(quitModel); !ok || err != nil {
		t.Errorf("runTeaProgram = %#v, %v", m, err)
	}
}

// A download is reported on stderr, so a run that reached the network says
// so even when its output is piped elsewhere.
func TestFetchLogWritesToStderr(t *testing.T) {
	got := captureFile(t, &os.Stderr, func() { fetchLog("draft: fetched arXiv:2306.05685") })
	if got != "draft: fetched arXiv:2306.05685\n" {
		t.Errorf("stderr %q", got)
	}
}
