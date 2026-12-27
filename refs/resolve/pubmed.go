// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package resolve

import (
	"regexp"

	"github.com/sebastienrousseau/draft/refs"
)

var (
	pubMedLink = regexp.MustCompile(`^https?://pubmed\.ncbi\.nlm\.nih\.gov/(\d{1,8})\b`)
	pmcLink    = regexp.MustCompile(`^https?://(?:pmc\.ncbi\.nlm\.nih\.gov|(?:www\.)?ncbi\.nlm\.nih\.gov/pmc)/articles/(PMC\d{1,9})\b`)
)

// PubMedID is the work an entry's link to PubMed or PubMed Central names, as
// OpenAlex writes it: "pmid:10811908" or "pmcid:PMC4981194". It is "" for any
// other link.
func PubMedID(ref refs.Reference) string {
	if m := pubMedLink.FindStringSubmatch(ref.URL); m != nil {
		return "pmid:" + m[1]
	}
	if m := pmcLink.FindStringSubmatch(ref.URL); m != nil {
		return "pmcid:" + m[1]
	}
	return ""
}
