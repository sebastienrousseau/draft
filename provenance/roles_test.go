// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package provenance

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
)

// Reviews by different roles of the same text are all kept, in the one
// review assertion; a second review in the same role replaces the first.
func TestAttestKeepsOtherRolesOfTheSameText(t *testing.T) {
	m := testManifest(t, "text\n")
	out, _, err := AttestAs(m, "text\n", "Ada", "editor", reviewTime)
	if err != nil {
		t.Fatal(err)
	}
	out, _, _ = AttestAs(out, "text\n", "Bo", "legal", reviewTime)
	out, rv, _ := AttestAs(out, "text\n", "Cy", "editor", reviewTime)
	if n := strings.Count(string(out), ReviewLabel); n != 1 {
		t.Errorf("%d review assertions, want 1", n)
	}
	if rv.Reviewer != "Cy" || rv.Role != "editor" || len(rv.Earlier) != 1 || rv.Earlier[0].Reviewer != "Bo" {
		t.Errorf("review = %+v", rv)
	}
	r := CheckArticle("text\n", out, nil, nil)
	if !r.OK() || r.Review.Reviewer != "Cy" {
		t.Errorf("check = %+v", r)
	}
	if missing := r.MissingRoles([]string{"editor", "legal"}); len(missing) != 0 {
		t.Errorf("missing %v", missing)
	}
}

// A review of another text answers for nothing now, so a review of the
// edit does not carry it forward.
func TestAttestDropsReviewsOfAnotherText(t *testing.T) {
	m := testManifest(t, "text\n")
	out, _, _ := AttestAs(m, "text\n", "Bo", "legal", reviewTime)
	out, rv, _ := AttestAs(out, "edited\n", "Ada", "editor", reviewTime)
	if len(rv.Earlier) != 0 {
		t.Errorf("a review of the old text was kept: %+v", rv.Earlier)
	}
	r := CheckArticle("edited\n", out, nil, nil)
	if missing := r.MissingRoles([]string{"editor", "legal"}); !slices.Equal(missing, []string{"legal"}) {
		t.Errorf("missing %v, want [legal]", missing)
	}
}

// A role is required of the text being checked: a review of an earlier
// version, or one with no role, does not count.
func TestARoleCountsForThisTextOnly(t *testing.T) {
	m := testManifest(t, "text\n")
	if missing := CheckArticle("text\n", m, nil, nil).MissingRoles([]string{"editor"}); !slices.Equal(missing, []string{"editor"}) {
		t.Errorf("no review: missing %v", missing)
	}
	out, _, _ := Attest(m, "text\n", "Ada", reviewTime)
	if missing := CheckArticle("text\n", out, nil, nil).MissingRoles([]string{"editor"}); !slices.Equal(missing, []string{"editor"}) {
		t.Errorf("a review without a role: missing %v", missing)
	}
	out, _, _ = AttestAs(m, "text\n", "Ada", "editor", reviewTime)
	if missing := CheckArticle("changed\n", out, nil, nil).MissingRoles([]string{"editor"}); !slices.Equal(missing, []string{"editor"}) {
		t.Errorf("a review of another text: missing %v", missing)
	}
	if missing := CheckArticle("text\n", out, nil, nil).MissingRoles(nil); missing != nil {
		t.Errorf("nothing required: missing %v", missing)
	}
}

func TestRoleIsValidated(t *testing.T) {
	m := testManifest(t, "text\n")
	for _, role := range []string{"Editor", "legal team", "-x", strings.Repeat("a", 33)} {
		if _, _, err := AttestAs(m, "text\n", "Ada", role, reviewTime); err == nil {
			t.Errorf("role %q was accepted", role)
		}
	}
	if err := ValidRole("copy-editor"); err != nil {
		t.Error(err)
	}
}

// The record lists every review of the text and fails on a missing role.
func TestRecordRequireRoles(t *testing.T) {
	m := testManifest(t, "text\n")
	out, _, _ := AttestAs(m, "text\n", "Ada", "editor", reviewTime)
	out, _, _ = AttestAs(out, "text\n", "Bo", "legal", reviewTime)
	r := CheckArticle("text\n", out, nil, nil)
	rec := NewVerificationRecord(r, nil)
	if !rec.Verified || rec.Review.Role != "legal" || len(rec.Review.Earlier) != 1 || !rec.Review.Earlier[0].Matches {
		t.Fatalf("record: %+v", rec.Review)
	}
	rec.RequireRoles(r, []string{"editor", "legal"})
	if !rec.Verified || rec.MissingRoles != nil {
		t.Errorf("both present: %+v", rec)
	}
	rec.RequireRoles(r, []string{"editor", "security"})
	if rec.Verified || !slices.Equal(rec.MissingRoles, []string{"security"}) {
		t.Errorf("security missing: verified %v, missing %v", rec.Verified, rec.MissingRoles)
	}
}

// A review added beside a signed one, in any role, changes the one review
// assertion, so the credential no longer vouches for the manifest.
func TestAddedRoleReviewIsUnbound(t *testing.T) {
	m := testManifest(t, "text\n")
	signedManifest, _, _ := AttestAs(m, "text\n", "Ada", "editor", reviewTime)
	signed := map[string]json.RawMessage{}
	var mf struct {
		Assertions []struct {
			Label string          `json:"label"`
			Data  json.RawMessage `json:"data"`
		} `json:"assertions"`
	}
	if err := json.Unmarshal(signedManifest, &mf); err != nil {
		t.Fatal(err)
	}
	for _, a := range mf.Assertions {
		signed[a.Label] = a.Data
	}
	if why := Unbound(signedManifest, signed); why != "" {
		t.Fatalf("the signed manifest itself: %s", why)
	}
	added, _, _ := AttestAs(signedManifest, "text\n", "Mallory", "legal", reviewTime)
	if why := Unbound(added, signed); !strings.Contains(why, ReviewLabel) {
		t.Errorf("an added legal review was not caught: %q", why)
	}
}
