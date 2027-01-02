// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

// Package fetch downloads a source named by an address rather than a path:
// an https URL, an arXiv identifier or a DOI. It is the one place draft
// reaches the network for a source, so it is where the network is fenced:
// HTTPS only, public addresses only (checked after DNS, on the address
// actually dialled), a bounded number of redirects and a bounded body, and
// a PDF or nothing. A fetched file is kept under its digest, so what was
// read can be re-read and re-verified later without the network.
package fetch

import (
	"regexp"
	"strings"
)

// Kinds of remote source.
const (
	KindURL   = "url"
	KindArXiv = "arxiv"
	KindDOI   = "doi"
)

// Remote is a source argument that names a document elsewhere.
type Remote struct {
	Kind string // KindURL, KindArXiv or KindDOI
	ID   string // the URL, the arXiv identifier or the DOI
}

// arXiv identifiers: the scheme since 2007 (2604.05018, with an optional
// version) and the older archive/number one (hep-th/9901001).
var (
	arxivNew = regexp.MustCompile(`^\d{4}\.\d{4,5}(v\d+)?$`)
	arxivOld = regexp.MustCompile(`^[a-z-]+(\.[A-Z]{2})?/\d{7}(v\d+)?$`)
	// doiShape is a DOI's registrant prefix and a non-empty suffix.
	doiShape = regexp.MustCompile(`^10\.\d{4,9}/\S+$`)
)

// arxivDOIPrefix is the prefix arXiv registers its DOIs under; such a DOI
// names an arXiv paper, which arXiv serves directly.
const arxivDOIPrefix = "10.48550/arxiv."

// Parse reports whether arg names a remote source, and which. A bare
// arXiv identifier or DOI counts; the caller decides whether a local file of the
// same name wins (draft's does: a path that exists always means the file).
func Parse(arg string) (Remote, bool) {
	lower := strings.ToLower(arg)
	switch {
	case strings.HasPrefix(lower, "arxiv:"):
		return arxiv(arg[len("arxiv:"):])
	case strings.HasPrefix(lower, "doi:"):
		return doi(arg[len("doi:"):])
	case strings.HasPrefix(lower, "https://doi.org/"):
		return doi(arg[len("https://doi.org/"):])
	case strings.HasPrefix(lower, "https://"), strings.HasPrefix(lower, "http://"):
		// http is parsed so the refusal can say why, rather than the
		// argument being reported as a missing file.
		return Remote{Kind: KindURL, ID: arg}, true
	}
	if r, ok := doi(arg); ok {
		return r, true
	}
	return arxiv(arg)
}

func arxiv(id string) (Remote, bool) {
	if arxivNew.MatchString(id) || arxivOld.MatchString(id) {
		return Remote{Kind: KindArXiv, ID: id}, true
	}
	return Remote{}, false
}

func doi(id string) (Remote, bool) {
	if !doiShape.MatchString(id) {
		return Remote{}, false
	}
	if strings.HasPrefix(strings.ToLower(id), arxivDOIPrefix) {
		if r, ok := arxiv(id[len(arxivDOIPrefix):]); ok {
			return r, true
		}
	}
	return Remote{Kind: KindDOI, ID: id}, true
}
