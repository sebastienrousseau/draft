# draft/refs

Reads a source's reference list into records a citation can point at, the
citation markers in a quote into the records they name, and BibTeX files;
`refs/resolve` decides whether a record names a real work, and `refs/support`
whether the work says what the citing claim says.

[![Go reference](https://img.shields.io/badge/go.dev-reference-00ADD8?style=flat-square&logo=go&logoColor=white)](https://pkg.go.dev/github.com/sebastienrousseau/draft/refs)
[![Website](https://img.shields.io/badge/draftlib.com-ff6b5a?style=flat-square)](https://draftlib.com)

Every field is read from the entry's own text by a fixed rule and is a
stretch of that text: a DOI, an arXiv id, a year, a title and a first author
are found in the entry or not at all. Nothing is read by a model.

## Contents

- [Install](#install)
- [Quick start](#quick-start)
- [API](#api)
- [Resolution](#resolution)
- [License](#license)

## Install

```sh
go get github.com/sebastienrousseau/draft@latest
```

```go
import (
	"github.com/sebastienrousseau/draft/refs"
	"github.com/sebastienrousseau/draft/refs/resolve"
)
```

## Quick start

```go
list := refs.Parse(`Lu, C., Lange, R. (2024). The AI scientist. arXiv:2408.06292.
Yamada, Y. (2025). The AI scientist v2. arXiv:2504.08066.`, "paper.pdf")

// The IDs of the entries a quote's markers name.
ids := refs.Cited("v1 (Lu et al., 2024) drafted papers", list)

// Whether an entry names a real work: no lookups, no network, no answer.
r := &resolve.Resolver{Lookups: []resolve.Lookup{
	&resolve.ArXiv{Fetcher: &resolve.Fetcher{UserAgent: "my-tool/1.0"}},
}}
res := r.Resolve(ctx, list[0]) // res.Status is "resolved", res.Work the record
```

## API

| Symbol                    | Purpose                                                                                                  |
| ------------------------- | -------------------------------------------------------------------------------------------------------- |
| `Reference`               | One entry: `ID`, `Raw`, `Source`, `Label`, `Key`, `FirstAuthor`, `Title`, `Year`, `DOI`, `ArXiv`, `URL`  |
| `Parse`                   | Reads numbered, labelled, author-year, bullet and `\bibitem` lists into entries                          |
| `EntryID`                 | An entry's id: `r` and ten hex digits of the SHA-256 of its normalised text                              |
| `Markers`                 | The citation markers in a text: `[3, 7-9]`, `\cite{a,b}`, `(Lu et al., 2024)`, `Lu et al. (2024)`        |
| `Cited`                   | The IDs of the entries a text's markers name; a marker that names none, or several, links nothing        |
| `FromBibTeX`              | BibTeX entries as references                                                                             |
| `bibtex.Parse`            | Reads a `.bib` file: entries, fields, `@string`, `@comment`, `@preamble`, braced and quoted values, `#`  |
| `resolve.Resolver`        | Runs lookups in order until one decides                                                                  |
| `resolve.Match`           | The fixed rule deciding whether a work is the entry                                                      |
| `resolve.Crossref`        | Lookup by DOI, else by the entry's text, in Crossref's public API                                        |
| `resolve.ArXiv`           | Lookup by arXiv id in arXiv's public API                                                                 |
| `resolve.BibFile`         | Lookup in BibTeX records the user vouches for, without the network                                       |
| `resolve.Fetcher`         | HTTP with a per-source rate, bounded retries that honour `Retry-After`, a response cache and size limits |
| `resolve.OpenAlex`        | Lookup by DOI, else by title, in OpenAlex: abstracts and open-access PDFs, no key                        |
| `resolve.PubMed`          | Lookup by the PubMed number an entry links, in NCBI's public API                                         |
| `resolve.ArXivSearch`     | Search of arXiv by title and authors, for an entry without an identifier                                 |
| `resolve.OpenAlexAuthors` | Search of OpenAlex for what an entry's first authors wrote together                                      |
| `resolve.Page`            | The work the page an entry links describes, and whether the page exists                                  |
| `resolve.Extra`           | A lookup asked last, and no more once it has failed                                                      |
| `resolve.SemanticScholar` | Lookup by DOI, arXiv id or title; its API key goes in a header, never a URL or log                       |
| `resolve.Zotero`          | A local Zotero library as records, read with `sqlite3`; stored PDFs are full texts                       |
| `Complete`                | Fills an entry's missing fields from another reader, keeping only stretches of it                        |
| `support.Decide`          | Whether a model's quote from a cited work verifies and carries the citing claim                          |
| `support.Passages`        | The passages of a cited work most relevant to a claim, by BM25, never joined                             |

## Resolution

`Match` never trusts a source's ranking. A work is the entry when:

- its DOI or arXiv id is the entry's **and** its first author is the entry's
  or its title is in the entry; or
- the entry's year is within one of the work's, its first author is the
  work's, and 85% of the work's title words are in the entry (or the title,
  squashed of spaces and punctuation, is in the squashed entry), or the
  work's volume and first page are.

One match resolves, two are `ambiguous`, none is `not_found`. A lookup that
could not be asked makes the reference `unavailable`, and no lookups at all
leave it `offline_unchecked`: neither is ever taken as valid or invented. A
real DOI attached to the wrong paper does not resolve.

## Support

A resolved reference names a real work; `refs/support` decides whether the
work says what the citing claim says. A model proposes a quote from the work,
and the citation is `supported` only when the quote is found within one
passage and carries every number the claim states (`claims.Verify`). Each
verdict records the tier of text read: only a `full_text` that fails makes a
citation `unsupported`; an `abstract` that fails leaves it `unconfirmed`, and
no text leaves it `unchecked`.

`Parse`, `Markers`, `bibtex.Parse` and `support.Decide` are fuzzed, and
`refs`, `refs/bibtex`, `refs/resolve` and `refs/support` are held to 100%
mutation efficacy by `make mutation`.

## License

Licensed under either of [Apache License 2.0](../LICENSE-APACHE) or
[MIT License](../LICENSE-MIT), at your option. © Sebastien Rousseau.

<p align="right"><a href="#draftrefs">Back to top ↑</a></p>
