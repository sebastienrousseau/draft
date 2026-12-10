// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sebastienrousseau/draft/internal/c2pa"
	"github.com/sebastienrousseau/draft/provenance"
)

// With a trust list, a credential must be on it; without one, a valid
// credential passes and its chain is described plainly: self-signed, and
// by whom.
func TestVerifyTrustListAndSelfSigned(t *testing.T) {
	origA, origV := c2paAvail, c2paVerify
	defer func() { c2paAvail, c2paVerify = origA, origV }()
	day, stem := writeSet(t, "# Title\n\nA grounded sentence about a result.", false)
	manifestPath := filepath.Join(day, "provenance", stem+"-c2pa.json")
	if err := os.WriteFile(strings.TrimSuffix(manifestPath, ".json")+".c2pa", []byte("cred"), 0o644); err != nil {
		t.Fatal(err)
	}
	final := filepath.Join(day, "final", stem+"-final.md")
	c2paAvail = func() bool { return true }
	var gotList string
	verdict := func(trusted bool) {
		c2paVerify = func(_ context.Context, _ string, _ []byte, list string) (c2pa.Report, error) {
			gotList = list
			return c2pa.Report{SignatureValid: true, Trusted: trusted, State: "Valid", Root: "draft dev root", SelfSigned: true,
				Assertions: signedAssertions(t, manifestPath)}, nil
		}
	}
	for _, tc := range []struct {
		name    string
		list    string
		trusted bool
		code    int
		want    string
	}{
		{"no list", "", false, 0, `valid; self-signed: the chain ends at "draft dev root", which signed itself and is on no trust list`},
		{"on the list", "trust.pem", true, 0, `valid and trusted: the chain ends at "draft dev root", on the trust list`},
		{"not on the list", "trust.pem", false, 1, `NOT TRUSTED: the chain ends at "draft dev root", which is not on the trust list`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			verdict(tc.trusted)
			var out, errb strings.Builder
			if code := runVerify(final, verifyOptions{trustList: tc.list}, &out, &errb); code != tc.code || !strings.Contains(out.String(), tc.want) {
				t.Errorf("exit %d, want %d:\n%s", code, tc.code, out.String())
			}
			if gotList != tc.list {
				t.Errorf("trust list passed as %q", gotList)
			}
			out.Reset()
			runVerifyJSON(final, verifyOptions{trustList: tc.list}, &out, &errb)
			var rec provenance.VerificationRecord
			if err := json.Unmarshal([]byte(out.String()), &rec); err != nil {
				t.Fatal(err)
			}
			s := rec.Signature
			if rec.Verified != (tc.code == 0) || s.Root != "draft dev root" || !s.SelfSigned || s.TrustList != (tc.list != "") {
				t.Errorf("record: verified %v, %+v", rec.Verified, s)
			}
		})
	}
}

func TestTrustListFlag(t *testing.T) {
	var o options
	if err := newFlagSet(&o, &strings.Builder{}).Parse([]string{"--verify", "a.md", "--trust-list", "t.pem"}); err != nil || o.trustList != "t.pem" {
		t.Errorf("%v, trust list %q", err, o.trustList)
	}
}
