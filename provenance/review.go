// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package provenance

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"
)

// A person who reviews an article and takes editorial responsibility for it
// is what the EU AI Act's Art. 50(4) exemption for AI-generated text turns
// on, and a reviewer usually edits. The review assertion records who
// reviewed, when, and the digest of exactly the text they approved, so
// --verify can tell "edited and then reviewed" from "edited since".

// ReviewLabel is the assertion label a human review sits under.
const ReviewLabel = "com.draftlib.review"

// Review is the data of the com.draftlib.review assertion.
type Review struct {
	Schema   int    `json:"schema"`
	Reviewer string `json:"reviewer"`
	When     string `json:"when"`
	// ArticleSHA256 is the digest of the text the reviewer approved, which
	// may differ from the grounding assertion's article_sha256.
	ArticleSHA256 string `json:"article_sha256"`
	// Edited records that the approved text is not the text draft wrote, so
	// the grounding figures describe draft's version, not this one.
	Edited bool `json:"edited"`
	// Role is what the reviewer answered for (editor, legal), empty when
	// none was given. Earlier holds the reviews other roles made of the
	// same text before this one: every review stays in the one assertion,
	// so the signature check compares them all.
	Role    string   `json:"role,omitempty"`
	Earlier []Review `json:"earlier,omitempty"`
	// Accepted lists the sentences the reviewer accepted one by one, by
	// index, when the review applied a decisions file; empty otherwise.
	Accepted []int `json:"accepted,omitempty"`
}

// Attestation is who reviews a text, in what role and when, and which of its
// sentences they accepted one by one.
type Attestation struct {
	Reviewer string
	Role     string
	When     time.Time
	Accepted []int
}

// rolePattern is a role: a lower-case word, hyphens allowed inside, so
// roles compare exactly and list cleanly after --require-reviews.
var rolePattern = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]{0,30}[a-z0-9])?$`)

// ValidRole reports whether role can name a reviewer's role.
func ValidRole(role string) error {
	if !rolePattern.MatchString(role) {
		return fmt.Errorf("role %q must be a lower-case word of at most 32 letters, digits and inner hyphens", role)
	}
	return nil
}

// Attest is AttestAs with no role.
func Attest(manifest []byte, body, reviewer string, when time.Time) ([]byte, Review, error) {
	return AttestAs(manifest, body, reviewer, "", when)
}

// AttestAs returns manifest with a review of body by reviewer, in role, at
// when, and the review itself. A review answers for the text as it now
// stands, and only one text stands: an earlier review in the same role, or
// of another text, is dropped, and those by other roles of this text are
// kept in Earlier. The rest of the manifest is carried over unchanged.
func AttestAs(manifest []byte, body, reviewer, role string, when time.Time) ([]byte, Review, error) {
	return AttestWith(manifest, body, Attestation{Reviewer: reviewer, Role: role, When: when})
}

// AttestWith is AttestAs for the review a, which may carry the sentences
// accepted one by one.
func AttestWith(manifest []byte, body string, a Attestation) ([]byte, Review, error) {
	reviewer, role, when := strings.TrimSpace(a.Reviewer), a.Role, a.When
	if reviewer == "" {
		return nil, Review{}, errors.New("a review needs a reviewer")
	}
	if role != "" {
		if err := ValidRole(role); err != nil {
			return nil, Review{}, err
		}
	}
	g, _, err := ParseManifest(manifest)
	if err != nil {
		return nil, Review{}, err
	}
	// ParseManifest has decoded manifest as a JSON object, and any object
	// decodes into a map of raw values, so this cannot fail.
	var top map[string]json.RawMessage
	_ = json.Unmarshal(manifest, &top)
	var assertions []json.RawMessage
	if err := json.Unmarshal(top["assertions"], &assertions); err != nil {
		return nil, Review{}, fmt.Errorf("malformed assertions: %w", err)
	}
	sum := sha256.Sum256([]byte(body))
	rv := Review{
		Schema:        Schema,
		Reviewer:      reviewer,
		When:          when.UTC().Format(time.RFC3339),
		ArticleSHA256: hex.EncodeToString(sum[:]),
		Role:          role,
		Accepted:      a.Accepted,
	}
	rv.Edited = rv.ArticleSHA256 != g.ArticleSHA256
	rv.Earlier = standing(previousReview(assertions), rv)
	updated, err := withReview(assertions, rv, g.Model)
	if err != nil {
		return nil, Review{}, err
	}
	// Each entry is either one the manifest held, so valid JSON, or one entry
	// encoded, so Marshal has nothing it could fail on.
	top["assertions"], _ = json.Marshal(updated)
	out, err := json.MarshalIndent(top, "", "  ")
	return out, rv, err
}

// previousReview is the review assertion manifest already carries, if any.
// A malformed one is dropped with the rest of the old reviews: the new
// review replaces it.
func previousReview(assertions []json.RawMessage) *Review {
	for _, a := range assertions {
		if labelOf(a) != ReviewLabel {
			continue
		}
		var e struct {
			Data Review `json:"data"`
		}
		if json.Unmarshal(a, &e) == nil {
			return &e.Data
		}
	}
	return nil
}

// standing returns the reviews in prev, and those it kept, that still stand
// beside rv: of the same text, by another role, the latest per role.
func standing(prev *Review, rv Review) []Review {
	if prev == nil {
		return nil
	}
	var out []Review
	seen := map[string]bool{rv.Role: true}
	for _, r := range append([]Review{*prev}, prev.Earlier...) {
		if r.Role == "" || seen[r.Role] || r.ArticleSHA256 != rv.ArticleSHA256 {
			continue
		}
		seen[r.Role] = true
		r.Earlier = nil
		out = append(out, r)
	}
	return out
}

// MissingRoles returns each of roles that no review of the text being
// checked was made in.
func (r CheckReport) MissingRoles(roles []string) []string {
	var missing []string
	for _, role := range roles {
		if !r.reviewedAs(role) {
			missing = append(missing, role)
		}
	}
	return missing
}

func (r CheckReport) reviewedAs(role string) bool {
	if r.Review == nil {
		return false
	}
	for _, rv := range append([]Review{*r.Review}, r.Review.Earlier...) {
		if rv.Role == role && rv.covers(r.BodySHA256) {
			return true
		}
	}
	return false
}

// covers reports whether rv approved the text with digest sum. No review
// covers anything.
func (rv *Review) covers(sum string) bool {
	return rv != nil && rv.ArticleSHA256 == sum
}

// withReview replaces any earlier review with rv and raises the AI
// disclosure to human_validated where it stands, so the other assertions keep
// their bytes and their order.
func withReview(assertions []json.RawMessage, rv Review, model string) ([]json.RawMessage, error) {
	out := withoutLabel(assertions, ReviewLabel)
	if noModel(assertions) {
		return append(out, entry(ReviewLabel, rv)), nil
	}
	d, err := validated(assertions, model)
	if err != nil {
		return nil, err
	}
	disclosure := entry(AIDisclosureLabel, d)
	i := slices.IndexFunc(out, func(a json.RawMessage) bool { return labelOf(a) == AIDisclosureLabel })
	if i >= 0 {
		out[i] = disclosure
	} else {
		out = append(out, disclosure)
	}
	return append(out, entry(ReviewLabel, rv)), nil
}

// noModel reports a manifest that says no model made the article, so that a
// review has no AI disclosure to raise.
func noModel(assertions []json.RawMessage) bool {
	return slices.ContainsFunc(assertions, func(a json.RawMessage) bool {
		var actions struct {
			Data json.RawMessage `json:"data"`
		}
		return labelOf(a) == "c2pa.actions" && json.Unmarshal(a, &actions) == nil && RuleMade(createdSourceType(actions.Data))
	})
}

// entry encodes one assertion. Its data is a struct of strings, ints and
// bools, which encoding/json cannot fail on, so there is no error to return.
func entry(label string, data any) json.RawMessage {
	b, _ := json.Marshal(Assertion{Label: label, Data: data})
	return b
}

func labelOf(a json.RawMessage) string {
	var head struct {
		Label string `json:"label"`
	}
	_ = json.Unmarshal(a, &head)
	return head.Label
}

// withoutLabel drops every assertion under label, keeping the others as
// they were written.
func withoutLabel(assertions []json.RawMessage, label string) []json.RawMessage {
	kept := assertions[:0:0]
	for _, a := range assertions {
		if labelOf(a) != label {
			kept = append(kept, a)
		}
	}
	return kept
}
