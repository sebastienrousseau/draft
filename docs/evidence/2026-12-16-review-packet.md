# Draft 0.0.60: human review packet

Prepared 16 December 2026. This is a review template, not an approval,
security certification, awarded badge or claim of independent participation.
It has not been sent to a reviewer.

## Review scope

- Release PR: [207](https://github.com/sebastienrousseau/draft/pull/207).
- Full release comparison: [0.0.59 to this iteration](https://github.com/sebastienrousseau/draft/compare/v0.0.59...feat/v0.0.60).
- Verified signed checkpoint: `4b1140a87bb696ed7c49424929eb16a79da88075`.
- Application verification checkpoint: `95b8eecfc00148605905534278f9a08bef40374a`.
  Its executable Go code and module graph remain unchanged at that checkpoint. Later commits
  tighten native package source identity, prevent isolated-helper cache writes
  and provide one final bounded mutation timeout rerun.
- The full release range includes changes already merged after 0.0.59.
  Reviewing only the current PR diff does not cover that entire range.

The historical GitHub audit covers all 174 merged PRs returned by pagination.
It finds zero non-author human review events before merge, including comments
and dismissed reviews. This excludes direct commits and reviews conducted
outside GitHub. It does not certify a project-wide review percentage. The Gold
criterion requires actual review before release; retain the review scope and
date rather than treating a configured approval rule as evidence of review.

## Checks for the reviewer

1. Confirm that a claim reaches the writing prompt only after its quotation
   and numbers pass the source gate. Check resumed/cache data and correction
   proposals as well as fresh extraction.
2. Review provider restrictions, temporary working directories, credential
   scrubbing, untrusted-text framing and the actual offline boundary.
3. Review correction staging, source snapshots, identity binding, signed
   rendition regeneration and rollback/recovery on partial publication.
4. Review fetch boundaries, archive/path/expansion limits and private
   snapshots. Check immutable tag-object verification and exact source-commit
   binding for package attestations.
5. Review OCR cancellation, adaptive page limits, empty-answer retry, native
   text fallback and cache/provenance attribution.
6. Inspect the failing-first and compiled negative controls, 100% statement
   gate, full mutation/fuzz runs and the live recall/injection results.
   Statement coverage does not establish branch coverage.
7. Confirm that performance, packaging and integration claims reflect the
   measured scope, including failures, missing costs and unverified platforms.

## Dated security-review report to complete

- Reviewer name and GitHub identity:
- Relevant security knowledge and relationship to the author:
- Date and exact reviewed commit/range:
- Security requirements and security boundary considered:
- Design and implementation areas inspected:
- Static/dynamic evidence examined:
- Findings, severity and supporting source locations:
- Fixes reviewed and residual limitations:
- Actual review decision and its GitHub/report URL:

An automated agent has not completed these fields. A genuine human must write
and retain the substantive review and decision.

## Other evidence that needs an actual person

- Name a second capable maintainer and document their real responsibility and
  ability to maintain the project. A nominal appointment is insufficient.
- Retain genuine significant contribution and organisational-independence
  evidence for the Gold contributor criterion. Agent identities are not people.
- Confirm the applicable personal 2FA requirements. Do not supply passwords,
  recovery codes or authentication secrets to this packet.
- Review the 145 criterion assessments and submit only substantiated answers
  in the authenticated badge portal. Publication and personal certifications
  remain the maintainer's actions.
- Approve the named verification tools before execution, authenticate Cursor
  locally, and select suitable local-model/OCR hardware or an endpoint.
- Publish reviewed distribution submissions through the maintainer's own
  accounts; a generated recipe is not a public distribution listing.

The [maintainer's later decisions](2026-12-16-maintainer-deferrals.md) permit
0.0.60 with documented verification deferrals, retain existing connection
defaults and approve only the reviewed gobco revision as a new verification
tool. Nix and new models remain unapproved. The private HTTPS migration is
not selected for this version; plaintext loopback services remain an unmet
Gold protocol criterion. This packet grants no merge, tagging, publication
or personal-certification authority.
