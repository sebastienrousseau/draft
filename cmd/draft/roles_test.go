// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"encoding/json"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/sebastienrousseau/draft/provenance"
)

// --require-reviews fails a set until the text is reviewed in every role
// named, in the human report and the verification record alike.
func TestVerifyFailsWithoutRequiredRole(t *testing.T) {
	hermeticAttest(t)
	day, stem := writeSet(t, "# Title\n\nA sentence.", false)
	final := filepath.Join(day, "final", stem+"-final.md")
	require := []string{"--verify", final, "--require-reviews", "editor,legal"}

	if code, _, errs := runCLI(t, "--attest", final, "--reviewed-by", "Ada", "--role", "editor"); code != 0 {
		t.Fatalf("attest: exit %d: %s", code, errs)
	}
	code, out, _ := runCLI(t, require...)
	if code != 1 || !strings.Contains(out, `no review in the role "legal"`) || !strings.Contains(out, "Ada (editor)") {
		t.Errorf("legal missing: exit %d\n%s", code, out)
	}
	rec := recordFor(t, append(require, "--json")...)
	if rec.Verified || !slices.Equal(rec.MissingRoles, []string{"legal"}) || rec.Review.Role != "editor" {
		t.Errorf("record: %+v", rec)
	}

	if code, _, errs := runCLI(t, "--attest", final, "--reviewed-by", "Bo", "--role", "legal"); code != 0 {
		t.Fatalf("attest: exit %d: %s", code, errs)
	}
	if code, out, _ := runCLI(t, require...); code != 0 || !strings.Contains(out, "Ada (editor)") || !strings.Contains(out, "Bo (legal)") {
		t.Errorf("both roles: exit %d\n%s", code, out)
	}
	rec = recordFor(t, append(require, "--json")...)
	if !rec.Verified || rec.MissingRoles != nil || len(rec.Review.Earlier) != 1 || rec.Review.Earlier[0].Role != "editor" {
		t.Errorf("record: %+v", rec)
	}
}

func recordFor(t *testing.T, args ...string) provenance.VerificationRecord {
	t.Helper()
	_, out, _ := runCLI(t, args...)
	var rec provenance.VerificationRecord
	if err := json.Unmarshal([]byte(out), &rec); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	return rec
}

func TestRoleFlagsAreValidated(t *testing.T) {
	hermeticAttest(t)
	day, stem := writeSet(t, "# Title\n\nA sentence.", false)
	final := filepath.Join(day, "final", stem+"-final.md")
	for _, args := range [][]string{
		{"--verify", final, "--require-reviews", "editor,Legal"},
		{"--verify", final, "--require-reviews", ","},
		{"--attest", final, "--reviewed-by", "Ada", "--role", "Chief Editor"},
	} {
		if code, _, errs := runCLI(t, args...); code != 2 || !strings.Contains(errs, "role") {
			t.Errorf("%v: exit %d, %s", args, code, errs)
		}
	}
}

// The options --verify runs with carry every --verify flag.
func TestVerifyOptsCarryEveryFlag(t *testing.T) {
	opts, err := verifyOpts(options{requireSignature: true, requireReviews: "editor, legal", trustList: "t.pem"})
	if err != nil || !opts.requireSignature || !slices.Equal(opts.requireReviews, []string{"editor", "legal"}) || opts.trustList != "t.pem" {
		t.Errorf("%+v, %v", opts, err)
	}
}
