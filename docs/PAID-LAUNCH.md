# Paid launch checklist

draft is free, and [SECURITY.md](../SECURITY.md#eu-cyber-resilience-act)
gives the maintainer's reading that the EU Cyber Resilience Act's
manufacturer duties do not apply to it. A paid edition would change that
from its first sale. **No paid edition launches until every box below is
ticked.** Nothing here is work on the free edition.

This is an engineering checklist, not legal advice. The articles are those of
Regulation (EU) 2024/2847, read on 2026-12-25 from a third-party copy because
EUR-Lex did not answer. Check each against the Official Journal, with a
lawyer, before relying on it.

## Support period

- [ ] A support period is set and justified: at least five years, or the
      expected use time where that is shorter (Art. 13(8)).
- [ ] Its end date, month and year at least, is stated at the point of sale
      (Art. 13(19)).
- [ ] Each security update stays available for 10 years after it is issued,
      or for the rest of the support period if that is longer (Art. 13(9)).

## Records

- [ ] The technical documentation and the EU declaration of conformity are
      written, and kept for 10 years after the product is placed on the
      market or for the support period, whichever is longer (Art. 13(13)).
- [ ] A named person holds them, somewhere that outlives this repository.

## Single point of contact

- [ ] Users have one address for reaching the manufacturer directly and
      quickly. It is easy to find, is in the user information, and is not
      only an automated tool (Art. 13(17)).
- [ ] Someone other than the maintainer can answer it during an absence.

## Reporting (Art. 14)

Reports go to the coordinating CSIRT and to ENISA at the same time, through
the single reporting platform (Art. 14(1), 14(3) and 14(7)).

| Report        | Actively exploited vulnerability, Art. 14(2)   | Severe incident, Art. 14(4)      |
| ------------- | ---------------------------------------------- | -------------------------------- |
| Early warning | 24 hours after becoming aware                  | 24 hours after becoming aware    |
| Notification  | 72 hours after becoming aware                  | 72 hours after becoming aware    |
| Final report  | 14 days after a fix or mitigation is available | One month after the notification |

- [ ] The coordinating CSIRT is identified, and access to the platform has
      been tested before the first sale.
- [ ] The three reports have templates, and one rehearsal has met the
      24-hour limit.
- [ ] Affected users can be told of a vulnerability or incident
      (Art. 14(8)). The edition has no telemetry, so this needs a mailing
      list or an advisory feed the buyer is shown.

## SBOM retention

- [ ] The SBOM of every paid release is kept for as long as its technical
      documentation. Release archives already carry one each; see
      [Release security](RELEASE_SECURITY.md).
- [ ] Its format meets the Act's Annex I, Part II, point 1, and any
      Commission act under Art. 13(24). The annex was not read for this
      checklist.
