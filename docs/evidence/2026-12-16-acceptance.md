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

A separate 3,200-token resumed writing trial succeeded in 340.077 seconds,
with 2,877 words and 26 reverified claims. Verification confirms that its
article and sources match their saved provenance. Three review warnings
remain. This writing-only success does not replace the required fresh
three-paper runs or certify a RAM profile.

A fresh extraction-to-article calibration at that token setting failed in
2,305.42 seconds. It verified 24 claims and dropped two, then failed the
unchanged emoji rule after both writing retries. The saved output contains
two U+2705 check-mark buttons. This failure stops the remaining papers for
this configuration; it does not establish a usable 8 GiB profile. Native CLI
timing excludes a paused scheduling controller, and its exit status was
collected from the completed native timer before reaping. The sampled memory
record distinguishes server allocation, process RSS and whole-host swap.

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
`make cover` passes with **14,423 of 14,423 application statements** executed.

## Distribution and website

The [distribution inventory](../distribution.md) records authenticated recipe
generation and the exact limits of native installation evidence. Homebrew and
AUR recipes now derive their release hashes and source identity from verified
published inputs. Their generator executes all 217 helper lines in 23 tests.
At signed checkpoint `ebb8f58`, native macOS Homebrew installation, tests
and removal, Linux source checks and staged installation, and Windows package
commands all pass in [package CI][package-ci]. These authenticate published
0.0.59 inputs with the candidate contracts; they are not publication of
0.0.60 or native Arch/Nix installation.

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

## Review enforcement

The [live branch-protection record][review-enforcement] confirms one required
approval, stale-review dismissal, signed commits, strict required checks and
administrator enforcement. Force pushes and branch deletion are disabled.
This verifies configuration; it does not supply an actual independent review
or establish the historical review ratio. The security assurance case now
inventories cryptographic mechanisms and network boundaries, including
plaintext local services and external-tool verification gaps.

## Immutable tag-object verification

The [release-verification record][release-verification] retains the regression
identities, result counts and raw-log digests.

The recipe verifier previously checked a mutable tag name, then resolved its
source target separately. A concurrent ref update could therefore select an
unverified replacement. The regression fails on the originating recipe commit
`775f440` and three times on the pre-fix current source, selecting the
replacement commit. The repair resolves an exact annotated object first and
uses it for both signature verification and commit selection. At the initial
repair checkpoint the attack
regression and 19 recipe tests passed, with 204/204 helper lines executed.
This repair changes neither published tag nor signing trust configuration.

## Generated Nix package and archive source binding

The authenticated recipe generator now emits a Nix binary package as well as
Homebrew and AUR recipes. All four Unix SRI hashes derive from verified release
inputs; the existing nixpkgs dependency is pinned and flake-utils is removed.
Native Nix validation remains unverified pending named tool approval. The
source-build path and its checks remain; its vendor hash and native Nix
validation require the named tool approval.

All four archive attestations must now name the exact signed source commit.
A real GitHub verifier negative control rejects a different expected commit,
and the actual signed 0.0.59 inputs pass. The helper currently executes
217/217 lines in 23 tests, including rejection of incomplete output sets.
Native package CI is extended to six OS/architecture combinations and installs
the 0.0.60 development candidate from source; new-head results remain separate
from the three passing published-package jobs at `ebb8f58`.

## Empty OCR readings and format diagnostics

The [empty-reading proof][empty-ocr] retains regression and coverage records.
The [format diagnostic][ocr-format] retains both real response measurements
and their native parser verdicts.

Empty OCR output, including figure labels discarded during cleaning, could
replace native page text and seed an inaccurate throughput estimate. An empty
legacy cache entry could also prevent a fresh model reading. Both regressions
fail on their introducing commit `d4d490b` and on the pre-fix current source.
The repair retries empty answers and ignores empty cached readings. Each
compiled negative control fails independently; restored source passes.

The thinking-capable model diagnostic confirms that a default single-page
answer contains reasoning and that `reasoning_effort=none` suppresses it. The
native parser accepts the default response and rejects the disabled response
for missing front matter. This is not a verified OCR performance fix, a
long-document completion or a successful RAM profile. The response protocol
is kept strict.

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

[package-ci]: https://github.com/sebastienrousseau/draft/actions/runs/49799700943

[review-enforcement]: https://github.com/sebastienrousseau/draft/blob/feat/v0.0.60/docs/evidence/2026-12-16-review-enforcement.json

[release-verification]: https://github.com/sebastienrousseau/draft/blob/feat/v0.0.60/docs/evidence/2026-12-16-release-verification.json

[empty-ocr]: https://github.com/sebastienrousseau/draft/blob/feat/v0.0.60/docs/evidence/2026-12-16-empty-ocr-regression.json
[ocr-format]: https://github.com/sebastienrousseau/draft/blob/feat/v0.0.60/docs/evidence/2026-12-16-ocr-format-diagnostic.json
