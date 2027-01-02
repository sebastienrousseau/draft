// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package render

import (
	"fmt"
	"strings"
	"testing"

	"github.com/sebastienrousseau/draft/provenance"
)

// attributed is article with its first section sentence resting on two
// claims, as provenance.Attribute would record it.
func attributed() (string, provenance.Attribution) {
	s := "The system reached 0.82 on the test set [1]."
	at := strings.Index(article, s)
	return article, provenance.Attribution{Sentences: []provenance.Sentence{
		{Index: 4, Text: s, Start: at, End: at + len(s), Claims: []string{"c0123456789", "cabcdefabcd"}},
	}}
}

func TestHTMLSentenceSpansCarryClaimIDs(t *testing.T) {
	body, att := attributed()
	out, err := Render(HTML, body, att, Meta{Lang: "en-GB"})
	if err != nil {
		t.Fatal(err)
	}
	html := string(out)
	for _, want := range []string{
		"<!DOCTYPE html>\n<html lang=\"en-GB\">",
		"<title>The Result That Holds</title>",
		"<h1>The Result That Holds</h1>",
		`<p><span data-claim="c0123456789 cabcdefabcd" data-sentence="4">The system reached 0.82 on the test set [1].</span> It held <em>across</em> runs, as <code>seed=3</code> shows.</p>`,
		`<aside class="post-lead"><p><strong>TL;DR.</strong> A grounded look.</p>`,
		"<blockquote><p><strong>Executive Summary</strong></p>\n<ul>\n<li>The system reached 0.82 on the test set.</li>\n</ul>\n</blockquote>",
		`<ol start="3">`,
		`<a href="https://doi.org/10.1/x">the paper</a>`,
		"<h3>Detail</h3>",
	} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %q in\n%s", want, html)
		}
	}
}

// Text is escaped everywhere, the title and an attribute value included, so
// a document cannot write markup into a rendition.
func TestHTMLEscapesEverything(t *testing.T) {
	body := "# A <b>&\"</b>\n\nx < y & [z](https://e.org/?a=\"b\"&c) `<i>`\n"
	out, err := Render(HTML, body, provenance.Attribution{}, Meta{Lang: `en"><script>`})
	if err != nil {
		t.Fatal(err)
	}
	html := string(out)
	for _, bad := range []string{"<b>", "<i>", "<script>", `"b"`} {
		if strings.Contains(html, bad) {
			t.Errorf("unescaped %q in\n%s", bad, html)
		}
	}
	if !strings.Contains(html, `<a href="https://e.org/?a=&#34;b&#34;&amp;c">z</a>`) {
		t.Errorf("link not escaped as expected:\n%s", html)
	}
}

func TestHTMLWithoutLangOrTitle(t *testing.T) {
	out, err := Render(HTML, "Text only.\n\n---\n", provenance.Attribution{}, Meta{})
	if err != nil {
		t.Fatal(err)
	}
	if html := string(out); !strings.Contains(html, "<html>") || strings.Contains(html, "<h1>") || !strings.Contains(html, "<hr>") {
		t.Errorf("got\n%s", html)
	}
}

func TestRenderRefusesWhatItCannotRender(t *testing.T) {
	if _, err := Render(HTML, "bad \xff byte", provenance.Attribution{}, Meta{}); err == nil || !strings.Contains(err.Error(), "UTF-8") {
		t.Errorf("invalid UTF-8: %v", err)
	}
	if _, err := Render("rtf", "x", provenance.Attribution{}, Meta{}); err == nil || !strings.Contains(err.Error(), "rtf") {
		t.Errorf("unknown format: %v", err)
	}
}

// Rendering twice gives the same bytes, so a rendition's digest in the
// manifest can be checked by anyone with the article.
func TestRenderIsDeterministic(t *testing.T) {
	body, att := attributed()
	for _, f := range Formats() {
		a, errA := Render(f, body, att, Meta{Lang: "en-GB"})
		b, errB := Render(f, body, att, Meta{Lang: "en-GB"})
		if errA != nil || errB != nil || string(a) != string(b) {
			t.Errorf("%s: not deterministic (%v, %v)", f, errA, errB)
		}
	}
}

func TestAnUnknownFormatNamesTheChoices(t *testing.T) {
	for in, want := range map[string]string{"": "[]", "html": "[html]", " pdf , html,pdf": "[pdf html]", "docx,html,pdf": "[docx html pdf]"} {
		got, err := ParseFormats(in)
		if err != nil || fmt.Sprint(got) != want {
			t.Errorf("ParseFormats(%q) = %v, %v; want %s", in, got, err, want)
		}
	}
	for _, in := range []string{"rtf", "html,,pdf", "HTML"} {
		if _, err := ParseFormats(in); err == nil || !strings.Contains(err.Error(), "html, docx or pdf") {
			t.Errorf("ParseFormats(%q) = %v", in, err)
		}
	}
}
