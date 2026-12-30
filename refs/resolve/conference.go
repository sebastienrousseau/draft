// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package resolve

import (
	"context"
	"fmt"
	"net/url"
	"slices"
	"strconv"

	"github.com/sebastienrousseau/draft/refs"
)

// proceedings is the name Crossref has a conference's papers under, for each
// of the venues whose publisher registers them there.
var proceedings = map[string]string{
	"AAAI":        "Proceedings of the AAAI Conference on Artificial Intelligence",
	"ACL":         "Annual Meeting of the Association for Computational Linguistics",
	"CVPR":        "IEEE/CVF Conference on Computer Vision and Pattern Recognition",
	"EACL":        "European Chapter of the Association for Computational Linguistics",
	"EMNLP":       "Conference on Empirical Methods in Natural Language Processing",
	"ICASSP":      "IEEE International Conference on Acoustics, Speech and Signal Processing",
	"ICCV":        "IEEE/CVF International Conference on Computer Vision",
	"IJCAI":       "International Joint Conference on Artificial Intelligence",
	"Interspeech": "Interspeech",
	"KDD":         "ACM SIGKDD Conference on Knowledge Discovery and Data Mining",
	"NAACL":       "North American Chapter of the Association for Computational Linguistics",
	"NeurIPS":     "Advances in Neural Information Processing Systems",
	"SIGIR":       "ACM SIGIR Conference on Research and Development in Information Retrieval",
	"WWW":         "ACM Web Conference",
}

const (
	// conferenceRows is how many papers are read of a conference's year, and
	// minAtVenue how many of them must be that conference's for the title's
	// absence to say anything.
	conferenceRows = 20
	minAtVenue     = 10
)

// conferenceOf is the one conference an entry names, or "". A workshop's papers
// are printed elsewhere or not at all.
func conferenceOf(ref refs.Reference) string {
	text := withoutHouses(afterTitle(ref))
	named := venuesIn(text)
	if ref.Title == "" || len(named) != 1 || besideConference.MatchString(text) {
		return ""
	}
	return named[0]
}

// missingAt asks whether the conference an entry names lacks it. It answers
// only when Crossref, asked for the entry's title among that conference's papers
// of the entry's year, returns the conference's papers and no title near it.
func (c *Crossref) missingAt(ctx context.Context, ref refs.Reference) (*Holding, error) {
	venue := conferenceOf(ref)
	if proceedings[venue] == "" || ref.Year == 0 {
		return nil, nil
	}
	body, err := c.Fetcher.Get(ctx, c.address("/works", url.Values{
		"query.container-title": {proceedings[venue]}, "query.title": {clip(ref.Title, maxQuery)}, "rows": {strconv.Itoa(conferenceRows)},
		"filter": {fmt.Sprintf("from-pub-date:%d,until-pub-date:%d", ref.Year, ref.Year)},
	}))
	if err != nil {
		return nil, err
	}
	works, err := crossrefList(body)
	if err != nil {
		return nil, err
	}
	held := 0
	for _, w := range works {
		if titleShare(w.Title, ref.Raw) >= minCloseShare && titleShare(ref.Title, w.Title) >= minCloseShare {
			return nil, nil
		}
		if slices.Contains(venuesIn(w.Venue), venue) {
			held++
		}
	}
	if held < minAtVenue {
		return nil, nil
	}
	return &Holding{Journal: venue, Year: ref.Year, Works: held, Conference: true}, nil
}

// Unplaced reports an entry that names a conference, where no work the lookups
// returned under its title was published there or anywhere else but arXiv.
func Unplaced(ref refs.Reference, works []Work) bool {
	if slices.ContainsFunc(works, func(w Work) bool { return w.Venue != "arXiv" && titleShare(w.Title, ref.Raw) >= MinTitleShare }) {
		return false
	}
	return conferenceOf(ref) != ""
}

// SamePeople is the paper an entry's authors, all of them and in its order,
// have at its conference in its year, for a title no lookup has. Two authors are
// a team with many papers, so theirs must share its subject. It is nil when
// there is none.
func SamePeople(ref refs.Reference, works []Work) *Work {
	named := listedNames(listOf(ref))
	for i, w := range works {
		if len(named) < 2 || len(named) != len(w.Authors) || w.Year != ref.Year || !AtVenue(ref, w) || !inOrder(named, w) {
			continue
		}
		if len(named) > 2 || sharedSubject(ref.Title, w.Title) {
			return &works[i]
		}
	}
	return nil
}

func inOrder(named []string, w Work) bool {
	if len(w.Names) != len(w.Authors) {
		return false
	}
	for i, n := range named {
		if !readPerson(n).matches(w.Authors[i], w.Names[i]) {
			return false
		}
	}
	return true
}

// sharedSubject reports two titles with two long words in common.
func sharedSubject(a, b string) bool {
	theirs, common := words(b), 0
	for _, w := range words(a) {
		if len(w) > 5 && slices.Contains(theirs, w) {
			common++
		}
	}
	return common > 1
}
