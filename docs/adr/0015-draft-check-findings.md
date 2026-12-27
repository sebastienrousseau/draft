# 0015. `draft check` calls a reference fabricated only on a false identifier

- **Status:** Accepted
- **Date:** 2026-11-29

## Context

`draft check` verifies manuscripts draft did not write. Its findings will
be read as accusations: a venue desk-rejecting a paper, a reviewer
doubting an author. A verifier that calls real references fabricated is
worse than none. Two of its judgements are hard: whether an entry no
lookup knows was made up, and whether a cited work supports its sentence.

Lookups miss real works. Crossref has no record of a DataCite DOI
(Zenodo, figshare), of most books, or of web pages; on 40 sampled entries
in v0.0.54, 9 were not found and 7 of those were real. And the support
check, run on the PaperOrchestra paper against the full texts of the works
it cites, found no supporting passage for 33 of 39 citations, though the
paper's citations are presumably right: a citing sentence mixes what the
work says with the author's view of it.

## Decision

- `REF-FABRICATED` needs the entry's own identifier to be false: a DOI the
  DOI system's handle API (`doi.org`, which knows every registration
  agency) says was never issued, or an arXiv id with no paper. An entry
  without an identifier that no lookup knows is `REF-UNVERIFIABLE`, a
  warning. When the DOI system cannot be asked, a DOI no lookup knows is
  unverifiable, not fabricated.
- `REF-MISMATCH` is an identifier that a lookup returns a record for, which
  `resolve.Match` says is not the entry.
- `REF-DETAILS` (added in v0.0.61) is a work that was found and whose record
  differs from the entry: a year two or more apart, title words replaced by
  others, or authors left out of a list without "et al.". It is a warning,
  since a record can be the one that is wrong, and says what differs so a
  person can check. A one-year gap (online and print dates), a subtitle left
  out, accents and spelling are not reported. Since v0.0.62 it also covers
  one or two authors the record does not have, another conference, a volume or
  first page that differs within one venue, and a DOI that was never issued on
  a work that exists. Volume and pages are not compared across venues, since a
  paper can have a conference version and a journal version. Since v0.0.63 it
  is also a journal whose name has nothing of the record's, when entry and
  record share an identifier, or the volume and first page. An author with two
  letters side by side swapped is reported too, and so is another word inside a
  title that is the record's on both sides of it. Any other difference in a name
  can be another way to write it, and a title that differs at an end can be one
  the parser misread, so neither is. A year later than arXiv's own record is
  not reported since then either: that record keeps the year of the preprint.
- `REF-NOT-IN-JOURNAL` (added in v0.0.62) is an entry with no DOI or arXiv id
  that no lookup knows and whose journal lacks it. Crossref must list exactly
  one journal of that name, hold at least 20 of its works for the entry's year
  and some for the years on both sides, and return no title near the entry's
  from those years. When it returns nothing, it is asked again without the
  title, to tell a journal it cannot search from a title it has no word of. It
  is a warning, not `REF-FABRICATED`: a title registered in another language
  would look the same. Since v0.0.63 it is also an entry whose journal Crossref
  holds too little of around that year, when at least five of the first 20
  later works have a volume and all are in lower ones than the entry's.
- `CITE-UNSUPPORTED` is a warning, a list to check by hand, and fails a run
  only at `--fail-on unsupported`. Each one carries what the model answered:
  no passage found, or a quote the work does not contain.
- The default `--fail-on fabricated` exits 1 only on `REF-FABRICATED` and
  `REF-MISMATCH`, the two findings a fixed rule proves.
- A lookup that could not be asked makes the check incomplete, exit 3,
  never clean, unless `--offline` says local sources are all there is.

## Alternatives considered

- **Fabricated when every lookup says not found.** Lost on the 7 real
  entries of 9 not found in v0.0.54's sample.
- **`CITE-UNSUPPORTED` as an error, as the plan had it.** Lost on the
  PaperOrchestra run: an error the tool raises on most correct citations
  teaches users to ignore it.
- **A title-similarity threshold for fabrication (no match above 0.5).**
  Lost because a preprint retitled for publication falls below it, and a
  fabricated entry with a real paper's title passes it.

## Consequences

- `draft check` will miss a fabricated entry that carries no identifier,
  or a real DOI of a different paper with a matching title. The first is
  reported as unverifiable, so it is still in front of the reader.
- The precision and recall of `REF-FABRICATED` are not measured; the
  labelled set (WP-E3.4) needs DraftBench's annotators.
- The support check's verdicts need human review until DraftBench measures
  how often the model is wrong.
