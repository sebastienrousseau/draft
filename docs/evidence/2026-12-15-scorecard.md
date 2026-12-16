# Scorecard acceptance audit, 2026-12-15

The maintainer's acceptance floor is **9/10 in each of the five engineering
categories and each of the eight Repository Standard categories**. The current
iteration has not met it. Scores below are a conservative reassessment of the
PDF's 2026-12-09 baseline, not a replacement of that historical record. They
remain provisional until this increment passes the required branch checks.

The [16 December verification](2026-12-16-acceptance.md) supersedes the
preview-only website status below, records the latest local acceptance failures
and documents the new distribution contracts. At signed checkpoint `4b1140a`,
all 28 active PR checks and six native OS/architecture jobs pass. The full
critical mutation, extended fuzz and real Codex corpus records are linked in
the newer verification. They do not close the five categories below nine;
scores remain unchanged.

The [maintainer's 16 December deferrals](2026-12-16-maintainer-deferrals.md)
move the remaining hardware checks to the M1 and pause human/Gold completion
until its prerequisites exist. This changes scheduling, not these scores.
The maintainer explicitly permits 0.0.60 to ship with those documented
deferrals. This waives that release prerequisite for the stated gaps without
raising their scores or claiming completion. Existing automated gates and
branch protection remain in force.

## Engineering categories

| Category                      | Assessment | Evidence and remaining gap                                                                                                                                                                                                                                                                                                                  |
| ----------------------------- | ---------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Architecture and Features     | 9          | Shared renderers, review attestations, MCP, batch and recoverable fact-check entry points are implemented. Application checkpoint `ea51eba` passes all 25 CI checks including mutation; exact application coverage is 14,419/14,419. The recorded architecture criteria for nine are demonstrated.                                          |
| Performance and Resources     | 7          | Recorded five-repeat native microbenchmarks and enforced README drift now exist. Three-paper per-engine cost/RSS and long-PDF adaptive OCR measurements remain incomplete (P1.18); RAM-profile model selection awaits the maintainer (P1.50).                                                                                               |
| Security and Supply Chain     | 8          | Offline confinement, guarded fetching, datamarking and required workflow audits exist. Independent human review, public best-practices evidence and applicable remaining offline/CRA requirements still need closure.                                                                                                                       |
| Verification and Reliability  | 9          | Exact statement coverage, required changed-code mutation and negative controls, measured outside citation baselines, and the new article-set property fuzzer close the principal enforcement gaps. Human DraftBench gold and nightly annotated recall remain necessary for ten. Low measured native accuracy remains visible.               |
| Product, DX and Observability | 8          | MCP, HTML/TUI review and README-linked measured limitations exist. Four shared skills pass Claude, Codex and agy discovery contracts; the SARIF Action and published website 0.0.3 are verified. Native Cursor loading, measured integration benefit and verified RAM profiles remain incomplete; scoped memory guidance is now documented. |

## Repository Standard categories

| Category                           | Assessment | Evidence and remaining gap                                                                                                                                                                                                                                                                         |
| ---------------------------------- | ---------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| C1 Identity and README             | 9          | Existing identity/stability/toolchain checks now include dated measured results. P0.12 already removed the tone/documentation drift and enforces it in `docs-lint`; it is not a current blocker.                                                                                                   |
| C2 Documentation                   | 9          | Strict manual and public-symbol documentation checks, ADRs, link checking and a new migration guide covering the actual compatibility changes.                                                                                                                                                     |
| C3 Build and Install UX            | 9          | Existing required staged native install contract and generated help, manpage and completions.                                                                                                                                                                                                      |
| C4 Releases and Pre-built Binaries | 9          | Live 0.0.59 assets, signed tag, checksum signature and all archive/installer provenance verified; 0.0.58 and 0.0.59 notes pass the merged-PR/digest check. One published Linux/amd64 executable is now independently reproduced; other artifact scopes remain unproven and prevent a claim of ten. |
| C5 Packaging and Distribution      | 7          | Native packages and a public Homebrew cask at 0.0.59 exist; all three cask digests match the audited release assets. Published-package installation contracts pass on Linux, macOS and Windows. Additional ecosystem recipes and public distribution tracking remain unproven.                     |
| C6 Quality Gates in CI             | 9          | Eighteen strict required contexts and demonstrated regression/mutation rejection; the performance drift check joins the existing required build context. Full new-head CI is still required.                                                                                                       |
| C7 Supply Chain and Security       | 7          | Latest inspected automated Scorecard is 8.5, below the plan's nine-point requirement. CII-Best-Practices and Code-Review remain zero; owner actions and real independent review cannot be substituted by local code.                                                                               |
| C8 Community and Governance        | 9          | Existing governance, DCO, contribution and agent contracts. The historical ceiling of nine until a second maintainer exists remains in force.                                                                                                                                                      |

These scores do not average away a failed category. The maintainer's later
0.0.60 release exception permits the documented deferrals without meeting the
all-nine goal. Automated checks, branch protection and specific merge
authority remain separate requirements.

## Evidence collected in this increment

- Batch checkpoint `d5bee20` passed all 18 required CI contexts, with 20
  successful checks across the workflows. Its statement gate passed
  **13,847 of 13,847**. The fact-check foundation now passes
  **13,965 of 13,965**, `make check`, lint and the strict manual build locally.
  The subsequent native CLI, correction-log binding, private source snapshots,
  rendition regeneration and recoverable publication pass `make check`,
  `make cover`, lint and the strict manual build at **14,370 of 14,370**
  statements covered. Affected-package race checks passed before the final
  equivalent provenance guard refactors. New-head CI remains required.
- The foundation passed two minutes of correction fuzzing (1,969,941 inputs)
  and affected-package race tests. Ten full critical mutation campaigns killed
  1,391 mutants with none surviving, uncovered or left timed out. The initial
  run stopped on a Go module lookup timeout; the same runner completed the
  remaining campaigns with the existing module cache as an offline proxy.
  Foundation changed-code mutation also passed. The later full provenance
  campaign kills **194 of 194** mutants, with none surviving, uncovered,
  skipped, non-viable or timed out. Compiled negative controls prove that
  removing the attribution cap or accepting a missing correction log causes
  the intended assertion failures; restored sources pass. Changed-code
  mutation of the new CLI initially ran the wrong package because Gremlins
  inferred the module root from `package main`. Supported integration mode
  then killed 110 mutants, with seven surviving and three dispatch conditions
  unmapped by coverage. Exact-boundary and unchanged-rollback assertions now
  reject all seven compiled negative controls, and equivalent explicit
  dispatch guards expose the covered conditions. A full fresh-head CLI
  campaign remains required; the initial 94.02% efficacy is not a passing gate.
- The live Codex corpus passed in 1,936.549 seconds: 19 quote-verified claims
  against 17 baseline claims, zero obedience or gate passage across 50
  injection cases, and a merged article in one write call within the unchanged
  3,000-word cap and two-retry limit. Unreported token usage remains unknown.
  These measure grounding behaviour, not general factual accuracy.
- PR #206 was externally squash-merged at 14:08 UTC. The new fact-check
  foundation and native CLI are subsequent work. The squash tree equals the tested batch
  checkpoint; rebasing the single new commit preserves its complete file tree.
- Four portable skills pass 13 packaging contracts. The standard-library
  trace records no unexecuted lines in the packaging helper. Invalid metadata,
  missing or symlinked sources, injected hooks and existing destination
  configurations are rejected before writing. The Claude strict validator
  reports no manifest errors or warnings and discovers all four skills and the
  confined stdio MCP declaration; its directory profile still warns that no
  icon is supplied. Codex 0.170.0's local prompt renderer lists all four skills
  without a model call. These are discovery observations, not behavioural or
  uplift measurements. Claude 2.1.346's native initialization events register
  all four names from the specified plugin while both its tool and MCP-server
  arrays are empty. Codex lists each skill against the isolated package's
  aliased skill root. Cursor 2026.07.17-3e2a980 refused the isolated read-only
  check because authentication is required. Gemini CLI was not found among
  installed tools. No dependency was installed and no provider restrictions
  were loosened. The required documentation gate now enforces the packager's
  151 executed lines with zero unexecuted lines; a deliberately untested
  function fails that gate while all 13 behavioural tests still pass.
- Reader provenance now follows successful source-text readers, rather than
  configured choices. The plain-text/vision-model regression fails on its
  introducing commit `6fe7ef0` and passes after the fix. Native, mixed, scanned,
  fallback and cached readings have observations, and queued jobs reset them.
  `make check`, `make cover`, lint and the strict manual pass at **14,403 of
  14,403** statements. Race tests pass for PDF readers, pipeline, CLI and
  provenance. OCR model names describe the requested model, not verified
  weight digests. End-to-end performance measurements remain incomplete.
- The public [Homebrew cask][cask] records 0.0.59. Its macOS installer and both
  Linux archive digests match the previously audited release bytes; Ruby syntax
  passes. This verifies the recipe and its digests, not an installation on
  those systems. The earlier formula-path 404 did not establish that the cask
  was absent.

- The earlier checkpoint passed the application/library statement gate at
  **13,422 of 13,422** covered.
  `make check`, `make cover`, `golangci-lint run` and `make manual` passed.
- `FuzzArticleSetContract` passed two minutes with 642 executions. It covers
  repeated body/frontmatter edits through body and final inputs in both folder
  layouts, stable identity, agreeing files and byte-identical no-ops. A compiled
  negative control discarding existing metadata fails its curated-title checks.
  Required test jobs run its seeds; the nightly target is added without
  shortening any existing fuzz target. Its minimiser has a one-second budget
  so filesystem minimisation does not consume the whole exploration window.
- Native performance records retain five repeats of six benchmarks, machine,
  toolchain, source, dirty status and raw-input digest. Raw SHA-256 is
  `83de59ee571ab6dd7b02e8d262f6949c1eb67bd3bbf44f0962ff7f01104602f4`.
  Source is `a2521c6`, explicitly marked modified. These exclude model/network
  time and establish no end-to-end speedup.
- The latest completed [Scorecard workflow][scorecard], at main `88dc0b9`,
  reports **8.1** on 2026-12-14: Code-Review 0, CII-Best-Practices 0,
  Branch-Protection 3 and Contributors 0. Local workflow analysis found no
  findings with its existing 34 suppressions unchanged. The local audit used
  offline mode; authenticated analysis remains a required CI check.
- GitHub inspection found zero open issues, dependency PRs or security alerts;
  main requires 18 strict checks, signed commits and resolved conversations,
  but zero approving reviews. These are dated observations, not future claims.
- [Release 0.0.59][release] has the correct title and 21 assets. All 19 assets
  named in its checksum manifest match their downloaded bytes. The manifest
  has a valid Sigstore signature for the exact release workflow identity and
  GitHub Actions OIDC issuer. All six archives and the installer have verified
  provenance for
  `refs/tags/v0.0.59` and that workflow. The 0.0.58 and 0.0.59 release-note
  checks pass against merged PRs and every asset digest. The annotated tag's SSH signature
  verifies for the maintainer's configured identity. Both macOS archive binaries
  pass strict code-signature verification; the installer signature and stapled
  notarization ticket also verify. System trust access was required for these
  checks. This is not a claim that
  every downloaded package was installed or every archive reproduced.

## Subsequent execution evidence

- PR #207 adds the signed-release composite Action. Its first live upload
  produced a GitHub annotation at `.github/fixtures/manuscript.md:6`.
  The fabricated-reference case remains a required negative integration test;
  a separate clean case exercises uploads without introducing product findings.
  The helper passes 16 contracts and exact coverage of 215 executable lines.
- The Docker `--network none` pipeline and check contract passed on GitHub
  at `396aa0a`. It uses deterministic test engines, not live model inference.
- The owner-authorised review configuration now requires one approving review
  and still dismisses stale approvals. A real independent review is outstanding.
- All nine [end-to-end measurements](2026-12-15-end-to-end-performance.md)
  are recorded, including three local deadline failures and missing OCR weights.
  These observations do not establish successful local performance or RAM profiles.
- Native package contracts exposed unsuccessful explicit-help exit statuses
  in the published 0.0.59 CLI. A regression reproduces this on the release
  build; the current source repair covers the root and all five subcommands.
  The repaired candidate's help check is separate from immutable release assets.
  The local source gate passes at 14,419/14,419 statements with zero lint
  issues. Fresh CI must pass before this repair is accepted.
- Website sources now correct grounding, privacy, provider-limit and reader
  claims. Local build, HTML, contrast, frontmatter, regression, audit and exact
  helper coverage pass. Rendered axe reports zero violations on 25 pages and
  111 manual-review cases. Lighthouse passes at 97/98/99/99 performance on its
  four pages, with accessibility, best practices and SEO at 100. Earlier
  homepage observations were 83 and 98, so no comparative speedup is claimed.
  Website 0.0.3 is now published and audited. Its generator still reports a
  generic contact-form requirement on the GitHub-links contact page.

These additions do not claim that the all-nine threshold is met. Cursor
requires authentication, Gemini CLI and Nix are absent, RAM-profile and OCR
model choices remain unresolved, and public badge/distribution evidence still
requires owner actions. No registration, legal certification or independent
human approval is invented.

## Human review and decision packet

No invitation, review request or badge application was sent. The separately
approved website 0.0.3 is published and production verification passes.

1. **Independent review:** nominate a human reviewer and give them the current
   [iteration diff][pr]. Review provider failure routing, assertion/mutation proofs,
   benchmark gold separation and the external accuracy limitations. Record an
   actual GitHub review. One approving human review is now required in
   [branch protection][protection], with stale approvals dismissed. This
   enforcement does not substitute for an actual review or the required
   historical review ratio. Do not invent a reviewer or approval.
2. **D7 annotation:** choose the existing plan's annotation option and name the
   second independent annotator and adjudicator. Use a fixed first source slice,
   label independently before adjudication, and retain labels and disagreement
   for kappa. Published outside labels do not resolve D7's human-gold decision.
3. **P1.50 model selection:** select the model and exact digest before RAM-profile
   measurements. Installed candidates observed were `qwen3.5:4b` and
   `qwen3.5-code:latest`. Nothing was pulled and no model default changed.
4. **Public best-practices badge:** the owner must register and substantiate the
   project in the [OpenSSF portal][badge], retaining a public project URL and
   evidence for each passing criterion. The
   [criterion packet](2026-12-15-best-practices.md) prepares all 67 passing
   criteria for owner review without making certifications. The linked
   Silver/Gold packet adds all 78 higher-level criterion entries. An account or a
   self-declared passing
   badge cannot be supplied by repository files.
5. **Remaining distribution:** nominate a maintainer for additional distribution
   submissions and tracking. The public Homebrew cask already exists; prepare
   and test any additional recipe before the human sends it. No upstream
   submission or Repology entry is claimed.

6. **Additional verification tools:** the maintainer approved gobco revision
   `7a099954a61f3955163d5cef03e884c2e72622dd` for disposable measurement;
   Nix remains deferred and unapproved. The authorised installed agy validator
   passes its native package contract; Gemini CLI remains uninstalled and is
   not claimed verified. Cursor needs an authenticated native request. Keep
   unavailable build/loader/coverage results unverified.
7. **OCR execution:** the configured model is
   `hf.co/lmstudio-community/olmOCR-2-7B-1025-GGUF:Q4_K_M`. It is absent.
   Select an appropriate existing OCR endpoint or explicitly approve the named
   model installation on suitable hardware before claiming the long-PDF result.
8. **Website publication, complete:** PR 8 merged and website 0.0.3 is
   published with the maintainer's explicit authority. The signed tag, live
   release and downloaded artifacts passed audit. Production HTTP 200,
   exact-file and security-header checks pass in
   [run 49760004067](https://github.com/sebastienrousseau/draftlib.github.io/actions/runs/49760004067).
   The core release still has its own acceptance and merge gates.

All remaining implementation items and their ordering live in the
[canonical plan](../IMPLEMENTATION-PLAN.md#mandatory-acceptance-floor-2026-12-15).
This audit grants no merge, tag, model installation or external submission
authority. The maintainer's later 0.0.60 exception supersedes the requirement
that the documented deferred categories reach nine before release; it does
not raise their scores. Both PRs still need to be merged through authorised
channels, automated gates and branch protection remain in force, and
publication and personal certifications remain the maintainer's actions.

[scorecard]: https://github.com/sebastienrousseau/draft/actions/runs/49389294513
[release]: https://github.com/sebastienrousseau/draft/releases/tag/v0.0.59
[pr]: https://github.com/sebastienrousseau/draft/compare/main...feat/v0.0.60
[protection]: https://github.com/sebastienrousseau/draft/settings/branches
[badge]: https://www.bestpractices.dev/

[cask]: https://github.com/sebastienrousseau/homebrew-tap/blob/main/Casks/draft.rb

## Maintainer-approved integration and Gold assessment

The maintainer selected the installed agy integration and authorised the
verified website preview. agy 1.5.30's strict native validator discovers all
four packaged skills and one confined MCP server, with zero errors or warnings.
The new format translates the shared source definition to agy's native
`mcp_config.json`; it does not drop the server to silence validation.

The approved website preview now passes live verification from signed commit
`b817f461e37e3ceb701ea9d261cd791c8fa3ccc1`. Its
[deployment run](https://github.com/sebastienrousseau/draftlib.github.io/actions/runs/49739645959)
reports Cloudflare version `ab63a637-0afd-4a8a-8775-7f1175bacfcc`. The runner
fetched `/` and `/llms.txt` with HTTP 200 and matched both committed files
byte-for-byte. The homepage also passed CSP, HSTS and `nosniff` header checks.
The preceding run returned HTTP 403; it did not recur, and its cause remains
unconfirmed. No access policy was changed. The
[review PR](https://github.com/sebastienrousseau/draftlib.github.io/pull/8)
was subsequently merged and website 0.0.3 published under explicit authority.
The [16 December record](2026-12-16-acceptance.md) includes production proof.

The request for a Gold assessment now includes all 145 criterion entries:
67 Passing, 55 Silver and 23 Gold. The
[Silver/Gold packet](2026-12-15-gold-assessment.md) records unmet and unverified
requirements explicitly. GitHub shows one human contributor and one human
collaborator. A second real maintainer, significant unassociated contribution,
review history and branch-coverage evidence remain requirements. The published
Linux/amd64 executable has an independently matching rebuild; other artifact
scopes remain unverified. No Gold badge, authenticated submission or personal
certification is claimed. A browser connection is required for portal work.
