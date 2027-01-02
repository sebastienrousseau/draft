// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/sebastienrousseau/draft/frontmatter"
	"github.com/sebastienrousseau/draft/internal/brand"
	"github.com/sebastienrousseau/draft/internal/c2pa"
	"github.com/sebastienrousseau/draft/pipeline"
	"github.com/sebastienrousseau/draft/provenance"
)

// Seams over the c2pa package so signature reporting is testable without the
// c2patool binary. Production points them at the real functions.
var (
	c2paAvail  = c2pa.Available
	c2paVerify = c2pa.Verify
)

// setSuffixes are the filename endings that identify one file of a draft set,
// longest first so "-frontmatter.yaml" is matched before a bare stem guess.
var setSuffixes = []string{"-body.md", "-final.md", "-final.html", "-final.docx", "-final.pdf", "-final.tex", "-frontmatter.yaml", "-c2pa.json", "-attribution.json"}

// locateSet resolves any one file of a day-folder set to the body Markdown and
// the C2PA manifest beside it. The layout is <day>/{source,yaml,final,provenance}/<stem>-<kind>,
// so the stem and day root are recovered from the given path and the siblings
// are addressed by convention.
func locateSet(path string) (bodyPath, manifestPath string, err error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", "", err
	}
	base := filepath.Base(abs)
	stem := ""
	for _, suf := range setSuffixes {
		if strings.HasSuffix(base, suf) {
			stem = strings.TrimSuffix(base, suf)
			break
		}
	}
	if stem == "" {
		return "", "", fmt.Errorf("%s is not a draft set file (expected one ending in %s)", base, strings.Join(setSuffixes, ", "))
	}
	// The kind directory (source/yaml/final/provenance) is the file's parent;
	// the day root is its grandparent.
	dayRoot := filepath.Dir(filepath.Dir(abs))
	bodyPath = filepath.Join(dayRoot, "source", stem+"-body.md")
	manifestPath = filepath.Join(dayRoot, "provenance", stem+"-c2pa.json")
	return bodyPath, manifestPath, nil
}

// loadSet resolves a set file, reads its body and manifest (and a ledger if one
// is still present), and runs the digest checks. A load failure is reported to
// stderr and ok is false. It is shared by the human and JSON verify paths so
// both check exactly the same thing.
func loadSet(path string) (report provenance.CheckReport, bodyPath, manifestPath string, err error) {
	bodyPath, manifestPath, err = locateSet(path)
	if err != nil {
		return
	}
	body, err := readBodyOrFinal(bodyPath, path)
	if err != nil {
		return
	}
	manifest, err := os.ReadFile(manifestPath)
	if err != nil {
		err = fmt.Errorf("no manifest for this article (%s); it was written before provenance existed, or the file was moved out of its set", filepath.Base(manifestPath))
		return
	}
	// The ledger is normally cleaned up after a successful run, so its digest
	// is checked only when a --keep-artifacts ledger is still beside the set.
	dayRoot := filepath.Dir(filepath.Dir(manifestPath))
	stem := strings.TrimSuffix(filepath.Base(manifestPath), "-c2pa.json")
	ledger := findLedger(dayRoot, stem, manifest)
	resolve, refused := sourceResolver(manifestPath)
	report = provenance.CheckArticle(body+"\n", manifest, ledger, resolve)
	if err = checkRendition(&report, path); err != nil {
		return
	}
	err = refused()
	return
}

// findLedger returns the kept ledger in dayRoot that belongs to the set named
// stem. The ledger whose SHA-256 matches the manifest's recorded ledger_sha256
// is selected. Failing that, only a ledger named for this set is returned, so a
// modified ledger is still reported as a mismatch while another paper's ledger
// in the same day folder (a failed job's leftover) is not checked at all.
func findLedger(dayRoot, stem string, manifest []byte) []byte {
	// A run since v0.0.53 binds the digest to its JSON ledger and writes a
	// text view beside it; an older run wrote only the text form. Look at
	// both, JSON first.
	var matches []string
	for _, suffix := range []string{pipeline.LedgerJSONSuffix, pipeline.LedgerSuffix} {
		found, _ := filepath.Glob(filepath.Join(dayRoot, "*"+suffix))
		matches = append(matches, found...)
	}
	if len(matches) == 0 {
		return nil
	}
	g, _, err := provenance.ParseManifest(manifest)
	if err != nil || g.LedgerSHA256 == "" {
		// Without a recorded digest the ledger is never compared, so which
		// candidate is returned cannot change the verdict.
		first, _ := os.ReadFile(matches[0])
		return first
	}
	var own []byte
	for _, m := range matches {
		b, err := os.ReadFile(m)
		if err != nil {
			continue
		}
		sum := sha256.Sum256(b)
		if hex.EncodeToString(sum[:]) == g.LedgerSHA256 {
			return b
		}
		if own == nil && ownsLedger(filepath.Base(m), stem, g) {
			own = b
		}
	}
	return own
}

// ownsLedger reports whether a ledger file name belongs to the set: the name
// the manifest records, or its text view. A manifest from before that was
// recorded falls back to the names a ledger could have had: named for the
// article, or after the job's sources under the date of the run.
func ownsLedger(name, stem string, g provenance.Grounding) bool {
	if g.Ledger != "" {
		return name == g.Ledger || name == strings.TrimSuffix(g.Ledger, pipeline.LedgerJSONSuffix)+pipeline.LedgerSuffix
	}
	if name == stem+pipeline.LedgerJSONSuffix || name == stem+pipeline.LedgerSuffix {
		return true
	}
	sources := g.Sources
	if len(sources) == 0 {
		return false
	}
	paths := make([]string, len(sources))
	for i, s := range sources {
		paths[i] = s.Path
	}
	return pipeline.IsLedgerFor(name, paths)
}

// runVerify checks an article against the provenance written beside it and
// prints a human report, returning 0 when the article still matches its
// manifest and 1 when it does not or a file is missing.
// verifyOptions are the --verify settings beyond the path.
type verifyOptions struct {
	// requireSignature fails a set that carries no valid, bound credential,
	// or one that could not be checked here.
	requireSignature bool
	// requireReviews are roles the text must have been reviewed in
	// (--require-reviews editor,legal).
	requireReviews []string
	// trustList is a PEM file of trusted roots; a credential must then
	// chain to one of them.
	trustList string
}

func runVerify(path string, opts verifyOptions, stdout, stderr io.Writer) int {
	stdout = brand.Writer(stdout)
	report, bodyPath, manifestPath, err := loadSet(path)
	if err != nil {
		fmt.Fprintln(stderr, "draft:", err)
		return 1
	}
	printVerifyReport(stdout, path, manifestPath, report)

	// A manifest that could not be read is already reported by
	// printVerifyReport; there is nothing further to check.
	if len(report.Problems) > 0 {
		return 1
	}

	// When a signed credential sits beside the set, validate its signature too,
	// binding it to the body file the manifest was computed over.
	sigOK := true
	if sig := signatureFor(bodyPath, manifestPath, report.Grounding.Signed, opts); sig != nil {
		sigOK = printSignatureReport(stdout, sig)
	}

	rolesOK := printRequiredRoles(stdout, report, opts.requireReviews)

	fmt.Fprintln(stdout)
	if report.OK() && sigOK && rolesOK {
		if !report.DigestMatches {
			fmt.Fprintln(stdout, "  "+brand.Help.Render("Verified as reviewed. "+reviewerName(*report.Review)+" took editorial responsibility for this text."))
			return 0
		}
		fmt.Fprintln(stdout, "  "+brand.Help.Render("Verified. The article matches the provenance written beside it."))
		return 0
	}
	reason := notVerifiedReason(report)
	if report.OK() && sigOK {
		reason = "A review this text needs is missing; see REQUIRED REVIEWS above."
	}
	fmt.Fprintln(stdout, "  "+brand.Accent.Render("Not verified.")+" "+reason)
	return 1
}

// runVerifyJSON checks a set and prints a portable verification record — the
// machine-readable form of --verify — to stdout, exiting 0 when the record's
// verdict is verified. It is the stable seam a program (CI, a hosted verifier)
// consumes: bring your own artifact, verify anywhere.
func runVerifyJSON(path string, opts verifyOptions, stdout, stderr io.Writer) int {
	report, bodyPath, manifestPath, err := loadSet(path)
	if err != nil {
		// A program reading the record must not have to tell "unverified"
		// from "no output": a set that cannot be loaded is a record too.
		fmt.Fprintln(stderr, "draft:", err)
		b, _ := json.MarshalIndent(provenance.VerificationRecord{Kind: provenance.RecordKind, Error: err.Error()}, "", "  ")
		fmt.Fprintln(stdout, string(b))
		return 1
	}
	var sig *provenance.SignatureState
	if len(report.Problems) == 0 {
		sig = signatureFor(bodyPath, manifestPath, report.Grounding.Signed, opts)
	}
	record := provenance.NewVerificationRecord(report, sig)
	record.RequireRoles(report, opts.requireReviews)
	// A record holds only strings, booleans, integers and slices of them,
	// none with a custom marshaller, so encoding it cannot fail.
	b, _ := json.MarshalIndent(record, "", "  ")
	fmt.Fprintln(stdout, string(b))
	if record.Verified {
		return 0
	}
	return 1
}

// readBodyOrFinal returns the article body. It prefers the body file the
// manifest was computed over; if the user pointed at a final document and the
// body file is gone, it strips the frontmatter from the final instead.
func readBodyOrFinal(bodyPath, givenPath string) (string, error) {
	if b, err := os.ReadFile(bodyPath); err == nil {
		return strings.TrimSpace(string(b)), nil
	}
	if strings.HasSuffix(givenPath, "-final.md") {
		b, err := os.ReadFile(givenPath)
		if err != nil {
			return "", err
		}
		_, body := frontmatter.Split(string(b))
		return strings.TrimSpace(body), nil
	}
	return "", fmt.Errorf("cannot read the article body at %s", bodyPath)
}

func printVerifyReport(w io.Writer, path, manifestPath string, r provenance.CheckReport) {
	head := func(s string) string { return brand.Title.Render(s) }
	dim := func(s string) string { return brand.Help.Render(s) }
	row := func(status, label, detail string) { fmt.Fprintf(w, "  %-3s %-20s %s\n", status, label, dim(detail)) }
	ok, bad, note := "ok", "!!", "--"

	fmt.Fprintf(w, "%s\n", head("PROVENANCE"))
	if len(r.Problems) > 0 {
		for _, p := range r.Problems {
			row(bad, "manifest", p)
		}
		fmt.Fprintln(w, "\n  "+brand.Accent.Render("Cannot verify.")+" The manifest could not be read.")
		return
	}
	row(ok, "made by", fmt.Sprintf("%s %s", firstNonEmpty(r.Generator.Name, "draft"), r.Generator.Version))
	if r.Grounding.Engine != "" {
		row(note, "written with", strings.TrimSpace(r.Grounding.Engine+" "+r.Grounding.Model))
	}
	printArticle(row, r)
	printRendition(row, r)
	if r.LedgerChecked {
		if r.LedgerMatches {
			row(ok, "claim ledger", "matches the verified claims")
		} else {
			row(bad, "claim ledger", "does not match the recorded digest")
		}
	}
	printReview(w, r)
	fmt.Fprintf(w, "\n%s\n", head("GROUNDING"))
	g := r.Grounding
	row(note, "claims", fmt.Sprintf("%d verified", len(g.Claims)))
	attributed := fmt.Sprintf("%d of %d sentences rest on a claim", g.Attributed, g.Sentences)
	if g.SentencesWithUngroundedNumbers > 0 {
		attributed += fmt.Sprintf("; %d carry a figure no claim contains", g.SentencesWithUngroundedNumbers)
	}
	row(note, "attribution", attributed)
	printDerivations(row, r)

	if len(r.Sources) > 0 {
		fmt.Fprintf(w, "\n%s\n", head("SOURCES"))
		printSources(row, r.Sources)
	}
}

// printSources says, for each source the article was drafted from, whether
// the file on this machine is still the one that was read.
func printSources(row func(status, label, detail string), sources []provenance.SourceCheck) {
	for _, s := range sources {
		switch {
		case !s.Found:
			row("--", filepath.Base(s.Path), "not on this machine (provenance still checks)")
		case s.Matches:
			row("ok", filepath.Base(s.Path), "unchanged since it was read")
		default:
			row("!!", filepath.Base(s.Path), "differs from the source that was read")
		}
	}
}

// printDerivations reports the numbers the article computed from data, each
// recomputed; nothing when it computed none.
func printDerivations(row func(status, label, detail string), r provenance.CheckReport) {
	if r.Derivations == 0 {
		return
	}
	for _, p := range r.DerivationProblems {
		row("!!", "derivation", p)
	}
	if len(r.DerivationProblems) > 0 {
		return
	}
	detail := fmt.Sprintf("%d recomputed and correct", r.Derivations)
	if r.DerivationValuesChecked {
		detail += "; their values match the claim ledger"
	} else {
		detail += " (no ledger kept to check their values)"
	}
	row("ok", "derivations", detail)
}

// notVerifiedReason names what failed, so a wrong derived number is not
// reported as an edited article.
func notVerifiedReason(r provenance.CheckReport) string {
	if len(r.DerivationProblems) > 0 {
		return "A number derived from data no longer holds; see the derivations above."
	}
	return "The article or a source no longer matches its manifest."
}

// printArticle prints how the article was made and whether it is still the
// text the provenance, or a review, accounts for.
func printArticle(row func(status, label, detail string), r provenance.CheckReport) {
	if provenance.AIGenerated(r.SourceType) {
		row("--", "AI-generated", "marked as made by a trained model (IPTC trainedAlgorithmicMedia)")
	}
	if provenance.RuleMade(r.SourceType) {
		row("--", "no model", "made by rules from text of the source (IPTC algorithmicMedia)")
	}
	if r.Oversight != "" {
		row("--", "human oversight", r.Oversight+" (C2PA AI disclosure)")
	}
	switch {
	case r.DigestMatches:
		row("ok", "article", "unchanged since it was written ("+shortHash(r.BodySHA256)+")")
	case r.ReviewMatches:
		row("ok", "article", "edited after it was written, then reviewed as it stands ("+shortHash(r.BodySHA256)+")")
	default:
		row("!!", "article", "does NOT match the manifest — it was edited after the provenance was written")
	}
}

// signatureFor validates a detached C2PA credential beside the set, if one is
// present, and returns its state. It returns nil when no credential
// accompanies the article and the manifest records none; a recorded
// credential that has gone is reported missing. When c2patool is not
// installed the credential is reported as present-but-unchecked rather than
// failed: the digest checks still stand, and a verifier that can check the
// signature still can.
func signatureFor(bodyPath, manifestPath string, expected bool, opts verifyOptions) *provenance.SignatureState {
	return signatureForContext(context.Background(), bodyPath, manifestPath, expected, opts)
}

func signatureForContext(ctx context.Context, bodyPath, manifestPath string, expected bool, opts verifyOptions) *provenance.SignatureState {
	required := opts.requireSignature
	sc, err := os.ReadFile(sidecarPath(manifestPath))
	if err != nil {
		if !expected && !required {
			return nil
		}
		// A credential the manifest records, or the caller requires, is not
		// there: checked, and not valid.
		return &provenance.SignatureState{Checked: true, State: "missing", Expected: expected, Required: required}
	}
	if !c2paAvail() {
		return &provenance.SignatureState{Present: true, State: "unchecked: c2patool not installed", Expected: expected, Required: required}
	}
	rep, err := c2paVerify(ctx, bodyPath, sc, opts.trustList)
	if err != nil {
		return &provenance.SignatureState{Present: true, Checked: true, State: "error: " + err.Error(), Expected: expected, Required: required}
	}
	st := &provenance.SignatureState{
		Present: true, Checked: true, Valid: rep.SignatureValid, Trusted: rep.Trusted, State: rep.State,
		Uncovered: rep.Uncovered, Expected: expected, Required: required,
		Root: rep.Root, SelfSigned: rep.SelfSigned, TrustList: opts.trustList != "",
	}
	// The signature covers the article bytes; the evidence about them is in
	// the unsigned manifest, so the credential must have signed that too.
	manifest, err := os.ReadFile(manifestPath)
	if err != nil {
		st.Unbound = "the manifest cannot be read"
	} else {
		st.Unbound = provenance.Unbound(manifest, rep.Assertions)
	}
	if st.Unbound != "" {
		st.Valid = false
	}
	return st
}

// printSignatureReport prints a SIGNATURE section for a credential's state and
// returns whether it is acceptable for the overall verdict. A valid-but-
// untrusted credential (a development certificate) is acceptable and reported
// as such; a present-but-unchecked credential is noted but not a failure; only
// a checked-and-invalid signature fails.
func printSignatureReport(w io.Writer, sig *provenance.SignatureState) bool {
	fmt.Fprintf(w, "\n%s\n", brand.Title.Render("SIGNATURE"))
	status, label, detail := signatureRow(sig)
	fmt.Fprintf(w, "  %-3s %-20s %s\n", status, label, brand.Help.Render(detail))
	return sig.Acceptable()
}

// signatureRow is the SIGNATURE line for a credential's state.
func signatureRow(sig *provenance.SignatureState) (status, label, detail string) {
	if status, label, detail, ok := credentialRow(sig); ok {
		return status, label, detail
	}
	switch {
	case sig.Uncovered != "":
		return "!!", "signature", "INVALID — " + sig.Uncovered
	case sig.Unbound != "":
		return "!!", "binding", "INVALID — the credential does not vouch for this manifest: " + sig.Unbound
	case !sig.Valid:
		return "!!", "signature", "INVALID — the credential does not match this article"
	case sig.Trusted:
		return "ok", "signature", "valid and trusted" + rootClause(sig, ", on the trust list")
	case sig.TrustList:
		return "!!", "trust", "NOT TRUSTED: " + strings.TrimPrefix(rootClause(sig, ", which is not on the trust list"), ": ")
	case sig.SelfSigned:
		return "--", "signature", "valid; self-signed" + rootClause(sig, ", which signed itself and is on no trust list")
	default:
		return "--", "signature", "valid; signing certificate not in a known trust list (e.g. a development certificate)"
	}
}

// rootClause names the root the signing chain ends at, followed by what is
// known of it.
func rootClause(sig *provenance.SignatureState, what string) string {
	if sig.Root == "" {
		return strings.TrimPrefix(what, ", ")
	}
	return fmt.Sprintf(": the chain ends at %q%s", sig.Root, what)
}

// credentialRow is the SIGNATURE line for a credential that is missing or
// was not checked, and ok is false for one that was.
func credentialRow(sig *provenance.SignatureState) (status, label, detail string, ok bool) {
	switch {
	case !sig.Present && sig.Expected:
		return "!!", "credential", "MISSING — the manifest records a signed credential, but none is beside the article", true
	case !sig.Present:
		return "!!", "credential", "none — --require-signature needs a valid signed credential", true
	case !sig.Checked && sig.Required:
		return "!!", "credential", "present but unchecked; --require-signature needs c2patool to verify it", true
	case !sig.Checked:
		return "--", "credential", "signed credential present; install c2patool to verify its signature", true
	}
	return "", "", "", false
}

func shortHash(h string) string {
	if len(h) > 12 {
		return h[:12]
	}
	return h
}

func firstNonEmpty(a, b string) string {
	if strings.TrimSpace(a) != "" {
		return a
	}
	return b
}
