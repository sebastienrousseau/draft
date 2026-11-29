# 0013. Cite only what a verified quote cites and a lookup resolves

- **Status:** Accepted
- **Date:** 2026-11-29

## Context

Until v0.0.54 the reader dropped everything after a source's last
"References" heading, so draft could not cite anything, and an article that
named prior work did so from the claims alone, with no record of the works
behind them. Invented citations are the commonest failure of model-written
research text: an entry that does not exist, or a real DOI attached to the
wrong paper. PaperOrchestra checks that a paper exists; it does not check that
the citing sentence is one the source made.

Reference lists are also where a reader's heuristics break. On 112 local
sources the old end-matter pattern matched lines of prose ("references to
detailed inputs...") and cut away up to half a paper, and a reference list was
itself extracted as claims.

## Decision

References are records held to the same rule as claims: read by fixed rules
from the source's own text, never by a model, and trusted only once checked.

- The reader keeps a source's reference list apart from its sections
  (`pdf.SplitDocument`); no entry is extracted as a claim.
- `refs` reads the list into entries and a quote's markers into the entries
  they name. A claim cites a reference only when its verified quote carries a
  marker that names exactly one entry.
- `refs/resolve` asks lookups (a user's `.bib`, arXiv by id, Crossref) for
  candidates and decides by a fixed rule (`resolve.Match`): an identifier
  match must also agree on first author or title, and a description match
  needs year, first author and title, or volume and page. One match
  resolves; two are ambiguous; none is not found.
- The writer is shown, for each such claim, the markers of its resolved
  references and may cite nothing else. draft numbers the markers and writes
  the reference list from the resolved records.
- The ledger, attribution and manifest bind what was cited, by which lookup,
  and the digest of the record it returned.

Network lookups are opt-in (`--resolve-refs`) and send only the cited entries.
A reference no lookup could check is `offline_unchecked` or `unavailable`,
never assumed valid or invented; it is citable only with
`--allow-unchecked-refs`.

## Alternatives considered

- **Let the writer cite from the reference list.** Lost because the writer
  would choose which work supports a sentence, which is exactly the judgement
  that invents citations. Tying a citation to a quote that makes it removes
  the choice.
- **Trust a lookup's top result.** Lost because search rankings return the
  nearest match, and a near match on a fabricated entry is a real paper with
  the wrong content. Match decides on agreed fields, never on rank.
- **Resolve with a model reading the entry.** Lost for the reason ADR 0002
  rejects model-read facts: a model's reading cannot be checked against the
  text, a regular expression's can.
- **Resolve by default.** Lost because draft is keyless and local by default
  (ADR 0003); sending a document's references to third parties is the user's
  choice.

## Consequences

- An article cites only what its source cites; it cannot add a reference the
  source did not make. Discovery of other work is a separate, later choice.
- Recall depends on the parser and the lookups. On 40 sampled entries from
  local sources, 30 resolved (29 the right work by hand); a book Crossref
  ranks below its reviews, and DOIs registered with DataCite, are not found.
- Two papers by one first author in one year cannot be told apart by an
  author-year marker, so neither is linked.
- Whether a cited work supports the citing sentence (E2.5) is not checked
  yet; a resolved reference shows the work exists and is the one the source
  named.
- The reader's end-matter heading is now a heading, not a word that opens a
  line; on the same 112 sources, 57 split as before, and the PaperOrchestra
  paper loses only its 5,400-character reference list.
