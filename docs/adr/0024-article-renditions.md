# 0024. Render HTML, DOCX and PDF from the article, bound by digest

- **Status:** Accepted
- **Date:** 2026-12-09

## Context

draft wrote Markdown only. A reader who wants a PDF or a Word file converts
it with another tool, and the converted file carries none of the provenance:
`--verify` cannot say whether a PDF still holds what draft wrote, and the
claim IDs that tie each sentence to the ledger are lost. Plan item P1.8 (the
November audit's F18) asks for one model that every renderer reads, so
attribution is computed once rather than re-implemented per format.

## Decision

`internal/render` parses the saved article Markdown into a small model
(title, headings, paragraphs, lists, the Executive Summary quote, the lead
aside, rules; bold, italic, code and links) and writes it as HTML, DOCX or
PDF. `--format html,docx,pdf` writes `final/<stem>-final.<ext>` beside the
Markdown.

- **The Markdown stays the article.** The model is read from it, never the
  reverse; the article digest, the attribution offsets and the signature
  are all over the Markdown, and its bytes are unchanged.
- **Each rendition is bound by its own digest**, in a `renditions` list in
  the grounding assertion, omitted when no format is asked for. `--verify`
  accepts a rendition, checks the article as before, then the rendition's
  digest; a file the manifest does not record fails.
- **Claims travel with the text:** a `data-claim` span in HTML, a hidden
  bookmark per claim in DOCX, a named destination per claim in PDF, each
  named for the claim and the sentence.
- **No code dependency.** DOCX is written with `archive/zip` and
  `encoding/xml`, PDF by hand. The PDF embeds a subset of DejaVu Serif
  (regular, bold, italic, bold italic) and DejaVu Sans Mono for code: the
  2.34 files from TeX Live 2026, under the DejaVu licence
  (`LICENSES/LicenseRef-DejaVu.txt`), which permits embedding and
  redistribution. `internal/render` reads their widths and Unicode map and
  copies out the outlines an article uses, about 75 KB a PDF; the five
  files add about 1.7 MB to the binary. There is no shaping or kerning:
  one character, one glyph.
  The maintainer approved adding these five files by name on 2026-12-09,
  after seeing their licence, source, size and coverage (AGENTS.md
  section 11).
- **No substitution.** A character a format cannot carry (a control
  character in DOCX, a character DejaVu has no glyph for in the PDF) fails that
  format with the character named, rather than dropping or replacing a word
  of the article. The run still saves the Markdown and the other formats.
- **The lead aside is rebuilt, not passed through.** It is the one HTML the
  writer produces, and the unsafe-markup gate is a blocklist; the model
  keeps its text, paragraphs, lists, bold and italic, and each renderer
  writes its own markup.

## Alternatives considered

- **A Markdown, DOCX or PDF library.** Each adds a dependency tree (AGENTS.md
  section 11), and a general Markdown parser accepts far more than the
  writer is asked to produce; the model reads only that.
- **Courier, a standard font every reader carries.** No font to embed and
  one advance width, but it draws Windows-1252 only: of the six articles
  draft wrote on 2026-12-09, it refused five (η, χ, √, ′, 𝔰). Times and
  Helvetica cover the same set, and their widths come from Adobe metric
  files whose redistribution terms are not in this repository.
- **Noto Serif.** Same licence class, but it lacks ten of the twenty
  characters those articles hold beyond Windows-1252 (√, ≤, ∞, ↔ among
  them); DejaVu Serif lacks two, both mathematical letters.
- **Re-rendering to verify.** `--verify` could render the Markdown again and
  compare bytes. A renderer that changes in a later release would then fail
  every older rendition; a recorded digest does not.
- **A Markdown renderer from the model.** Markdown is already the source;
  writing it back out could only introduce a difference.

## Consequences

- Plan item P1.8's Markdown round trip is met by not touching the Markdown:
  no code path that writes it changed, and a manifest without renditions is
  byte-for-byte the same.
- A PDF of an article holding a character DejaVu cannot draw (CJK,
  mathematical letters such as 𝔰 and, until 2026-12-31, 𝑞) is refused; HTML and DOCX carry
  them. Of the six articles of 2026-12-09, one is refused.
- Scripts that need shaping (Arabic, Indic) would draw wrongly; DejaVu
  Serif has no glyphs for them, so they are refused today, and a font that
  adds them needs shaping first.
- *Changed on 2026-12-31:* a PDF is written for every new draft unless
  `--format` names other formats or `none`. The bold, italic and bold italic
  mathematical letters are drawn as the same letters in those faces, and
  copy out as ordinary letters; three zero-width characters are left out.
  Script, fraktur and the other alphabets are still refused. Of 35 digests of
  2026-12-31, four were refused before this and none after.
- *Changed again on 2026-12-31:* [ADR 0030](0030-pdf-for-every-reader.md)
  replaces what this record says of the PDF's fonts and refusals. All
  mathematical letters are drawn as they are, and copy out so.
- `--format` does not apply to `--review`, which edits an article that
  already exists.
- Output is deterministic: the same article gives the same bytes in every
  format, so anyone with the Markdown can check a rendition's digest.
