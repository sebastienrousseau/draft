// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

// Package resolve finds out whether a reference names a real work, and which.
//
// A lookup (Crossref, arXiv, a local .bib file) returns the works an entry
// could be; Match decides, by a fixed rule, whether one of them is the
// entry. The rule never trusts a lookup's ranking or score: a work is the
// entry only if their identifiers agree and its author or title is in the
// entry, or if its title is in the entry and its year and first author
// agree. A DOI that exists but names another paper, the commonest form of
// an invented citation, does not resolve.
//
// Only reference entries are sent anywhere, and only when the caller asks:
// a Resolver with no lookups resolves nothing and marks every reference
// unchecked, which is never taken as either valid or invented.
package resolve

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"regexp"
	"strings"
	"time"

	"github.com/sebastienrousseau/draft/refs"
)

// The statuses a reference can have once resolution has run.
const (
	// Resolved: exactly one work from a lookup is the entry.
	Resolved = "resolved"
	// Ambiguous: more than one work is, so none is chosen.
	Ambiguous = "ambiguous"
	// NotFound: every lookup answered, and no work is the entry.
	NotFound = "not_found"
	// Unavailable: a lookup could not be asked (network, rate limit), so
	// nothing is known either way.
	Unavailable = "unavailable"
	// Unchecked: resolution did not run.
	Unchecked = "offline_unchecked"
)

// Work is what a lookup knows about a published work.
type Work struct {
	Title string `json:"title"`
	// Authors are family names, in order.
	Authors []string `json:"authors,omitempty"`
	Year    int      `json:"year,omitempty"`
	// Names are the authors' names in full where the source gives them, one
	// for each of Authors, and Years every year it dates the work to: online,
	// in print, and by its issue. Like Abstract they are read afresh.
	Names []string `json:"-"`
	Years []int    `json:"-"`
	// Published is set when Years has those of the published version of a
	// preprint, so that no later one is left to be the entry's.
	Published bool   `json:"-"`
	Venue     string `json:"venue,omitempty"`
	// Publisher and Place are who published it and where its conference was
	// held. Like Names they are read afresh.
	Publisher string `json:"-"`
	Place     string `json:"-"`
	// Volume and Page locate a journal article: "96" and "181602" for
	// Phys. Rev. Lett. 96, 181602. Page is the first page or article number.
	Volume string `json:"volume,omitempty"`
	Page   string `json:"page,omitempty"`
	DOI    string `json:"doi,omitempty"`
	ArXiv  string `json:"arxiv,omitempty"`
	// PubMed is the number the work was asked for by, as PubMedID gives it.
	PubMed string `json:"pubmed,omitempty"`
	URL    string `json:"url,omitempty"`
	// Abstract is the work's abstract as the source gives it, markup
	// removed, and FullText is where the work itself can be read: a URL, or
	// a local file a .bib entry names. Both feed the support check
	// (refs/support) and are read afresh from the record each run, so
	// neither is stored.
	Abstract string `json:"-"`
	FullText string `json:"-"`
	// Retracted is set when the source records a retraction of the work:
	// Crossref's "updated-by" of type retraction, or OpenAlex's
	// is_retracted.
	Retracted bool `json:"retracted,omitempty"`
}

// Resolution is what resolving one reference found.
type Resolution struct {
	Status   string `json:"status"`
	Resolver string `json:"resolver,omitempty"`
	// Work is the matched work, when Status is Resolved.
	Work *Work `json:"work,omitempty"`
	// Digest is the SHA-256 of the response the match was read from, so a
	// provenance record can name exactly what was relied on.
	Digest    string `json:"digest,omitempty"`
	Retrieved string `json:"retrieved,omitempty"`
	// Failures are the lookups that could not be asked, as "name: error",
	// so an unavailable reference says which service failed and how. Not
	// serialised: an error is about this run, not about the reference.
	Failures []string `json:"-"`
}

// Lookup asks one source of bibliographic records about a reference.
type Lookup interface {
	Name() string
	// Find returns the works the reference could be and the response they
	// were read from. No works and no error means the source answered and
	// knows of none.
	Find(ctx context.Context, ref refs.Reference) (works []Work, body []byte, err error)
}

// Resolver runs lookups in order until one finds the entry.
type Resolver struct {
	Lookups []Lookup
	// Now stamps a resolution; nil means time.Now.
	Now func() time.Time
}

// Resolve resolves one reference. The first lookup with a matching work
// decides; when none has one, the reference is not found if every lookup
// answered, and unavailable if any could not be asked.
func (r *Resolver) Resolve(ctx context.Context, ref refs.Reference) Resolution {
	if r == nil || len(r.Lookups) == 0 {
		return Resolution{Status: Unchecked}
	}
	var failures []string
	for _, l := range r.Lookups {
		works, body, err := l.Find(ctx, ref)
		if err != nil {
			failures = append(failures, l.Name()+": "+err.Error())
			continue
		}
		if res, ok := decide(ref, works); ok {
			res.Resolver, res.Digest, res.Retrieved = l.Name(), digest(body), r.now().UTC().Format(time.RFC3339)
			return res
		}
	}
	if failures != nil {
		return Resolution{Status: Unavailable, Failures: failures}
	}
	return Resolution{Status: NotFound}
}

// decide applies Match to a lookup's works: one match resolves, several
// are ambiguous, none leaves the reference to the next lookup.
func decide(ref refs.Reference, works []Work) (Resolution, bool) {
	var hits []Work
	for _, w := range works {
		if !Match(ref, w) {
			continue
		}
		if i := sameWork(hits, w); i >= 0 {
			hits[i] = published(hits[i], w)
			continue
		}
		hits = append(hits, w)
	}
	switch len(hits) {
	case 0:
		return Resolution{}, false
	case 1:
		return Resolution{Status: Resolved, Work: &hits[0]}, true
	}
	return Resolution{Status: Ambiguous}, true
}

// sameWork is the index of w among hits, or -1: the same record listed
// twice, or one work's preprint and its published version, which share a
// title and first author but not a DOI. Two published records of one title
// stay two: a conference paper and its journal version are both citable.
func sameWork(hits []Work, w Work) int {
	for i, h := range hits {
		same := h.DOI == w.DOI && h.ArXiv == w.ArXiv && h.Title == w.Title
		preprint := isPreprint(h) || isPreprint(w)
		versions := preprint && squash(h.Title) != "" && squash(h.Title) == squash(w.Title) && firstOf(h.Authors) == firstOf(w.Authors)
		if same || versions {
			return i
		}
	}
	return -1
}

// published is the version of a work to cite: the published one when one
// of the two is a preprint and the other is not, else the first.
func published(a, b Work) Work {
	if isPreprint(a) && !isPreprint(b) && b.DOI != "" {
		return b
	}
	return a
}

// preprints are the DOI prefixes of the servers that hold only preprints:
// arXiv, bioRxiv and medRxiv, SSRN, Research Square, Preprints.org, ChemRxiv,
// TechRxiv and OSF.
var preprints = regexp.MustCompile(`^10\.(?:48550|1101/20|2139/ssrn|21203/rs|20944/preprints|26434/chemrxiv|36227/techrxiv|31219/osf|31234/osf)`)

// isPreprint reports a record that says it is a preprint: a preprint server's
// DOI, or an arXiv id and no other DOI.
func isPreprint(w Work) bool {
	return preprints.MatchString(strings.ToLower(w.DOI)) || (w.DOI == "" && w.ArXiv != "")
}

func firstOf(authors []string) string {
	if len(authors) == 0 {
		return ""
	}
	return strings.ToLower(authors[0])
}

func (r *Resolver) now() time.Time {
	if r.Now != nil {
		return r.Now()
	}
	return time.Now()
}

func digest(body []byte) string {
	if body == nil {
		return ""
	}
	sum := sha256.Sum256(body)
	return hex.EncodeToString(sum[:])
}
