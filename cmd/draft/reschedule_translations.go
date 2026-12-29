// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/sebastienrousseau/draft/frontmatter"
)

// translationsFolder holds a day's translated articles, one folder a language.
const translationsFolder = "translations"

// frontmatterEnd closes a Markdown file's frontmatter.
const frontmatterEnd = "\n---\n"

// addTranslations adds to moves the translations of this set. A translation
// is named for its own title, so the name does not say whose it is; its feed
// links do, since they keep the address of the article it translates.
func addTranslations(p reschedulePlan, moves map[string]string) {
	address := regexp.MustCompile(`/` + regexp.QuoteMeta(p.oldStem) + `["/\s]`)
	oldDay, newDay := p.oldDate.Format("2006-01-02")+"-", p.newDate.Format("2006-01-02")+"-"
	for _, folder := range languageFolders(p.oldDay) {
		entries, _ := os.ReadDir(filepath.Join(p.oldDay, folder))
		for _, e := range entries {
			if e.IsDir() || filepath.Ext(e.Name()) != ".md" {
				continue
			}
			// One that cannot be read stays where it is.
			content, _ := os.ReadFile(filepath.Join(p.oldDay, folder, e.Name()))
			matter, _, found := strings.Cut(string(content), frontmatterEnd)
			if !found || !address.MatchString(matter+"\n") {
				continue
			}
			name := e.Name()
			if rest, dated := strings.CutPrefix(name, oldDay); dated {
				name = newDay + rest
			}
			moves[filepath.Join(folder, e.Name())] = filepath.Join(folder, name)
		}
	}
}

// languageFolders lists a day's translation folders, relative to the day.
func languageFolders(day string) []string {
	entries, _ := os.ReadDir(filepath.Join(day, translationsFolder))
	var folders []string
	for _, e := range entries {
		if e.IsDir() {
			folders = append(folders, filepath.Join(translationsFolder, e.Name()))
		}
	}
	return folders
}

// redateTranslation moves the dates in a translation's frontmatter and leaves
// its text alone. Any other file is returned as it is.
func redateTranslation(p reschedulePlan, path string, data []byte) []byte {
	if !strings.HasPrefix(path, translationsFolder+string(filepath.Separator)) {
		return data
	}
	matter, text, _ := strings.Cut(string(data), frontmatterEnd)
	return []byte(frontmatter.RewriteDates(matter, p.oldDate, p.newDate) + frontmatterEnd + text)
}
