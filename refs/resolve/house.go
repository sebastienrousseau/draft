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

// houses are the publishers entries name, each with the names its records and
// imprints go by. Two are told apart only when both are here: publishers are
// bought and renamed, and no rule can follow that. Each pattern is held to a
// whole name, since "IEEE" and "ACM" are in the names of conferences too.
var houses = map[string]*regexp.Regexp{
	"AAAI":      house(`AAAI(?: Press)?|Association for the Advancement of Artificial Intelligence(?: \(AAAI\))?`),
	"ACL":       house(`ACL|Association for Computational Linguistics(?: \(ACL\))?`),
	"ACM":       house(`ACM(?: Press)?|Association for Computing Machinery(?: \(ACM\))?`),
	"Cambridge": house(`Cambridge University Press(?: \(CUP\))?|CUP`),
	"Elsevier":  house(`Elsevier(?: BV| B\.V\.?| Ltd\.?| Science)?|Academic Press|Morgan Kaufmann|Pergamon(?: Press)?|North[- ]Holland|Cell Press`),
	"IEEE":      house(`IEEE(?: Press| Computer Society)?|Institute of Electrical and Electronics Engineers(?: \(IEEE\))?`),
	"MIT Press": house(`(?:The )?MIT Press`),
	"Oxford":    house(`Oxford University Press(?: \(OUP\))?|OUP`),
	"Springer":  house(`Springer(?:[- ]Verlag| Nature| International Publishing| Berlin Heidelberg| Science ?(?:and|&|\+) ?Business Media(?: LLC)?)?|Nature Portfolio|Nature Publishing Group|Palgrave Macmillan|BioMed Central|Birkh[äa]user`),
	"Wiley":     house(`(?:John )?Wiley(?: ?(?:&|and) Sons| Periodicals|-Blackwell)?(?:,? Inc\.?| Ltd\.?)?|Blackwell(?: Publishing)?`),
}

func house(names string) *regexp.Regexp { return regexp.MustCompile(`^(?i:` + names + `)$`) }

// houseHints are what a text that names one of houses holds one of, in small
// letters; see venue.
var houseHints = []string{
	"aaai", "advancement of", "acl", "computational lingui", "acm", "computing machinery", "cambridge", "cup", "evier", "academic", "morgan",
	"pergamon", "north", "cell pre", "ieee", "electrical and electronic", "mit pre", "oxford", "oup", "pringer", "nature p", "palgrave",
	"biomed central", "bir", "wiley", "well",
}

// holdsAny reports whether text, in small letters, holds one of hints.
func holdsAny(text string, hints []string) bool {
	small := strings.ToLower(text)
	return slices.ContainsFunc(hints, func(h string) bool { return strings.Contains(small, h) })
}

// houseOf is the publisher a name is of, or "".
func houseOf(name string) string {
	for h, pat := range houses {
		if pat.MatchString(strings.TrimSpace(name)) {
			return h
		}
	}
	return ""
}

// piece is what stands between two marks of an entry: a publisher is one.
var piece = regexp.MustCompile(`\s*(?:[.,;:]\s+|[.,;]$)`)

// otherHouse says that an entry names another publisher than the record, or "".
func otherHouse(text string, w Work) string {
	theirs := houseOf(w.Publisher)
	if theirs == "" {
		return ""
	}
	for _, p := range piece.Split(text, -1) {
		if ours := houseOf(p); ours != "" && ours != theirs && !isVenue(p) {
			return fmt.Sprintf("the entry's publisher is %s, the record's %s", strings.TrimSpace(p), w.Publisher)
		}
	}
	return ""
}

// isVenue reports a name that is a conference's as well as a publisher's: "ACL"
// and "AAAI" alone are where a paper appeared.
func isVenue(name string) bool { return len(words(name)) == 1 && len(venuesIn(name)) > 0 }

// withoutHouses is what an entry says after its title without its publisher,
// whose name can hold a conference's: "... Artificial Intelligence (AAAI)".
func withoutHouses(text string) string {
	if !holdsAny(text, houseHints) {
		return text
	}
	for _, p := range piece.Split(text, -1) {
		if houseOf(p) != "" && !isVenue(p) {
			text = strings.ReplaceAll(text, strings.TrimSpace(p), " ")
		}
	}
	return text
}

// place is a city and its country at the end of a part of an entry:
// "Berlin, Germany", "Miami, Florida, USA".
var place = regexp.MustCompile(strings.Join([]string{`(?:^|[.;:]\s+)(\p{Lu}[\p{L}' -]+(?:,\s\p{Lu}[\p{L}. -]+)?),\s(`, strings.Join(countries, "|"), `)(?:[.;]|$)`}, ""))

// online is a conference held nowhere else.
var online = regexp.MustCompile(`(?i)^(?:online|virtual)(?: event| conference)?$`)

// countries are those conferences are held in.
var countries = []string{
	"Argentina", "Australia", "Austria", "Belgium", "Brazil", "Canada", "Chile", "China", "Colombia",
	"Croatia", "Cyprus", "Czechia", "Czech Republic", "Denmark", "Dominican Republic", "Egypt",
	"Estonia", "Finland", "France", "Germany", "Greece", "Hong Kong", "Hungary", "Iceland", "India",
	"Indonesia", "Ireland", "Israel", "Italy", "Japan", "Korea", "Latvia", "Lithuania", "Luxembourg",
	"Macau", "Malaysia", "Malta", "Mexico", "Morocco", "Netherlands", "The Netherlands",
	"New Zealand", "Norway", "Peru", "Philippines", "Poland", "Portugal", "Qatar",
	"Republic of Korea", "Romania", "Rwanda", "Saudi Arabia", "Scotland", "Serbia", "Singapore",
	"Slovakia", "Slovenia", "South Africa", "South Korea", "Spain", "Sweden", "Switzerland", "Taiwan",
	"Thailand", "Tunisia", "Turkey", "Türkiye", "UAE", "UK", "USA", "United Arab Emirates",
	"United Kingdom", "United States", "Uruguay", "Vietnam",
}

// cityStates are places given by one name.
var cityStates = regexp.MustCompile(`(?:^|[.;:]\s+)(Singapore|Hong Kong|Macau|Luxembourg)(?:[.;]|$)`)

// placeIn is the city and country in text, or "".
func placeIn(text string) string {
	if m := place.FindStringSubmatch(text); m != nil {
		return fmt.Sprintf("%s, %s", m[1], m[2])
	}
	if m := cityStates.FindStringSubmatch(text); m != nil {
		return m[1]
	}
	return ""
}

// otherCity says that an entry holds the conference in another place than the
// record, or "".
func otherCity(text string, w Work) string {
	ours, theirs := placeIn(text), placeIn(w.Place)
	if online.MatchString(w.Place) {
		theirs = "online"
	}
	if ours == "" || theirs == "" || share(words(ours), append(words(w.Place), "online")) {
		return ""
	}
	return fmt.Sprintf("the entry places it in %s, the record has %s", ours, theirs)
}

// publicationDifferences says where an entry gives another publisher or city
// than the record of the same version of the work.
func publicationDifferences(ref refs.Reference, w Work) []string {
	text := strings.TrimSpace(afterTitle(ref))
	if isPreprint(w) && len(venuesIn(w.Venue)) == 0 || !AtVenue(ref, w) && !inOnePlace(ref, w, text) {
		return nil
	}
	return slices.DeleteFunc([]string{otherHouse(text, w), otherCity(text, w)}, func(s string) bool { return s == "" })
}
