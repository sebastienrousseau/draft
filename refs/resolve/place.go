// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package resolve

import (
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/sebastienrousseau/draft/refs"
)

// venues are those an entry and a record name in more than one way:
// "ICLR" for one is "International Conference on Learning Representations" for
// the other. Two venues are told apart only when both are in this list, since
// a journal's name is shortened in ways no rule can follow.
var venues = map[string]venue{
	"AAAI":        {regexp.MustCompile(`\bAAAI\b`), []string{"aaai"}},
	"ACL":         {regexp.MustCompile(`\bACL\b|(?i:Annual Meeting of the Association for Computational Linguistics)`), []string{"acl", "ociation for"}},
	"COLING":      {regexp.MustCompile(`\bCOLING\b|(?i:International Conference on Computational Linguistics)`), []string{"coling", "on computational"}},
	"CVPR":        {regexp.MustCompile(`\bCVPR\b|(?i:Computer Vision and Pattern Recognition)`), []string{"cvpr", "computer vi"}},
	"EACL":        {regexp.MustCompile(`\bEACL\b|(?i:European Chapter of the Association for Computational Linguistics)`), []string{"eacl", "european chapter"}},
	"ECCV":        {regexp.MustCompile(`\bECCV\b|(?i:European Conference on Computer Vision)`), []string{"eccv", "on computer vi"}},
	"EMNLP":       {regexp.MustCompile(`\bEMNLP\b|(?i:Empirical Methods in Natural Language Processing)`), []string{"emnlp", "empirical"}},
	"ICASSP":      {regexp.MustCompile(`\bICASSP\b|(?i:Acoustics, Speech,? and Signal Processing)`), []string{"icassp", "peech"}},
	"ICCV":        {regexp.MustCompile(`\bICCV\b|(?i:International Conference on Computer Vision)`), []string{"iccv", "on computer vi"}},
	"ICLR":        {regexp.MustCompile(`\bICLR\b|(?i:International Conference on Learning Representations)`), []string{"iclr", "on learning"}},
	"ICML":        {regexp.MustCompile(`\bICML\b|(?i:International Conference on Machine Learning)`), []string{"icml", "on machine learning"}},
	"IJCAI":       {regexp.MustCompile(`\bIJCAI\b|(?i:International Joint Conferences? on Artificial Intelligence)`), []string{"ijcai", "joint conference"}},
	"Interspeech": {regexp.MustCompile(`(?i:\binterspeech\b)`), []string{"inter"}},
	"KDD":         {regexp.MustCompile(`\bKDD\b|(?i:Knowledge Discovery (?:and|&) Data Mining)`), []string{"kdd", "data mining"}},
	"NAACL":       {regexp.MustCompile(`\bNAACL\b|(?i:North American Chapter of the Association for Computational Linguistics)`), []string{"naacl", "north american"}},
	"NeurIPS":     {regexp.MustCompile(`\bNeurIPS\b|\bNIPS\b|(?i:Neural Information Processing Systems)`), []string{"neurip", "nip", "neural information"}},
	"SIGIR":       {regexp.MustCompile(`\bSIGIR\b`), []string{"sigir"}},
	// Journals a conference paper is wrongly placed in. The name must stand
	// alone: "Nature Communications" is another journal.
	"Nature":  {regexp.MustCompile(`^\W*Nature\W*(?:\d|$)`), []string{"nature"}},
	"Science": {regexp.MustCompile(`^\W*Science\W*(?:\d|$)`), []string{"cience"}},
	"WWW":     {regexp.MustCompile(`\bWWW\b|World Wide Web|ACM Web Conference`), []string{"www", "world wide web", "web conference"}},
}

// atConference is a record's venue held at a conference, whose papers are cited
// by the conference's name: "BlackboxNLP@EMNLP".
var atConference = regexp.MustCompile(`(?i)\bworkshops?\b|\bcompanion\b`)

// series is a venue that prints the papers of many conferences and workshops,
// and so contradicts none of them.
var series = regexp.MustCompile(`(?i)^(?:Proceedings of Machine Learning Research|PMLR|Lecture Notes in .*|CEUR .*)$`)

// AtVenue reports a record of the conference an entry names.
func AtVenue(ref refs.Reference, w Work) bool {
	theirs := venuesIn(w.Venue)
	if len(theirs) == 0 {
		return false
	}
	return share(venuesIn(withoutHouses(afterTitle(ref))), theirs)
}

// besideConference is a paper at an event beside a conference: "ML4H@NeurIPS".
var besideConference = regexp.MustCompile(`(?i)\bworkshops?\b|\bcompanion\b|\bsymposium\b|\bfindings\b|@`)

// ofVersion reports a record of the version of a work an entry names: at its
// conference, or in its volume and on its page.
func ofVersion(ref refs.Reference, w Work) bool { return AtVenue(ref, w) || locatedIn(ref, w) }

// Version is the record of the version an entry names, among those with its
// title and first author, or nil.
func Version(ref refs.Reference, works []Work) *Work {
	for i, w := range works {
		if ofVersion(ref, w) && firstAuthorMatches(ref, w) && titleShare(w.Title, ref.Raw) >= MinTitleShare {
			return &works[i]
		}
	}
	return nil
}

// venue is how a conference or a journal is named. A text that names it holds one
// of hints in small letters, which is far quicker to look for. A hint for a name
// in any letters has no "k" and no "s", which in Unicode have a third form.
type venue struct {
	name  *regexp.Regexp
	hints []string
}

func venuesIn(text string) []string {
	var out []string
	small := strings.ToLower(text)
	for name, v := range venues {
		if slices.ContainsFunc(v.hints, func(h string) bool { return strings.Contains(small, h) }) && v.name.MatchString(text) {
			out = append(out, name)
		}
	}
	return out
}

func share(a, b []string) bool {
	return slices.ContainsFunc(a, func(s string) bool { return slices.Contains(b, s) })
}

var (
	// addresses are links and identifiers, whose digits are no volume.
	addresses = regexp.MustCompile(`(?i)https?://\S+|\b(?:doi:\s*)?10\.\d{4,9}/\S+|\barxiv[:\s]*\S+`)
	// volumeIn are the places a volume sits: "vol. 36" and "v. 36",
	// "80(4)", ". 34. 3430-3437", ", 43, 299-319" and "36:1234-1245".
	// What follows is kept, to tell "Volume 1: Long Papers", a part of a
	// conference, from a journal's volume.
	volumeIn = []*regexp.Regexp{
		regexp.MustCompile(`(?i)\bv(?:ol(?:ume|\.)?|\.)\s*(\d{1,4})\b(\s*:)?`),
		regexp.MustCompile(`\b(\d{1,4})\s?\(\d{1,4}(?:[-–/]\d{1,4})?\)()`),
		regexp.MustCompile(`\.\s(\d{1,4})\.\s\d+[-–]\d()`),
		regexp.MustCompile(`,\s(\d{1,4}),\s(?:pp?\.\s?)?[A-Za-z]?\d+[-–][A-Za-z]?\d()`),
		regexp.MustCompile(`[\s;](\d{1,4}):[A-Za-z]?\d+[A-Za-z]?[-–][A-Za-z]?\d()`),
	}
	pagesIn  = regexp.MustCompile(`\b(\d{1,6})\s?[-–—‐]\s?\d{1,6}\b`)
	yearLike = regexp.MustCompile(`^(?:1[89]|20)\d{2}$`)
	number   = regexp.MustCompile(`^\d+$`)
)

// addressHints are what a text with one of addresses holds one of.
var addressHints = []string{"http", "10.", "arxiv"}

// afterTitle is what an entry says after its title: a title can name a
// conference or give a range of its own. It is the whole entry when the title
// is not found, without links and identifiers.
func afterTitle(ref refs.Reference) string {
	text := ref.Raw
	if _, after, found := strings.Cut(text, ref.Title); found {
		text = after
	}
	if !holdsAny(text, addressHints) {
		return text
	}
	return addresses.ReplaceAllString(text, " ")
}

func volumesIn(text string) []string {
	var out []string
	for _, pat := range volumeIn {
		for _, m := range pat.FindAllStringSubmatch(text, -1) {
			if m[2] == "" && !yearLike.MatchString(m[1]) {
				out = append(out, m[1])
			}
		}
	}
	return out
}

// firstPagesIn are the first pages of the ranges in text. A range from the
// entry's own year is one of years.
func firstPagesIn(text string, year int) []string {
	var out []string
	for _, m := range pagesIn.FindAllStringSubmatch(text, -1) {
		if !yearLike.MatchString(m[1]) || year != 0 && abs(atoiPrefix(m[1])-year) > 1 {
			out = append(out, m[1])
		}
	}
	return out
}

// placeDifferences says where an entry puts its work elsewhere than the record
// does: another conference, volume or first page.
func placeDifferences(ref refs.Reference, w Work) []string {
	// Checked first: a record without a venue, as a preprint's is, has nothing
	// to compare, and reading the entry for venues is the costly part.
	if w.Venue == "" {
		return nil
	}
	text := afterTitle(ref)
	ours, theirs := venuesIn(withoutHouses(text)), venuesIn(w.Venue)
	same := share(ours, theirs)
	// OpenAlex gives a conference paper its preprint's DOI beside the
	// conference's own name, volume and page, which are no preprint's.
	if isPreprint(w) && len(theirs) == 0 {
		return nil
	}
	if !same && len(ours) > 0 && elsewhere(text, ref.Year, theirs, w) || otherJournal(ref, w) {
		return []string{fmt.Sprintf("the record's venue is %q", w.Venue)}
	}
	// A paper can have a conference version and a journal version, so volume
	// and pages are compared only within one venue or one identifier.
	if same {
		return numberDifferences(text, ref.Year, inSeries(w))
	}
	if inOnePlace(ref, w, text) {
		return numberDifferences(text, ref.Year, w)
	}
	return nil
}

// inOnePlace reports an entry and a record of one version of a work: they
// share an identifier, or the entry names the record's venue.
func inOnePlace(ref refs.Reference, w Work, text string) bool {
	return SameID(ref, w) || titleShare(w.Venue, text) >= MinTitleShare
}

// inSeries is a conference's record without the volume 1 OpenAlex gives some
// proceedings, whatever number their series has.
func inSeries(w Work) Work {
	if w.Volume == "1" {
		w.Volume = ""
	}
	return w
}

// elsewhere reports a record, not of the venue an entry names, that is no
// other version of the work: its venue is known too, or its first page is the
// entry's and it is no series.
func elsewhere(text string, year int, theirs []string, w Work) bool {
	if atConference.MatchString(w.Venue) {
		return len(theirs) > 0 && startsAt(text, year, w)
	}
	return len(theirs) > 0 || startsAt(text, year, w) && !series.MatchString(w.Venue) || inNatureOrScience(text) && w.Venue != "arXiv"
}

// onSite is the dash before the name of the site a page is on: "- Nature" ends
// the title of every page of nature.com, whichever journal it is from.
var onSite = regexp.MustCompile(`^\W*[-–|]\s`)

// inNatureOrScience reports an entry that names one of the two alone. They print
// no paper that appeared elsewhere under its title.
func inNatureOrScience(text string) bool {
	if onSite.MatchString(text) {
		return false
	}
	return venues["Nature"].name.MatchString(text) || venues["Science"].name.MatchString(text)
}

// startsAt reports an entry that gives the record's first page: the same
// version of the work, whatever the entry calls its venue.
func startsAt(text string, year int, w Work) bool {
	page := firstPage(w.Page)
	return number.MatchString(page) && slices.Contains(firstPagesIn(text, year), page)
}

// numberDifferences compares the volume and the first page. A record that
// starts at page 1 often numbers the article on its own, so it is passed over.
func numberDifferences(text string, year int, w Work) []string {
	var out []string
	if given, differs := otherNumber(text, volumesIn(text), w.Volume); differs {
		out = append(out, fmt.Sprintf("the entry gives the volume %s, the record %s", given, w.Volume))
	}
	page := firstPage(w.Page)
	if given, differs := otherNumber(text, firstPagesIn(text, year), page); differs && (page != "1" || otherLength(text, w.Page)) {
		out = append(out, fmt.Sprintf("the entry starts at page %s, the record at %s", given, page))
	}
	return out
}

// otherNumber is the number an entry gives where the record has another, when
// the record's is nowhere in the entry.
func otherNumber(text string, given []string, recorded string) (string, bool) {
	if len(given) == 0 || !number.MatchString(recorded) || slices.Contains(words(text), recorded) {
		return "", false
	}
	return given[0], true
}

// otherLength reports an entry whose pages are not as many as the record's: not
// the same article numbered from its own page 1.
func otherLength(text, pages string) bool {
	theirs := rangeIn.FindStringSubmatch(pages)
	ours := rangeIn.FindAllStringSubmatch(text, -1)
	if theirs == nil || len(ours) == 0 {
		return false
	}
	last := ours[len(ours)-1]
	return atoiPrefix(last[2])-atoiPrefix(last[1]) != atoiPrefix(theirs[2])-atoiPrefix(theirs[1])
}

// rangeIn is a range of pages, both ends in full.
var rangeIn = regexp.MustCompile(`\b(\d{1,6})\s?[-–—‐]\s?(\d{1,6})\b`)
