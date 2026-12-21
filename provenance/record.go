// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package provenance

// RecordKind identifies the verification-record schema and version. It is a
// stable contract: anything that consumes a record — CI, another tool, a hosted
// verifier — keys on it, so it changes only when the schema does.
const RecordKind = "draft.verification-record/v1"

// VerificationRecord is the portable, machine-readable outcome of checking an
// article against the provenance beside it — the same thing `draft --verify`
// reports for a human, in a form a program can consume and store.
//
// It is deliberately self-contained and transport-agnostic: it names what was
// checked (digests, grounding, sources, signature) and the verdict, without
// reference to where the files live. That is what lets verification happen
// anywhere — a receipt travels with the artifact, and re-verifying it needs
// only the record and (for the digests) the article. The type lives in this
// importable package so a separate verifier can depend on the schema without
// pulling in the CLI.
type VerificationRecord struct {
	Kind      string         `json:"kind"`
	Verified  bool           `json:"verified"`
	Generator Generator      `json:"generator"`
	Article   ArticleState   `json:"article"`
	Grounding GroundingState `json:"grounding"`
	Ledger    *DigestState   `json:"ledger,omitempty"`
	Sources   []SourceState  `json:"sources,omitempty"`
	// CorrectionLog is required evidence when a manifest records one.
	CorrectionLog *SourceState    `json:"correction_log,omitempty"`
	Signature     *SignatureState `json:"signature,omitempty"`
	Problems      []string        `json:"problems,omitempty"`
	// Disclosure and Review were added within v1: a consumer that does not
	// know them still reads every field it did.
	Disclosure DisclosureState `json:"disclosure"`
	Review     *ReviewState    `json:"review,omitempty"`
	// Derivations is present when the manifest records any. Added within v1.
	Derivations *DerivationState `json:"derivations,omitempty"`
	// Rendition is present when the file checked was a rendition (HTML,
	// DOCX or PDF) rather than the Markdown. Added within v1.
	Rendition *RenditionState `json:"rendition,omitempty"`
	// Error says why the set could not be read at all, in which case
	// Verified is false and nothing else was checked. Added within v1.
	Error string `json:"error,omitempty"`
	// MissingRoles are the roles --require-reviews named that no review of
	// this text was made in; any fails the record. Added within v1.
	MissingRoles []string `json:"missing_roles,omitempty"`
}

// RequireRoles records the required roles report has no review in, and
// fails the record when there are any.
func (rec *VerificationRecord) RequireRoles(r CheckReport, roles []string) {
	rec.MissingRoles = r.MissingRoles(roles)
	if len(rec.MissingRoles) > 0 {
		rec.Verified = false
	}
}

// DisclosureState is how the manifest says the article was made, the
// machine-readable marking the EU AI Act's Art. 50(2) asks for.
type DisclosureState struct {
	AIGenerated       bool   `json:"ai_generated"`
	DigitalSourceType string `json:"digital_source_type,omitempty"`
	// HumanOversightLevel is the C2PA AI disclosure's declared human
	// involvement: prompt_guided, or human_validated once a review is attested.
	HumanOversightLevel string `json:"human_oversight_level,omitempty"`
}

// RenditionState is how a rendition held up against the manifest's record
// of it: whether the manifest names it, and whether its digest matches.
type RenditionState struct {
	Path     string `json:"path"`
	Format   string `json:"format,omitempty"`
	Recorded bool   `json:"recorded"`
	Matches  bool   `json:"matches"`
}

// DerivationState is how the numbers the article computed from data held up
// when recomputed: how many, whether their values were checked against the
// kept ledger, and each that failed.
type DerivationState struct {
	Recomputed    int      `json:"recomputed"`
	ValuesChecked bool     `json:"values_checked"`
	Problems      []string `json:"problems,omitempty"`
}

// ReviewState is the recorded human review and whether it covers this text.
type ReviewState struct {
	Reviewer string `json:"reviewer"`
	When     string `json:"when"`
	SHA256   string `json:"sha256"`
	Edited   bool   `json:"edited"`
	Matches  bool   `json:"matches"`
	// Role and Earlier (other roles' reviews of the same text) were added
	// within v1.
	Role    string        `json:"role,omitempty"`
	Earlier []ReviewState `json:"earlier,omitempty"`
	// Accepted counts the sentences the reviewer accepted one by one, with
	// draft review --html; added within v1.
	Accepted int `json:"accepted,omitempty"`
}

// ArticleState is the body digest and whether it still matches the manifest.
type ArticleState struct {
	SHA256  string `json:"sha256"`
	Matches bool   `json:"matches"`
}

// GroundingState is the grounding summary the manifest recorded.
type GroundingState struct {
	Claims                    int `json:"claims"`
	Sentences                 int `json:"sentences"`
	Attributed                int `json:"attributed"`
	UngroundedNumberSentences int `json:"ungrounded_number_sentences"`
}

// DigestState is the outcome of a digest check that is only made when the file
// is present (the ledger).
type DigestState struct {
	Checked bool `json:"checked"`
	Matches bool `json:"matches"`
}

// SourceState is one source's identity and whether it was found and unchanged.
type SourceState struct {
	Path    string `json:"path"`
	Found   bool   `json:"found"`
	Matches bool   `json:"matches"`
}

// SignatureState is the outcome of validating a detached C2PA credential. It is
// a plain value so this package needs no dependency on the signing tool: the
// caller fills it from whatever verified the credential. Present is false when
// no credential accompanied the set.
type SignatureState struct {
	Present bool `json:"present"`
	// Checked is false when a credential was present but could not be validated
	// here (for example c2patool is not installed). An unchecked credential does
	// not fail the record — a verifier that can check it would — but it is
	// reported so nothing is silently ignored.
	Checked bool   `json:"checked"`
	Valid   bool   `json:"valid"`
	Trusted bool   `json:"trusted"`
	State   string `json:"state,omitempty"`
	// Uncovered says why the credential's data hash leaves part of the
	// article unsigned. Such a credential is invalid even when c2patool calls
	// it valid. Added within v1.
	Uncovered string `json:"uncovered,omitempty"`
	// Unbound says why the credential does not vouch for the manifest beside
	// the article: one of draft's assertions differs from, or is missing
	// from, the copy the credential signed. Such a credential is invalid,
	// since the evidence it would vouch for may have been rewritten. Added
	// within v1.
	Unbound string `json:"unbound,omitempty"`
	// Expected is true when the manifest records that a signed credential
	// was issued for it. Such a set is checked as signed: a credential that
	// has gone missing fails it rather than leaving an unsigned set. Added
	// within v1.
	Expected bool `json:"expected,omitempty"`
	// Required is true when the caller asked for a signature
	// (--require-signature): then a missing credential, or one that could not
	// be checked here, fails the record. Added within v1.
	Required bool `json:"required,omitempty"`
	// Root is the common name of the certificate the signing chain ends
	// at, and SelfSigned is true when it signed itself: anyone can make
	// such a root, so only a trust list vouches for it. Added within v1.
	Root       string `json:"root,omitempty"`
	SelfSigned bool   `json:"self_signed,omitempty"`
	// TrustList is true when a trust list was given (--trust-list): then a
	// credential that does not chain to one of its roots fails the record.
	// Added within v1.
	TrustList bool `json:"trust_list,omitempty"`
}

// Acceptable reports whether the credential state lets a set verify. A
// credential that was checked must be valid; one that could not be checked
// here does not fail the set unless a signature was required, since a
// verifier with c2patool still can check it.
func (s SignatureState) Acceptable() bool {
	if !s.Checked {
		return !s.Required
	}
	return s.Valid && (s.Trusted || !s.TrustList)
}

// NewVerificationRecord builds a record from a CheckReport and an optional
// signature outcome. The overall verdict is the report's own verdict AND, when
// a credential was checked, a valid signature — a valid-but-untrusted
// credential (a development certificate) does not fail the record, matching
// `draft --verify`.
func NewVerificationRecord(r CheckReport, sig *SignatureState) VerificationRecord {
	rec := VerificationRecord{
		Kind:      RecordKind,
		Generator: r.Generator,
		Article:   ArticleState{SHA256: r.BodySHA256, Matches: r.DigestMatches},
		Grounding: GroundingState{
			Claims:                    len(r.Grounding.Claims),
			Sentences:                 r.Grounding.Sentences,
			Attributed:                r.Grounding.Attributed,
			UngroundedNumberSentences: r.Grounding.SentencesWithUngroundedNumbers,
		},
		Problems:   r.Problems,
		Disclosure: DisclosureState{AIGenerated: AIGenerated(r.SourceType), DigitalSourceType: r.SourceType, HumanOversightLevel: r.Oversight},
	}
	if rv := r.Review; rv != nil {
		rec.Review = reviewState(*rv, r.BodySHA256)
	}
	if r.LedgerChecked {
		rec.Ledger = &DigestState{Checked: true, Matches: r.LedgerMatches}
	}
	for _, s := range r.Sources {
		rec.Sources = append(rec.Sources, SourceState(s))
	}
	if log := r.CorrectionLog; log != nil {
		state := SourceState(*log)
		rec.CorrectionLog = &state
	}
	if r.Derivations > 0 {
		rec.Derivations = &DerivationState{Recomputed: r.Derivations, ValuesChecked: r.DerivationValuesChecked, Problems: r.DerivationProblems}
	}
	if rd := r.Rendition; rd != nil {
		rec.Rendition = &RenditionState{Path: rd.Path, Format: rd.Format, Recorded: rd.Recorded, Matches: rd.Matches}
	}
	rec.Signature = sig
	// A signature fails the verdict when it was checked and found invalid, or
	// is missing or unchecked where one was expected or required; see
	// SignatureState.Acceptable. This matches `draft --verify`.
	rec.Verified = r.OK() && (sig == nil || sig.Acceptable())
	return rec
}

// reviewState is rv as the record reports it, with whether it covers the
// text whose digest is body.
func reviewState(rv Review, body string) *ReviewState {
	st := &ReviewState{Reviewer: rv.Reviewer, When: rv.When, SHA256: rv.ArticleSHA256, Edited: rv.Edited, Matches: rv.covers(body), Role: rv.Role, Accepted: len(rv.Accepted)}
	for _, e := range rv.Earlier {
		st.Earlier = append(st.Earlier, *reviewState(e, body))
	}
	return st
}
