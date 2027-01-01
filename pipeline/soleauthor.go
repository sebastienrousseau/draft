// SPDX-FileCopyrightText: 2027 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"regexp"
	"strings"
)

// anotherName is what follows an author's name on a page that has a second one:
// the signs and numbers of the first, a comma or "and", and the rest of that line
// and of the next.
const anotherName = `[^\p{L}]*(?:[,·&]\s*|\band\s+)(\p{Lu}[^\n]*)(?:\n([^\n]*))?`

var (
	plainHyphen = strings.NewReplacer("‐", "-", "‑", "-")
	// anAddress is in a line that says where an author works, not with whom.
	anAddress = regexp.MustCompile(`\b(?:Building|College|Department|Hospital|Institute|Road|School|Street|University)\b`)
)

// citedHere opens the line in which a journal says how to cite the paper.
const citedHere = `(?:Citation|[Cc]ite this article):\s+`

// initialsAre are the initials that follow a surname in a citation: "Abumalloh
// RA," of a record that says "Abumalloh Rabab Ali" (PMC13750939).
const initialsAre = ` \p{Lu}(?:-?\p{Lu}){0,3}`

// alone reports whether the page names its author and nobody else. one is what
// the record or the line of names says. How the journal cites the paper, or
// heads its page ("Kang BMC Genomics", "Kang et al."), goes before it.
func (s sourceInfo) alone(one bool) bool {
	head, name := plainHyphen.Replace(s.head), regexp.QuoteMeta(s.Author)
	if m := regexp.MustCompile(citedHere + name + initialsAre + `([,.]| \()`).FindStringSubmatch(head); m != nil {
		return m[1] != ","
	}
	if m := regexp.MustCompile(`(?m)^` + name + ` (?:(et al)|\p{Lu}[\p{L} ]+\n\(20\d\d\) \d)`).FindStringSubmatch(head); m != nil {
		return m[1] == ""
	}
	// With a name before it: "(McAvoy and Allen, 2021)" is a work the text cites.
	for _, m := range regexp.MustCompile(`\p{L}\.? `+name+anotherName).FindAllStringSubmatch(head, -1) {
		if !anAddress.MatchString(m[1]) || authorLine.MatchString(m[2]) {
			return false
		}
	}
	return one
}

// surnameOf is the last word of a name. It is the first where the last is an
// initial, "Kaufhold Stephan P." (PMC13692775), or the page cites it so.
func surnameOf(name []string, head string) string {
	first, last := name[0], name[len(name)-1]
	if strings.HasSuffix(last, ".") || regexp.MustCompile(citedHere+regexp.QuoteMeta(first)+initialsAre+`[,.]`).MatchString(head) {
		return first
	}
	return last
}
