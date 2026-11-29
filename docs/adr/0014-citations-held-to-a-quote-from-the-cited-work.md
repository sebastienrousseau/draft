# 0014. Record a citation as supported only when the cited work can be quoted for it

- **Status:** Accepted
- **Date:** 2026-11-29

## Context

ADR 0013 lets an article cite a work only when a verified quote cites it and
a lookup resolves it. That shows the work exists and is the one the source
named. It does not show the work says what the citing sentence claims: a
source can cite a paper for something the paper never states, and an article
that repeats the citation repeats the error. PaperOrchestra checks that a
cited paper exists; neither tool checked what it says.

The check needs the cited work's text, which draft does not hold. arXiv,
OpenAlex and Semantic Scholar give abstracts and open-access PDFs, and a
user's own library (a `.bib` with file fields, or Zotero) holds full texts
without the network.

## Decision

`--check-citations` holds each citation the article makes to the rule every
claim meets (ADR 0002): a model proposes a quote from the cited work for the
citing claim, and the citation is supported only when the quote verifies
within one passage of the work and carries every number the claim states
(`claims.Verify`).

- The check runs after writing, on the citations the article makes, so its
  cost follows the article rather than the ledger. Up to three of the claims
  citing a reference are tried, until one is supported.
- The work is read at the best tier available, and the tier is recorded with
  the verdict: full text, else abstract, else metadata only.
- A full text that fails makes a citation `unsupported`; an abstract that
  fails leaves it `unconfirmed`, because the work may say it further in; a
  work with no text, or a model that cannot be asked, leaves it `unchecked`.
- No citation is removed. An `unsupported` one is named in the log for the
  author to check, and the attribution records each citation's verdict,
  tier, verified quote and the digest of the text read. `draft check` (E3)
  is where an unsupported citation becomes a finding.
- Passages are chosen by BM25 and never joined, so a quote cannot verify
  across two stretches the text does not join.

The same rule lets a model fill the reference fields the fixed rules could
not read (title, first author, year), before resolution: a field is kept only
when it is a stretch of the entry. This refines ADR 0013's rejection of
model-read entries; the model proposes, and the entry decides.

## Alternatives considered

- **Ask a model whether the work supports the claim.** Lost because a
  verdict without a quote cannot be checked; the second gate (ADR 0002's
  opt-in pass) is advisory for the same reason.
- **Remove a citation whose full text does not support it.** Built first,
  and lost on the first live run: of two citations checked against full
  texts, one removal was wrong. CycleResearcher's paper says its input bib
  file "contains all references and their corresponding abstracts"; the
  model judged the citing claim, which also carried PaperOrchestra's own
  comment on it, unsupported. A model's "unsupported" is a reason for the
  author to look, not proof.
- **Remove a citation whose abstract does not support it.** Lost because an
  abstract states a paper's headline, not every result in it.
- **Check every claim's citations before writing.** Lost on cost: a ledger
  cites far more works than an article does.
- **Download every cited work by default.** Lost because draft is keyless and
  local by default (ADR 0003); full texts come from the user's library, or
  from the network under `--resolve-refs`.

## Consequences

- A citation recorded as supported is backed by a verified quote from the
  cited work, with the text's digest; one recorded as unsupported is flagged,
  not removed.
- Most citations will be `unconfirmed` or `unchecked` unless the user's
  library holds the full texts or the works are open access; the log and the
  attribution say which, rather than implying more.
- A claim's own citation markers are taken out before it is checked, so the
  year in "(Weng et al., 2024)" is not a number the cited work must state;
  the prompt asks the model to judge only what the claim attributes to the
  work, not the citing paper's view of it.
- Measured once, live: on the PaperOrchestra paper with 12 of its 16 cited
  works' PDFs, the article cited 3, one was supported from its full text, one
  was judged unsupported (wrongly, by hand), one had no text. How often the
  model is wrong over many citations is unknown until DraftBench (E1.3, E1.4)
  has cited works annotated.
