// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package validate

import (
	"github.com/sebastienrousseau/draft/claims"
	"github.com/sebastienrousseau/draft/provenance"
)

// attribution is an article's sentence attribution, computed on first use
// and then shared: it is the costliest step of the checks that read it, and
// most articles give a check nothing to look at.
type attribution struct {
	article string
	records []claims.Record
	att     *provenance.Attribution
}

func newAttribution(article string, records []claims.Record) *attribution {
	return &attribution{article: article, records: records}
}

func (a *attribution) get() provenance.Attribution {
	if a.att == nil {
		att := provenance.Attribute(a.article, a.records)
		a.att = &att
	}
	return *a.att
}
