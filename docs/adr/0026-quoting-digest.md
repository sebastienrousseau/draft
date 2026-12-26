# 0026. Quote the source in a digest, and hold each restated line to one sentence

- **Status:** Accepted
- **Date:** 2026-12-25

## Context

In three rounds of four papers on 2026-12-25, every article `qwen3.5:4b`
wrote offline held a false statement no check caught. The statements were in
the sentences it wrote to link the claims. An article made of the claims
alone held one false and three garbled sentences in about 160, but 107 of its
133 longer sentences had twelve words in a row of the source, unmarked.

Two things were then tried on single sentences. Asked to say one sentence
again in fewer words, the model got about five of 36 wrong, nearly all in a
way that shows when the two are compared: a dropped "at least", an added
"outperforms". Asked to say what the source was discussing when it made a
statement, it got about five of twenty wrong ("a majority" for 40.55%), and
nothing on the page would have shown it.

## Decision

A `digest` skeleton prints whole sentences of the source in quotation marks
with their page. Every other statement restates one sentence of the source,
is compared with it by `validate.RestatementFault`, and is left out when it
drifts. draft lays the page out; the model picks sentences by number, words
headings and restates.

On 2026-12-26 the maintainer made it the default shape of an `--offline` run
that names none. Four more articles by the same model that day held at least
one false statement each, one of them advice the source argues against.

## Alternatives considered

- **Print the claims as prose, with a warning.** Built and dropped the same
  day: a reader cannot tell whose words they are.
- **Let the model write each quotation's context.** It is the line a reader
  can least check, and the one it got wrong most. The context is instead the
  source's own preceding sentence. It was restated at first; three of four
  wrong lines in four digests on 2026-12-26 were contexts, one of them made
  only of its sentence's own words, so it is now quoted.
- **Let the model choose from every sentence.** Given all of RFC 9958's it led
  on who funds quantum computing. It now chooses from the 24 that draft ranks
  first, by wording and place. The next RFC digest led on what Shor's
  algorithm breaks, and still quoted the funding sentence.
- **Call evidence "verified" without saying what was.** draft checks that a
  sentence is in the source, not that its result holds, so the page says so.
- **Fill in the disclosure.** Whether a publisher is independent is not
  draft's to state; it comes from the configuration or reads "not stated".

## Consequences

- The check compares words, not meaning. A restated line can still be wrong,
  and an article a local model wrote is still marked as needing review.
- A quotation can need the sentence before it. "The proposed agent's mean
  latency rises to about 15 s" is word for word, and holds only for the
  smallest of the topologies the paper tried. A sentence, restated line or
  heading that moves a value to a figure without saying when is now refused,
  and so are the figures after it, up to a sentence that names a condition.
  A setting given in any other way is not noticed.
- A digest has no argument of its own. It shows what a source says and where.
- A sentence with a formula, brackets or a long list is not quoted or not
  restated, so a digest can miss a source's main table.
- A source with fewer than four sentences that can be quoted has no digest.
- The topic line stands above the H1, as the maintainer asked, so the rule
  that an article opens on its H1 has one exception.
