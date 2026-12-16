# Acceptance verification, 16 December 2026

The 0.0.60 acceptance floor is still unmet. This record extends the
[scorecard](2026-12-15-scorecard.md); it does not raise a category without
its required evidence.

## Local generation and OCR

The [machine-readable record][local-proof] preserves the frozen application
commit, executable digest, exact model digest, paper identity, parameters,
failures and private raw-log digests. The existing 8 GiB host completed claim
extraction for the 11-page paper but failed the unchanged article-length gate
after two retries. The explicit 1,024-token cap is part of this failed trial,
not a new default or a recommended profile. The other two papers were not run
with this configuration after the first failure. A separate resumed writing
trial used the normal token setting and a 600-second call limit. It failed
after 1,591.213 seconds and two retries: 4,284 words exceeded the unchanged
3,000-word maximum. It does not establish a successful configuration or a
fresh end-to-end timing.

The 64-page adaptive OCR attempt ran for 1,800.019 seconds and returned no
completed document. The real native heuristic selected 26 pages. This replaces
the earlier uncorroborated count of 15; the earlier missing-model failure
remains a failure, not a successful OCR measurement. The candidate was the
already-installed `qwen3.5:4b`, not the configured olmOCR-2 weights.

[Memory guidance](../memory.md) now distinguishes measured failures, CLI RSS,
model-server observations and unverified hardware profiles. Successful local
generation, OCR throughput and the required RAM profiles remain open.

## OCR deadline regression

An HTTP server can send headers promptly and then stall its response body.
Previously that page deadline became a server failure, aborting later-page
fallback. The regression fails on its originating commit
`6fe7ef0a132623eede0be44fcf1dc6bebd20fb12` and on the pre-fix current tree.
The repair classifies deadlines consistently before and after headers.
Parent cancellation still stops the complete run; a compiled negative control
removing that distinction fails the new parent-deadline test.

This repair is separate from the frozen 4b91370 OCR attempt above. That attempt
does not benchmark the repair. The full PDF suite passes after the repair. An isolated
changed-line mutation
campaign killed its one selected mutant, with no survivor, uncovered mutant
or timeout. The complete PR campaign is separate from this one-mutant
regression proof.
`make cover` passes with **14,421 of 14,421 application statements** executed.

## Distribution and website

The [distribution inventory](../distribution.md) records authenticated recipe
generation and the exact limits of native installation evidence. Homebrew and
AUR recipes now derive their release hashes and source identity from verified
published inputs. Their generator executes all 201 helper lines in 18 tests.
Native Homebrew installation passes at checkpoint `cf169b0`; Linux source
checks exposed missing Poppler, now declared and installed before those tests.
Fresh CI must verify the hardened parser and dependency setup.

The separately versioned website is published as
[draftlib.github.io 0.0.3][site-release]. PR 8 merged at
`3fedd890cbcb0d2ee32fec88d2a41451f27e155d`. The signed tag, release title,
notes and downloaded asset hashes were audited. [Production deployment][site-ci]
verified HTTP 200, exact built homepage and `llms.txt` bytes, CSP, HSTS and
`nosniff`. A further [production probe][site-headers] confirms all four Gold
headers, including `X-Frame-Options: DENY`, on both primary files, with HTTP
200 and exact released bytes. This supersedes the preview-only publication
status; the remaining Gold criteria still require their own evidence.

## Development-tool supply chain

The [tool audit record][tool-proof] covers the existing pre-commit bootstrap.
Universal Python 3.10 resolution would choose filelock 4.1.0, for which official
PyPI metadata reports 44 advisories. That compatibility branch is excluded.
The optional tool now requires Python 3.11 or newer and `filelock>=4.3.0`;
the devcontainer already declares Python 3.12. Documentation tools retain
their separate Python 3.10 floor.

The resolved 11-package closure has 95 official artifact hashes and no
advisories reported by those versioned PyPI records at inspection. Every
locally downloaded wheel matches the official hashes. A fresh offline
installation passes `pip check` and reports pre-commit 4.6.2; a tampered-hash
negative control is rejected. The native Linux CI installation remains a
new-head check. No application Go dependency changed.

## Boundary regressions and verification baseline

The [boundary record][boundaries] preserves the ten distinct compiled batch
negative controls. They cover eleven observed mutation variants, including
log/snapshot ordinals, exact source and directory budgets, the shared topic/job
limit and a strict sorting comparator. Restored source passes; the named
comparator keeps its mutable comparison and makes its strict-order contract
executable, including comparing an entry with itself.

The first local campaign used stale `origin/main` at `88dc0b9`, predating
PR 206. It was stopped after exposing those missing assertions, and is not
counted as a passing campaign. The tracking ref now matches GitHub's actual
PR base `ba05a83`, which is already an ancestor of this branch. The proper
required PR campaign uses that base. All discovered boundary gaps retain
regressions and compiled negative controls.

The archive helper additionally counts directory entries, bounds decoded
metadata before parsing and bounds reads when files grow. Both unlimited-read
negative controls fail. Missing source metadata and truncated gzip produce
controlled errors; the real signed 0.0.59 inputs still authenticate and render.

## Remaining acceptance evidence

- Successful local-engine runs across the three papers, successful long-PDF
  OCR and actual RAM-profile measurements.
- An authenticated native Cursor skill-discovery run. The attempted native
  request returned `Authentication required`; CLI status alone is insufficient.
- A real Nix build and installation, native ecosystem packaging evidence and
  a verified public distribution-tracking listing. No upstream publication
  has been made on the maintainer's behalf.
- An independent human review and qualified security review, with actual
  review history and genuine maintainer/contributor participation.
- Measured branch coverage, remaining exact Passing/Silver/Gold criteria and
  authenticated badge evidence. Statement coverage is not branch coverage.

The engineering scores remain **9, 7, 8, 9, 8** and Repository Standard scores
remain **9, 9, 9, 9, 7, 9, 7, 9**. PR 207 remains a draft and the core release
remains blocked. Named verification-tool approvals, suitable OCR hardware or
an endpoint, Cursor authentication and actual independent people are required
inputs; none can be supplied by changing a score.

[local-proof]: https://github.com/sebastienrousseau/draft/blob/feat/v0.0.60/docs/evidence/2026-12-16-local-acceptance.json
[site-release]: https://github.com/sebastienrousseau/draftlib.github.io/releases/tag/v0.0.3
[site-ci]: https://github.com/sebastienrousseau/draftlib.github.io/actions/runs/49760004067

[tool-proof]: https://github.com/sebastienrousseau/draft/blob/feat/v0.0.60/docs/evidence/2026-12-16-development-tools.json

[site-headers]: https://github.com/sebastienrousseau/draft/blob/feat/v0.0.60/docs/evidence/2026-12-16-site-hardening.json

[boundaries]: https://github.com/sebastienrousseau/draft/blob/feat/v0.0.60/docs/evidence/2026-12-16-boundary-regressions.json
