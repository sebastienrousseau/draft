# Measuring Citation and Grounding Checkers Without Grade Inflation

*Draft technical note for owner review prior to publication.*

Most tools that promise to catch hallucinated citations or ungrounded summaries
report a single accuracy figure on a self-authored test set. While building
`draft check` and `draftbench`, we hit three traps that made early numbers look
better than the checker actually was, and rebuilt the benchmark to keep each
failure mode separate.

## 1. Separating fabrication, metadata drift and citation support

A citation check answers three distinct questions:

1. **Does the cited work exist?** (`REF_FABRICATED` / `REF_UNVERIFIED`)
2. **Do the authors, year, venue and identifiers match the registry record?**
   (`REF_WRONG_AUTHORS`, `REF_WRONG_YEAR`, `REF_RETRACTED`)
3. **Does the cited work's text actually support the citing sentence?**
   (`CITATION_UNSUPPORTED`)

Bundling all three into one F1 score hides a common failure: a checker with
strict DOI matching scores high precision on metadata drift while missing
plausible-sounding fabricated conference papers that carry no DOI. `draftbench`
scores fabrication, reference errors and contextual support independently across
1,200 stratified external cases drawn from CiteME, CiteCheck, CiteTracer and
recorded OpenAlex snapshots (CC0), failing CI whenever any axis drops by more
than two percentage points.

## 2. Reference extraction before registry lookup

Registry lookups are only as good as the reference parser feeding them. Policy
PDFs with superscript footnotes, hyphen-broken URLs across line wraps, and book
entries carrying ISBN-10 or ISBN-13 identifiers previously degraded into single
run-on strings or lost their identifiers. Adding checksum-verified ISBN-10/13
extraction, line-wrap URL folding and superscript footnote splitting lifted
deterministic field extraction above 0.95 accuracy across a 30-list golden
corpus spanning IEEE, ACM, APA, Nature and NeurIPS styles.

## 3. Verbatim quotes versus semantic overstatement

In `draft`'s generation pipeline, `claims.Verify` guarantees that every claim in
the ledger carries a verbatim quote from its source section. Running
`draftbench grounding` across the grounding corpus shows that deterministic
quote and faithfulness gates eliminate fabricated numbers, reversed numeric
comparisons (`validate` comparison-direction check), polarity inversions and
relocated manner adverbs that appear in ungated prose, while keeping
per-article faithfulness validation around 3.1 ms on Apple Silicon.

Where quote verification stops is semantic entailment: a true quote from a
narrow ablation table can still be overstated as a general conclusion. For that
boundary, `draft` treats quote verification as a hard gate, offers
`--entailment local` as a high-precision warning pass for hedged or narrow-scope
quotes rewritten with universal quantifiers, and records human sign-off
separately via `draft --attest`.
