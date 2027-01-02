// SPDX-FileCopyrightText: 2027 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package latex

import (
	"fmt"
	"strings"
	"time"
)

// Venue describes one built-in LaTeX publication template and when its style
// rules were last verified.
type Venue struct {
	Name          string
	DocumentClass string
	Preamble      string
	Updated       time.Time
}

// venueStyle is the style file that a venue hands out to its authors.
var venueStyle = map[string]string{
	"iclr2026": "iclr2026_conference.sty", "neurips2026": "neurips_2026.sty", "cvpr2026": "cvpr.sty", "acl2026": "acl.sty",
}

// StyleNote tells the author of a paper for v that its official style is not
// part of draft, or is "" where none is needed. LaTeX makes a plain page
// without it, and says nothing.
func (v Venue) StyleNote() string {
	style := venueStyle[v.Name]
	if style == "" {
		return ""
	}
	return "put " + style + " from " + v.Name + "'s author kit beside the .tex file; without it the page is a plain one"
}

var templateUpdated = time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)

const commonPreamble = `\usepackage[utf8]{inputenc}` + "\n" +
	`\usepackage[T1]{fontenc}` + "\n" +
	`\usepackage{amsmath,amssymb}` + "\n" +
	`\usepackage{hyperref}` + "\n" +
	`\DeclareUnicodeCharacter{00B0}{\ensuremath{^\circ}}` + "\n" +
	`\DeclareUnicodeCharacter{00B1}{\ensuremath{\pm}}` + "\n" +
	`\DeclareUnicodeCharacter{00B2}{\ensuremath{^2}}` + "\n" +
	`\DeclareUnicodeCharacter{00B3}{\ensuremath{^3}}` + "\n" +
	`\DeclareUnicodeCharacter{00B7}{\ensuremath{\cdot}}` + "\n" +
	`\DeclareUnicodeCharacter{00B9}{\ensuremath{^1}}` + "\n" +
	`\DeclareUnicodeCharacter{00D7}{\ensuremath{\times}}` + "\n" +
	`\DeclareUnicodeCharacter{00F7}{\ensuremath{\div}}` + "\n" +
	`\DeclareUnicodeCharacter{0393}{\ensuremath{\Gamma}}` + "\n" +
	`\DeclareUnicodeCharacter{0394}{\ensuremath{\Delta}}` + "\n" +
	`\DeclareUnicodeCharacter{0398}{\ensuremath{\Theta}}` + "\n" +
	`\DeclareUnicodeCharacter{039B}{\ensuremath{\Lambda}}` + "\n" +
	`\DeclareUnicodeCharacter{03A0}{\ensuremath{\Pi}}` + "\n" +
	`\DeclareUnicodeCharacter{03A3}{\ensuremath{\Sigma}}` + "\n" +
	`\DeclareUnicodeCharacter{03A6}{\ensuremath{\Phi}}` + "\n" +
	`\DeclareUnicodeCharacter{03A8}{\ensuremath{\Psi}}` + "\n" +
	`\DeclareUnicodeCharacter{03A9}{\ensuremath{\Omega}}` + "\n" +
	`\DeclareUnicodeCharacter{03B1}{\ensuremath{\alpha}}` + "\n" +
	`\DeclareUnicodeCharacter{03B2}{\ensuremath{\beta}}` + "\n" +
	`\DeclareUnicodeCharacter{03B3}{\ensuremath{\gamma}}` + "\n" +
	`\DeclareUnicodeCharacter{03B4}{\ensuremath{\delta}}` + "\n" +
	`\DeclareUnicodeCharacter{03B5}{\ensuremath{\varepsilon}}` + "\n" +
	`\DeclareUnicodeCharacter{03B6}{\ensuremath{\zeta}}` + "\n" +
	`\DeclareUnicodeCharacter{03B7}{\ensuremath{\eta}}` + "\n" +
	`\DeclareUnicodeCharacter{03B8}{\ensuremath{\theta}}` + "\n" +
	`\DeclareUnicodeCharacter{03BA}{\ensuremath{\kappa}}` + "\n" +
	`\DeclareUnicodeCharacter{03BB}{\ensuremath{\lambda}}` + "\n" +
	`\DeclareUnicodeCharacter{03BC}{\ensuremath{\mu}}` + "\n" +
	`\DeclareUnicodeCharacter{03BD}{\ensuremath{\nu}}` + "\n" +
	`\DeclareUnicodeCharacter{03BE}{\ensuremath{\xi}}` + "\n" +
	`\DeclareUnicodeCharacter{03C0}{\ensuremath{\pi}}` + "\n" +
	`\DeclareUnicodeCharacter{03C1}{\ensuremath{\rho}}` + "\n" +
	`\DeclareUnicodeCharacter{03C3}{\ensuremath{\sigma}}` + "\n" +
	`\DeclareUnicodeCharacter{03C4}{\ensuremath{\tau}}` + "\n" +
	`\DeclareUnicodeCharacter{03C6}{\ensuremath{\phi}}` + "\n" +
	`\DeclareUnicodeCharacter{03C7}{\ensuremath{\chi}}` + "\n" +
	`\DeclareUnicodeCharacter{03C8}{\ensuremath{\psi}}` + "\n" +
	`\DeclareUnicodeCharacter{03C9}{\ensuremath{\omega}}` + "\n" +
	`\DeclareUnicodeCharacter{2032}{\ensuremath{^\prime}}` + "\n" +
	`\DeclareUnicodeCharacter{2033}{\ensuremath{^{\prime\prime}}}` + "\n" +
	`\DeclareUnicodeCharacter{2070}{\ensuremath{^0}}` + "\n" +
	`\DeclareUnicodeCharacter{2074}{\ensuremath{^4}}` + "\n" +
	`\DeclareUnicodeCharacter{2075}{\ensuremath{^5}}` + "\n" +
	`\DeclareUnicodeCharacter{2076}{\ensuremath{^6}}` + "\n" +
	`\DeclareUnicodeCharacter{2077}{\ensuremath{^7}}` + "\n" +
	`\DeclareUnicodeCharacter{2078}{\ensuremath{^8}}` + "\n" +
	`\DeclareUnicodeCharacter{2079}{\ensuremath{^9}}` + "\n" +
	`\DeclareUnicodeCharacter{207A}{\ensuremath{^+}}` + "\n" +
	`\DeclareUnicodeCharacter{207B}{\ensuremath{^-}}` + "\n" +
	`\DeclareUnicodeCharacter{2080}{\ensuremath{_0}}` + "\n" +
	`\DeclareUnicodeCharacter{2081}{\ensuremath{_1}}` + "\n" +
	`\DeclareUnicodeCharacter{2082}{\ensuremath{_2}}` + "\n" +
	`\DeclareUnicodeCharacter{2083}{\ensuremath{_3}}` + "\n" +
	`\DeclareUnicodeCharacter{2084}{\ensuremath{_4}}` + "\n" +
	`\DeclareUnicodeCharacter{2085}{\ensuremath{_5}}` + "\n" +
	`\DeclareUnicodeCharacter{2086}{\ensuremath{_6}}` + "\n" +
	`\DeclareUnicodeCharacter{2087}{\ensuremath{_7}}` + "\n" +
	`\DeclareUnicodeCharacter{2088}{\ensuremath{_8}}` + "\n" +
	`\DeclareUnicodeCharacter{2089}{\ensuremath{_9}}` + "\n" +
	`\DeclareUnicodeCharacter{2190}{\ensuremath{\leftarrow}}` + "\n" +
	`\DeclareUnicodeCharacter{2192}{\ensuremath{\rightarrow}}` + "\n" +
	`\DeclareUnicodeCharacter{2194}{\ensuremath{\leftrightarrow}}` + "\n" +
	`\DeclareUnicodeCharacter{2208}{\ensuremath{\in}}` + "\n" +
	`\DeclareUnicodeCharacter{2212}{\ensuremath{-}}` + "\n" +
	`\DeclareUnicodeCharacter{221A}{\ensuremath{\surd}}` + "\n" +
	`\DeclareUnicodeCharacter{221E}{\ensuremath{\infty}}` + "\n" +
	`\DeclareUnicodeCharacter{223C}{\ensuremath{\sim}}` + "\n" +
	`\DeclareUnicodeCharacter{2248}{\ensuremath{\approx}}` + "\n" +
	`\DeclareUnicodeCharacter{2260}{\ensuremath{\neq}}` + "\n" +
	`\DeclareUnicodeCharacter{2264}{\ensuremath{\le}}` + "\n" +
	`\DeclareUnicodeCharacter{2265}{\ensuremath{\ge}}`

var builtinVenues = []Venue{
	{Name: "generic", DocumentClass: `\documentclass[11pt]{article}`, Preamble: commonPreamble, Updated: templateUpdated},
	{Name: "arxiv", DocumentClass: `\documentclass[11pt]{article}`, Preamble: `\usepackage[margin=1in]{geometry}` + "\n" + commonPreamble, Updated: templateUpdated},
	{Name: "iclr2026", DocumentClass: `\documentclass{article}`, Preamble: `\IfFileExists{iclr2026_conference.sty}{\usepackage{iclr2026_conference,times}}{\usepackage[margin=1in]{geometry}\usepackage{times}}` + "\n" + commonPreamble, Updated: templateUpdated},
	{Name: "neurips2026", DocumentClass: `\documentclass{article}`, Preamble: `\IfFileExists{neurips_2026.sty}{\usepackage{neurips_2026}}{\usepackage[margin=1in]{geometry}}` + "\n" + commonPreamble, Updated: templateUpdated},
	{Name: "cvpr2026", DocumentClass: `\documentclass[10pt,twocolumn,letterpaper]{article}`, Preamble: `\IfFileExists{cvpr.sty}{\usepackage{cvpr}}{\usepackage[margin=0.75in]{geometry}}` + "\n" + commonPreamble, Updated: templateUpdated},
	{Name: "acl2026", DocumentClass: `\documentclass[11pt]{article}`, Preamble: `\IfFileExists{acl.sty}{\usepackage{acl}}{\usepackage[margin=1in]{geometry}}` + "\n" + commonPreamble, Updated: templateUpdated},
	{Name: "ieee-conf", DocumentClass: `\documentclass[conference]{IEEEtran}`, Preamble: `\usepackage{cite}` + "\n" + commonPreamble, Updated: templateUpdated},
}

// Venues returns a copy of every built-in venue template.
func Venues() []Venue {
	out := make([]Venue, len(builtinVenues))
	copy(out, builtinVenues)
	return out
}

// VenueByName looks up a built-in template. An empty name selects "generic".
func VenueByName(name string) (Venue, error) {
	key := strings.ToLower(strings.TrimSpace(name))
	if key == "" {
		key = "generic"
	}
	for _, v := range builtinVenues {
		if v.Name == key {
			return v, nil
		}
	}
	return Venue{}, fmt.Errorf("latex: unknown venue %q", name)
}
