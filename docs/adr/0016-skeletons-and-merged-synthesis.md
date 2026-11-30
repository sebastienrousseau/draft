# 0016. Article shapes are data, and a merged article is held to each source

- **Status:** Accepted
- **Date:** 2026-11-29

## Context

Until v0.0.57 every draft had one shape, hard-coded twice: in the writing
prompt's output skeleton and in the validator's structure checks. Synthesis
across sources (`--merge`) used the single-source writer budget, 45 claims
spread in ledger order, so one long source could take every slot, and
nothing stopped the commonest synthesis fabrication: a contrast between two
papers that neither states.

## Decision

- A skeleton is a JSON file (`skeleton/builtin/*.json`, embedded): the format
  rule, output structure and task the writer is given, the word band, and the
  structure the draft is held to. `article` reproduces the earlier prompts
  byte for byte, checked against golden files recorded from v0.0.56.
  `landscape`, `related-work`, `brief` and `explainer` are built in; a user's
  file of the same name, or a path, replaces one. A skeleton that cannot be
  loaded stops the run.
- A merged writer gets up to 30 claims a source and 90 in all, shared so a
  short source keeps all its claims, grouped under each source's title, lead
  author and year as its first page gives them.
- A sentence that compares sources by name must rest on a claim from each
  source it names. A source is named by its lead author's surname or its
  title's first word, read from its first page by fixed rules.
- `--discover` reads cited works as sources only through claims verified
  against their own full text.

## Alternatives considered

- **TOML skeletons, as planned.** Lost because the config reader takes only
  flat keys, a skeleton holds a multi-line template, style files are already
  JSON, and a TOML library would be a new dependency.
- **Let the writer name sources however it likes.** Lost because the
  comparison rule then cannot tell which sources a sentence names; giving the
  writer the names it is checked against makes the rule enforceable.
- **Web search for discovery.** Lost for now: the seed's own resolved
  references are candidates whose relevance the seed vouches for; a search
  brings candidates draft would have to judge on its own.

## Consequences

- A source whose first page does not give its authors in the expected layout
  is named only by its title's first word, or not at all; the comparison rule
  then cannot see it named, and does not apply to it.
- A related-work section must cite at least three works, or every one the
  writer was given when fewer were, so a run with few resolvable references
  writes a sparsely cited section rather than failing.
- Measured once, live: PaperOrchestra merged with CycleResearcher as a
  related-work section drew 24 sentences from each and 9 from both, and passed
  `--verify`. Whether the shapes read better than the article for their
  purpose is WP-E4.5's side-by-side study, not yet run.
