# 0030. Write the PDF for every reader: tagged, archivable, in Beonux Sans

- **Status:** Accepted
- **Date:** 2026-12-31
- **Changed by:** [ADR 0031](0031-what-a-pdf-carries.md), which makes it PDF/A-4f

## Context

Every new draft has a PDF since 2026-12-31 ([ADR 0024](0024-article-renditions.md)).
It looked like text and said nothing else about itself: no structure, no
reading order, no links a screen reader could describe. veraPDF found nine
different faults in one digest against PDF/UA-2 and PDF/A-4f. Tables, code and
flowcharts stood in it as the characters of their Markdown, in the HTML and
the DOCX too.

The owner asked for PDFs that are accessible, ready to print on A4, set to the
quality of Apple's Style Guide, and with every document property filled in.

## Decision

- **Three standards, checked by a program that is not ours.** The file is PDF
  2.0 and declares PDF/UA-2 (ISO 14289-2), the accessibility level of
  Well-Tagged PDF 1.0 and PDF/A-4 (ISO 19005-4). `TestThePDFPassesVeraPDF`
  runs veraPDF for all three where it is installed; our own tests hold the
  structure where it is not.
- **Structure is built with the layout.** Every text drawn belongs to one
  element of the tree; what is only decoration is an artifact. A test fails if
  a page draws anything outside both.
- **Tables, code and flowcharts are blocks of the model**, so all three
  formats have them. A table's header names its columns. A Mermaid flowchart
  is written as its arrows, one a line ("Consent withdrawn → Payment held"),
  because a reader can follow that with or without seeing it. A diagram of
  another kind keeps its source, as code.
- **Every property a viewer lists, and none invented.** Title, author,
  description, keywords, rights, dates, producer, identifiers and the
  article's own facts (its hash, engine and model) are in the XMP packet. What
  nobody told draft is left out: without `[site]` a PDF has no author and its
  copyright status is unknown. It does not claim PDF/X, PDF/VT or PDF/E.
- **Set in Beonux Sans**, the maintainer's own family, which is adapted from
  Inter: four faces, one of Beonux Sans Mono and Beonux Sans Math, copied
  unchanged from beonux-fonts at `86ebefc` under the SIL Open Font License
  1.1. DejaVu Serif stays, for the 1,000 or so characters the others lack. The
  maintainer named the fonts on 2026-12-31. The files take 2.5 MB of the
  binary, where DejaVu's took 1.7 MB.
- **Kerning is read from the font.** There is still no shaping.

## Alternatives considered

- **Inter itself**, from its own releases. The same letters, by the people who
  draw them; the owner chose their own family.
- **Chrome, LaTeX or a PDF library** to make the file. Each is a dependency
  (AGENTS.md section 11), and the first two have to be installed by whoever
  runs draft.
- **PDF/UA-1 on PDF 1.7**, which more checkers know. It is the older standard;
  readers that do not know PDF 2.0 still open the file and read its tags.
- **A document information dictionary beside the XMP**, for old viewers.
  PDF/A-4 forbids one.
- **A flowchart as a drawing alone.** A picture needs a description beside it to
  be accessible, and the steps are that description. Since 2026-12-31 a PDF has
  both: the drawing, a picture that says where its steps are, and the steps. A
  chart that goes in a circle, or does not fit the page, has its steps only.

## Consequences

- **A program checks only part of accessibility.** Whether the reading order
  makes sense, or a link's words say where it goes, is for people. draft's
  PDFs have been read by no one with a screen reader yet.
- Viewers that read only the old dictionary, `pdfinfo` among them, show no
  title or author. Acrobat reads the XMP.
- The file is not linearised, so "Fast Web View" says No. At about 70 KB there
  is nothing to win.
- The same article, configuration and time give the same bytes. The time is the
  run's, so a PDF written again later differs in its dates.
- Text a font lacks (CJK) still refuses the PDF, with the character named.
- beonux-fonts has no release yet, and its letter widths can change before
  0.1.0. The copies here are pinned, so an update is our change to make.
