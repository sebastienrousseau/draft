// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

// Package sandbox runs draft's helper processes with no network, so that
// --offline is enforced by the operating system rather than promised.
//
// draft talks to Ollama itself, over loopback, so no helper it starts (a
// document reader, sqlite3, c2patool) needs the network at all. Cutting
// them off means a helper that misbehaves, or a document crafted to make
// one misbehave, cannot send the source text anywhere. See ADR 0023.
package sandbox

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os/exec"
)

// ErrUnsupported is the reason --offline is refused on a platform with no
// sandbox draft can use: a flag that promised offline and did not enforce
// it would be worse than none.
var ErrUnsupported = errors.New("draft cannot confine a process on this platform")

// ErrOffline is what a request made in an offline run fails with.
var ErrOffline = errors.New("offline: draft sends nothing over the network")

type offlineKey struct{}

// Offline is ctx marked so that Confine cuts every helper started under it
// off the network.
func Offline(ctx context.Context) context.Context {
	return context.WithValue(ctx, offlineKey{}, true)
}

// IsOffline reports whether ctx was marked by Offline.
func IsOffline(ctx context.Context) bool {
	v, _ := ctx.Value(offlineKey{}).(bool)
	return v
}

// Confine prepares cmd, which must not have started, to run with no
// network when ctx is offline, and leaves it alone otherwise. Where it
// cannot, cmd fails to start with ErrUnsupported: a helper is never run
// unconfined in an offline run.
func Confine(ctx context.Context, cmd *exec.Cmd) {
	if IsOffline(ctx) {
		confine(cmd)
	}
}

// Command is exec.CommandContext for a helper process, confined when ctx
// is offline. Every helper draft starts is built here, so none can be
// missed; TestEveryHelperIsBuiltByCommand holds the rest of the module to
// that.
func Command(ctx context.Context, name string, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, name, args...)
	Confine(ctx, cmd)
	return cmd
}

// Check reports whether this machine can confine a helper, by confining
// one and running it: nil means --offline will be enforced. It is a run,
// not a guess from the platform, because Linux distributions can switch
// off the namespaces Confine relies on.
func Check() error {
	cmd := exec.Command("true")
	confine(cmd)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("%s: %w", Mechanism, err)
	}
	return nil
}

// NoNetwork is a transport that refuses every request, for the HTTP
// clients an offline run must never use.
var NoNetwork http.RoundTripper = noNetwork{}

type noNetwork struct{}

// RoundTrip fails every request with ErrOffline, before it is sent.
func (noNetwork) RoundTrip(*http.Request) (*http.Response, error) {
	return nil, ErrOffline
}
