# 0031. A PDF carries its provenance and leads to its original

- **Status:** Accepted
- **Date:** 2026-12-31

## Context

A PDF travels without the folder it was made in. Whoever is sent one has no
manifest, no Markdown and no way back to the source, and on paper not even a
link. The owner asked for PDF/A-4f, the archive format that may carry files,
and for a QR code to the owner's site or to the original document.

## Decision

- **One code, to the original if its address is known, else to the publisher's
  site.** The owner chose this over two codes and over always the site. The
  address is known when the article has one source that was fetched, or that
  is an arXiv preprint by its own stamp. A DOI on a first page may be a cited
  work's, so it does not count. With no address, one
  longer than a code holds or one the fonts cannot draw, there is no code.
- **The address stands beside the code**, as a link and in letters, and the
  code is a figure whose description says what it opens.
- **The PDF is PDF/A-4f and carries two files**: `article.md`, the article as
  written, and `provenance.json`, which says which of its sentences rest on a
  claim that draft verified.
- **The record leaves out the source's words.** The owner chose this. Anyone
  who has the PDF can open its files, and the source may not be public. A
  claim is named by its identifier, which is made from its quotation, so
  somebody with the source can check it. Source file names are left out too.
- **The encoder is ours** (`internal/qr`): bytes, error correction level M,
  up to 213 of them. AGENTS.md section 11 asks for no new dependency, and it
  is about 350 lines over a public standard.

## Alternatives considered

- **The full attribution, quotations included.** A reader could check each
  sentence from the PDF alone, and an unpublished source would leak with it.
- **The C2PA manifest inside the PDF.** It holds the PDF's own hash, which
  cannot be inside the file it is the hash of.
- **The article's own page on the site.** It may not exist yet, or ever, when
  the PDF is written.

## Consequences

- The codes of all ten sizes were read by Apple's Vision on 2026-12-31, and
  their hash is a test. The owner's telephone read one from a printed page.
- The record is not signed. It shows what draft wrote, not that nobody changed
  the PDF since; `draft --verify` checks that against the manifest.
- A PDF is a few KB larger.
