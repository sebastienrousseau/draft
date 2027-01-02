// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package frontmatter

import (
	"testing"
	"time"
)

// Every key Override is asked for lands in its own field, so a draft.toml
// [site] key or DRAFT_SITE_* variable cannot fill the wrong one.
func TestSiteOverrideSetsEveryKeyInItsField(t *testing.T) {
	file := map[string]string{
		"base-url": "https://example.org", "cdn": "https://cdn.example.org", "name": "Example",
		"short-name": "Ex", "email": "ed@example.org", "twitter": "@ex",
		"location": "London", "disclosure": "Independent", "measurement-id": "G-1",
		"author-title": "Editor", "copyright-url": "https://example.org/terms",
	}
	got := Site{}.Override(func(k string) string { return file[k] })
	want := Site{
		BaseURL: "https://example.org", CDN: "https://cdn.example.org", Name: "Example",
		ShortName: "Ex", Email: "ed@example.org", TwitterHandle: "@ex",
		Location: "London", Disclosure: "Independent", MeasurementID: "G-1",
		AuthorTitle: "Editor", CopyrightURL: "https://example.org/terms",
	}
	if got != want {
		t.Errorf("Override = %+v, want %+v", got, want)
	}
}

// A stem that is only a date gives the date and no slug, rather than a slug
// made of the date.
func TestAStemThatIsOnlyADateHasNoSlug(t *testing.T) {
	slug, date := identityFromStem("2024-05-06-", time.Time{})
	if slug != "" || !date.Equal(time.Date(2024, 5, 6, 0, 0, 0, 0, time.UTC)) {
		t.Errorf("identityFromStem = %q, %v", slug, date)
	}
}

// Shortening keeps whole sentences that fit, and a full stop inside a number
// is not a sentence end.
func TestShortenKeepsWholeSentences(t *testing.T) {
	if got := shorten("Version 3.5 shipped. It is faster than before.", 24); got != "Version 3.5 shipped." {
		t.Errorf("shorten = %q", got)
	}
	if end := sentenceEnd("3.5", 1); end != 0 {
		t.Errorf("sentenceEnd inside a number = %d", end)
	}
}
