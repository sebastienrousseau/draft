// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/sebastienrousseau/draft/engine"
	"github.com/sebastienrousseau/draft/internal/fetch"
	"github.com/sebastienrousseau/draft/internal/pdf"
	"github.com/sebastienrousseau/draft/prompt"
	"github.com/sebastienrousseau/draft/provenance"
	"github.com/sebastienrousseau/draft/refs"
	"github.com/sebastienrousseau/draft/refs/resolve"
	"github.com/sebastienrousseau/draft/refs/support"
)

// The support check reads what each cited work says and keeps a citation
// only when the work can be quoted for the claim that cites it. It runs on
// the citations the article makes, after writing, so its cost follows the
// article and not the ledger.

const (
	// supportBudget bounds the time a run spends checking support.
	supportBudget = 10 * time.Minute
	// maxSupportClaims bounds the claims checked for one reference: the
	// first that the work supports settles it.
	maxSupportClaims = 3
	// supportPassageChars is how much of a cited work a model is shown.
	supportPassageChars = 12000
	// minFullTextChars is the least text a full text must give to count as
	// one: less is a cover page or an error page.
	minFullTextChars = 2000
	// maxFullTextBytes bounds a downloaded full text.
	maxFullTextBytes = 64 << 20
)

// extractText reads a full text; a variable so tests need no pdftotext.
var extractText = pdf.Extract

// checkSupport checks each reference the article cites, when the run asks,
// and names in the log every citation a cited work's full text does not
// support. The citation is kept, and marked in the attribution: a model's
// "unsupported" is a reason to look, not proof, and on the first live run
// one of two such verdicts was wrong.
func (r *Runner) checkSupport(ctx context.Context, md string) {
	if !r.cfg.References.CheckSupport {
		return
	}
	ids := r.citedInOrder(md)
	if len(ids) == 0 {
		return
	}
	r.log(fmt.Sprintf("checking that %d cited work(s) say what the article cites them for", len(ids)))
	ctx, cancel := context.WithTimeout(ctx, supportBudget)
	defer cancel()
	for _, id := range ids {
		cr := r.citations.byID[id]
		cr.support = r.supportFor(ctx, cr, r.citations.citing[id])
		if cr.support.Verdict == support.Unsupported {
			r.warn(fmt.Sprintf("check this citation: no passage of the full text of %q was found to support %q", clipText(cr.describe(), 100), clipText(cr.support.Claim, 120)))
		}
	}
	r.reportSupport(ids)
}

// citedInOrder is the references the article cites that the writer was
// given, each once, in the order first cited.
func (r *Runner) citedInOrder(md string) []string {
	var ids []string
	seen := map[string]bool{}
	for _, m := range citeMarker.FindAllStringSubmatch(md, -1) {
		if id := m[1]; !seen[id] && r.citations.given[id] && r.citations.byID[id] != nil {
			seen[id] = true
			ids = append(ids, id)
		}
	}
	return ids
}

// supportFor checks the claims citing a reference until the work supports
// one. A work with no text to read is unchecked, never assumed either way.
func (r *Runner) supportFor(ctx context.Context, cr *citedRef, claimTexts []string) support.Result {
	text, tier := r.citedText(ctx, cr)
	if tier == support.Metadata {
		return support.Result{Tier: tier, Verdict: support.Unchecked}
	}
	sum := sha256.Sum256([]byte(text))
	digest := hex.EncodeToString(sum[:])
	res := support.Result{Tier: tier, Verdict: support.Unchecked, Digest: digest}
	for i, claim := range claimTexts {
		if i == maxSupportClaims {
			break
		}
		// "(Weng et al., 2024)" names the cited work; its year is not one
		// the work must state.
		claim = refs.StripMarkers(claim)
		passages := support.Passages(text, claim, supportPassageChars)
		answer, err := r.askSupport(ctx, digest, claim, passages)
		if err != nil {
			r.warn(fmt.Sprintf("could not check a citation's support: %v", err))
			return support.Result{Tier: tier, Verdict: support.Unchecked, Claim: claim, Digest: digest}
		}
		res = support.Decide(tier, answer, claim, passages)
		res.Digest = digest
		if res.Verdict == support.Supported {
			return res
		}
	}
	return res
}

// askSupport asks the edit chain about one claim, reusing a cached answer.
// A cached answer is decided afresh, so it can only fail to verify.
func (r *Runner) askSupport(ctx context.Context, digest, claim string, passages []string) (string, error) {
	key := supportKey(digest, claim, r.editIdentity())
	if r.cache != nil {
		if a, ok := r.cache.Get(key); ok {
			return a, nil
		}
	}
	res, err := r.generate(ctx, engine.Request{
		Kind:        engine.KindEdit,
		Prompt:      prompt.Support(claim, support.Join(passages)),
		Temperature: editTemperature,
		NumPredict:  400,
	})
	if err != nil {
		return "", err
	}
	if r.cache != nil {
		_ = r.cache.Put(key, res.Text)
	}
	return res.Text, nil
}

// editIdentity names the engine and model the edit chain would answer with,
// so a verdict cached from one model is not served for another.
func (r *Runner) editIdentity() string {
	e := r.chainFor(engine.KindEdit).active()
	if e == nil {
		return ""
	}
	return e.Name() + "\x00" + engine.ModelFor(r.cfg, e, engine.KindEdit)
}

func supportKey(digest, claim, engineName string) string {
	sum := sha256.Sum256([]byte("support\x00" + prompt.SupportVersion() + "\x00" + engineName + "\x00" + digest + "\x00" + claim))
	return hex.EncodeToString(sum[:])
}

// citedText is the most of the cited work the run can read: its full text,
// else its abstract, else nothing. A record without either is completed
// from OpenAlex or Semantic Scholar, when the run may ask them.
func (r *Runner) citedText(ctx context.Context, cr *citedRef) (string, string) {
	w := cr.res.Work
	if w == nil {
		return "", support.Metadata
	}
	if w.FullText == "" && w.Abstract == "" {
		r.complete(ctx, w)
	}
	if w.FullText != "" {
		if text, err := r.fullText(ctx, w.FullText, cr.res.Resolver); err == nil && len(text) >= minFullTextChars {
			return text, support.FullText
		} else if err != nil {
			r.warn(fmt.Sprintf("could not read the full text of %q: %v", clipText(plainTitle(w.Title), 80), err))
		}
	}
	if strings.TrimSpace(w.Abstract) != "" {
		return w.Abstract, support.Abstract
	}
	return "", support.Metadata
}

// complete fills a work's abstract and full-text link from a lookup that
// gives them, asked by the work's own identifier.
func (r *Runner) complete(ctx context.Context, w *resolve.Work) {
	if w.DOI == "" && w.ArXiv == "" {
		return
	}
	for _, l := range r.activeLookups(ctx) {
		if n := l.Name(); n != "openalex" && n != "semanticscholar" {
			continue
		}
		if found, ok := textOf(ctx, l, *w); ok {
			w.Abstract, w.FullText = found.Abstract, found.FullText
			return
		}
	}
}

// textOf is the work as l knows it, when l has its abstract or full text.
func textOf(ctx context.Context, l resolve.Lookup, w resolve.Work) (resolve.Work, bool) {
	works, _, err := l.Find(ctx, refs.Reference{DOI: w.DOI, ArXiv: w.ArXiv})
	if err != nil || len(works) == 0 || !sameIdentifier(works[0], w) {
		return resolve.Work{}, false
	}
	return works[0], works[0].Abstract != "" || works[0].FullText != ""
}

func sameIdentifier(a, b resolve.Work) bool {
	if b.DOI != "" {
		return strings.EqualFold(a.DOI, b.DOI)
	}
	return strings.TrimSuffix(a.ArXiv, versionSuffix(a.ArXiv)) == strings.TrimSuffix(b.ArXiv, versionSuffix(b.ArXiv))
}

var arxivVersion = regexp.MustCompile(`v\d+$`)

func versionSuffix(id string) string { return arxivVersion.FindString(id) }

// fullText reads a work's text from where its record says: a local file
// the user's library names, or, with --resolve-refs, an https address. A
// download is kept in the cache as text, so it is read once.
func (r *Runner) fullText(ctx context.Context, loc, resolver string) (string, error) {
	u, err := url.Parse(loc)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") {
		return extractText(ctx, r.localPath(loc, resolver))
	}
	if u.Scheme != "https" {
		return "", fmt.Errorf("%s: %w", u.Redacted(), fetch.ErrNotHTTPS)
	}
	if !r.cfg.References.Resolve {
		return "", fmt.Errorf("it is online, and --resolve-refs is off")
	}
	key := supportKey("fulltext", loc, "")
	if r.cache != nil {
		if text, ok := r.cache.Get(key); ok {
			return text, nil
		}
	}
	text, err := r.download(ctx, u)
	if err == nil && r.cache != nil {
		_ = r.cache.Put(key, text)
	}
	return text, err
}

// localPath resolves a .bib entry's relative file against the .bib file.
func (r *Runner) localPath(loc, resolver string) string {
	if resolver == "bibfile" && !filepath.IsAbs(loc) && r.cfg.References.BibPath != "" {
		return filepath.Join(filepath.Dir(r.cfg.References.BibPath), loc)
	}
	return loc
}

// download fetches a PDF and reads it, at arXiv's rate for arXiv.
func (r *Runner) download(ctx context.Context, u *url.URL) (string, error) {
	name, interval := "fulltext", time.Second
	if strings.HasSuffix(u.Hostname(), "arxiv.org") {
		name, interval = "fulltext-arxiv", 3*time.Second
	}
	body, err := r.textFetcher(name, interval).Get(ctx, u.String())
	if err != nil {
		return "", err
	}
	if !bytes.HasPrefix(body, []byte("%PDF-")) {
		return "", fmt.Errorf("%s did not answer with a PDF", u.Hostname())
	}
	tmp, err := os.CreateTemp("", "draft-cited-*.pdf")
	if err != nil {
		return "", err
	}
	defer func() { _ = os.Remove(tmp.Name()) }()
	_, err = tmp.Write(body)
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return "", err
	}
	return extractText(ctx, tmp.Name())
}

// textFetcher is a fetcher for full texts: larger bodies, and no cache,
// because the text read from one is cached instead. A full text's address
// comes from a third party's record, not from a source draft chose, so it
// goes through the fetch guard unless the run has its own client (offline,
// or a test).
func (r *Runner) textFetcher(name string, interval time.Duration) *resolve.Fetcher {
	c := &r.citations
	if f := c.fetchers[name]; f != nil {
		return f
	}
	f := r.fetcher(name, interval, nil)
	f.Cache, f.MaxBody = nil, maxFullTextBytes
	if f.Client == nil {
		f.Client = fetch.Guarded()
	}
	return f
}

// reportSupport logs what the check found.
func (r *Runner) reportSupport(ids []string) {
	counts := map[string]int{}
	for _, id := range ids {
		counts[r.citations.byID[id].support.Verdict]++
	}
	r.log(fmt.Sprintf("citation support: %d supported, %d unconfirmed from the abstract, %d unchecked, %d not supported by the full text",
		counts[support.Supported], counts[support.Unconfirmed], counts[support.Unchecked], counts[support.Unsupported]))
}

// supportRecord is the support check's finding as the attribution records
// it, or nil when the check did not run for this reference.
func (cr *citedRef) supportRecord() *provenance.CitationSupport {
	s := cr.support
	if s.Verdict == "" {
		return nil
	}
	return &provenance.CitationSupport{Verdict: s.Verdict, Tier: s.Tier, Claim: s.Claim, Quote: s.Quote, Digest: s.Digest}
}
