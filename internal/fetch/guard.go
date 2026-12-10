// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package fetch

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"time"
)

// ErrPrivateAddress is a host that resolves only to addresses draft will
// not connect to: loopback, private, link-local and the like. A URL in a
// document someone sent must not be able to reach the user's router, a
// cloud metadata service or a port on their own machine.
var ErrPrivateAddress = errors.New("refusing a host that resolves only to private or local addresses")

// ErrNotHTTPS is an address, or a redirect, that is not HTTPS.
var ErrNotHTTPS = errors.New("only https addresses are fetched")

// maxRedirects bounds the redirects followed for one fetch.
const maxRedirects = 5

// sharedSpace is the carrier-grade NAT range (RFC 6598), which netip does
// not count as private but which is no more public than 10/8.
var sharedSpace = netip.MustParsePrefix("100.64.0.0/10")

// Public reports whether a is an address draft may fetch from: a global
// unicast address outside the private, shared and unique-local ranges.
func Public(a netip.Addr) bool {
	a = a.Unmap()
	return a.IsGlobalUnicast() && !a.IsPrivate() && !sharedSpace.Contains(a)
}

// Lookup resolves a host name to its addresses.
type Lookup func(ctx context.Context, host string) ([]netip.Addr, error)

// guard is what the transport consults before it dials.
type guard struct {
	allow  func(netip.Addr) bool
	lookup Lookup
	dialer net.Dialer
}

// dial resolves addr's host itself and connects only to an address allow
// accepts. Checking the address dialled, not the name, is what stops a
// name that resolves to a public address for the check and a private one
// for the connection.
func (g *guard) dial(ctx context.Context, network, addr string) (net.Conn, error) {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return nil, err
	}
	ips, err := g.lookup(ctx, host)
	if err != nil {
		return nil, err
	}
	for _, ip := range ips {
		if g.allow(ip) {
			return g.dialer.DialContext(ctx, network, net.JoinHostPort(ip.Unmap().String(), port))
		}
	}
	return nil, fmt.Errorf("%s: %w", host, ErrPrivateAddress)
}

// systemLookup resolves through the system resolver.
func systemLookup(ctx context.Context, host string) ([]netip.Addr, error) {
	return net.DefaultResolver.LookupNetIP(ctx, "ip", host)
}

// newHTTPClient is a client that dials only what allow accepts, never
// through a proxy (a proxy would make the address check meaningless),
// follows at most maxRedirects redirects and only to https, and gives up
// on a request after timeout.
func newHTTPClient(allow func(netip.Addr) bool, lookup Lookup, timeout time.Duration) *http.Client {
	g := &guard{allow: allow, lookup: lookup, dialer: net.Dialer{Timeout: 30 * time.Second}}
	return &http.Client{
		Timeout: timeout,
		Transport: &http.Transport{
			Proxy:               nil,
			DialContext:         g.dial,
			TLSHandshakeTimeout: 30 * time.Second,
			ForceAttemptHTTP2:   true,
		},
		CheckRedirect: checkRedirect,
	}
}

// Guarded is the client for an address draft was handed by someone else:
// a source on the command line, or a cited work's full text that a
// bibliographic record names. It reaches public addresses over https only.
func Guarded() *http.Client {
	return newHTTPClient(Public, systemLookup, RequestTimeout)
}

func checkRedirect(req *http.Request, via []*http.Request) error {
	if len(via) >= maxRedirects {
		return fmt.Errorf("stopped after %d redirects", maxRedirects)
	}
	if req.URL.Scheme != "https" {
		return fmt.Errorf("redirect to %s: %w", req.URL.Redacted(), ErrNotHTTPS)
	}
	return nil
}
