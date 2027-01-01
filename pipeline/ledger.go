// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/sebastienrousseau/draft/claims"
	"github.com/sebastienrousseau/draft/internal/atomicfile"
)

// saveLedger writes the ledger the article is about to be written from and
// records its digest for provenance. The ledger is the canonical JSON of
// claims.RenderLedgerJSON, and the digest is of those bytes, so it names the
// claims rather than one encoder's layout of them. A text view of the same
// records is written beside it for a person fact-checking the draft; the
// view is not what the manifest binds. A resumed run writes one too: the
// records it kept may be fewer than the file it read held, and the manifest's
// ledger_sha256 must name the ledger that was used, not the one it came from.
//
// The write goes through a rename, so a concurrent --resume reading the same
// folder sees a whole ledger or none, never a truncated one. The ledger
// quotes the user's documents verbatim and is scratch rather than a
// publication, so it is readable by the user alone.
//
// Report what actually happened. Logging "claims saved" unconditionally
// after a discarded write tells the user a fact-checking artefact exists
// when it may not.
func (r *Runner) saveLedger(path string, records []claims.Record, dropped int) {
	// RenderLedgerJSON cannot fail here: a ledger holds only strings, ints
	// and bools, which always encode, and its canonical form fails only on a
	// number outside float64's range, which no int reaches.
	data, _ := claims.RenderLedgerJSON(claims.Ledger{Sources: r.ledgerSources(), Claims: records, Dropped: dropped, References: r.ledgerReferences()})
	r.ledgerDigest = sha256Hex(string(data))
	r.ledgerPath = path
	if err := atomicfile.Write(path, data, 0o600); err != nil {
		r.ledgerPath = ""
		r.warn(fmt.Sprintf("could not save the claim ledger: %v", err))
		return
	}
	view := claims.RenderLedger(records, dropped) + "\n"
	if err := atomicfile.Write(ledgerView(path), []byte(view), 0o600); err != nil {
		r.warn(fmt.Sprintf("could not save the claim ledger's text view: %v", err))
	}
	r.log("claims saved to " + shortPath(r.cfg, path))
}

// ledgerReferences are the references the verified claims cite, with what
// resolving each found, for the ledger to bind.
func (r *Runner) ledgerReferences() []claims.LedgerReference {
	out := make([]claims.LedgerReference, 0, len(r.citations.cited))
	for _, cr := range r.citations.cited {
		out = append(out, claims.LedgerReference{Reference: cr.ref, Resolution: cr.res})
	}
	return out
}

// ledgerSources names the job's sources by file name, digest and publication
// year when known. The ledger is scratch in the output folder, so it carries
// no directory paths.
func (r *Runner) ledgerSources() []claims.LedgerSource {
	out := make([]claims.LedgerSource, 0, len(r.sourceDigests))
	for _, s := range r.sourceDigests {
		base := filepath.Base(s.Path)
		year := s.Year
		if year <= 0 {
			if y, err := strconv.Atoi(r.sources[base].Year); err == nil && y > 0 {
				year = y
			}
		}
		out = append(out, claims.LedgerSource{Path: base, SHA256: s.SHA256, Year: year})
	}
	return out
}

// ledgerView is the text view written beside a JSON ledger, and
// ledgerSibling the other file of a ledger's pair, whichever path it is given.
func ledgerView(path string) string {
	return strings.TrimSuffix(path, LedgerJSONSuffix) + LedgerSuffix
}

func ledgerSibling(path string) string {
	if base, ok := strings.CutSuffix(path, LedgerJSONSuffix); ok {
		return base + LedgerSuffix
	}
	return strings.TrimSuffix(path, LedgerSuffix) + LedgerJSONSuffix
}

// ownLedgerPath names the verified-claim ledger this run writes.
//
// The name carries a token drawn once per run. Without it, two runs of the
// same paper on the same day wrote one file, and the first to succeed
// deleted the ledger the other was still writing its article from.
func (r *Runner) ownLedgerPath(outputDir string, job Job) string {
	if r.runToken == "" {
		var b [4]byte
		// crypto/rand.Read is documented never to return an error since Go 1.24.
		_, _ = rand.Read(b[:])
		r.runToken = hex.EncodeToString(b[:])
	}
	return filepath.Join(outputDir, ledgerName(job, r.runToken))
}

// ledgerName is a ledger's file name for today. The source stem keeps two
// papers drafted the same day apart, and the source count keeps a --merge
// job apart from a single-source job that starts from the same file. An
// empty token gives the name ledgers had before they carried one.
func ledgerName(job Job, token string) string {
	name := time.Now().Format("2006-01-02") + "-" + LedgerStem(job.Sources)
	if token != "" {
		name += "." + token
	}
	return name + LedgerJSONSuffix
}

// LedgerJSONSuffix ends a verified-claim ledger's file name, and LedgerSuffix
// the name of its text view. Runs before v0.0.53 wrote only the text form,
// which --resume and --verify still read.
const (
	LedgerJSONSuffix = "-verified-claim-ledger.json"
	LedgerSuffix     = "-verified-claim-ledger.md"
)

// ledgerSuffixes are the endings of the files a run writes for its ledger.
var ledgerSuffixes = []string{LedgerJSONSuffix, LedgerSuffix}

// LedgerStem is the part of a ledger's name, between the date and
// LedgerSuffix, that identifies the job's sources. It is exported so --verify
// can tell a set's own ledger from another paper's in the same day folder.
func LedgerStem(sources []string) string {
	stem := "sources"
	if len(sources) > 0 {
		base := filepath.Base(sources[0])
		stem = slugify(strings.TrimSuffix(base, filepath.Ext(base)))
	}
	if len(sources) > 1 {
		stem = fmt.Sprintf("%s-plus-%d", stem, len(sources)-1)
	}
	return stem
}

// IsLedgerFor reports whether name is a ledger the pipeline wrote, on any
// day, for a job over these sources: <date>-<stem>[.<run token>] followed by
// LedgerJSONSuffix or LedgerSuffix. A slug never contains a dot, so the
// token is unambiguous.
func IsLedgerFor(name string, sources []string) bool {
	rest, ok := cutLedgerSuffix(name)
	if !ok {
		return false
	}
	if i := strings.LastIndexByte(rest, '.'); i >= 0 {
		if !isRunToken(rest[i+1:]) {
			return false
		}
		rest = rest[:i]
	}
	date, ok := strings.CutSuffix(rest, "-"+LedgerStem(sources))
	if !ok {
		return false
	}
	_, err := time.Parse("2006-01-02", date)
	return err == nil
}

// cutLedgerSuffix strips whichever ledger ending name has.
func cutLedgerSuffix(name string) (string, bool) {
	for _, suffix := range ledgerSuffixes {
		if rest, ok := strings.CutSuffix(name, suffix); ok {
			return rest, true
		}
	}
	return name, false
}

func isRunToken(s string) bool {
	if s == "" {
		return false
	}
	_, err := hex.DecodeString(s)
	return err == nil && strings.ToLower(s) == s
}

// resumableLedger finds today's ledger for the job's sources, if any. With a
// ledger per run there may be several, from earlier failed attempts; the
// newest is the attempt the user is retrying. Whichever is picked is only a
// candidate: resume re-verifies it against the sources before using any of it.
func resumableLedger(outputDir string, job Job) (string, bool) {
	entries, err := os.ReadDir(outputDir)
	if err != nil {
		return "", false
	}
	today := time.Now().Format("2006-01-02") + "-"
	var best string
	var newest time.Time
	for _, e := range entries {
		name := e.Name()
		if !e.Type().IsRegular() || !strings.HasPrefix(name, today) || !IsLedgerFor(name, job.Sources) {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		if best == "" || info.ModTime().After(newest) {
			best, newest = filepath.Join(outputDir, name), info.ModTime()
		}
	}
	return preferJSON(best), best != ""
}

// preferJSON swaps a text view for the JSON ledger beside it. A run writes
// its JSON ledger and then the view, so the view can be the newer file; the
// JSON keeps what the text form cannot, such as which records are table
// cells. A text ledger with no JSON beside it, from a run before v0.0.53, is
// returned as it is.
func preferJSON(path string) string {
	if !strings.HasSuffix(path, LedgerSuffix) {
		return path
	}
	if info, err := os.Stat(ledgerSibling(path)); err == nil && info.Mode().IsRegular() {
		return ledgerSibling(path)
	}
	return path
}

// cleanupArtifacts removes the scratch claim ledger after a successful draft so
// the dated folder holds only finished articles, along with the ledger a
// resumed run consumed. Each run removes only files it wrote or read, never
// another run's. The --keep-artifacts flag preserves them for fact-checking.
func (r *Runner) cleanupArtifacts() {
	if r.cfg.KeepArtifacts {
		return
	}
	removed := false
	for _, p := range []string{r.ledgerPath, r.resumedFrom} {
		if p == "" {
			continue
		}
		for _, f := range []string{p, ledgerSibling(p)} {
			if os.Remove(f) == nil {
				removed = true
			}
		}
	}
	if removed {
		r.log("cleaned up claim ledger (use --keep-artifacts to keep it)")
	}
}
