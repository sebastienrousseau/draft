# 0019. Read HTML and EPUB with the standard library and a tokenizer of our own

- **Status:** Accepted
- **Date:** 2026-12-04

## Context

Web pages and books could not be sources (F16). The implementation plan
named `golang.org/x/net/html` for HTML. It is not in the module graph
today, and the Go vulnerability database lists 37 advisories against
`golang.org/x/net` as a module. The repository's rule is to build a
capability in-house unless a dependency is clearly the safer choice, and
the maintainer chose the standard library.

The first candidate was `encoding/xml` in its non-strict mode, which has
HTML settings (`AutoClose`, `HTMLEntity`). A probe on typical markup
refuted it: it stops with an error at an unquoted attribute holding a dot
(`src=x.png`), at a bare `<` in prose (`5 < 6`), at the end tags it
closes out of order, and at a `<` inside a script. A reader that stops at
the first of those loses most of a real page.

## Decision

**HTML** is read by a small tokenizer in `internal/pdf/html.go`, not a
parser: draft needs a page's text, not its tree. It passes over comments,
declarations and raw-text elements (`script`, `style`, `title` and the
like) to their end tag; drops page furniture (`head`, `nav`, `aside`,
`footer`, `form`, `svg`, `noscript` and the like); turns block elements
into paragraph breaks and `h1` to `h6` into Markdown headings; decodes
entities with the standard library's `html.UnescapeString`, which knows
every HTML5 named entity. Where a page marks its content with `main` or
`article` and that holds text, only that is kept, as a reader view would.
Anything that is not a tag, such as `5 < 6`, is text.

**EPUB** is opened with `archive/zip`. `META-INF/container.xml` and the
package file are strict XML, read with `encoding/xml`; the spine gives the
reading order, and each chapter goes through the HTML reader. An
encrypted book (DRM) is refused by name. What may be unpacked is capped at
the source size limit, so a small archive that expands to gigabytes is
refused rather than read.

Both end in `NormaliseSpace`, which strips invisible characters.

## Alternatives considered

- **`golang.org/x/net/html`.** It implements the HTML5 parsing algorithm,
  so a page parses as a browser would. It is a new module with a long
  advisory history, for a task that needs text, not a tree.
- **`encoding/xml` in non-strict mode.** Refuted by the probe above.

## Consequences

- No dependency is added; `go.mod` and `go.sum` are unchanged.
- A page is read more loosely than a browser would: implied end tags are
  not inferred, so an unclosed `nav` or `footer` swallows the rest of the
  page. Each claim is still verified against the text produced, so a
  misread page loses claims and cannot gain one.
- A page whose text is built by a script reads as empty; draft reports it
  as having no text.
- `FuzzHTMLReader` holds the reader to never panicking and never letting
  text in a script or a `nav` through.
