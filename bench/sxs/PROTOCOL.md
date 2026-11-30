# Side-by-side study: related work, draft against PaperOrchestra

Status: draft protocol, for review before any rater starts (WP-E4.5). Not
run. It needs five domain raters (decision D7) and the owner's Gemini key
for PaperOrchestra (decision D4).

## Question

Given the same seed papers, is a related-work section written by draft's
`related-work` skeleton better or worse than one written by PaperOrchestra's
Literature Review Agent, on coverage, synthesis, accuracy and citation
correctness? Each axis is reported on its own: if draft loses on coverage and
wins on accuracy, the result says exactly that.

## Materials

- 20 topics. For each, 5 seed papers: CC-BY or CC0 arXiv papers on one
  narrow topic, posted after the latest training cutoff of both systems' models
  where possible, chosen by someone who is not a rater.
- draft: `draft --merge --skeleton related-work --resolve-refs --discover 5`
  over the 5 seeds, with the engine and model recorded.
- PaperOrchestra: its Literature Review Agent fed the same 5 seeds as its
  documented inputs, at its pinned commit, with the model recorded.
- Both outputs are rendered to the same plain Markdown, with citations as
  numbered markers and the reference list beneath, so layout does not reveal
  the system.

## Raters

- 5 raters with research experience in the topics' field, none involved in
  either system.
- Each rater sees every topic once, as a pair (A and B), in a random order,
  and the side each system is on is randomised per pair; the key is kept by
  someone who does not rate.
- Raters have the 5 seed papers and may read them; they are not told which
  system is which, and are asked afterwards whether they could tell.

## Scoring

For each pair, on each axis, a rater says A better, tie, or B better, and
may add a note:

| Axis                 | Question asked                                                                           |
| -------------------- | ---------------------------------------------------------------------------------------- |
| Coverage             | Which section covers more of what a reader of these seeds should know about?             |
| Synthesis            | Which section better relates the works to each other, rather than listing them?          |
| Accuracy             | Which section states fewer things the seeds or cited works do not support?               |
| Citation correctness | Which section cites fewer works that do not exist or do not say what they are cited for? |

For accuracy and citation correctness, raters mark each sentence they judge
unsupported, so the counts can be checked, not only the preference.

## Analysis

- Per axis: wins, ties and losses for draft over the 100 judgements (20
  topics, 5 raters), with a two-sided sign test on wins against losses, ties
  excluded and reported.
- Inter-rater agreement per axis (Krippendorff's alpha).
- The share of raters who said they could tell the systems apart.
- No axis is combined with another, and no overall winner is declared.

## Output

`results/<date>/sxs-related-work.json`, one object per axis:

```json
{"axis": "accuracy", "win": 0, "tie": 0, "loss": 0, "p": 0.0, "alpha": 0.0}
```

with the raw judgements, the topic list, both systems' versions and models,
and this protocol at the commit it was run under. The result is published
with its protocol whatever it says.
