# 0029. Keep local entailment checks warning-only

- **Status:** Accepted, rules replaced 2026-12-30
- **Date:** 2026-12-29

## Context

The verbatim quote gate (`claims.Verify`) proves that a claim's quote occurs in
the source section and contains the claim's numbers. It does not prove that the
claim follows from the quote: an extraction model can turn a hedged sentence
("may reduce tail latency under nominal conditions") into a settled one
("proves lower tail latency across all workloads") while quoting the hedged
sentence verbatim.

The first rules, five patterns, scored full precision on 20 pairs written with
them. On 1,581 claims from real runs they warned 38 times, nearly always
wrongly, and on sentences they were not written with 44 of their 171 warnings
were false.

## Decision

`draft --entailment local` (`DRAFT_ENTAILMENT=local`) compares each verified
claim with its quote, using `internal/contrast`:

- `contrast.Reverses` finds a claim that says the opposite: a denial added or
  removed, a comparison turned round, or a word replaced by its opposite, where
  the two sentences are otherwise about the same thing;
- `contrast.Overstates` finds a claim that says more: a hedge dropped, or a word
  such as "never", "proves", "all" or "causes" that the quote does not support.

The findings are warnings. The check never adds a claim, never removes one and
never blocks an article. The same mode compares each sentence of the finished
article with the claim closest to it, and warns when it says the opposite.

## Measured

`internal/contrast/testdata/statements.json` holds 187 sentences from 49 papers
under CC BY 4.0. For each, a model wrote two claims that follow from it, one that
reverses it and one that overstates it. The rules were fixed before they were
scored on them.

| Rules            | Wrong claims found (of 374) | Right claims flagged (of 374) | Precision |
| :--------------- | --------------------------: | ----------------------------: | --------: |
| The first five   | 127                         | 44                            | 74%       |
| The present ones | 174                         | 13                            | 93%       |

On the 1,581 real claims the warnings fell from 38 to 6. The plan asked for 95%
precision before the check could do more than warn. It is not met, so it does not.
Three faults that these sentences did not show were fixed after the scoring; one
fewer right claim is flagged for it.

On finished articles the comparison has not yet been right. It ran on every
article at first; on 22 articles by claude, 3,224 sentences, it warned 31 times,
each time wrongly. One cause was fixed ("worst when small, best when large", told
in another order), 19 warnings were left, and it now runs only when asked for. It
is meant for local models, which do turn claims round.

Over half of the wrong claims are missed: 200 of 374. `--second-gate`, which asks
a model, found 40 of 40 wrong claims and flagged none of 30 right ones on a
sample of these sentences with claude sonnet, for about $0.006 a claim. A model
of the same family wrote the sentences, so expect less on others. It was not
measured with a local model.

## Alternatives considered

- **Drop flagged claims automatically.** One warning in fourteen is wrong, so
  true findings would be lost. `--second-gate` already offers opt-in filtering.
- **Require a local NLI model download.** Adds hundreds of megabytes of weights
  and extra RAM pressure on 8 GiB machines.

## Consequences

- Runs offline with no extra memory or network calls.
- A reversal told in entirely new words is not caught, and stays with the person
  who reviews the article.
- `TestTheEntailmentCheckKeepsItsMeasuredScore` fails when the score falls.
