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

var templateUpdated = time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)

var builtinVenues = []Venue{
	{Name: "generic", DocumentClass: `\documentclass[11pt]{article}`, Preamble: `\usepackage[utf8]{inputenc}` + "\n" + `\usepackage{hyperref}`, Updated: templateUpdated},
	{Name: "arxiv", DocumentClass: `\documentclass[11pt]{article}`, Preamble: `\usepackage[margin=1in]{geometry}` + "\n" + `\usepackage{hyperref}`, Updated: templateUpdated},
	{Name: "iclr2026", DocumentClass: `\documentclass{article}`, Preamble: `\usepackage{iclr2026_conference,times}` + "\n" + `\usepackage{hyperref}`, Updated: templateUpdated},
	{Name: "neurips2026", DocumentClass: `\documentclass{article}`, Preamble: `\usepackage{neurips_2026}` + "\n" + `\usepackage{hyperref}`, Updated: templateUpdated},
	{Name: "cvpr2026", DocumentClass: `\documentclass[10pt,twocolumn,letterpaper]{article}`, Preamble: `\usepackage{cvpr}` + "\n" + `\usepackage{hyperref}`, Updated: templateUpdated},
	{Name: "acl2026", DocumentClass: `\documentclass[11pt]{article}`, Preamble: `\usepackage{acl}` + "\n" + `\usepackage{hyperref}`, Updated: templateUpdated},
	{Name: "ieee-conf", DocumentClass: `\documentclass[conference]{IEEEtran}`, Preamble: `\usepackage{cite}` + "\n" + `\usepackage{hyperref}`, Updated: templateUpdated},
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
