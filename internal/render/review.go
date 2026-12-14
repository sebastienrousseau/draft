// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package render

import (
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"html"
	"strings"

	"github.com/sebastienrousseau/draft/provenance"
)

// ReviewInput is what the review page shows: one text's sentences with the
// claims each rests on, and the digest a decisions file must name.
type ReviewInput struct {
	Stem          string
	ArticleSHA256 string
	Attribution   provenance.Attribution
	// Note says how the attribution was obtained when it is not the one
	// draft wrote for this text; empty when it is.
	Note string
}

// reviewStyle and reviewScript are the page's only style and script. The
// policy names them by hash, so nothing else on the page can run or restyle
// it, whatever the sentences and quotes contain.
const reviewStyle = `body{margin:0 auto;max-width:48rem;padding:2rem 1rem;font:1rem/1.5 system-ui,sans-serif}` +
	`ol{padding-left:2rem}li{margin:1rem 0;padding:.5rem .75rem;border-left:4px solid #999}` +
	`li.grounded{border-color:#2a7}li.numbers{border-color:#c33}blockquote{margin:.25rem 0 .25rem 1rem;color:#444}` +
	`.note{padding:.5rem;border:1px solid #c90}.warn{color:#c33}input[type=text]{width:100%}`

const reviewScript = `document.getElementById("save").addEventListener("click",function(){` +
	`var b=document.body,out=[];` +
	`document.querySelectorAll("li[data-i]").forEach(function(li){` +
	`var i=li.dataset.i,v=li.querySelector("input[name=v"+i+"]:checked");` +
	`if(!v)return;` +
	`out.push({index:+i,text:li.querySelector(".text").textContent,verdict:v.value,note:li.querySelector("input[name=n"+i+"]").value});});` +
	`var a=document.createElement("a");` +
	`a.href=URL.createObjectURL(new Blob([JSON.stringify({schema:1,article_sha256:b.dataset.sha256,sentences:out},null,2)+"\n"],{type:"application/json"}));` +
	`a.download=b.dataset.stem+"-decisions.json";a.click();` +
	`document.getElementById("status").textContent=out.length+" decisions saved as "+a.download;});`

// ReviewPage writes a self-contained page for reviewing a text sentence by
// sentence: each with its claims and quotes, and a verdict and note the
// reviewer saves as a decisions file for draft --attest --decisions.
func ReviewPage(in ReviewInput) []byte {
	var b strings.Builder
	esc := html.EscapeString
	fmt.Fprintf(&b, "<!DOCTYPE html>\n<html>\n<head>\n<meta charset=\"utf-8\">\n<meta name=\"viewport\" content=\"width=device-width, initial-scale=1\">\n")
	fmt.Fprintf(&b, "<meta http-equiv=\"Content-Security-Policy\" content=\"default-src 'none'; script-src %s; style-src %s; base-uri 'none'; form-action 'none'\">\n", cspSource(reviewScript), cspSource(reviewStyle))
	fmt.Fprintf(&b, "<title>Review: %s</title>\n<style>%s</style>\n</head>\n", esc(in.Stem), reviewStyle)
	fmt.Fprintf(&b, "<body data-sha256=\"%s\" data-stem=\"%s\">\n<h1>Review: %s</h1>\n", esc(in.ArticleSHA256), esc(in.Stem), esc(in.Stem))
	fmt.Fprintf(&b, "<p>%s Text SHA-256 %s.</p>\n", summary(in.Attribution.Sentences), esc(in.ArticleSHA256))
	if in.Note != "" {
		fmt.Fprintf(&b, "<p class=\"note\">%s</p>\n", esc(in.Note))
	}
	claims := map[string]provenance.Claim{}
	for _, c := range in.Attribution.Claims {
		claims[c.ID] = c
	}
	b.WriteString("<ol start=\"0\">\n")
	for _, s := range in.Attribution.Sentences {
		reviewSentence(&b, s, claims)
	}
	b.WriteString("</ol>\n<p><button id=\"save\" type=\"button\">Save decisions</button> <span id=\"status\"></span></p>\n")
	b.WriteString("<noscript><p class=\"warn\">Saving decisions needs JavaScript.</p></noscript>\n")
	fmt.Fprintf(&b, "<script>%s</script>\n</body>\n</html>\n", reviewScript)
	return []byte(b.String())
}

// cspSource names an inline script or style by its digest, as a
// Content-Security-Policy source.
func cspSource(s string) string {
	sum := sha256.Sum256([]byte(s))
	return "'sha256-" + base64.StdEncoding.EncodeToString(sum[:]) + "'"
}

// summary counts the sentences that rest on a claim and those that carry a
// number no claim contains.
func summary(sentences []provenance.Sentence) string {
	grounded, numbers := 0, 0
	for _, s := range sentences {
		if len(s.Claims) > 0 {
			grounded++
		}
		if len(s.UngroundedNumbers) > 0 {
			numbers++
		}
	}
	rests := "rest"
	if grounded == 1 {
		rests = "rests"
	}
	carries := "carry"
	if numbers == 1 {
		carries = "carries"
	}
	return fmt.Sprintf("%d sentences: %d %s on a claim, %d %s a number found in no claim.", len(sentences), grounded, rests, numbers, carries)
}

// reviewSentence writes one sentence: its text, its claims with their
// quotes, the numbers no claim holds, and the verdict and note controls.
func reviewSentence(b *strings.Builder, s provenance.Sentence, claims map[string]provenance.Claim) {
	esc := html.EscapeString
	class := "framing"
	switch {
	case len(s.UngroundedNumbers) > 0:
		class = "numbers"
	case len(s.Claims) > 0:
		class = "grounded"
	}
	fmt.Fprintf(b, "<li class=\"%s\" data-i=\"%d\">\n<p class=\"text\">%s</p>\n", class, s.Index, esc(s.Text))
	if n := len(s.Claims); n > 0 {
		label := "claims"
		if n == 1 {
			label = "claim"
		}
		fmt.Fprintf(b, "<details><summary>%d %s</summary>\n", n, label)
		for _, id := range s.Claims {
			c, ok := claims[id]
			if !ok {
				fmt.Fprintf(b, "<p>%s: not in the attribution file</p>\n", esc(id))
				continue
			}
			fmt.Fprintf(b, "<p>%s</p>\n<blockquote>%s</blockquote>\n", esc(c.Claim), esc(c.Quote))
		}
		b.WriteString("</details>\n")
	}
	for _, num := range s.UngroundedNumbers {
		fmt.Fprintf(b, "<p class=\"warn\">%s: found in no verified claim</p>\n", esc(num))
	}
	fmt.Fprintf(b, "<label><input type=\"radio\" name=\"v%d\" value=\"accept\"> Accept</label>\n", s.Index)
	fmt.Fprintf(b, "<label><input type=\"radio\" name=\"v%d\" value=\"flag\"> Flag</label>\n", s.Index)
	fmt.Fprintf(b, "<input type=\"text\" name=\"n%d\" placeholder=\"Note\" aria-label=\"Note on sentence %d\">\n</li>\n", s.Index, s.Index)
}
