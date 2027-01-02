# The `draft check` report

`draft check --json` writes one report per manuscript, as a JSON object
per line. Its shape is `draft.check-report/v1`, given as a JSON Schema in
[`docs/schemas/check-report-v1.json`][schema]; the schema is the contract.
A later change to it that drops or renames a field is a breaking change
under the [stability guarantees](../README.md#stability-guarantees), and
adding a field or a finding code is not.

```json
{
  "schema": "draft.check-report/v1",
  "source": "paper.pdf",
  "generator": "draft 0.0.56",
  "summary": {
    "references": 42, "cited": 39, "resolved": 36, "unavailable": 0,
    "unchecked": 0, "supported": 21, "errors": 1, "warnings": 4
  },
  "findings": [
    {
      "code": "REF-MISMATCH",
      "severity": "error",
      "reference": "B. Jones. Caching at scale. Commun. ACM 12, 2021. doi:10.1145/363235.363259",
      "reason": "the entry's identifier names a different work",
      "evidence": "https://doi.org/10.1145/363235.363259: \"An axiomatic basis for computer programming\" by Hoare"
    }
  ],
  "unavailable": false
}
```

## Fields

- `summary` counts the reference-list entries (`references`), those a
  citation names (`cited`), and how resolution went: `resolved`,
  `unavailable` (a lookup could not be asked) and `unchecked` (no lookup
  ran, or `--offline` and no local source knew the entry). `supported` is
  the citations a quote from the cited work verified.
- `findings` are errors first, then warnings, each in line order. `line`
  is the line of the extracted text, from 1; a finding about the reference
  list as a whole has none. `page` is the page that line is on, from 1, for
  a PDF read with pdftotext, which marks where each page ends; it is absent
  for a manuscript without pages (Markdown, TeX, a Docling conversion).
  `sentence` is the citing sentence, `reference` the entry as the list
  gives it, and `evidence` what the finding rests on: a record's address,
  or the quote.
- `unavailable` is true when a lookup could not be asked about some
  reference and `--offline` was not given. The report is then incomplete,
  and `draft check` exits 3 unless it found something at the `--fail-on`
  level.
- `notes` say what was not checked: no reference list was found, no model was
  available for the support check, no citation of a listed entry was
  recognised, or the citations are superscript numbers, which show that an
  entry is cited but not where. In the last two cases an entry nobody cites is not a finding.

## Finding codes

| Code                 | Severity | Rule                                                                                                                                                                                                                                                                                                                                                                                                                                                                     |
| -------------------- | -------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| `REF-FABRICATED`     | error    | The entry's DOI is unknown to `doi.org`, which knows every registration agency, or arXiv or PubMed has no record with its number                                                                                                                                                                                                                                                                                                                                         |
| `REF-MISMATCH`       | error    | A lookup returned a record at the entry's DOI, arXiv id, PubMed number or link that is not the entry (`resolve.Match`), whether or not the title is found elsewhere                                                                                                                                                                                                                                                                                                      |
| `REF-RETRACTED`      | error    | The resolved record is retracted: Crossref `updated-by` of type retraction, or OpenAlex `is_retracted`                                                                                                                                                                                                                                                                                                                                                                   |
| `CITE-DANGLING`      | error    | A citation marker names no entry: a number or key that none, or several, match, or an author and year that none match                                                                                                                                                                                                                                                                                                                                                    |
| `QUOTE-UNSOURCED`    | error    | A quotation of three words or more is not in the cited work's full text                                                                                                                                                                                                                                                                                                                                                                                                  |
| `INJECTION`          | error    | A line carries invisible characters, or text addressed to a model reading the manuscript; five or more words in a row that a PDF holds and its page does not show are a warning                                                                                                                                                                                                                                                                                          |
| `CITE-UNSUPPORTED`   | warn     | The cited work's full text was read and no quote from it verifies for the sentence; a list to check by hand, and an exit 1 at `--fail-on unsupported`                                                                                                                                                                                                                                                                                                                    |
| `NUM-UNSOURCED`      | warn     | A number in a citing sentence is not in the cited work's full text; with `--data`, any number not in the data file is an error                                                                                                                                                                                                                                                                                                                                           |
| `REF-DETAILS`        | warn     | The record differs: a year it was not published in, title words replaced, dropped or added, an author misspelt, added, swapped, listed in another order, or left out without "et al.", another journal, conference, city, publisher, volume or first page, or a DOI nobody issued; or the entry's link has a publisher's address at another site, or leads to no page; or no lookup has its title and its authors have another paper at that conference that year        |
| `REF-NOT-IN-JOURNAL` | warn     | An entry with no identifier, unknown to every lookup, whose journal has no title near its own around that year in Crossref, or was at another volume that year, a lower one later or a higher one before; or an entry whose conference has papers of that year in Crossref and none with its title. Also one its venue's own list (NeurIPS, ICML, ICLR, JMLR) does not have for its year, or has in another volume, and one said to be on arXiv that arXiv does not have |
| `REF-AMBIGUOUS`      | warn     | Two records match the entry                                                                                                                                                                                                                                                                                                                                                                                                                                              |
| `REF-UNVERIFIABLE`   | warn     | No lookup has a record of the entry and its identifier is not shown false; often a book or report                                                                                                                                                                                                                                                                                                                                                                        |
| `REF-UNCITED`        | warn     | No citation names an entry of the manuscript's own list                                                                                                                                                                                                                                                                                                                                                                                                                  |
| `CITE-WEAK`          | warn     | Only the cited work's abstract was read, and it does not state the sentence                                                                                                                                                                                                                                                                                                                                                                                              |
| `HEDGE-UPGRADE`      | warn     | The verified quote hedges ("may", "suggests") and the sentence does not                                                                                                                                                                                                                                                                                                                                                                                                  |

Years are not held to a cited work or a data file: a sentence states them
about the work, not from it.

## SARIF

`--sarif` writes the same findings as SARIF 2.1.0, one run per
manuscript, each code a rule, so GitHub code scanning can show them on a
pull request. A finding with a line has a region; the message carries the
reason, the entry and the evidence.

[schema]: https://github.com/sebastienrousseau/draft/blob/main/docs/schemas/check-report-v1.json
