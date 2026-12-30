// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package sandbox

import (
	"context"
	"errors"
	"net"
	"net/http"
	"os"
	"os/exec"
	"slices"
	"testing"
)

// helperEnv makes the test binary, run as a helper, dial the address it
// names and exit 0 if it connected; it is how a test asks whether a
// confined process can reach the network.
const helperEnv = "DRAFT_SANDBOX_TEST_DIAL"

// Name asked for by go test.
func TestMain(m *testing.M) {
	if addr := os.Getenv(helperEnv); addr != "" {
		conn, err := net.Dial("tcp", addr)
		if err != nil {
			os.Exit(3)
		}
		_ = conn.Close()
		os.Exit(0)
	}
	os.Exit(m.Run())
}

// dialer is the test binary run as a helper that dials addr.
func dialer(addr string) *exec.Cmd {
	cmd := exec.Command(os.Args[0], "-test.run=^$")
	cmd.Env = append(os.Environ(), helperEnv+"="+addr)
	return cmd
}

func listen(t *testing.T) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ln.Close() })
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			_ = c.Close()
		}
	}()
	return ln.Addr().String()
}

func TestOnlineLeavesTheCommandAlone(t *testing.T) {
	cmd := exec.Command("true", "x")
	path, args := cmd.Path, slices.Clone(cmd.Args)
	Confine(context.Background(), cmd)
	if cmd.Path != path || !slices.Equal(cmd.Args, args) || cmd.SysProcAttr != nil {
		t.Errorf("an online Confine changed the command: %q %q", cmd.Path, cmd.Args)
	}
	if IsOffline(context.Background()) || !IsOffline(Offline(context.Background())) {
		t.Error("IsOffline does not follow Offline")
	}
}

// The unconfined run is the control: without it a helper that could not
// dial at all would make the confined run pass for the wrong reason.
func TestConfinedHelperCannotConnect(t *testing.T) {
	if err := Check(); errors.Is(err, ErrUnsupported) {
		t.Skip(err)
	}
	addr := listen(t)
	if err := dialer(addr).Run(); err != nil {
		t.Fatalf("unconfined helper could not dial %s: %v", addr, err)
	}
	cmd := dialer(addr)
	Confine(Offline(context.Background()), cmd)
	// Exit 3 is the helper's own "could not dial": anything else, a helper
	// that never started included, would pass for the wrong reason.
	err := cmd.Run()
	if exit, ok := errors.AsType[*exec.ExitError](err); !ok || exit.ExitCode() != 3 {
		t.Fatalf("confined helper: %v, want exit status 3 (could not dial %s)", err, addr)
	}
}

func TestTheSandboxWorksOrIsUnsupported(t *testing.T) {
	if err := Check(); err != nil && !errors.Is(err, ErrUnsupported) {
		t.Fatalf("Check() = %v", err)
	}
}

func TestCheckReportsAProbeThatCannotRun(t *testing.T) {
	t.Setenv("PATH", "")
	if err := Check(); err == nil {
		t.Fatal("Check passed with no probe to run")
	}
}

func TestNoNetworkRefusesEveryRequest(t *testing.T) {
	c := &http.Client{Transport: NoNetwork}
	_, err := c.Get("http://127.0.0.1:1/")
	if !errors.Is(err, ErrOffline) {
		t.Fatalf("err = %v, want ErrOffline", err)
	}
}
