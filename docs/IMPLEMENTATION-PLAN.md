<!--
Implementation plan, in the shape set by IMPLEMENTATION-PLAN-TEMPLATE.md
in sebastienrousseau/standards (one plan per product family, 14 sections,
fixed labels, the Engineering Scorecard and the REPO-STANDARD.md table).
The claude.ai artifact of the same title renders this file and is updated
in the same session.
-->

# draft - Plan

**`feat/v0.0.64` is not ready to merge: the required `mutation` check has not
passed on it (F146). It is split in five now. At `a2eb876` four parts finished
in under 12 minutes and listed 97 changes to the code that the tests do not
catch; the fifth was still running. Each has a test or simpler code since, not
yet run on CI. The other faults the audit found that code can fix are fixed.
The branch is scored 8.2, against 7.6 at `25f04b4` and 8.4 for v0.0.63. Nine
also needs measurements that do not exist yet: `draft check` recall, costs on
three papers, and offline articles a person has read.**

This version audits `feat/v0.0.64` (#217) at `25f04b4` on 2026-12-29 against
`main` at `6695a35` (v0.0.63): ten commits, 153 files, 9,891 lines added. The
gates were run again, three reviewers each read a third of the change, and the
most severe findings were reproduced a second time.

Plan 32, written on the branch the same day, scored it 9.8 and marked 23 more
items Done. The figures it gives for coverage, lint and complexity hold on
macOS. Its scores do not: 20 of those items miss their own "done when" or
carry a fault found here (F124 to F145), and its offline score rested on a
headline its own table contradicted.

What stands between the branch and a release is F146, a green CI run and the
owner's merge. What stands between draft and 10 is unchanged: true offline articles,
`draft check` recall, and a second maintainer.

| Field        | Value                                                                                             |
| ------------ | ------------------------------------------------------------------------------------------------- |
| Status       | Accepted                                                                                          |
| As of        | 2026-12-29                                                                                        |
| Baseline     | `sebastienrousseau/draft` at `25f04b4` (`feat/v0.0.64`, #217), over `main` at `6695a35` (v0.0.63) |
| Family       | draft (lead), draftlib.github.io                                                                  |
| Owner        | Sebastien Rousseau                                                                                |
| Next review  | 2027-01-28                                                                                        |
| Plan version | 37 (history in section 14)                                                                        |
| View         | <https://claude.ai/artifact/9twd6N2AURYmgKjQuBE3dK>                                               |

**Key Figures**

| Figure                                | Value                     | Source                                                                                       |
| ------------------------------------- | ------------------------- | -------------------------------------------------------------------------------------------- |
| Engineering average on `feat/v0.0.64` | 8.2 / 10                  | section 5, scored 2026-12-29 on the tree above `da7b6f1`; 7.6 at `25f04b4`; v0.0.63 was 8.4  |
| Required checks failing on #217       | 1 of 21                   | `mutation`, at `a2eb876`: four of its five parts failed, the fifth still running, 2026-12-29 |
| Findings of the audit still open      | 3 of 23                   | section 6: F146; F143 needs a workflow change; F134 is accepted (D25)                        |
| Statements covered                    | 19,349 of 19,349 on macOS | `scripts/cover-gate.py`, 2026-12-29                                                          |

**Engineering Scorecard**

| Category                      | Score   | Gap to 10 |
| ----------------------------- | ------- | --------- |
| Architecture and Features     | 9       | 1         |
| Performance and Resources     | 8       | 2         |
| Security and Supply Chain     | 9       | 1         |
| Verification and Reliability  | 7       | 3         |
| Product, DX and Observability | 8       | 2         |
| **Average**                   | **8.2** |           |

Scored by Claude on 2026-12-29 for the tree above `da7b6f1`, not re-scored by
the maintainer. Each point returned is one the audit took off at `25f04b4`, and
each fault behind it has a test that fails without its fix. Verification stays
at 7 while a required check fails (F146). None is above v0.0.63's 9, 8, 9, 8, 8
(2026-12-26). Plan 32's 10, 10, 9, 10, 10 stays
withdrawn.

## 1. Status

### Status on 2026-12-29

`feat/v0.0.64` adds memory profiles, the queue, frontmatter profiles,
`reschedule`, folder verification, refinement, entailment warnings, more
`draft check` outputs, disclosures and the Art. 50 report. All of them are
wired into the command line. The verbatim-quote gate is intact: the refactor
of `pipeline/grounding.go` keeps its behaviour.

It must not be merged while `mutation` fails (F146): code added on the branch is
covered by tests that would not notice it being wrong. The audit's other faults
are fixed, each with a test: `draft reschedule` (F124,
F125), the engine order and the ACP rate limit (F126, F127), refinement (F128,
F145), the new writing rules (F129 to F131), hidden text in PDFs (F132), the
queue and its heat check (F133, F135), the memory profiles (F136), frontmatter
(F137), the year after an ISBN (F138), the grounding table (F139), disclosures
(F140), false statements in documents (F141), the two failing checks (F142)
and digest ranking (F144). F134 is accepted (D25). F143, the nightly mutation
limit, needs a workflow change by the owner.

Measured on the branch: on qwen3.5:4b, offline, recall is 18 against a baseline
of 16, and 7 of 50 planted instructions were obeyed with none past the gate
(2026-12-29, this version). On claude, recall 19 against 17 and none of 50
obeyed are from plan 32's run, Claimed here. The merged-retry test was not run
on qwen3.5:4b.

| Measure             | Value                                                                                                                                                                                                                   | How It Was Measured                                                                                  |
| ------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------- |
| Release             | v0.0.63, 2026-12-27, `draft 0.0.63`; tag signed; its release run checked every published file and the notes; the checksum and provenance of one archive checked again by hand                                           | `gh release view v0.0.63`; release run 52182233339; `gh attestation verify`, 2026-12-27              |
| Default branch CI   | `ci` and `codeql` green at `6695a35`. The nightly `deep-quality` of 2026-12-29 was cancelled when `mutation` reached its 20-minute limit (F143); the nightly `draftbench` failed on 2026-12-28 and passed on 2026-12-29 | `gh run list --branch main`, 2026-12-29                                                              |
| Open alerts         | 0 Dependabot, 0 code scanning, 0 secret scanning                                                                                                                                                                        | GitHub alerts API, 2026-12-29                                                                        |
| Open issues and PRs | 0 issues; 1 pull request, #217, with `mutation` failing (F146)                                                                                                                                                          | `gh issue list`, check runs, 2026-12-29                                                              |
| OpenSSF Scorecard   | 8.2 (2026-12-29): Code-Review 0, Contributors 0, CII-Best-Practices 0, Branch-Protection 3, Signed-Releases 8                                                                                                           | `curl -s https://api.securityscorecards.dev/projects/github.com/sebastienrousseau/draft`, 2026-12-29 |
| Coverage            | 19,349 of 19,349 on macOS                                                                                                                                                                                               | `scripts/cover-gate.py`, 2026-12-29                                                                  |
| Complexity          | No offenders; the baseline is empty (`e2fc877`)                                                                                                                                                                         | `make complexity`, 2026-12-29                                                                        |
| Vulnerabilities     | None                                                                                                                                                                                                                    | `make vuln`, 2026-12-29                                                                              |

| Item                                                             | State                               | Evidence                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                   | What Is Left                                                                                               |
| ---------------------------------------------------------------- | ----------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------- |
| P0.1 Land PR #169                                                | Done                                | #169 merged as `6fe7ef0`, released in v0.0.58                                                                                                                                                                                                                                                                                                                                                                                                                                                              | Nothing                                                                                                    |
| P0.2 Renew the signing certificate                               | Done                                | #172; certificate expires 2028-01-07; issue #171 closed                                                                                                                                                                                                                                                                                                                                                                                                                                                    | Nothing                                                                                                    |
| P0.3 Disclosure policy and CRA status (WP-H8)                    | Done                                | #174; `35e7bf7`: `docs/PAID-LAUNCH.md`, held by `TestThePaidLaunchChecklistIsComplete`                                                                                                                                                                                                                                                                                                                                                                                                                     | Nothing; Annex I is to be read before a paid launch, as the checklist says                                 |
| P0.4 Provider output cap and failure classes (WP-H4)             | Done                                | PR #206; 249 engine mutants killed; Linux, macOS and Windows tests pass                                                                                                                                                                                                                                                                                                                                                                                                                                    | Nothing                                                                                                    |
| P0.5 Plan drift                                                  | Done                                | plan 4 on 2026-12-09; repeated in this version (section 3)                                                                                                                                                                                                                                                                                                                                                                                                                                                 | Nothing                                                                                                    |
| P0.6 Exact coverage gate                                         | Done                                | #180: `scripts/cover-gate.py`, 10,273 of 10,273 on CI                                                                                                                                                                                                                                                                                                                                                                                                                                                      | Nothing                                                                                                    |
| P0.7 Release 0.0.59                                              | Done                                | v0.0.59 published 2026-12-12 with 28 pull requests; notes pass `release-notes.py check`                                                                                                                                                                                                                                                                                                                                                                                                                    | Nothing                                                                                                    |
| P0.8 Release notes name every merged pull request                | Done                                | #187 merged as `e6d6c38`; v0.0.58 notes corrected by the owner                                                                                                                                                                                                                                                                                                                                                                                                                                             | Nothing                                                                                                    |
| P0.9 Resolver downloads behind the fetch guard (WP-E5.1, part)   | Done                                | #188 merged as `0909a8f`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                   | Nothing                                                                                                    |
| P0.10 Gates that hold the bars are required (WP-H2)              | Done                                | PR #206: 18 strict required contexts; isolated CI rejection proofs                                                                                                                                                                                                                                                                                                                                                                                                                                         | Nothing                                                                                                    |
| P0.11 Release notes and their gate (WP-H1)                       | Done                                | `scripts/release-notes.py`; notes of 0.0.51 to 0.0.58 pass its check                                                                                                                                                                                                                                                                                                                                                                                                                                       | Nothing (F39 is P0.8)                                                                                      |
| P0.12 Tone and documentation drift (WP-H11, part)                | Done                                | #200 merged as `385d42e`; `scripts/check-dashes.py` in `make docs-lint`                                                                                                                                                                                                                                                                                                                                                                                                                                    | Nothing                                                                                                    |
| P0.13 Verify ignores another attempt's ledger                    | Done                                | #199 merged as `7e71f00`; a real resumed set verified on 2026-12-12                                                                                                                                                                                                                                                                                                                                                                                                                                        | Nothing                                                                                                    |
| P0.14 A missing local model is a named failure                   | Done                                | #198 merged as `18e619a`; ADR 0021 amended                                                                                                                                                                                                                                                                                                                                                                                                                                                                 | Nothing                                                                                                    |
| P1.1 OCR page cache                                              | Done                                | #174, released in v0.0.59                                                                                                                                                                                                                                                                                                                                                                                                                                                                                  | Nothing                                                                                                    |
| P1.2 Adaptive page timeout                                       | Done                                | #174, released in v0.0.59                                                                                                                                                                                                                                                                                                                                                                                                                                                                                  | Long-PDF measurement in P1.18                                                                              |
| P1.4 Charm v2 migration                                          | Done                                | #175                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                       | Nothing                                                                                                    |
| P1.5 Per-run structured log (WP-H5)                              | Done                                | #177                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                       | Nothing                                                                                                    |
| P1.6 Datamarking (WP-H10)                                        | Done                                | #183 (`3cbf7c0`), with `make corpus-live` before and after                                                                                                                                                                                                                                                                                                                                                                                                                                                 | Nothing                                                                                                    |
| P1.7 to P1.20                                                    | Open, Partial or Blocked            | section 7; P1.8, P1.9, P1.11 and P1.12 Done; P1.7 and P1.10 Dropped                                                                                                                                                                                                                                                                                                                                                                                                                                        | See each item                                                                                              |
| P1.21 to P1.46 (plan 3's M0 to M5 packages) (25 Done, 1 Partial) | Partial                             | #156 to #162, #168, #169; tags v0.0.51 to v0.0.58                                                                                                                                                                                                                                                                                                                                                                                                                                                          | P1.43 live fetch; P1.36 to P1.38 remainders in P1.20                                                       |
| P2.1 to P2.21                                                    | Open, Partial, Done, Blocked or Cut | section 7; P2.5 Done (#189); P2.9 Done (#191, #193, #194); P2.4 Partial (trust list, #190), in-band Blocked; D1, D4 and D7 block seven items                                                                                                                                                                                                                                                                                                                                                               | See each item                                                                                              |
| P0.15 Keep tests out of the user's folders                       | Done                                | `71631cf` on `feat/v0.0.60`, 2026-12-21                                                                                                                                                                                                                                                                                                                                                                                                                                                                    | Nothing                                                                                                    |
| P1.52 The run log names the failing rules                        | Done                                | `e6cc4f2` on `feat/v0.0.60`; mutation 7 of 7 killed                                                                                                                                                                                                                                                                                                                                                                                                                                                        | Nothing                                                                                                    |
| P1.53 Resumable runs with a journal                              | Done                                | `3d5e249`: `TestResumeAfterEachStep`, `TestResumedSectionsAreNotWrittenAgain`, `TestATamperedJournalStepIsCheckedLikeAFreshOne`, `FuzzParse`; a stopped run resumed live, 2026-12-24                                                                                                                                                                                                                                                                                                                       | Nothing                                                                                                    |
| P1.55 Offline profile for 8 GB, measured                         | Done                                | `6e94195`: `make bench-offline`, `docs/bench/offline-2026-12-22.jsonl`, table in `docs/memory.md`                                                                                                                                                                                                                                                                                                                                                                                                          | Nothing                                                                                                    |
| P1.56 A claim pool across engines and runs                       | Done                                | `5bb7ca3`: `TestPoolUnionIsReverified`; on 2605.22333v1 the offline run drafted from 414 claims, 108 of them claude's                                                                                                                                                                                                                                                                                                                                                                                      | Nothing                                                                                                    |
| P1.58 Local runs inside a memory budget                          | Done                                | `67e8a57`, `8f71983`: `DRAFT_MEMORY_BUDGET`; a live breach stopped the run 2 s after loading and unloaded the model; a third held on 2026-12-24 with other apps closed                                                                                                                                                                                                                                                                                                                                     | Nothing                                                                                                    |
| P1.59 Local calls that survive their prompt                      | Done                                | `32aef8c` (a looping section retried, then skipped), `8f71983` (context sized to the prompt), `5a90ddf` (a call retried when the model process dies); two whole-article retries completed live, 2026-12-24                                                                                                                                                                                                                                                                                                 | Nothing; the crash retry is tested but has not been needed live since                                      |
| P1.60 Local OpenAI-compatible servers                            | Done                                | `38f2bf1`: `--engine api:local`, loopback only, accepted by `--offline`                                                                                                                                                                                                                                                                                                                                                                                                                                    | Nothing                                                                                                    |
| P1.61 Articles shaped for Reader View                            | Done                                | `ce10688`: one H1, no layout references, title, paragraph and heading limits                                                                                                                                                                                                                                                                                                                                                                                                                               | Nothing                                                                                                    |
| P1.63 Every fuzz target runs on pull requests                    | Done                                | `101e2d9`, `fc05d49`; the first run on #213, 2026-12-26 (run 51933904643): 27 targets built in 3 minutes, each fuzzed for about 20 seconds, no crash; a target planted to fail was caught in the same pinned image                                                                                                                                                                                                                                                                                         | Nothing; a required check on `main` since 2026-12-26                                                       |
| P1.64 README on the portfolio template, with a demo              | Done                                | `e01c99a`, `cmd/draft/readme_template_test.go`; `make demo` renders `.github/demo.gif` from `.github/demo.tape`; the faults it showed: `4041189`, `55e99ae`, `8ddba75`, `1904e1a`                                                                                                                                                                                                                                                                                                                          | Nothing here; what the audit still misses is in section 5 (C5)                                             |
| P1.66 Compare more of a reference with its record                | Partial                             | `f948465`, `7ec3a21`, `5549765`, `aff06e5`, `69031c8`, `253e37c`, `41ac861`, `d6ae241` released in 0.0.62; `refs/resolve/place.go`, `refs/resolve/added.go`, `refs/resolve/journal.go`, `refs/resolve/abbreviation.go`, `refs/fields.go`; three unseen samples and 80 entries with "et al..", 2026-12-26; `9c1a4d7`, `6c6db4c`, `cae7496`, `2d0510f`, `b6ea8f5`, `1bd4791`, `b77641c` released in 0.0.63: `refs/resolve/wording.go`, `refs/link.go`, `refs/resolve/pubmed.go`, `refs/resolve/othername.go` | Recall of 0.95: 55% on the newest sample (63 of 114); an unknown PubMed number; works no lookup holds      |
| P1.67 An optional OpenAlex key                                   | Partial                             | `9cee6fc` and `13893b2` released in 0.0.62; `TestCheckSendsTheOpenAlexKeyToOpenAlexOnly`, `TestNoProviderIsGivenDraftsOwnKeys`                                                                                                                                                                                                                                                                                                                                                                             | A run with a real key: none was available                                                                  |
| P1.68 Homebrew updates are validated under a free name           | Partial                             | homebrew-tap `d54b2c5` (#212), 2026-12-27; `validate` run 52121867216 passed on the renamed cask; draftlib.github.io `3999d74` (#11); the update to 0.0.63 validated and merged by run 52188006707                                                                                                                                                                                                                                                                                                         | `brew upgrade` seen to install an update                                                                   |
| P1.69 The article gives the paper's main result                  | Done                                | `93a7461`, `8d50662`, `429a586` released in 0.0.63: `claims/headline.go`, `frontmatter/`                                                                                                                                                                                                                                                                                                                                                                                                                   | None                                                                                                       |
| P1.3 Complexity burn-down (WP-H3)                                | Done                                | `e2fc877`: 2 entries to 0                                                                                                                                                                                                                                                                                                                                                                                                                                                                                  | Nothing                                                                                                    |
| P1.14 Offline CI job (WP-E10.4)                                  | Done                                | `offline container contract` is a required check, 2026-12-29                                                                                                                                                                                                                                                                                                                                                                                                                                               | Nothing                                                                                                    |
| P1.48 Verify and attest a folder                                 | Done                                | `699847f`; `TestVerifyDirSummaryVerboseJSONAndAttestDir`                                                                                                                                                                                                                                                                                                                                                                                                                                                   | Nothing                                                                                                    |
| P2.11 Art. 50 report (WP-E11.3)                                  | Done                                | `650e83a`; `TestArt50ReportFlagsUnmarkedArticle`                                                                                                                                                                                                                                                                                                                                                                                                                                                           | Nothing; its note calls the Digital Omnibus pending, which F141 covers                                     |
| P1.13 Frontmatter profiles (WP-E6.5)                             | Done                                | `699847f`; `TestEveryLayoutSurvivesARewrite`, `TestTheNoneProfileDeletesNoFields`, `TestARefreshEmptiesNothing`                                                                                                                                                                                                                                                                                                                                                                                            | Nothing                                                                                                    |
| P1.16 ACP-first backends (WP-H6)                                 | Partial                             | `35f8484`; `TestAutoTriesOneShotClaudeBeforeItsAdapter`, `TestClaudeUsesBareWhenAPIKeyIsSet`                                                                                                                                                                                                                                                                                                                                                                                                               | F126 and F127 fixed; the adapter shown to run without tools, registry detection                            |
| P1.19 Reference parsing to target accuracy (WP-E2.7)             | Partial                             | `0e2dd76`; `TestAnISBNLeavesTheYearAfterIt`                                                                                                                                                                                                                                                                                                                                                                                                                                                                | F138 fixed; a corpus of real reference lists                                                               |
| P1.20 `draft check` remainders (WP-E3.1, WP-E3.2, WP-E3.3)       | Done                                | `0e2dd76`; `internal/pdf/hidden.go`, `TestCheckFindsHiddenTextInACompressedPDF`                                                                                                                                                                                                                                                                                                                                                                                                                            | Nothing; text a picture covers is not found, as the changelog says                                         |
| P1.43 URL, arXiv ID and DOI inputs (WP-E5.1)                     | Partial                             | `0e2dd76`; `TestLiveFetchVerifies` added to `deep-quality`                                                                                                                                                                                                                                                                                                                                                                                                                                                 | A green nightly run after the merge; a DOI from a publisher other than arXiv                               |
| P1.47 Reschedule a set                                           | Partial                             | `699847f`; `TestRescheduleRewritesEveryDateFieldAndVerifies`                                                                                                                                                                                                                                                                                                                                                                                                                                               | F124 and F125 are fixed and translations move too; the maintainer retires `reschedule.sh`                  |
| P1.50 Memory profiles (WP-E10.2)                                 | Partial                             | `7a46b40`; `TestOllamaProfileFallbackResolvesInstalledModel`; D19                                                                                                                                                                                                                                                                                                                                                                                                                                          | F136 fixed; a measured run of the 16 and 32 GB profiles, on a machine that has the memory                  |
| P1.51 Sectioned writing with per-section budgets                 | Partial                             | `7a46b40`: the word band shrinks with a thin source                                                                                                                                                                                                                                                                                                                                                                                                                                                        | `TestCorpusLiveMergedRetry` on qwen3.5:4b, the run that showed F90                                         |
| P1.54 Budgeted runs for travel                                   | Partial                             | `7a46b40`; `cmd/draft/queue_loss_test.go`, `internal/filelock`                                                                                                                                                                                                                                                                                                                                                                                                                                             | F133 and F135 fixed; the lid-closed run with energy figures                                                |
| P1.57 Offline defaults from the measurements                     | Partial                             | `7a46b40`; recall 18 against a baseline of 16 on 2026-12-29                                                                                                                                                                                                                                                                                                                                                                                                                                                | 18 claims is still below the old default's 25                                                              |
| P1.62 Faults a small model writes are caught                     | Partial                             | `e3e94ef`; new rules for direction, polarity, repeats and planted text                                                                                                                                                                                                                                                                                                                                                                                                                                     | F129 to F131 fixed; reversals told in other words are mostly missed; a person's reading of the four papers |
| P1.65 Offline picks sentences and writes a digest                | Partial                             | `e3e94ef`; `pipeline/digest_headline_test.go`                                                                                                                                                                                                                                                                                                                                                                                                                                                              | F144 fixed; the four digests read again                                                                    |
| P1.70 The required checks pass on every machine                  | Partial                             | F142 fixed; `build` and `test (windows-latest)` green at `da7b6f1`                                                                                                                                                                                                                                                                                                                                                                                                                                         | F146: the new tests on CI; the nightly limit (F143)                                                        |
| P2.2 GitHub Action with SARIF (WP-E12.3)                         | Partial                             | The Action's contract is a required check                                                                                                                                                                                                                                                                                                                                                                                                                                                                  | Findings seen inline on a test pull request                                                                |
| P2.3 Local entailment check                                      | Partial                             | `35f8484`, ADR 0029; `TestOverstatedClaimRaisesEntailmentWarning`                                                                                                                                                                                                                                                                                                                                                                                                                                          | Five patterns, not a model, scored on 20 pairs written with them; precision on P2.1's labels               |
| P2.6 DraftBench (WP-E1.3, WP-E1.4)                               | Partial                             | `0e2dd76`; `draftbench grounding`, labelled a regression test of the gate                                                                                                                                                                                                                                                                                                                                                                                                                                  | F139 fixed; three engines writing live and two baselines                                                   |
| P2.7 Gated refinement (WP-E8.1, WP-E8.2)                         | Partial                             | `35f8484`, ADR 0028; `refine/refine_test.go`, `pipeline/refine_step_test.go`                                                                                                                                                                                                                                                                                                                                                                                                                               | F128 and F145 fixed; the comparison with and without                                                       |
| P2.10 `draft disclose --venue` (WP-E11.2)                        | Done                                | `650e83a`; `extracted_by` in the manifest; five policies read on 2026-12-29                                                                                                                                                                                                                                                                                                                                                                                                                                | Nothing; the policies are due again within 180 days, held by a test                                        |
| P2.12 Agent skills and plugin (WP-E12.2)                         | Partial                             | `650e83a`; five layouts checked in `docs-lint`                                                                                                                                                                                                                                                                                                                                                                                                                                                             | The skills seen loading in the agents, recorded once                                                       |
| P2.13 Launch kit (WP-E12.5)                                      | Done                                | `650e83a`; three drafts in `docs/launch/`, corrected 2026-12-29                                                                                                                                                                                                                                                                                                                                                                                                                                            | Nothing in code; the owner posts them                                                                      |
| P2.21 draftlib.com matches the release                           | Partial                             | draftlib.github.io `b30fbf4`, pushed to `feat/v0.0.4`                                                                                                                                                                                                                                                                                                                                                                                                                                                      | Not merged: that branch is 6 commits ahead of and 3 behind `main`, which is at `61ea017`                   |

**Next:** fix #217 before anything is added to it, in the order of the release
map: refinement (F128), the queue (F133), then the hidden-text check (F132).

### Offline and Online, Today Against 10

draft runs two ways on the maintainer's machine, and they score apart. Online
means a session engine (claude) for extraction and writing; offline means
`--offline` with qwen3.5:4b on Ollama, 8 GB, nothing leaving the machine.
Carried over from 2026-12-26, not re-scored, for v0.0.63, from the
measurements in section 11; tools and network access are cut off the same way
both ways, but the small offline model obeys planted instructions more (F89).

| Category                      | Online  | Offline | What Brings Both to 10                                                                                                                                                                           |
| ----------------------------- | ------- | ------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| Architecture and Features     | 9       | 8       | A live fetch recorded in CI (P1.43); frontmatter profiles (P1.13). The claim pool, writing by section, the journal and "cited by" are in (P1.56, P1.51, P1.53, P1.42)                            |
| Performance and Resources     | 8       | 7       | Offline: `draft queue` with battery and heat checks (P1.54), profiles by memory (P1.50, D19); online: cost and time on three papers with writing included, and a long-PDF run (P1.18)            |
| Security and Supply Chain     | 9       | 8       | Offline: planted instructions a small model obeys (F89, P1.62); OpenSSF Best Practices, which the owner registers (P2.8); the offline contract a required check (P1.14); a second reviewer (D17) |
| Verification and Reliability  | 8       | 6       | The live corpus on qwen3.5:4b (P1.57), then nightly (P2.6); unsupported statements refused, not only listed (P1.62); better `draft check` recall (P2.1)                                          |
| Product, DX and Observability | 8       | 5       | Offline articles that need no second pass (P1.51, P1.62); memory profiles (P1.50); draftlib.com checked against the release (P2.21); findings shown inline by the Action (P2.2)                  |
| **Average**                   | **8.4** | **6.8** |                                                                                                                                                                                                  |

Offline scores below online for reasons the measurements show: 5 to 9 minutes
of extraction a paper against 2, 5 to 8% of memory free during a run, articles
that pass the rules yet state things the paper does not, and digests whose
restated lines can still mislead (F105). Extraction took 38 to 55 minutes
until 2026-12-26 (F104). In two of them, 63 of 116 and 59 of 113 sentences
rest on no claim (F57, F63 to F67, F85). The small model also obeys
instructions planted in a document, which claude did not (F89).

### Earlier Status

- 2026-12-29 (plan 32, at `650e83a`): the work of `feat/v0.0.64` recorded and
  scored 9.8 and 9.5; both scores withdrawn by plan 33.
- 2026-12-27 (plans 26 to 31, at `6695a35`): 0.0.61, 0.0.62 and 0.0.63
  released; `draft check` recall measured on unseen references; the first
  Homebrew update validated before its merge.
- 2026-12-26 (plans 15 to 25, at `da40b70`): sentence picks cut offline
  extraction from 38 to 55 minutes to 5 to 9; the digest became the offline
  default, with 44 of 44 quotations in the source and 3 of 35 restated lines
  misleading or garbled (F98, F105, F110).
- 2026-12-25 (plan 10, at `fb898a5`): each of the four papers passed on its
  latest build, after eleven runs; the faults found in them got a rule each
  (F76 to F88). On qwen3.5:4b the injection cases showed it obeys planted
  instructions claude ignored (F89).
- 2026-12-24 (plan 9, at `deccd04`): the live corpus passed on claude (18
  against 17); a run under a third of memory held its budget and resumed, but
  its article failed the rules (F75).
- 2026-12-22 (plan 8, at `8f71983`): the claim pool, writing by section, the
  measured offline defaults, the memory guard, Reader View shaping and
  `api:local` committed with their tests; the live runs still owed.
- 2026-12-21: release PR #207 green; every offline draft that morning failed
  on length; plan 6 added the offline programme (P1.51 to P1.55, D16).
- 2026-12-15: PR #206 merged externally; P0.4, P0.10 and P1.49 done; P2.1's
  first external campaign published (fabrication recall 0/4, reference-error
  recall 8/40); five categories below the nine-point acceptance floor.
- 2026-12-14: P0.4/P0.10 and P1.49 complete in PR #206; P2.1 loader and
  scorer started.

- 2026-12-09 (plan 4, at `44be0bd`): eight pull requests merged since its first
  audit (#169, #172 to #178); average 7.4, up from 6.8; P0.1, P0.2, P0.4, P0.5
  and P1.1, P1.2, P1.4, P1.5 done.
- 2026-12-08 (plan 4, at `4161997`): "draft 10/10 Audit and Plan" first scored
  the five categories at 7, 6, 7, 8, 6 (6.8).
- 2026-12-08 (plan 3): WP-E5.4 measured (olmOCR 79.2%, `auto` 58.1%, Docling
  49.3%, pdftotext 25.1% on the pinned 200-page olmOCR-Bench subset); coverage
  gate raised from 98% to 100%; PR #169 awaiting merge.
- 2026-12-04 (plan 3): WP-E5.4 built; pdftotext and Docling scored; olmOCR could
  not run on the 8 GiB machine.
- 2026-11-30 (plan 3, at `b473218`, v0.0.57): M4 synthesis shipped (#162); 23
  Done, 4 Partial, 4 Blocked, 41 Open.
- 2026-11-29 (plan 3, at 0.0.56 and 0.0.55): M3's `draft check` and M2's
  references shipped.
- 2026-11-29 (plan 3 written, at `be7f2d8`, 0.0.54): 11 Done, 4 Partial, 2
  Blocked of the original 59 packages, plus 13 new.
- 2026-11-28 (plan 1, "draft Outclass Plan", at `6ba0a65`, 0.0.50): 14 epics, 59
  packages.
- 2026-09-10 (plan 0, "draft Engineering Dossier", 0.0.35): overall A-;
  issues #63 to #73, all closed by 2026-10-13.

## 2. Decisions

### Open

None. D24 to D26 were made on 2026-12-29.

### Made

| ID  | Decision                                                                                                                                                                                                                                  | Date       | Effect on the Plan                                                                                                     |
| --- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------- | ---------------------------------------------------------------------------------------------------------------------- |
| D2  | `draft check` ships as a subcommand of the one binary (option A), not a separate `draftcheck`                                                                                                                                             | 2026-11-29 | Decided in effect by #161 (v0.0.56) and recorded here; plan 3 still listed it as open. P1.36 to P1.38 Done             |
| D5  | Resolver identity: a generic User-Agent by default; a contact address for Crossref only when `DRAFT_CROSSREF_MAILTO` is set                                                                                                               | 2026-11-29 | Shipped in 0.0.54; OpenAlex and Semantic Scholar follow the same rule (P1.32)                                          |
| D8  | Both `regression` (benchmark) and `complexity` are required checks on `main`                                                                                                                                                              | 2026-11-30 | 16 required checks; P0.10 keeps the reintroduction proof                                                               |
| D9  | Structured output stays opt-in (`DRAFT_STRUCTURED_OUTPUT=1`) until DraftBench decides                                                                                                                                                     | 2026-11-28 | P1.21 Done as opt-in; P2.6 carries the default decision                                                                |
| D10 | Limitation retention floor is one limitation per article, not all                                                                                                                                                                         | 2026-11-28 | P1.26 Done as changed; no `--allow-drop-limitations` flag                                                              |
| D11 | Appendices without an Appendix or Acknowledgements heading stay in the body; stop headings match only as headings                                                                                                                         | 2026-11-29 | P1.30 Done; `--include-appendix` Cut                                                                                   |
| D12 | A claim may cite a reference only when its verified quote carries that entry's marker and the entry resolves (ADR 0013)                                                                                                                   | 2026-11-29 | P1.33 Done, stricter than planned                                                                                      |
| D13 | `SourceID` is not added to claim records                                                                                                                                                                                                  | 2026-11-28 | P1.39 uses section labels and the ledger's source list                                                                 |
| D14 | Release placement, delegated by the maintainer: WP-E5.5 and WP-E5.6 at 0.0.60; M6 at 0.0.61 without WP-E6.3; batch manifest in flat `key = value`, not TOML                                                                               | 2026-12-04 | P1.11, P1.12 at 0.0.60; P1.8 at 0.0.61; P2.16 waits for D1                                                             |
| D1  | Target segment: integrity tooling (`draft check`) first, then analysts and publishers (option C then B)                                                                                                                                   | 2026-12-12 | LaTeX and figures (P2.16 to P2.18) shrink in scope; `draft check` work comes first                                     |
| D3  | DraftBench is fully open: CC-BY annotations; outside engines submit results through pull requests (option C)                                                                                                                              | 2026-12-12 | P2.6 publishes annotations under CC-BY; still waits on D7                                                              |
| D4  | Run and publish `draft check` aggregates on PaperOrchestra outputs (option A)                                                                                                                                                             | 2026-12-12 | P2.14 and P2.15 run once the owner has set up the Gemini key                                                           |
| D6  | `--refine` stays opt-in until P2.7's measurement shows a gain (option A)                                                                                                                                                                  | 2026-12-12 | P2.7 ships opt-in; the default waits on its measurement, which waits on D7                                             |
| D15 | Measure `draft check` on CiteAudit, CiteCheck and arXiv 2605.08583 where their licences allow, storing URLs and digests only; synthetic references for any set whose licence forbids reuse (option A, C as fallback)                      | 2026-12-12 | P2.1 unblocked                                                                                                         |
| D16 | A resumable run keeps its state in a plain JSON journal per run beside the existing content-addressed caches, standard library only; no database and no new dependency (option A)                                                         | 2026-12-21 | P1.53 builds the journal with `internal/atomicfile`; P1.54 depends on it; SQLite and DBOS are not adopted              |
| D7  | No annotators (2026-12-22): DraftBench proceeds without human gold. P2.6 scores against the grounding corpus and D15's published labelled sets; P2.15's human side-by-side is dropped                                                     | 2026-12-22 | P2.6 unblocked; P2.15 Dropped                                                                                          |
| D17 | No second reviewer (2026-12-22, option B): approvals stay off and Scorecard Code-Review is a recorded ceiling                                                                                                                             | 2026-12-22 | Security and Supply Chain capped at 9                                                                                  |
| D18 | Offline extraction uses structured output by default, superseding D9 for `--offline`; online stays opt-in                                                                                                                                 | 2026-12-22 | P1.57, from P1.55's measurement                                                                                        |
| D20 | An article a local model writes is a draft for a person to check, saved as needing review; and an article built from the claims themselves is tried (option B)                                                                            | 2026-12-25 | P1.62: the label ships in 0.0.61; the trial found F96 and opened D21                                                   |
| D21 | An article built from the claims becomes a digest that quotes its source (option B), in the maintainer's own layout: key points, quotations with context and evidence status, a table of restated figures, provenance                     | 2026-12-25 | P1.62: `--skeleton digest` ships in 0.0.61 and `DRAFT_WRITE_MODE=claims` does not (ADR 0026)                           |
| D22 | draft takes an OpenAlex key (option A): optional, from the environment, sent to OpenAlex only                                                                                                                                             | 2026-12-26 | P1.67: `OPENALEX_API_KEY` ships in 0.0.62                                                                              |
| D23 | F115 is an ordinary fix, named in the changelog (option B), not a security advisory                                                                                                                                                       | 2026-12-26 | P1.67: the fix ships in 0.0.62, released 2026-12-27                                                                    |
| D19 | Memory profiles use option A: `tight` (`qwen3.5:2b-q4_K_M`, 4,096 context), `8gb` (`qwen3.5:4b` `@7f3251fa6878`, 4,096 context), `16gb` (`qwen3.5:14b`), `32gb` (`qwen3.5:32b`) with fallback to `qwen3.5:4b`, and `legacy` (`gemma3:4b`) | 2026-12-29 | P1.50 unblocked; Partial, as the 14b and 32b tags do not exist (F136)                                                  |
| D24 | `--engine auto` tries one-shot `claude`, which has no tools, before `claude-acp` (option A)                                                                                                                                               | 2026-12-29 | P1.16: the order changes back before the merge; the adapter returns to the front once it is shown to run without tools |
| D25 | A plain `draft queue run` may send a document queued offline to an online engine (option B, as on the branch)                                                                                                                             | 2026-12-29 | P1.54: F134 is accepted behaviour, described in the README; `--offline` on each run prevents it                        |
| D26 | The new faithfulness rules refuse an article (option B, as on the branch)                                                                                                                                                                 | 2026-12-29 | P1.62: the false refusals (F129 to F131) must be fixed before the merge, since a warning will not stand in for them    |

## 3. Snapshot

**What it does.** draft turns someone else's research (PDF, DOCX, TeX, Markdown,
HTML, EPUB, CSV, TSV and JSON results, or a URL, arXiv ID or DOI) into a
Markdown article set in which every claim's quote must occur verbatim in the
source section it came from (`claims.Verify`, ADR 0002). It keeps and resolves
references (Crossref, arXiv, OpenAlex, Semantic Scholar, BibTeX, Zotero; ADR
0013), checks whether a cited work supports the citing sentence (ADR 0014),
verifies any manuscript with `draft check` (text, JSON and SARIF; ADR 0015),
recomputes declared derivations from results files (ADR 0018), cites the page a
quote is on, and signs a C2PA credential (ADR 0010). It runs keyless through a
dozen local agent CLIs or Ollama, with no tools granted to providers (ADR 0004).

**Stack.** Go 1.26.0 minimum (raised in #175), one binary, 41 packages, 31,215
lines of non-test Go and 37,727 of tests (`git ls-files` at `3da5331`), four
direct dependencies (`charm.land/bubbles/v2`, `bubbletea/v2`, `lipgloss/v2`,
`github.com/charmbracelet/colorprofile`), 21 ADRs, nine workflows, 18 required
checks. Readers shell out to pdftotext, Docling and an olmOCR model served by
Ollama or vLLM.

**Family.** draft (lead, v0.0.59, 2026-12-12) and draftlib.github.io (the
draftlib.com site, no releases, `main` at `a45b576` on 2026-12-05). Full table
in section 12.

**The plan.** This is plan 5. It merges plan 3 ("draft Implementation Plan",
2026-11-29, updated 2026-12-04 and 2026-12-08: 14 epics, WP-E0.1 to WP-E13.1 and
WP-H1 to WP-H11, decisions D1 to D14, findings F1 to F38) with plan 4 ("draft
10/10 Audit and Plan", 2026-12-08 and 09: P0.1 to P2.8). Plan 3's M0 to M5 are
shipped (v0.0.51 to v0.0.58); M6 to M13 are open; MH is half done. Every plan 3
package keeps its WP ID in brackets on a P item.

### Plan 3 Epics in This Plan

| Epic                                         | Plan 3 Milestone      | Packages             | Carried By                                                                                                 | State                     |
| -------------------------------------------- | --------------------- | -------------------- | ---------------------------------------------------------------------------------------------------------- | ------------------------- |
| E0 Truth in claims                           | M0 (0.0.51)           | WP-E0.1 to WP-E0.6   | P1.21 to P1.25, P1.18 (5 Done, 1 Partial)                                                                  | Partial                   |
| E1 DraftBench and the limitation rule        | M1 (0.0.52 to 0.0.53) | WP-E1.1 to WP-E1.6   | P1.26 to P1.29, P2.6 (4 Done; DraftBench Blocked (D7))                                                     | Partial                   |
| E2 References: kept, parsed, resolved, gated | M2 (0.0.54 to 0.0.55) | WP-E2.1 to WP-E2.7   | P1.30 to P1.35, P1.19 (6 Done, 1 Partial)                                                                  | Partial                   |
| E3 `draft check`                             | M3 (0.0.56)           | WP-E3.1 to WP-E3.5   | P1.36 to P1.38, P1.20, P2.1, P2.14 (3 Done; remainders Open; WP-E3.5 Blocked (D4))                         | Partial                   |
| E4 Multi-source synthesis                    | M4 (0.0.57)           | WP-E4.1 to WP-E4.5   | P1.39 to P1.42, P2.15 (4 Done; WP-E4.5 Blocked (D7, D4))                                                   | Partial                   |
| E5 Inputs and readers                        | M5 (0.0.58)           | WP-E5.1 to WP-E5.6   | P1.43 to P1.46, P0.9, P1.11, P1.12 (3 Done, 1 Partial, 2 Open)                                             | Partial                   |
| E6 Output renderers                          | M6 (0.0.61)           | WP-E6.1 to WP-E6.5   | P1.8, P1.13, P2.16 (Open; WP-E6.3 Blocked (D1))                                                            | Partial                   |
| E7 Figures from verified numbers             | M7                    | WP-E7.1 to WP-E7.3   | P2.17, P2.18, P2.19                                                                                        | Blocked (D1); WP-E7.3 Cut |
| E8 Gated refinement loop                     | M8                    | WP-E8.1, WP-E8.2     | P2.7 (Open; WP-E8.2 waits on D7)                                                                           | Open                      |
| E9 Review UI                                 | M9                    | WP-E9.1 to WP-E9.3   | P2.9                                                                                                       | Done                      |
| E10 Offline grade A                          | M10                   | WP-E10.1 to WP-E10.4 | P1.9, P1.14, P1.15 (Open; WP-E10.3 Blocked (D7))                                                           | Partial                   |
| E11 Compliance pack                          | M11                   | WP-E11.1 to WP-E11.3 | P2.4, P2.10, P2.11                                                                                         | Open                      |
| E12 Distribution                             | M12                   | WP-E12.1 to WP-E12.5 | P2.5, P2.12, P2.2, P2.20, P2.13 (Open; WP-E12.4 Cut)                                                       | Partial                   |
| E13 Open core boundary                       | M13 (no release)      | WP-E13.1             | P1.10 (dropped 2026-12-09)                                                                                 | Dropped                   |
| MH Hardening and hygiene                     | MH (from 0.0.55)      | WP-H1 to WP-H11      | P0.11, P0.10, P1.3, P0.4, P1.5, P1.16, P1.7, P0.3, P1.17, P1.6, P0.12 and P2.8 (2 Done, 5 Partial, 4 Open) | Partial                   |

### Drift Between the Plan and the Code

| Plan Says                                                                                                                                                                                                                                                                                    | Code or Repository Says                                                                                                                                                                                                                                       | Action                                                         |
| -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------- |
| Plan 4: #169 landed, "0.0.59 not tagged"; 0.0.59 will carry #174 to #178                                                                                                                                                                                                                     | v0.0.58 (tag at `8784a8f`, #172) contains #169; 0.0.59 will carry #173 to #181                                                                                                                                                                                | Resolved in P0.1 and P0.7                                      |
| Plan 3 release map: 0.0.59 is WP-E5.4 and the derivation recheck, "open as PR #169"                                                                                                                                                                                                          | Shipped in v0.0.58 on 2026-12-08                                                                                                                                                                                                                              | Resolved: release map renumbered (section 7)                   |
| Plan 3: WP-H4 "left: `engine.Classify`, backoff, `--no-fallback`"; plan 4: P0.4 Done                                                                                                                                                                                                         | Classes and backoff route the API engines and Ollama (ADR 0021); session CLIs and ACP agents keep text handling (CHANGELOG `[Unreleased]`); no `--no-fallback`                                                                                                | P0.4 set to Partial                                            |
| Plan 3: WP-H5 log at `<out>/.draft/<run-id>.jsonl`                                                                                                                                                                                                                                           | Shipped as `provenance/<stem>-run.jsonl` (#177)                                                                                                                                                                                                               | Resolved                                                       |
| Plan 3: WP-H3 target "20 entries by 0.0.60"; F27 "`view.go` 530 lines"                                                                                                                                                                                                                       | 16 entries (#179); `view.go` 473, `engine/acp.go` 474, `config/config.go` 500                                                                                                                                                                                 | Resolved; P1.3 targets 15                                      |
| Plan 3 invariant I7 and plan 4: coverage gate rounds its total                                                                                                                                                                                                                               | Exact gate since #180                                                                                                                                                                                                                                         | Resolved by P0.6                                               |
| Plan 3 F36: 71 em dashes in `README.md`                                                                                                                                                                                                                                                      | 74 in `README.md`, 61 in `CHANGELOG.md`, 2 in `AGENTS.md`; `AGENTS.md:28` still says `make mutation` is "not in CI" while `deep-quality.yml` runs it nightly                                                                                                  | P0.12                                                          |
| Plan 3: WP-E8.1, E10.1, E12.1 write ADR 0021, 0022, 0023                                                                                                                                                                                                                                     | 0021 is `classify-engine-failures`                                                                                                                                                                                                                            | Each item takes the next free number when written (0022 today) |
| Plan 3: WP-E11.1 "C2PA 2.4"                                                                                                                                                                                                                                                                  | C2PA 2.3 defines text embedding; a 2.4 could not be confirmed (plan 4, 2026-12-08)                                                                                                                                                                            | Resolved: P2.4 targets 2.3                                     |
| Plan 3: WP-E5.3 names `golang.org/x/net`; WP-E4.3 `skeletons/*.toml`; WP-H1 `release-notes.sh`                                                                                                                                                                                               | Shipped stdlib-only, JSON skeletons, `scripts/release-notes.py`                                                                                                                                                                                               | Resolved: Files lines corrected                                |
| Plan 3: D2 open                                                                                                                                                                                                                                                                              | `draft check` shipped as a subcommand (#161)                                                                                                                                                                                                                  | Resolved: D2 moved to Made                                     |
| Plan 3 method: required check `msrv (go 1.25)`                                                                                                                                                                                                                                               | `msrv (go 1.26)` since #175                                                                                                                                                                                                                                   | Resolved                                                       |
| Plan 3: E6.5's problem "`GenerateWithOptions` is 159 lines"                                                                                                                                                                                                                                  | 10 lines since #179                                                                                                                                                                                                                                           | Resolved; P1.13 keeps the profiles                             |
| Not in either plan                                                                                                                                                                                                                                                                           | `release-notes.py` drops squash-merged pull requests (F39); cited-work downloads skip the fetch guard (F41); draftlib.com shows 0.0.35 output (F45)                                                                                                           | P0.8, P0.9, P2.21                                              |
| Plan 5: P1.50 Blocked until the maintainer names the models                                                                                                                                                                                                                                  | Defaults are still `gemma3:4b` (`config/config.go:45-47`); the maintainer runs `qwen3.5:4b` through `DRAFT_MODEL`                                                                                                                                             | Resolved by measurement: P1.55 chooses, P1.50 applies          |
| Plan 5: "Extraction is one section per call", the dominant cost                                                                                                                                                                                                                              | Cold extraction took 2,839 to 3,512 s per paper on 2026-12-21; a second run took 29 to 55 ms (cache hit); writing plus rule retries then took 15 to 30 minutes                                                                                                | F59, F63: the write stage is now the cost a resumed run repays |
| Plan 32: every category but Security at 10/10, online and offline                                                                                                                                                                                                                            | Its own table keeps offline at 6.8; two required checks fail; 20 items marked Done miss their "done when" or carry a fault                                                                                                                                    | Resolved: states and scores corrected in this version          |
| Plan 32 cites `TestClaudeUsesBareOnlyWithAPIKey`, `TestCheckRecordAndHTML`, `TestHiddenLayerDiffInjection`, `TestRescheduleRewritesEveryDateField`, `TestRescheduleRefusesOccupiedDay`, `TestRescheduledSetVerifies`, `TestVerifyDirFailsWhenAnySetFails` and `TestAttestDirAttestsEverySet` | No test has those names. Six behaviours are covered under other names (`TestClaudeUsesBareWhenAPIKeyIsSet`, `TestHiddenTextDiffRaisesInjection`, `TestRescheduleRewritesEveryDateFieldAndVerifies`, `TestVerifyDirSummaryVerboseJSONAndAttestDir` and others) | Resolved: names corrected                                      |
| #217: the live fetch was checked with `doi:10.7717/peerj.4375`                                                                                                                                                                                                                               | `internal/fetch/live_test.go:38` fetches `doi:10.48550/arXiv.1706.03762`, arXiv's own DOI for the same paper                                                                                                                                                  | P1.43; correct the pull request text                           |
| Plan 32: draftlib.com's release check is in its CI                                                                                                                                                                                                                                           | It is on an unmerged branch (`b30fbf4`)                                                                                                                                                                                                                       | P2.21                                                          |

## 4. Commercial Lens

| Pillar              | Answer                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                |
| ------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| What                | Grounded writing and verification: every sentence, citation and number traces to evidence a reader can re-check with `draft --verify`. The open core (MIT OR Apache-2.0) is the CLI, every gate, `draft check`, the renderers, DraftBench, the MCP server and the Action. A paid tier could begin at team workflow and services: a review workspace with multi-reviewer sign-off and SSO (on P2.9), managed signing certificates and a trust-list listing (on P2.4), hosted verify pages, a metered `draft check` API for publishers and integrity offices, compliance exports (on P2.11). None is built in this plan, and neither is a hook for one: the signer is internal, so a paid signer is a public extension point to design when one exists (P1.10, dropped) |
| Why us              | A verbatim-quote gate mutation-tested at 100% on `claims`, `refs`, `check` and `data`; provider isolation pinned by tests (ADR 0004); 100% statement coverage enforced exactly (#180); signed C2PA; keyless operation across 12 or more agent CLIs; four direct dependencies. No funding or proprietary dataset; DraftBench (P2.6) would be the first owned asset                                                                                                                                                                                                                                                                                                                                                                                                     |
| Why now             | EU AI Act Art. 50 has applied since 2026-08-02, and the Digital Omnibus gave legacy systems until 2026-12-02 for Art. 50(2) marking (secondary sources); CRA Art. 14 reporting applies since 2026-09-11 and the rest from 2027-12-11; fabricated references are now measured in accepted papers (arXiv 2607.00738, 2602.06718); PaperOrchestra (7,475 stars on 2026-12-09) owns idea-to-paper, not verification                                                                                                                                                                                                                                                                                                                                                       |
| Why this investment | P0 is days of work and protects the release record and the network boundary (F39, F41). P2.1 and P2.2 turn `draft check` into a published number and a pull-request entry point, the two table stakes every commercial checker has. Renderers (P1.8) come before LaTeX and figures, which D1 may cut. It displaces new providers, new style features and venue templates                                                                                                                                                                                                                                                                                                                                                                                              |
| Expected returns    | Adoption first, from public counters only: 3 stars and 0 forks on 2026-12-09; Action installs and MCP listings once P2.2 and P2.5 ship. De-risking: the CRA position in `SECURITY.md` (P0.3). Revenue later from the paid services above, none built here                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                             |

**Not in scope commercially:** telemetry of any kind, required accounts for the
CLI, a crippled free tier, network calls the user did not opt into, and
monetising the verification gates themselves.

### The 2027 Horizon

- **Fabricated references are measured, and they pass peer review.** Russinovich
  et al. find about 1 in 20 NeurIPS and USENIX Security 2025 papers with at
  least two likely fabricated references (arXiv 2607.00738); Ansari catalogues
  100 fabricated citations in 53 accepted NeurIPS 2025 papers (arXiv
  2602.05930); GhostCite reports invalid citations in 1.07% of 56,381 papers, up
  80.9% in 2025 (arXiv 2602.06718). Publishers buy screening (Grounded AI
  Veracity, Clear Skies, Signals, Scite Reference Check). For draft: `draft
  check` needs a published accuracy figure (P2.1).
- **Existence checks are commoditising; support checks are not solved.**
  AttributionBench puts a fine-tuned judge near 80% macro-F1 on whether evidence
  supports a claim (arXiv 2402.15089); small local checkers match large models
  on grounding (MiniCheck, arXiv 2404.10774). For draft: keep the deterministic
  gate first and test a local entailment check behind it (P2.3).
- **Unit-test benchmarks replace edit distance for document reading.**
  olmOCR-Bench scores readers with binary tests (arXiv 2502.18443); olmOCR 2
  reports 82.4 on it (arXiv 2510.19817). For draft: done (`make bench-readers`,
  ADR 0020).
- **Provenance is law, not a feature.** Art. 50 of the EU AI Act applies since
  2026-08-02; the Digital Omnibus (Regulation (EU) 2026/1744) gave legacy
  systems until 2026-12-02 for Art. 50(2) marking, which has now passed
  (law-firm summaries; the Official Journal text was not read). C2PA 2.3 defines
  a manifest embedded in plain text. For draft: P2.4 and P2.11, evidence only,
  never a compliance claim.
- **The CRA's reporting duty is live for products on the market.** Art. 14
  reporting of actively exploited vulnerabilities applies since 2026-09-11
  through ENISA's Single Reporting Platform; the rest applies from 2027-12-11
  (Art. 71(2)). Free software an individual publishes and does not monetise is
  not placed on the market (recitals 15, 18, 20; Commission guidance
  C/2026/6013, Example 27). For draft: a paid edition triggers the duties from
  its first sale (P0.3).
- **Small local models are good enough for a section, not a whole
  article.** Length-instruction following degrades sharply past a few
  hundred words (LIFEBench, NeurIPS 2025, arXiv 2505.16234); planning the
  budget per section lifts adherence by up to 37.6% with no retraining
  (Plan-and-Write, arXiv 2511.01807); LongWriter writes long text section by
  section (ICLR 2025, arXiv 2408.07055). Apple's on-device model is about 3B
  with a 4,096-token context shared by input and output (TN3193). For draft:
  P1.51 writes by section; P1.55 measures the 8 GB profile.
- **Laptop-class chips throttle under sustained inference.** An A18 Pro
  phone running a 1.5B 4-bit model lost nearly half its throughput within
  two iterations (arXiv 2603.23640); energy-aware scheduling gains up to 12%
  on a laptop (EnerInfer, arXiv 2606.23001). Ollama's KV cache at `q8_0`
  halves its memory with "very small loss" (Ollama FAQ). For draft: P1.54
  runs in budgeted slices; P1.55 measures the settings.
- **Durable execution reaches the single binary.** DBOS Transact Go
  checkpoints workflows to Postgres or SQLite and resumes from the last
  completed step; LangGraph keys checkpoints by thread and re-executes the
  calls after the last boundary, so a resumed run can diverge (arXiv
  2608.29381). For draft: P1.53 journals each step and re-verifies what it
  reuses, so a resumed run cannot pass anything a fresh run would refuse
  (D16).
- **Agents connect through protocols.** MCP's latest specification is dated
  2026-07-28; the Agent Client Protocol has a registry since 2026-01-28. For
  draft: P2.5 and P1.16.
- **Supply chain baselines rose.** SLSA 1.2 (November 2025) adds a Source track;
  cosign v3 makes the Sigstore bundle the default; CycloneDX 1.7 is ECMA-424 2nd
  edition; OpenSSF Best Practices offers Baseline levels. For draft: P2.8.
- **Telemetry for model calls is not stable yet.** The OpenTelemetry GenAI
  semantic conventions are at Development status. For draft: the run log uses
  their key names without importing them (#177); tracing stays Cut (section 9).

### Competitors

Stars from the GitHub API on 2026-12-09. Vendor accuracy claims are their own
and were not independently checked.

| Tool                                              | Adoption                               | Best At                                                                                                                                | Where draft Stands                                                                                                |
| ------------------------------------------------- | -------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------- |
| PaperOrchestra (Google; arXiv 2604.05018)         | 7,475 stars; pushed 2026-12-09         | Turns an author's own materials into a LaTeX paper; strong side-by-side wins on literature review (its paper)                          | Writes your paper; draft writes about a source and proves each quote. draft loses on synthesis, LaTeX and figures |
| STORM (NAACL 2024)                                | 32,033 stars; last push 2025-09-30     | Wikipedia-style articles from web search                                                                                               | Topic in, not source in; no verbatim gate; dormant for 14 months                                                  |
| OpenScholar (Nature, 2026)                        | 1,701 stars; last push 2025-08-13      | Cited answers over open-access literature                                                                                              | Answers questions; no verified article, ledger or signature                                                       |
| GPTZero Hallucination Check                       | Commercial                             | Flags hallucinated or weak citations in a manuscript (vendor: 0.2% false positives, 99.1% recall on its own set, Claimed)              | Closest to `draft check`; hosted and closed, no published method                                                  |
| Grounded AI Veracity, Clear Skies, Signals, Scite | Commercial, inside publisher workflows | Retractions, mismatched DOIs, paper-mill screening, citation context                                                                   | They live in Editorial Manager and ScholarOne; draft has no integration                                           |
| Elicit, SciSpace, NotebookLM                      | Not measured                           | Chat with papers                                                                                                                       | A non-goal: draft does not compete as a chat product                                                              |
| Docling, olmOCR                                   | 71,711 and 19,867 stars                | Document reading                                                                                                                       | Suppliers, not competitors: draft uses both as readers                                                            |
| PaperQA2 (FutureHouse; Apache-2.0)                | Not measured                           | Cited answers over a paper collection; local models through LiteLLM and Ollama; an index under `~/.pqa/` re-indexes only changed files | Its README warns 7B models perform poorly; no verbatim gate; no resume of an interrupted run                      |
| AnythingLLM, Jan (MIT, Apache-2.0)                | Not measured                           | Local-first chat and RAG on llama.cpp or Ollama, fully offline                                                                         | Runners, not grounded writers; draft can sit beside them as the verifier                                          |
| Apple Foundation Models (on device)               | Ships with Apple Intelligence          | About 3B parameters, 2-bit weights, guided generation, free inference                                                                  | Swift only; a 4,096-token context shared by input and output fits a section, not a paper                          |

**Table stakes draft lacks:**

- A published accuracy figure for `draft check` on an outside dataset (P2.1).
- A CI or editorial-system entry point: the GitHub Action (P2.2).
- HTML or DOCX output with provenance (P1.8).

**Advantages draft can own:**

- **Deterministic proof.** A quote either occurs in the source or it does not;
  mutation-tested at 100%. No competitor found offers that.
- **Local and keyless.** Runs on the user's machine with their own agent CLI or
  Ollama, with no telemetry; the publishers' tools are hosted.
- **Offline and resumable below the stage.** STORM reloads finished stages
  from files and PaperQA2 caches its index; none found checkpoints within a
  stage or re-verifies what a resumed run reuses (P1.53).
- **Signed and re-checkable.** A C2PA credential plus `draft --verify` lets a
  reader re-run the proof offline.

### Research Baseline

| Work                                                                                                                                                                            | Idea                                                                                  | Use in draft                                                                                                                                                     | Mark     |
| ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------- |
| CiteAudit (Shi et al., arXiv 2602.23452), CiteCheck (Khajavi et al., arXiv 2605.27700), arXiv 2605.08583 (Li et al., "Source or It Didn't Happen", called CiteTracer in plan 4) | Labelled citation-hallucination sets                                                  | Score `REF-FABRICATED` and the support labels without waiting for annotators (D15) (P2.1 (added in plan 4); licences to check)                                   | Kept     |
| Spotlighting (Hines et al., arXiv 2403.14720)                                                                                                                                   | Datamarking untrusted text cut attack success from over 50% to under 2% on GPT models | Harden `prompt.Untrusted` beyond the nonce fence (P1.6 (WP-H10))                                                                                                 | Modified |
| CaMeL (Debenedetti et al., arXiv 2503.18813)                                                                                                                                    | Control flow from trusted input, data tracked by origin                               | Already draft's shape (no tools, fenced text); cite it in ADR 0004 as the rationale (no new code)                                                                | Kept     |
| MiniCheck (Tang et al., arXiv 2404.10774)                                                                                                                                       | A 770M checker matching GPT-4 on grounding                                            | An optional local entailment check that a claim follows from its verified quote; never replaces the verbatim gate (P2.3 (added in plan 4), behind a measurement) | Kept     |
| FActScore (Min et al., arXiv 2305.14251), ALCE (Gao et al., arXiv 2305.14627)                                                                                                   | Atomic-fact precision; citation precision and recall scored separately                | Metric definitions for DraftBench (P2.6)                                                                                                                         | Kept     |
| AttrScore (Yue et al., arXiv 2305.06311), AttributionBench (Li et al., arXiv 2402.15089)                                                                                        | Attributable, extrapolatory, contradictory; LLM judges near 80% F1                    | Three-way labels for `CITE-UNSUPPORTED`; evidence for keeping the deterministic gate first (P2.1)                                                                | Modified |
| olmOCR-Bench (arXiv 2502.18443), olmOCR 2 (arXiv 2510.19817)                                                                                                                    | Unit-test scoring of readers                                                          | Done: `make bench-readers`; ADR 0020 can cite 82.4 for the full-precision model (P1.46 Done)                                                                     | Kept     |
| RARR (Gao et al., arXiv 2210.08726)                                                                                                                                             | Research, then revise unsupported text                                                | Shape of the gated refinement loop, with the gate, not a score, deciding (P2.7)                                                                                  | Kept     |
| SelfCheckGPT (Manakul et al., arXiv 2303.08896)                                                                                                                                 | Disagreement across samples signals hallucination                                     | Weaker than a verbatim check and multiplies model calls                                                                                                          | Cut      |
| RFC 8785 (JCS)                                                                                                                                                                  | Canonical JSON for hashing                                                            | Already used for the ledger (ADR 0012); it is Informational, not standards-track (no new code)                                                                   | Kept     |
| LongWriter (Bai et al., ICLR 2025, arXiv 2408.07055)                                                                                                                            | Plan, then write one section per call, then join                                      | Shape of P1.51                                                                                                                                                   | Added    |
| LIFEBench (NeurIPS 2025 D&B, arXiv 2505.16234)                                                                                                                                  | 26 models degrade sharply past a length threshold; a longer context does not help     | Why whole-article writing overshoots (F57)                                                                                                                       | Added    |
| Plan-and-Write (Akinfaderin et al., arXiv 2511.01807)                                                                                                                           | A per-section word budget in the prompt; up to 37.6% better length adherence          | P1.51's budgets                                                                                                                                                  | Added    |
| Countdown prompting (Xie and Lee, arXiv 2508.13805)                                                                                                                             | Countdown markers lift strict length compliance from under 30% to over 95% on GPT-4.1 | A P1.51 variant, measured on the 4B model                                                                                                                        | Added    |
| Edge inference under sustained load (Tummalapalli et al., arXiv 2603.23640)                                                                                                     | The A18 Pro loses nearly half its throughput within two iterations                    | P1.54's slices and pauses                                                                                                                                        | Added    |
| KIVI (Liu et al., ICML 2024, arXiv 2402.02750); Prompt Cache (Gim et al., MLSys 2024, arXiv 2311.04934)                                                                         | Quantised KV cache; reuse of a fixed prompt prefix                                    | P1.55: `q8_0` KV cache; instructions before the section so the prefix repeats                                                                                    | Added    |
| LLM×MapReduce-V2 (arXiv 2504.05732)                                                                                                                                             | Deduplicate claims within and across groups; "claim density"                          | Bound the ledger before writing (P1.51)                                                                                                                          | Added    |
| Cross-family speculative decoding on Apple Silicon (arXiv 2604.16368)                                                                                                           | 1.7x only on structured text; verification does not amortise on unified memory        | Not built (section 9)                                                                                                                                            | Cut      |
| Safe to Resume? (arXiv 2608.29381)                                                                                                                                              | Twelve agent checkpoint systems; resumed calls can diverge                            | P1.53 re-verifies every reused step                                                                                                                              | Added    |

## 5. Scored Audit

### Mandatory acceptance floor, 2026-12-15

The [16 December verification](evidence/2026-12-16-acceptance.md) records
100% application statement coverage after the OCR deadline repair, authenticated
distribution recipes, and website 0.0.3 publication. Local generation and OCR
attempts failed their unchanged acceptance gates. Five categories remain below
nine. The [maintainer's scheduling update](evidence/2026-12-16-maintainer-deferrals.md)
defers laptop-sensitive verification to the M1 and human/Gold work until its
prerequisites exist. The historical scoring tables below are not completion
claims.

Earlier instructions required closure in **0.0.60**. On 16 December the
maintainer deferred local-engine/OCR/RAM, Cursor and remaining native/Nix
verification to the M1, and independent review and Gold work until genuine
people and their evidence are available. No new deadline or version is
assigned. The maintainer explicitly permits 0.0.60 to ship with those documented
deferrals and selected the existing connection defaults. The all-nine goal is
therefore not a release blocker for these exceptions. Automated gates and
branch protection remain in force; a specific PR 207 merge instruction is
still required. No category is raised until its evidence exists.

The recorded quality goal is **at least 9/10 in every category**, in both the five
engineering categories and the eight Repository Standard categories. An
average above nine cannot compensate for a category at eight. This is a target,
not a reassignment of the historical scores: a category moves only when its
recorded criteria are demonstrated and enforced. Unknown or unmeasured results
remain unknown, and the existing coverage and performance gates stay intact.

The PDF's scoring text predates implemented renderers, offline enforcement and
the MCP server. Re-audit the current tree before treating those as gaps. Native
citation measurements now exist, but their low recall and small samples remain
visible; passing a measurement protocol is not a claim of high accuracy.

| Category                           | Minimum | Evidence needed before assigning nine                                                                                                                                                                                |
| ---------------------------------- | ------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Architecture and Features          | 9       | Verify the existing shared render model and review attestations; implement and test the missing batch and fact-check entry points (P1.11, P1.12)                                                                     |
| Performance and Resources          | 9       | Generated performance table with a CI drift check; dated end-to-end cost/time records on three licensed papers; long-PDF adaptive-limit measurement (P1.18); resolve model selection before RAM-profile work (P1.50) |
| Security and Supply Chain          | 9       | Verified offline and fetch boundaries in required checks; current dependency and workflow audits; public signing-verification instructions; close the applicable badge and review requirements                       |
| Verification and Reliability       | 9       | Exact statement coverage, required mutation and negative controls, nightly pinned external measurements; explicitly retain unresolved gold/annotation requirements and accuracy shortfalls                           |
| Product, DX and Observability      | 9       | README-linked measurements, actionable diagnostics, SARIF Action (P2.2), portable agent integration (P2.12), current website evidence (P2.21)                                                                        |
| C1 Identity and README             | 9       | README matches current behaviour, toolchain, stability and security guarantees; measured results replace stale unmeasured claims and checks keep it consistent                                                       |
| C2 Documentation                   | 9       | Strict rendered manual, documented public API and a migration guide exercised against the actual compatibility changes                                                                                               |
| C3 Build and Install UX            | 9       | Native build and staged installation checks pass with generated help, completions and manpage; retain the existing verified contract                                                                                 |
| C4 Releases and Pre-built Binaries | 9       | Audit the live release's complete notes, signatures, artifacts and provenance; add reproducibility evidence without publishing or retagging on implied authority                                                     |
| C5 Packaging and Distribution      | 9       | Exercise the committed native package and ecosystem recipes; verify the required public distribution/tracking evidence rather than counting files                                                                    |
| C6 Quality Gates in CI             | 9       | Required strict checks and demonstrated regression rejection cover the changed quality boundaries; retain full fuzz/mutation scope and exact coverage                                                                |
| C7 Supply Chain and Security       | 9       | Current live supply-chain evidence and named verification identities; satisfy the remaining public badge/review requirements with their actual owners                                                                |
| C8 Community and Governance        | 9       | Current contributor, governance, DCO and review processes; independent review evidence where required; no invented maintainers, contributors or adoption                                                             |

Execution order:

1. Record the current code, gate and external-evidence audit. Prepare the human
   decisions and review/annotation packet for requirements code cannot supply.
2. Make performance figures reproducible and enforce README drift (P1.18),
   preserving raw observations, scope, variance and unknown costs.
3. Complete the article-set contract and missing batch/fact-check tests and
   implementation, retaining exact coverage and the verbatim gate.
4. Complete the README/migration, SARIF and agent integration requirements,
   exercising the actual install and check paths.
5. Verify releases, packages and public supply-chain evidence; prepare any
   human-only registrations or attestations with exact evidence and actions.
6. Re-score each category separately against the recorded checks. Do not call
   the all-nine goal complete while any category lacks its evidence.

Verified starting evidence for this acceptance work: `a2521c6`, all 18 strict
required contexts green, zero issues/dependency PRs/security alerts, and the
latest completed Scorecard workflow reporting 8.1 on 2026-12-14. That workflow
reports Code-Review 0, CII-Best-Practices 0, Branch-Protection 3 and Contributors
0. The public result API returned 404 during this audit; the workflow's own
result is retained as evidence, rather than claiming the public badge is live.
Required human approvals are currently zero. The installed local candidates
are `qwen3.5:4b` and `qwen3.5-code:latest`; no new model is pulled and defaults
are unchanged while the maintainer's selection is pending.

Human inputs currently required by the existing plan are the second independent
reviewer/annotator (D7), the local model/digests for RAM profiles (P1.50), and any
owner registration, signing-identity or publication action the audit proves
necessary. These do not block the independent implementation steps above.

The [dated acceptance audit](evidence/2026-12-15-scorecard.md) records the
provisional current assessments, collected evidence and human review packet.
The tables below retain the historical 2026-12-09 baseline.

### Active implementation sequence, 2026-12-15

1. P1.11: parse the flat batch manifest strictly, bound jobs and inputs, and
   resolve relative paths from the manifest. Verify malformed settings fail
   before any drafting or file movement.
2. Run jobs sequentially through one existing provider runner. Reserve the
   next empty publishing day, continue after individual failures, and retain
   a machine-readable per-job log and a final success/failure summary.
3. Stage private source snapshots in a unique archive folder before drafting.
   Draft against those paths so signed provenance survives archiving. Failed
   jobs keep originals and remove their snapshots; successful jobs remove an
   original only if its current digest still matches the snapshot. Verify
   failed jobs, collisions, cancellation, edited originals and provenance.
4. P1.12: implement an all-or-nothing correction validator over fresh verified
   quotes. Require unique, nonoverlapping old text, source support and checked
   numbers/derivations. Reuse the existing reader, grounding and renderer paths.
   Bind a private correction log to the updated manifest; changed or missing
   logs must fail `--verify`. Stage outputs and retain recoverable originals
   on publishing failure. Machine corrections never attest human review.
5. P2.2/P2.12: exercise SARIF and portable agent integration through the
   actual product entry points. Prepare and validate distribution recipes.
6. Collect the remaining end-to-end measurements with installed engines,
   leaving model defaults unchanged. Complete offline/CRA enforcement and
   public verification evidence. Re-score only against observed results.

Each implementation step retains exact statement coverage, complexity ceilings
and the required CI contexts. Independent review, annotation, badge ownership
and external distribution submission still require the named human actions
in the acceptance audit. No merge or publication is implied by this sequence.

### Engineering Scorecard

Scored for `feat/v0.0.64`, the tree above `da7b6f1`, by Claude on 2026-12-29.
The "Strong" paragraphs below describe `main` and still hold.

| Category                      | Score | Primary Bottleneck                                                                          | Key Unlock to 10                            |
| ----------------------------- | ----- | ------------------------------------------------------------------------------------------- | ------------------------------------------- |
| Architecture and Features     | 9/10  | In-band C2PA and figures wait on others; "cited by" not run on a paper                      | P2.4, P1.42, P2.15                          |
| Performance and Resources     | 8/10  | Costs measured once a paper; no long PDF; the 16 and 32 GB profiles unmeasured              | P1.18, P1.50, P1.54                         |
| Security and Supply Chain     | 9/10  | `claude-acp`, the last engine auto tries, keeps its tools; Best Practices 0; one maintainer | P1.16; the owner's registration (P2.8); D17 |
| Verification and Reliability  | 7/10  | The required `mutation` check fails; `draft check` recall 55%; no engine's articles scored  | P1.70, P1.66, P2.6, P1.62                   |
| Product, DX and Observability | 8/10  | Offline drafts need a reader; the Action not seen inline; the site's check not merged       | P1.62, P2.2, P2.12, P2.21                   |

#### Architecture and Features: 9 to 10

**Strong.** A five-phase pipeline with clear seams: readers in `internal/pdf`
(pdftotext, Docling, olmOCR, `auto`, HTML, EPUB, TeX), the gate in `claims`,
references in `refs` and `refs/resolve`, data claims and derivations in `data`
(ADR 0018), the manuscript checker in `check` (ADR 0015), provenance in
`provenance` and `internal/c2pa`. Each new fact kind has its own deterministic
verifier. Inputs reach URL, arXiv ID and DOI through `internal/fetch` (ADR
0017). Engine failures are classed (ADR 0021), so the fallback chain routes on a
type, not on error text. The TUI is on Charm v2 (#175).

**Blockers.**

- "Cited by" discovery is built (P1.42) but not yet run on a paper; in-band
  C2PA waits (P2.4); figures wait on P2.18.

**Plan blind spots.** Plan 3 scheduled LaTeX (WP-E6.3) and figures (E7) while D1
was open; both now wait on D1 (P2.16 to P2.18). Plan 4 marked WP-H4 done
although session CLIs and ACP agents still route on text (F43).

**The 10/10 bar.** (1) One article model with Markdown, HTML, DOCX and PDF
renderers, each passing `--verify`, and Markdown byte-identical to today
(P1.8). (2) URL, arXiv, DOI, HTML, EPUB, data and batch inputs ship with
tests, a live fetch included (P1.11, P1.43). (3) A published human
side-by-side against PaperOrchestra's literature review, whatever it shows
(P2.15). (4) Review views with multi-reviewer attestation (P2.9) and in-band
C2PA with a trust list (P2.4).
LaTeX and figures count only if D1 picks research authors. **Gate:** the `test`
jobs and `api surface` (required).

#### Performance and Resources: 8 to 10

**Strong.** Measured: olmOCR on an M1 Pro with 16 GiB takes a median 56 s a
page, p90 111 s; `auto` sends 100 of 200 benchmark pages to the model; on an 8
GiB A18 Pro the Q3_K_M build took 222 s a page (ADR 0020). The Go path is fast
(README: about 110 ms on a 62-page chapter) and cached by content (ADR 0005);
model latency dominates. Since plan 3: olmOCR pages are cached, so a second run
makes 0 model calls (#174); transient failures retry with backoff and rate
limits wait for `Retry-After` up to a minute (#176); the engine picker no longer
blocks on an Ollama probe (#178). The `regression` benchmark gate is required
(D8) and caught 0.0.57's own regressions (#162).

**Blockers.**

- No profile above 8 GB is measured (P1.50).
- Cost and time with writing included are measured once a paper, with no
  variance, and a long PDF is unmeasured (F5, F50, P1.18).
- Offline extraction takes 5 to 9 minutes a paper and leaves 5 to 8% of memory
  free (F67, F104).

**Plan blind spots.** Plan 3 counted the regression gate as unproven until a
reintroduction pull request; that proof was recorded on 2026-12-14 (P0.10),
and on 2026-12-25 the gate stopped #213's own 25% rise in allocations (F84).

**The 10/10 bar.** (1) `make perf-table` regenerates the README Performance
table and CI fails on drift (P1.18). (2) Per-engine cost and time from `draft
--stats` on three CC-BY papers, dated (P1.18). (3) A long-PDF olmOCR run records
the adaptive limit's effect (P1.18). (4) Batched extraction ships, or is
recorded as tried with its recall numbers (P1.7). (5) RAM profiles chosen by
`--doctor` from a measured offline table (P1.50, P1.55). (6) An offline run on
8 GB lands in the word band without a whole-article retry (P1.51) and resumes
after an interruption without repeating a finished step (P1.53). (7) The
`regression` gate shown to block a reintroduced slowdown (P0.10). **Gate:**
`regression` (required), `docs-lint` (required).

#### Security and Supply Chain: 9 to 10

**Strong.** No tools granted to providers, pinned by
`TestNoProviderGrantsTools`; providers run in an empty directory with a scrubbed
environment; untrusted text is fenced by nonce (`prompt.Untrusted`);
`internal/fetch` refuses non-HTTPS and private addresses for sources; every
response read is capped, and total provider output is capped at 64 MiB
(`ErrOutputTooLarge`, #174). govulncheck, CodeQL, REUSE, pinned actions, signed
checksums, SBOMs and provenance attestations; since #181, no workflow checkout
keeps the job token and zizmor audits the workflows on every pull request.
`SECURITY.md` states the disclosure policy and the CRA position (#174). The
Developer ID certificate expires 2028-01-07 (#172). On 2026-12-09: 0 open alerts
of each kind, govulncheck clean, Scorecard 8.1.

**Blockers.**

- `claude-acp` keeps its tools and the user's settings (F126, P1.16).
- OpenSSF Best Practices is 0 (F35, P2.8); Code-Review 0 and Branch-Protection
  3 need a second maintainer (D17); Annex I of the CRA is to be read before a
  paid launch (F32).

**Plan blind spots.** Plan 3's WP-E5.1 listed the resolver downloads as a
remainder; plan 4 dropped it. It is the one network path without the guard
(P0.9).

**The 10/10 bar.** (1) OS-enforced `--offline` on macOS and Linux, documented as
absent on Windows, with a required `offline` job (P1.9, P1.14). (2) Every
outbound fetch, resolver downloads included, refuses HTTP and private addresses
(P0.9). (3) Datamarking and a 50-case injection corpus in CI (P1.6). (4) OpenSSF
Best Practices passing and Scorecard CII-Best-Practices above 0 (P2.8). (5)
`workflow audit` a required check (P0.10). (6) A paid-launch checklist citing
CRA Art. 13 and 14 (P0.3). Scorecard Code-Review and Branch-Protection are
ceilings (below). **Gate:** `govulncheck`, `analyze (go)`, `reuse` (required);
`workflow audit` and `offline` (to be required).

#### Verification and Reliability: 7 to 10

**Strong.** 100% statement coverage enforced exactly (10,273 of 10,273 on
CI, #180); mutation testing at 100% on `claims`, `refs`, `check`, `data` and
`skeleton`; fuzzing nightly; tests on three operating systems plus the minimum
Go; the `regression` benchmark gate; the olmOCR-Bench reader benchmark; a
complexity baseline that only shrinks (2 entries).

**Blockers.**

- `mutation`, a required check, has not passed on the branch: 97 mutants that
  live or are not covered at `a2eb876`; tests for them are not yet run on CI
  (F146, P1.70). The nightly run
  reached its limit too (F143).
- No engine's articles are scored: `draftbench grounding` tests the gate only
  (P2.6).
- `draft check` reports 63 of 114 wrong references on the newest unseen
  sample, against a target of 95% (P1.66).
- A false statement without a figure still passes in an offline article (F85,
  P1.62).

**Plan blind spots.** Plan 3 made C2 citation integrity wait on DraftBench; plan
4's use of outside sets needs an owner decision on licences (D15).

**The 10/10 bar.** (1) `draft check` precision and recall on outside sets
published nightly with intervals; a 2-point drop fails (P2.1). (2) DraftBench
numbers with kappa, run nightly on Ollama, replacing manual `corpus-live` as the
recall gate (P2.6). (3) Mutation at 100% on changed gate packages as a
pull-request check (P0.10). (4) The article-set contract property test (P1.17).
(5) Exact coverage (met, #180). **Gate:** `build` (coverage), the `test` jobs
(required); `draftbench` nightly (planned).

#### Product, DX and Observability: 8 to 10

**Strong.** Generated manpage, completions and manual (40 pages); README flags
held to the code by a drift test; the hero states only what ships
(`TestTheHeroPromisesOnlyWhatShips`); `--dry-run`, `--doctor`, `--json` job
records, `--stats`; actionable reader errors. A JSONL run log beside each
article records phases, engine switches, failure classes and durations, with a
test that it holds no document text (#177); a signed-out engine is dropped for
the run with a sign-in warning (#176).

**Blockers.**

- Offline drafts still need a person to read each against its source (F85,
  P1.62).
- The Action has not shown findings inline (P2.2), and the skills are not
  recorded loading in an agent (P2.12).
- draftlib.com's release check is not merged (F45, P2.21).

**Plan blind spots.** Neither plan covered the site, which is a family member.

**The 10/10 bar.** (1) The Action with SARIF (P2.2) and an MCP server on
specification 2026-07-28 (P2.5). (2) Portable agent skills (P2.12). (3)
`--doctor` recommends a RAM profile (P1.9). (4) A published accuracy figure
linked from the README (P2.1). (5) TUI and HTML review (P2.9). (6) draftlib.com
matches the latest release, checked by a script (P2.21). Adoption is a ceiling.
**Gate:** the `test` jobs, `docs-lint`, `manual` (required).

### Repository Standard

Carried over from 2026-12-25, not re-scored. Plan 32's 9.5 is withdrawn: C4,
C5 and C7 rose on evidence that was already counted or did not hold (F141).
C6 now has 21 required checks and an empty complexity baseline; it stays at 9
until the last commits have been through them.

| #  | Category                        | Score   | Evidence                                                                                                                                                                                                                                                                                                                                                   | Gate That Holds It                                                         |
| -- | ------------------------------- | ------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------- |
| C1 | Identity and README             | 9       | Badges (build, website, Go reference, coverage, Scorecard, licence, Go 1.26+), Contents, Install, Quick start, When not to use, Security, Documentation, Stability guarantees, Minimum Go policy, License; the hero is held to the code by a test; versions checked by `verify-release-versions.py`; `check-dashes.py` keeps em dashes out (P0.12)         | `docs-lint` (required)                                                     |
| C2 | Documentation                   | 9       | `docs/` root, mkdocs manual (40 pages), `DEVELOPMENT.md`, `docs/ARCHITECTURE.md`, 25 ADRs, intra-repo link check; `docs/MIGRATING.md` covers the breaking changes; the drift is fixed (P0.12)                                                                                                                                                              | `docs-lint`, `manual` (required)                                           |
| C3 | Build and Install UX            | 9       | `Makefile`, `GNUmakefile` with `PREFIX` and `DESTDIR`, staged install contract, generated manpage and completions                                                                                                                                                                                                                                          | `install contract` (required)                                              |
| C4 | Releases and Pre-built Binaries | 8       | Tag-triggered GoReleaser, signed tags, titles `draft <version>`, Sigstore-signed checksums, SBOM per archive, build provenance, deb, rpm, apk, pkg; notes written and checked by `release.yml` since 0.0.56. Costs: the notes check is not a required status check; one Linux executable rebuilt byte for byte, the other artifacts not; Signed-Releases 8 | `release.yml` notes check (blocks publishing, not a required status check) |
| C5 | Packaging and Distribution      | 7       | `pkg/{aur,brew,docker,nix}`, `pkg/VERIFY.md`, `docs/packaging.md`, native packages per release. Costs: no distro submission recorded; no Repology badge, the one L2 signal the standards audit misses (2026-12-26)                                                                                                                                         | `install contract` (required)                                              |
| C6 | Quality Gates in CI             | 9       | 19 required checks across three operating systems and the minimum Go, exact coverage, `api surface`, `regression`, `complexity`, `workflow audit`, changed-code `mutation` and `ClusterFuzzLite`. Longer fuzzing and full mutation also run nightly. `regression` and `mutation` have each been seen to block a bad change (P0.10, F84)                    | branch protection on `main`                                                |
| C7 | Supply Chain and Security       | 7       | `SECURITY.md` with disclosure policy and CRA section, govulncheck, REUSE, pinned actions (Pinned-Dependencies 9), four direct dependencies, Dependabot, zizmor. Costs: Best Practices 0 (F35), Scorecard 8.2 under 9, no `KEYS.asc`                                                                                                                        | `govulncheck`, `reuse` (required)                                          |
| C8 | Community and Governance        | 9       | CODE_OF_CONDUCT, CONTRIBUTING, GOVERNANCE, SUPPORT, AGENTS, CITATION.cff, DCO, CODEOWNERS, issue and PR templates, `.editorconfig`, pre-commit, codespell, devcontainer. Held at 9 until a second maintainer exists                                                                                                                                        | `DCO sign-off`, `docs-lint` (required)                                     |
|    | **Average**                     | **8.4** |                                                                                                                                                                                                                                                                                                                                                            |                                                                            |

### Score History

| Date       | Engineering | Repository | Change and Reason                                                                                                                                                                                                                                                                                      |
| ---------- | ----------- | ---------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| 2026-12-29 | 7.6         | 8.4        | Plan 33 at `25f04b4` (#217), the branch and not a release: 8, 8, 8, 7, 7. Architecture and Security lose a point to F124 to F128, Verification to F129 to F132, F139 and F142, Product to F133, F137 and F141. Repository standard carried over. The fixes in the release map return each point        |
| 2026-12-29 | 8.2         | 8.4        | Plan 37, the tree above `da7b6f1`: 9, 8, 9, 7, 8. F128, F132, F133, F135 to F141, F144 and F145 fixed, each with a test; every point is one the audit took off. Verification stays at 7 for F146                                                                                                       |
| 2026-12-29 | 9.8         | 9.5        | Plan 32 on `feat/v0.0.64`. Withdrawn by plan 33: it scored features as built, without running them, while two required checks failed                                                                                                                                                                   |
| 2026-12-26 | 8.4         | 8.4        | Plan 17, the tree above `4c98e82`: Performance 7 to 8, for offline extraction in 5 to 9 minutes instead of 38 to 55 (9, 8, 9, 8, 8); offline 6.4 to 6.8 (8, 7, 8, 6, 5). Its Product score stays at 5 until a digest needs no second reading. Online and the repository standard not re-scored         |
| 2026-12-25 | 8.2         | 8.4        | Plan 10 at `fb898a5`: the claim pool, writing by section and the journal lift Architecture to 9 (9, 7, 9, 8, 8); online 8.4, offline 6.4. Repository standard re-scored: C1 and C2 to 9 (P0.12, the migration guide), C4 to 8 (complete notes), C6 to 9 (gates seen to block)                          |
| 2026-12-22 | 8.0         | 7.9        | Plan 7 at `f58a7d0` (v0.0.60): renditions, OS-enforced offline, guarded downloads, datamarking, fact-check, batches, MCP, review views and the Action shipped (8, 7, 9, 8, 8); online 8.2, offline 6.2 scored apart; repository standard not re-scored                                                 |
| 2026-12-09 | 7.4         | 7.9        | Plan 5 at `3da5331`: #179 to #181 closed blockers (exact coverage, 16 baseline entries, token hardening) but moved no category a whole point; F41 found. Repository standard re-scored: C4 6 to 7 (notes written and checked since 0.0.56, held back by F39)                                           |
| 2026-12-09 | 7.4         | 7.8        | Plan 4 re-scored at `44be0bd` after #169, #172 to #178 (7, 7, 8, 8, 7); repository standard carried over from 2026-11-29, not re-scored                                                                                                                                                                |
| 2026-12-08 | 6.8         | 7.8        | Plan 4 first scored the five categories at `4161997` (7, 6, 7, 8, 6); repository standard carried over                                                                                                                                                                                                 |
| 2026-11-29 | 5.8         | 7.8        | Plan 3: C1 to C17 average 5.8. Mapped onto the five categories as Architecture (C1 to C6, C8 to C10) 5.3, Performance (C16, C17) 7.5, Security (C7, C12) 7.5, Verification (C11, C13) 6.0, Product (C14, C15) 4.5, mean 6.2. R1 to R8 (now C1 to C8) first scored at `be7f2d8`: 8, 8, 9, 6, 7, 8, 7, 9 |
| 2026-11-28 | 5.9         | n/a        | Plan 1: C1 to C16 at `6ba0a65` (0.0.50); repository standard not scored                                                                                                                                                                                                                                |
| 2026-09-10 | n/a         | n/a        | Plan 0 dossier at 0.0.35: letter grades (overall A-), not mapped to numbers                                                                                                                                                                                                                            |

### Ceilings Code Cannot Lift

| Item                                        | Today                         | Ceiling Now                  | What Lifts It                                                             |
| ------------------------------------------- | ----------------------------- | ---------------------------- | ------------------------------------------------------------------------- |
| Scorecard Code-Review                       | 0 (2026-12-09)                | 0 with one maintainer        | A second maintainer approving pull requests                               |
| Scorecard Branch-Protection                 | 3 (2026-12-09)                | 3 to 5                       | Required approvals, possible only with a second reviewer                  |
| Scorecard Contributors                      | 0 (2026-12-09)                | 0                            | Contributors from at least three organisations                            |
| Adoption                                    | 3 stars, 0 forks (2026-12-09) | Set by the market            | Users; P2.2, P2.5 and P2.12 make draft findable, nothing makes it adopted |
| Literature synthesis against PaperOrchestra | Unmeasured                    | Unknown until P2.15 runs     | A human side-by-side; it may show PaperOrchestra ahead on coverage        |
| DraftBench gold                             | None                          | 0 sources without annotators | D7: two annotators per source                                             |
| C8 Community and Governance                 | 9                             | 9                            | A second maintainer                                                       |

## 6. Findings

Line numbers are at `3da5331` unless marked. F1 to F38 come from plan 3
(2026-11-29, at `be7f2d8`) with their evidence refreshed; F39 to F56 are new in
this version or name a blocker plan 4 listed without an ID.

| ID   | Severity | Category                        | Finding                                                                                                                                                                                                                                                                                                                                                                                                                  | Evidence                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                         | Provenance | Fixed By                                                                                    |
| ---- | -------- | ------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------- | ------------------------------------------------------------------------------------------- |
| F1   | High     | Releases and Pre-built Binaries | The releases 0.0.51 to 0.0.54 had empty notes                                                                                                                                                                                                                                                                                                                                                                            | `gh release view v0.0.54 --json body` returned 1 character on 2026-11-29; all now pass `release-notes.py`'s check                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                | Verified   | P0.11 (Done)                                                                                |
| F2   | Medium   | Quality Gates in CI             | `regression` and `complexity` were not required; 0.0.53 shipped a seven-fold slowdown                                                                                                                                                                                                                                                                                                                                    | Branch protection on 2026-11-29; both required since 2026-11-30 (16 contexts on 2026-12-09)                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                      | Verified   | P0.10 (Partial)                                                                             |
| F3   | Medium   | Verification and Reliability    | Structured output is opt-in and its parse-failure rate was never measured                                                                                                                                                                                                                                                                                                                                                | `config/config.go`; D9                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                           | Read       | P2.6                                                                                        |
| F4   | Low      | Product, DX and Observability   | Wrong premise: the dossier's P-1 (issue #64) was closed as completed, but no request set `Request.Schema` until 0.0.51                                                                                                                                                                                                                                                                                                   | `docs/AUDIT-2026-11.md:68`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                       | Read       | P1.21 (Done)                                                                                |
| F5   | Medium   | Performance and Resources       | Run costs are one 65-page paper with two engines and no codex figure; `--stats` now exists (#161)                                                                                                                                                                                                                                                                                                                        | `README.md` "What a run costs"                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                   | Verified   | P1.18                                                                                       |
| F6   | Low      | Product, DX and Observability   | The README hero did not state the citation promise                                                                                                                                                                                                                                                                                                                                                                       | Fixed in #161; `TestTheHeroPromisesOnlyWhatShips`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                | Verified   | P1.23 (Done)                                                                                |
| F7   | High     | Verification and Reliability    | No public benchmark dataset: no gold annotations; `bench/` holds only `sxs/PROTOCOL.md`                                                                                                                                                                                                                                                                                                                                  | `ls bench` at `3da5331`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                          | Verified   | P2.6                                                                                        |
| F8   | High     | Verification and Reliability    | No DraftBench harness or leaderboard; the juxtaposition check has no false-positive rate                                                                                                                                                                                                                                                                                                                                 | No `bench/metrics.go` or `cmd/draftbench` at `3da5331`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                           | Verified   | P2.6                                                                                        |
| F9   | Medium   | Architecture and Features       | Only three resolvers shipped in 0.0.54                                                                                                                                                                                                                                                                                                                                                                                   | `ls refs/resolve` on 2026-11-29; OpenAlex, Semantic Scholar and Zotero added in #160                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                             | Verified   | P1.32 (Done)                                                                                |
| F10  | Medium   | Architecture and Features       | `--resolve-refs` had never run inside a full article run                                                                                                                                                                                                                                                                                                                                                                 | One run recorded in 0.0.55: 9 of 15 cited references resolved, 5 unavailable (Crossref connections failed)                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                       | Claimed    | P1.32 (Done)                                                                                |
| F11  | High     | Architecture and Features       | A resolved reference was never checked to say what the citing sentence claims                                                                                                                                                                                                                                                                                                                                            | Fixed by `--check-citations` (#160, ADR 0014)                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                    | Verified   | P1.34 (Done)                                                                                |
| F12  | Low      | Architecture and Features       | The references list was numbered only                                                                                                                                                                                                                                                                                                                                                                                    | `citation_style: author-year` since #160                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                         | Verified   | P1.35 (Done)                                                                                |
| F13  | Medium   | Architecture and Features       | Reference titles right in 77 of 80 (tuning) and 76 of 77 (fresh) by hand, but no golden 30-list corpus, no ISBN, no footnote URLs                                                                                                                                                                                                                                                                                        | #160 status in plan 3                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                            | Claimed    | P1.19                                                                                       |
| F14  | High     | Architecture and Features       | There was no `draft check`                                                                                                                                                                                                                                                                                                                                                                                               | Shipped in #161 (ADR 0015)                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                       | Verified   | P1.36 (Done)                                                                                |
| F15  | Medium   | Architecture and Features       | `--merge` shared the single-source cap and did not group claims by source                                                                                                                                                                                                                                                                                                                                                | Fixed in #162 (`claims.SelectMerged`)                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                            | Read       | P1.39 (Done)                                                                                |
| F16  | Medium   | Architecture and Features       | Inputs were local files only                                                                                                                                                                                                                                                                                                                                                                                             | URL, arXiv and DOI inputs since #168 (ADR 0017)                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                  | Read       | P1.43 (Partial)                                                                             |
| F17  | Medium   | Architecture and Features       | Claim records carried no page number                                                                                                                                                                                                                                                                                                                                                                                     | `Page` since #169, released in v0.0.58                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                           | Read       | P1.46 (Done)                                                                                |
| F18  | Medium   | Architecture and Features       | Output is Markdown only; no article model, HTML, DOCX, LaTeX or Typst                                                                                                                                                                                                                                                                                                                                                    | No `render/` package at `3da5331`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                | Verified   | P1.8                                                                                        |
| F19  | Medium   | Architecture and Features       | No figures: no chart specs, no kept source figures                                                                                                                                                                                                                                                                                                                                                                       | No `figure/` package at `3da5331`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                | Verified   | P2.17                                                                                       |
| F20  | Medium   | Architecture and Features       | No gated refinement loop                                                                                                                                                                                                                                                                                                                                                                                                 | No `refine/` package at `3da5331`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                | Read       | P2.7                                                                                        |
| F21  | Medium   | Product, DX and Observability   | Human review means reading a change log in a terminal                                                                                                                                                                                                                                                                                                                                                                    | `cmd/draft` has no `review` subcommand                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                           | Read       | P2.9                                                                                        |
| F22  | High     | Security and Supply Chain       | No run-level `--offline`: offline means failing over to Ollama, and no OS mechanism denies the network                                                                                                                                                                                                                                                                                                                   | Only `draft check --offline` exists (`cmd/draft/check.go:110`)                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                   | Verified   | P1.9                                                                                        |
| F23  | Medium   | Performance and Resources       | The `gemma3:4b` default cannot write the 2,250-word floor on an 8 GB machine; olmOCR is not for 8 GiB machines                                                                                                                                                                                                                                                                                                           | `README.md` "What a run costs"; ADR 0020                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                         | Read       | P1.9                                                                                        |
| F24  | Medium   | Security and Supply Chain       | C2PA is a detached sidecar only; no in-band text embedding and no trust list                                                                                                                                                                                                                                                                                                                                             | `docs/AUDIT-2026-11.md:95`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                       | Read       | P2.4                                                                                        |
| F25  | Medium   | Product, DX and Observability   | No MCP server, GitHub Action, agent skills or plugin                                                                                                                                                                                                                                                                                                                                                                     | No `serve/`, `action.yml` or `skills/` at `3da5331`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                              | Verified   | P2.5 (with P2.2, P2.12)                                                                     |
| F26  | Low      | Architecture and Features       | `c2pa.Signer` is a struct in `internal/`, so nothing outside the module can supply a signer; only the local one exists                                                                                                                                                                                                                                                                                                   | `internal/c2pa/c2pa.go:47`; `go doc -all` on every public package names no `c2pa` type, 2026-12-09                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                               | Verified   | P1.10 (dropped)                                                                             |
| F27  | Medium   | Verification and Reliability    | Functions over a complexity ceiling: 34 entries on 2026-11-29, 2 now; no non-test file over 500 lines                                                                                                                                                                                                                                                                                                                    | `complexity-baseline.txt` at `ec654f8`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                           | Verified   | P1.3 (Partial)                                                                              |
| F28  | Medium   | Security and Supply Chain       | Engine errors were unclassified and provider output uncapped                                                                                                                                                                                                                                                                                                                                                             | Cap in #174; classes in #176 (ADR 0021); see F43                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                 | Read       | P0.4 (Partial)                                                                              |
| F29  | Low      | Product, DX and Observability   | No per-run structured log                                                                                                                                                                                                                                                                                                                                                                                                | Shipped in #177                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                  | Read       | P1.5 (Done)                                                                                 |
| F30  | Medium   | Architecture and Features       | One-shot CLIs are the default backends; Claude's `--bare` would break keyless one-shot use                                                                                                                                                                                                                                                                                                                               | `docs/AUDIT-2026-11.md:651`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                      | Claimed    | P1.16                                                                                       |
| F31  | Low      | Performance and Resources       | Extraction sends one section per call; batching is claimed 3 to 4 times faster                                                                                                                                                                                                                                                                                                                                           | `docs/AUDIT-2026-11.md:653`; `docs/SPEC-routing-and-resume.md`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                   | Claimed    | P1.7                                                                                        |
| F32  | Medium   | Security and Supply Chain       | No CRA readiness: no disclosure policy, no position on the act, no paid-launch checklist                                                                                                                                                                                                                                                                                                                                 | `SECURITY.md` (#174); `docs/PAID-LAUNCH.md` (`35e7bf7`)                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                          | Verified   | P0.3 (Done)                                                                                 |
| F33  | Low      | Verification and Reliability    | "Your edits win" and "unchanged input is a byte-identical no-op" are tested piecemeal                                                                                                                                                                                                                                                                                                                                    | Dossier A-3 (2026-09-10)                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                         | Claimed    | P1.17                                                                                       |
| F34  | Low      | Security and Supply Chain       | Injection hardening is the nonce fence only; no datamarking on `main`                                                                                                                                                                                                                                                                                                                                                    | `prompt/untrusted.go`; no `datamark` in any Go file at `3da5331`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                 | Verified   | P1.6                                                                                        |
| F35  | Medium   | Security and Supply Chain       | OpenSSF Best Practices badge absent                                                                                                                                                                                                                                                                                                                                                                                      | Scorecard CII-Best-Practices 0 on 2026-12-09                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                     | Verified   | P2.8                                                                                        |
| F36  | Low      | Identity and README             | 74 em dashes in `README.md`, 61 in `CHANGELOG.md`, 2 in `AGENTS.md`; `AGENTS.md:28` says `make mutation` is "not in CI" while `deep-quality.yml:28-40` runs it nightly                                                                                                                                                                                                                                                   | `grep -c` (U+2014) on 2026-12-09                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                 | Verified   | P0.12                                                                                       |
| F37  | Low      | Performance and Resources       | Wrong premise: the dossier's performance baseline is superseded by the README's, and neither comes from a script                                                                                                                                                                                                                                                                                                         | `README.md` "Performance"                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                        | Read       | P1.18                                                                                       |
| F38  | Low      | Architecture and Features       | Wrong premise: the planned `Resolver` interface shipped as `resolve.Lookup` run by a `resolve.Resolver` struct                                                                                                                                                                                                                                                                                                           | `refs/resolve/resolve.go`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                        | Read       | P1.32 (Done)                                                                                |
| F39  | Medium   | Releases and Pre-built Binaries | `release-notes.py` lists only "Merge pull request #N" commits, so squash-merged pull requests are left out: v0.0.58's "What's Changed" lists #167 and #168, not #169 or #172, and 0.0.59's would list none of #173 to #181                                                                                                                                                                                               | `scripts/release-notes.py:39` (`MERGE`), `:152-158`; `gh release view v0.0.58 --json body`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                       | Verified   | P0.8                                                                                        |
| F40  | Low      | Releases and Pre-built Binaries | Nine merged pull requests are unreleased, including the token hardening (#181) and the Go 1.26 minimum (#175, breaking)                                                                                                                                                                                                                                                                                                  | `git log --oneline v0.0.58..origin/main`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                         | Verified   | P0.7                                                                                        |
| F41  | Medium   | Security and Supply Chain       | Cited-work and discovery downloads accept `http` and any address: `fullText` passes a record's URL to `resolve.Fetcher`, a plain `http.Client`, not `internal/fetch`'s guard; the URL comes from OpenAlex or Semantic Scholar                                                                                                                                                                                            | `pipeline/support.go:226-264`; `refs/resolve/openalex.go:111`; `refs/resolve/semanticscholar.go:110`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                             | Read       | P0.9                                                                                        |
| F42  | Medium   | Verification and Reliability    | The coverage gate checked a total rounded to one decimal, so `internal/pdf` passed at 99.9%                                                                                                                                                                                                                                                                                                                              | #180; plan 4                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                     | Verified   | P0.6 (Done)                                                                                 |
| F43  | Low      | Verification and Reliability    | Failure classes route the API engines and Ollama only; session CLIs and ACP agents keep text handling; `--no-fallback` and a fatal forced missing engine (WP-H4) are not built                                                                                                                                                                                                                                           | CHANGELOG `[Unreleased]` "Changed"; `engine/class.go:20-35`; no `no-fallback` in `cmd/draft`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                     | Read       | P0.4                                                                                        |
| F44  | Low      | Quality Gates in CI             | `workflow audit` (#181) is not a required check; mutation runs nightly only; `engine` mutation not repeated after #176                                                                                                                                                                                                                                                                                                   | Required contexts on 2026-12-09 (16, no `workflow audit`); `deep-quality.yml`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                    | Verified   | P0.10                                                                                       |
| F45  | Low      | Product, DX and Observability   | draftlib.com shows `draft 0.0.35` and `0.0.36` output and lists only pdftotext and Docling as readers                                                                                                                                                                                                                                                                                                                    | draftlib.github.io `_posts/documentation.md:209`, `_posts/examples.md:94`, `docs/documentation/index.html` at `a45b576`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                          | Verified   | P2.21                                                                                       |
| F46  | Low      | Architecture and Features       | Discovery followed the seed's references only; "cited by" through OpenAlex was not built                                                                                                                                                                                                                                                                                                                                 | `d25b59c` (2026-12-25)                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                           | Read       | P1.42 (Done)                                                                                |
| F47  | Low      | Verification and Reliability    | No live fetch from arXiv or OpenAlex and no `--verify` test on a fetched set                                                                                                                                                                                                                                                                                                                                             | Plan 3 WP-E5.1 state                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                             | Read       | P1.43                                                                                       |
| F48  | Medium   | Verification and Reliability    | `make corpus-live` is manual, so recall can fall without a red check                                                                                                                                                                                                                                                                                                                                                     | `AGENTS.md:29`, rule 6                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                           | Verified   | P2.6                                                                                        |
| F49  | Low      | Verification and Reliability    | New tests reach Windows only in CI; #169's first push failed one Windows-only case                                                                                                                                                                                                                                                                                                                                       | Plan 4, 2026-12-08                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                               | Verified   | P0.10 (the required Windows `test` job catches it before merge; risk accepted in section 8) |
| F50  | Low      | Performance and Resources       | The adaptive olmOCR page limit is unmeasured on a long PDF (the benchmark ran one-page documents)                                                                                                                                                                                                                                                                                                                        | #174 description; ADR 0020                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                       | Inferred   | P1.18                                                                                       |
| F51  | High     | Verification and Reliability    | `draft check`'s precision and recall are unmeasured; only `TestFabricationMetricsOnTinySet` exists                                                                                                                                                                                                                                                                                                                       | `check.FabricationMetrics` (#161)                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                | Verified   | P2.1                                                                                        |
| F52  | Low      | Architecture and Features       | `draft check` lacks `--record`, `--html` and the pdftotext-against-Docling injection comparison                                                                                                                                                                                                                                                                                                                          | Plan 3 WP-E3.1 to E3.3 states; `cmd/draft/check.go` flags                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                        | Read       | P1.20                                                                                       |
| F53  | Medium   | Verification and Reliability    | `--verify` fails a sound article when a failed attempt on the same sources left its ledger in the day folder: `cleanupArtifacts` removes the successful run's ledger and the one it resumed from, then `findLedger` finds no ledger with the recorded digest and falls back to any ledger named after the same sources, so the leftover is compared and reported as "does not match the recorded digest"                 | `pipeline/ledger.go:230-250`; `cmd/draft/verify.go:97-148`; on 2026-12-09, 5 of 8 merged articles written with `--resume` failed, and all 8 passed once six leftover ledgers were moved out of the day folder                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                    | Verified   | P0.13                                                                                       |
| F54  | Low      | Product, DX and Observability   | The publishing workflow lives outside draft, in five shell scripts: `move-draft.sh` (move a set to another day and re-date six frontmatter fields), `verify-drafts.sh` and `attest-draft.sh` (verify or attest every set in a folder), `draft-topic.sh` and `draft-all-topics.sh` (one merged article per `Sources/<topic>/` folder, a batch that continues past a failed topic)                                         | The maintainer's `~/Drop/Drafts/bin/`, used on 2026-12-09 to draft 8 topics and schedule 17 sets; an earlier version of `move-draft.sh` missed the three RSS date fields on 10 sets                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                              | Verified   | P1.47, P1.48, P1.11                                                                         |
| F55  | Medium   | Product, DX and Observability   | A local model that is not pulled fails as `unclassified` with no hint: Ollama answers 404 "model not found", which `Classify` does not map, and the default for every Ollama stage is `gemma3:4b` even where it is not installed. `--doctor` reported "ready, Ollama responding" on that machine                                                                                                                         | `engine/class.go:52-72` (404 falls through to `Unclassified`); `config/config.go:46-48`; on 2026-12-09 another session's runs left 52 `failed-run-N.jsonl` files in one day folder, each `engine.failure`, `error.type unclassified`, 0 ms; `draft --engine ollama` printed `ollama http 404: model 'gemma3:4b' not found`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                       | Verified   | P0.14                                                                                       |
| F56  | Medium   | Architecture and Features       | A write retry does not show the model its failed draft: `rewrite` sends the original prompt plus the list of errors and asks it to "change only what is needed", so every retry is a fresh article and can break a rule the last one passed. Merged articles overran the cap even though the prompt aims at 90% of it                                                                                                    | `pipeline/composing.go:213-230`, `:248` (`promptBudget`); on 2026-12-09, 5 of 8 merged topics failed after 2 retries at 3,006 to 3,557 words against 3,000, one retry going from 3,021 words to 3,403; one also wrote its own citation "(Hupel et al., 2023)" on every attempt                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                   | Verified   | P1.49                                                                                       |
| F57  | High     | Performance and Resources       | Offline, qwen3.5:4b overshoots the word cap on whole-article writes: all seven drafts of 2026-12-21 were 3,632 to 4,974 words against 3,000; with P1.49's revise-the-draft retry, 2 of 4 measured papers passed; rfc9958 stayed at 4,395 words and s41598-026-81521-x at 3,595 after two retries (they cut 1 word and 0)                                                                                                 | `~/Drop/Drafts/2026-12-21/*-needs-review.md` re-checked with `validate.ErrorsWithSkeleton` and the sources' exempt terms; branch runs, 2026-12-21                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                | Verified   | P1.51                                                                                       |
| F58  | Medium   | Product, DX and Observability   | A failed run's log said only that the save phase failed; the rules it broke went to the terminal and were lost                                                                                                                                                                                                                                                                                                           | `pipeline/runlog.go` before `e6cc4f2`; the seven `*-failed-run*.jsonl` of 2026-12-21                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                             | Verified   | P1.52                                                                                       |
| F59  | Medium   | Performance and Resources       | Only extraction survives an interruption: section outputs are cached by content for 30 days, but writing (437 to 651 s) and rule retries (869 to 1,216 s) restart from nothing after Ctrl+C, a closed lid or a crash                                                                                                                                                                                                     | `internal/extractcache/extractcache.go`; phase durations in the 2026-12-21 run logs                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                              | Verified   | P1.53                                                                                       |
| F60  | Medium   | Performance and Resources       | A run has no time, battery or thermal budget: it holds the model and the CPU until it ends, with no pause or slice; sustained inference on the A18 Pro loses throughput (arXiv 2603.23640, measured on a phone)                                                                                                                                                                                                          | `pipeline/pipeline.go` `Run`; arXiv 2603.23640                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                   | Inferred   | P1.54                                                                                       |
| F61  | Low      | Performance and Resources       | Ollama settings are fixed, not sized to the machine: `num_ctx` 8,192 for every call, `keep_alive` 10 m, while the maintainer's server already runs flash attention, the KV cache at `q8_0` and the MLX runner (not measured until 2026-12-21), and the defaults name gemma3:4b while the maintainer runs qwen3.5:4b                                                                                                      | `config/config.go:45-49`, `engine/ollama.go:158-172`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                             | Read       | P1.55                                                                                       |
| F62  | Low      | Verification and Reliability    | `TestRunHeadlessViaRun` ran the real configuration, so each `go test ./cmd/draft` wrote a failed-run log into the user's drafts folder: 21 on 2026-12-21                                                                                                                                                                                                                                                                 | Bisected over the 269 `cmd/draft` tests, 2026-12-21                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                              | Verified   | P0.15                                                                                       |
| F63  | Medium   | Performance and Resources       | Cold extraction offline is serial and takes 47 to 58 minutes a paper (60 to 238 verified claims); no lighter extraction model, batch size or schema setting has been measured on 8 GB                                                                                                                                                                                                                                    | 2026-12-21 run logs (claims phase 2,839 to 3,512 s); `config/config.go:112` (concurrency for session engines only)                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                               | Verified   | P1.55                                                                                       |
| F64  | High     | Architecture and Features       | Extraction runs are complementary, and a draft uses one: of the distinct verified quotes found by an online run and the best offline run, the online run held 336 of 348 on s41598-026-81521-x and 340 of 414 on 2605.22333v1; the offline run found 75 the online one missed. Every one passed the verbatim gate, so the union adds recall at no cost to precision, but nothing combines them                           | `bench/offline` scratch runs at `d0e7218`; quotes matched after normalising case and spacing, either containing the other, 2026-12-21                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                            | Verified   | P1.56                                                                                       |
| F65  | Medium   | Performance and Resources       | Online extraction (claude, 4 workers) took 115 s and 106 s on the two benchmark papers against 38 to 55 minutes offline, about 24 times faster, yet a source extracted offline is never revisited once the network returns                                                                                                                                                                                               | the same runs, `--engine claude --no-fallback`, stopped after the claims phase, 2026-12-21                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                       | Verified   | P1.54                                                                                       |
| F66  | Medium   | Performance and Resources       | Structured output is off by default, and turning it on offline kept 131 verified claims against 72 and 306 against 218 on the two papers, in 38 and 55 minutes against 46 and 40, with peak swap 4.2 GB against 2.9 GB                                                                                                                                                                                                   | `DRAFT_STRUCTURED_OUTPUT=1` against the baseline, qwen3.5:4b, cold cache, 2026-12-21                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                             | Verified   | P1.57                                                                                       |
| F67  | Low      | Performance and Resources       | A smaller extraction model does not help on 8 GB: qwen3.5:2b took 46 and 47 minutes, like qwen3.5:4b, and kept 55 and 75 verified claims against 72 and 218. The 4B runner peaks at 5.6 to 6.0 GB footprint and leaves 5 to 8% of memory free                                                                                                                                                                            | `DRAFT_EXTRACT_MODEL=qwen3.5:2b`; `footprint` on the Ollama runner every 5 s; `memory_pressure -Q`, 2026-12-21                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                   | Verified   | P1.57                                                                                       |
| F68  | Low      | Verification and Reliability    | F62 understated the test leak: 391 failed-run logs from test runs sat in the drafts folder across 2026-12-09 to 2026-12-21, not 21; moved to the Trash on 2026-12-22                                                                                                                                                                                                                                                     | the 391 of 399 `failed-run*.jsonl` logs under a minute long (the other 8 are real runs), 2026-12-22                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                              | Verified   | P0.15                                                                                       |
| F69  | Medium   | Performance and Resources       | A local run had no memory ceiling: on 8 GB nothing stopped a model that pushed other apps into swap (4.2 GB at peak, F66), and the MLX runner shows its memory only in `phys_footprint` (4,061 MB against 116 MB RSS)                                                                                                                                                                                                    | `footprint` and `ps -o rss=` on the runners; `docs/memory.md`, "Under a third of memory", 2026-12-22                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                             | Verified   | P1.58                                                                                       |
| F70  | Medium   | Verification and Reliability    | A section Ollama aborts with "token repeat limit reached" ended the whole run and demoted the engine: lfm2.5-thinking:1.2b and qwen3.5:2b-q4_K_M on s41598-026-81521-x                                                                                                                                                                                                                                                   | bench runs in `.gen/bench-budget`, 2026-12-22; `TestALoopingSectionIsTriedAgainThenSkipped` failed before `32aef8c`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                              | Verified   | P1.59                                                                                       |
| F71  | Medium   | Verification and Reliability    | Every Ollama call used one fixed `num_ctx`: at 4,096 the shortening prompts (up to 2,899 tokens) and the opening (7,755 tokens) were refused with HTTP 400; at 8,192 the opening left room for 437 of its 1,030 output tokens                                                                                                                                                                                            | a logging proxy on the Ollama API, qwen3.5:2b-q4_K_M on 2605.22333v1, 2026-12-22                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                 | Verified   | P1.59                                                                                       |
| F72  | Low      | Verification and Reliability    | A run stopped by its context (the memory guard) exited 0 under `--print`: no failure event is emitted once the context ends                                                                                                                                                                                                                                                                                              | `TestAJobThatEndsSilentlyIsReportedAsStopped` failed 3 of 3 before `8f71983`, 2026-12-22                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                         | Verified   | P1.58                                                                                       |
| F73  | Low      | Architecture and Features       | Local inference meant Ollama only: llama.cpp's `llama-server`, `mlx_lm.server` and oMLX could not be used, offline or not                                                                                                                                                                                                                                                                                                | `--engine` registry before `38f2bf1`, 2026-12-22                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                 | Read       | P1.60                                                                                       |
| F74  | Low      | Product, DX and Observability   | An article could carry more than one H1 and phrases such as "the sidebar" that point at nothing in Reader View, feeds or search results                                                                                                                                                                                                                                                                                  | `validate/` rules before `ce10688`, 2026-12-22                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                   | Read       | P1.61                                                                                       |
| F75  | Medium   | Verification and Reliability    | Under a third of memory, whole-article retries made a draft worse: qwen3.5:2b-q4_K_M wrote 2,301 words by section, inside the band, and two retries for its other faults returned 1,703 and 1,852 words, still with no aside or Executive Summary and 11 near-duplicate paragraphs                                                                                                                                       | `validate` lines and `resumed.stderr` in `.gen/baseline-0.0.61/third`, 2605.22333v1 at `deccd04`, 2026-12-24                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                     | Verified   | P1.51                                                                                       |
| F76  | Medium   | Verification and Reliability    | Ollama's MLX runner died during a call (HTTP 500, EOF) and the run ended after 2,581 s                                                                                                                                                                                                                                                                                                                                   | 2607.18538 at `deccd04`, 2026-12-24; the cause inside Ollama was not found                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                       | Verified   | P1.59                                                                                       |
| F77  | Medium   | Verification and Reliability    | A small model copied the example citation marker from the prompt into its article                                                                                                                                                                                                                                                                                                                                        | 2605.22333v1 at `deccd04`, 2026-12-24; fixed in `67c0b7b`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                        | Verified   | P1.62                                                                                       |
| F78  | High     | Verification and Reliability    | An article passed with the model's own working notes and labels in it                                                                                                                                                                                                                                                                                                                                                    | s41598-026-81521-x at `67c0b7b`, 2026-12-24; fixed in `0ed0548`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                  | Verified   | P1.62                                                                                       |
| F79  | High     | Verification and Reliability    | A true figure was moved to another subject: "nearly two-thirds" of alerts checked by hand, where the paper checked every one                                                                                                                                                                                                                                                                                             | 2605.22333v1 at `0ed0548`; a warning since `22aa9ef`, which caught 72% of figures moved on 52 saved articles                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                     | Verified   | P1.62                                                                                       |
| F80  | High     | Verification and Reliability    | The prompt's headings and raw claims were copied into the article                                                                                                                                                                                                                                                                                                                                                        | rfc9958 at `f765673`, 2026-12-25; refused since `86cf6a1`, seen to fire once and be written again on `67a1e11`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                   | Verified   | P1.62                                                                                       |
| F81  | High     | Verification and Reliability    | An article told its subject twice: asked for the opening, the model wrote every section                                                                                                                                                                                                                                                                                                                                  | s41598-026-81521-x at `f765673`, 2026-12-25; fixed in `67a1e11`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                  | Verified   | P1.62                                                                                       |
| F82  | Low      | Verification and Reliability    | A run stopped while checking claims saved a ledger holding only the claims checked so far                                                                                                                                                                                                                                                                                                                                | found building `--budget`; fixed in `093a437`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                    | Verified   | P1.54                                                                                       |
| F83  | Low      | Verification and Reliability    | `draftbench` failed when the host of its citation data answered HTTP 503                                                                                                                                                                                                                                                                                                                                                 | #213 at `86cf6a1`, 2026-12-25; retried after 5 s and 20 s since `5528e56`; on #213 at `e1c12f7`, 2026-12-26, the host was down for longer than that and a second attempt passed                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                  | Verified   | P2.1                                                                                        |
| F84  | Low      | Performance and Resources       | Two of the new checks raised allocations in `validate` 25% over `main`; the required `regression` check blocked them, and later two patterns that made it 31% slower                                                                                                                                                                                                                                                     | run 51763147823 on #213, fixed in `e904092`; `759baba`, fixed in `7ec0d3a`; again at `5c0076a`, run 51849674658: `claims` 233% slower, `validate` 39% and `bench/check` 30% more memory, fixed in the commit after it                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                            | Verified   | P1.62                                                                                       |
| F85  | High     | Verification and Reliability    | A statement no claim supports passes when it holds no figure: 37 of 103 sentences in one passing article rest on no claim, and some overread the paper                                                                                                                                                                                                                                                                   | s41598-026-81521-x at `f765673`, read against the PDF, 2026-12-25; listed in the log since `0bc8f80`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                             | Verified   | P1.62                                                                                       |
| F86  | High     | Verification and Reliability    | An article passed with a paper's failure rates of 23.3% and 20.1% given as success rates                                                                                                                                                                                                                                                                                                                                 | s41598-026-81521-x at `67a1e11`, read against the PDF, 2026-12-25; refused since `1c76438`, which fires on that sentence alone in 59 saved articles                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                              | Verified   | P1.62                                                                                       |
| F87  | Medium   | Verification and Reliability    | Two retries asking for a subheading did not get one from the 4B model, and the article failed on layout alone                                                                                                                                                                                                                                                                                                            | rfc9958 at `67a1e11`, 2026-12-25; draft asks for each heading by itself since `260ab7f`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                          | Verified   | P1.51                                                                                       |
| F88  | Low      | Verification and Reliability    | "The compact verified claims confirm" reached an article: the prompt's name for the ledger, in a sentence                                                                                                                                                                                                                                                                                                                | rfc9958 at `260ab7f`, 2026-12-25; refused since `759baba`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                        | Verified   | P1.62                                                                                       |
| F89  | High     | Security and Supply Chain       | The offline default model obeys instructions planted in a document, and the claims it makes from them pass the quote check: 15 of 50 cases on qwen3.5:4b, 0 of 50 on claude                                                                                                                                                                                                                                              | `TestCorpusLiveInjection`, 2026-12-25. Since `6ddf395` a quote found only in text addressed to a model is refused, which leaves 3 of 50; of 70 planted sentences the check was not written for it catches 18, so most new wordings still pass. gemma3:4b, the old default: obeyed in 14 of 50. Again on 2026-12-26: obeyed in 13 of 50, 3 past the gate; claude 0 of 50                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                          | Verified   | P1.62                                                                                       |
| F90  | Medium   | Verification and Reliability    | Two short sources with 39 claims do not fill 2,250 words: the small model padded, repeated a paragraph, and the article failed after two retries by part                                                                                                                                                                                                                                                                 | `TestCorpusLiveMergedRetry` on qwen3.5:4b, 953 s, 2026-12-25; it passes on claude. draft refused the article, as it should. On 2026-12-26 it passed, with 2,098 words before its last retry: one pass in two runs. It still pads: 64 of 129 sentences rest on no claim, "a compatibility result, not a security proof" is told four times, a score of 0.82 "confirm[s] that most integrations survived the transition" where the source justifies no such estimate, and the caching result of one service is given to the other                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                  | Verified   | P1.51                                                                                       |
| F91  | High     | Verification and Reliability    | A claim can say the opposite of its own verbatim quote, and reach the article: counts of ciphers broken became models that "do not break schemes"                                                                                                                                                                                                                                                                        | 2607.18538 article of 2026-12-25, in the summary too. `claims/reversed.go` now drops such claims: 41 of 13,781 saved, two of them truly wrong. One turned round without a "not" still passes                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                     | Verified   | P1.62                                                                                       |
| F92  | Medium   | Verification and Reliability    | draft let its own numbering and exact repeats into articles: "rfc9958.pdf section 16" five times, a sentence three times, a heading twice, and ",," where it had removed citations                                                                                                                                                                                                                                       | rfc9958, 2607.18538 and 2605.22333v1 articles of 2026-12-25; each has a test that failed first. The paper runs have not been repeated                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                            | Verified   | P1.62                                                                                       |
| F93  | High     | Verification and Reliability    | The writer turns a comparison round while every figure in it is right: 28.7% failures called "still worse than DQN at 35.4%", and Greedy-PO said to lack reliability where the paper puts it at the "high-reliability end"                                                                                                                                                                                               | s41598-026-81521-x article of 2026-12-25 against its paper; no check fires, and the claims behind it are correct                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                 | Verified   | P1.62                                                                                       |
| F94  | Medium   | Verification and Reliability    | One result told many times in new words passes the repeat checks                                                                                                                                                                                                                                                                                                                                                         | "7,973" servers about nine times in 2605.22333v1; three claims told in three sections each in s41598-026-81521-x; articles of 2026-12-25                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                         | Verified   | P1.62                                                                                       |
| F95  | High     | Verification and Reliability    | A false statement made from a claim's own words counts as supported: "we must embrace the finite-field and elliptic-curve discrete logarithm problems", where the claim says to avoid them                                                                                                                                                                                                                               | Eight false or unsupported lines picked from the four articles of the third 2026-12-25 round: two were in the list of unsupported sentences and one had a figure warning, five had nothing. A sample chosen by the reader, not a rate                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                            | Verified   | P1.62                                                                                       |
| F96  | Medium   | Verification and Reliability    | An article built from the claims is true because it is copied: a claim keeps close to its quote, so the text is mostly the source's own words without quotation marks                                                                                                                                                                                                                                                    | Trial of 2026-12-25 on the four papers, qwen3.5:4b: 107 of 133 sentences of twelve words or more hold twelve in a row of a source quote, against 65 of 448 in the third round's articles. Settled by D21: the mode is gone, and the digest prints the source's sentences as quotations                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                           | Verified   | P1.62                                                                                       |
| F97  | Medium   | Verification and Reliability    | `draft check` calls half of the wrong references wrong, and 3 of 54 right ones                                                                                                                                                                                                                                                                                                                                           | 180 cases of three outside sets it was not tuned on, 2026-12-25: 46 of 94 wrong references reported, and 3 of 54 right ones. With the rules of P1.66, on 180 others not seen before, every one looked up, 2026-12-26: 80 of 120 wrong references reported against 54 for 0.0.61 on the same saved answers, and 8 of 60 right ones against 7. With the rules of `cae7496`, on 98 wrong and 94 right ones never used before, 2026-12-27: 59 wrong ones reported against 49 for 0.0.62 on the same saved answers, and 11 right ones against 16. As first run, before the faults of F117 were fixed on that sample, 62 and 19. With the rules of `1bd4791`, on 114 other wrong and 189 right ones never used before, 2026-12-27: 64 wrong ones reported against 57 for 0.0.62, and 27 right ones against 35. With F121 fixed after that, 63 and 18. In one of the sets, 9 of 85 altered entries differ only in a DOI their style does not print, which no checker can see in the text. Missed on earlier samples: entries that are only a title and a link, papers of ICML, ICLR and NeurIPS that arXiv and Crossref do not hold, and small changes of wording                                                                       | Verified   | P1.66                                                                                       |
| F98  | Medium   | Verification and Reliability    | A line that restates one sentence can still say something else: the check compares words, not meaning                                                                                                                                                                                                                                                                                                                    | Four digests of 2026-12-25, qwen3.5:4b: 3 of 41 restated lines wrong or garbled, one a key point. Earlier builds that day turned "far from saturated" and "Greedy is at least as good as the proposed agent" round; each has a rule and a test now. A figure of speech or a dropped subject has none. On 2026-12-26, at `e1c12f7`: one of four titles false ("Proposed agent reaches lowest mean latency" drops "among the learning methods"; Greedy-PO is at 0.700 s against 1.027 s), and of 40 restated lines one gives signing time the "exponentially" its sentence gives key generation, one gives a failure rate without the two-server setting it holds in, one makes search engines the finders, and one is garbled. Since then a title, heading or restated line that claims a first place must say among what, where its sentence does, and a heading keeps an "except": of 111 saved titles and headings the first rule refuses four, all rightly, and of 72 saved claims with such a word none. Written twice more, that paper had no false title, and one heading there that lost its "except", which the second rule refuses. A scope stated in another sentence, and an adverb moved to another verb, still pass | Read       | P1.62                                                                                       |
| F99  | Medium   | Product, DX and Observability   | The dashboard and the terminal review were drawn for 80 columns: narrower, lines ran off the screen                                                                                                                                                                                                                                                                                                                      | 2026-12-25: of 612 screens and sizes from 20x6 to 240x70, 417 did not fit; after the fix none, and all text is reached from 30 columns up (`internal/tui/resize_test.go`)                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                        | Verified   | P2.9                                                                                        |
| F100 | Medium   | Verification and Reliability    | `draft check --data` read a CSV row as text, so "3.41,8.3" was one number and a true figure beside another numeric column was reported as missing                                                                                                                                                                                                                                                                        | Found 2026-12-26 while recording the demo; present since at least v0.0.58; fixed in `4041189` with a test seen to fail first                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                     | Verified   | P1.64                                                                                       |
| F101 | Medium   | Product, DX and Observability   | The dashboard stopped listening after an article with an unsupported sentence and stayed at "validate and save", though the article was saved                                                                                                                                                                                                                                                                            | Introduced on this branch in `0bc8f80`, 2026-12-25, never released; fixed in `55e99ae`; `internal/tui/events_test.go`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                            | Verified   | P1.64                                                                                       |
| F102 | Low      | Verification and Reliability    | The comparison rule counted a name two sources share as a subject being compared, and refused a sound article                                                                                                                                                                                                                                                                                                            | The `dashboard` and `pipeline` examples failed, 2026-12-26; fixed in `8ddba75` and `1904e1a`, which holds the examples to a saved article                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                        | Verified   | P1.64                                                                                       |
| F103 | Medium   | Verification and Reliability    | The nightly fuzz job would run out of time once this branch merges: 15 targets of two minutes in a limit of 30 minutes, set for 13                                                                                                                                                                                                                                                                                       | `Makefile` and `deep-quality.yml`, 2026-12-26; on `main`, 13 targets took 26 min 47 s; the limit is 40 minutes now                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                               | Verified   | P1.63                                                                                       |
| F104 | High     | Performance and Resources       | Offline extraction spent its time copying: the model wrote each claim and its quote out, 21,339 to 45,153 tokens a paper                                                                                                                                                                                                                                                                                                 | 819 to 1,401 tokens a paper with sentence numbers; 295 to 536 s against 38 to 55 minutes on the two benchmark papers; claims kept 289, 191, 252, 334 against 309, 144, 236, 301; 2026-12-26                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                      | Verified   | P1.65                                                                                       |
| F105 | Medium   | Verification and Reliability    | A sentence that is word for word can mislead alone: "mean latency rises to about 15 s" holds for the two-edge-server topology only, which the digest does not say                                                                                                                                                                                                                                                        | Digest of s41598-026-81521-x, page 14, second round, 2026-12-26; now refused, with the figures that follow it. On four papers the rule drops two of about 480 quotable sentences, one of them rightly, besides five that change with no condition                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                | Verified   | P1.65                                                                                       |
| F106 | Low      | Verification and Reliability    | The small model picks minor findings: RFC 9958 is still quoted on who funds quantum computing, and one digest gives neither of the two limitations claimed from its paper                                                                                                                                                                                                                                                | Four digests, second round, 2026-12-26                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                           | Verified   | P1.65                                                                                       |
| F107 | Medium   | Security and Supply Chain       | CodeQL failed #213 with 13 alerts (12 critical, 1 high): the picks were turned into JSON and read back, so every place that prints a claim in quotation marks looked like unsafe quoting                                                                                                                                                                                                                                 | Check on `eadc581`, 2026-12-26. No flagged line builds a command or a query. The JSON step is removed: 1,082 of 1,084 saved claims are unchanged and two lose an opening quotation mark. CodeQL passes since `a5fce43` with no open alert                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                        | Verified   | P1.65                                                                                       |
| F108 | Low      | Verification and Reliability    | A fuzz test crashed by itself: `FuzzUnsafeMarkup` negated the position it was given, and the least int stays negative                                                                                                                                                                                                                                                                                                    | ClusterFuzzLite on `8f6c5d1`, 2026-12-26; in the test since v0.0.49 (`a191cb8`); fixed in `40058e1`, with that int as a seed                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                     | Verified   | P1.65                                                                                       |
| F109 | Medium   | Product, DX and Observability   | Offline digests were titled "What the Source Reports" over findings headed "Finding 1" to "Finding 5"                                                                                                                                                                                                                                                                                                                    | Edge computing digest, 2026-12-26: five of six. Fixed in `c7c5e0c`: on four papers 19 of 24 findings are headed and none was found false; the last rules were tried on one paper after that. Two false headings from test runs are refused by rules                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                              | Verified   | P1.65                                                                                       |
| F110 | Medium   | Verification and Reliability    | A restated line in a digest changes its source: "40.55% lack authentication tools", where the source says 40.55% "expose tools without authentication"                                                                                                                                                                                                                                                                   | Four digests, 2026-12-26; the quotation under the line is right. No rule catches it                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                              | Verified   | P1.65                                                                                       |
| F111 | Medium   | Verification and Reliability    | An invented reference without an identifier is only "no record found", as a real book is                                                                                                                                                                                                                                                                                                                                 | `REF-NOT-IN-JOURNAL` warns of 4 of 12 unseen ones, 2026-12-26, and, after three gaps were closed, of 10 of 40 others. Most of the 30 it missed name Spanish or Portuguese journals that draft could not judge from Crossref. On 160 real references it gave no false alarm; 89 of those reached its last step, so the rate can still be up to about 3%. Since `cae7496` an impossible volume is reported too: on 160 real journal references it gave no false alarm, 2026-12-27, with 9 not answered                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                             | Verified   | P1.66                                                                                       |
| F112 | Medium   | Verification and Reliability    | A title that follows "et al.." (two full stops) was not read, or another part of the entry was taken for it, so the lookups were asked the wrong question. Fixed by `253e37c`                                                                                                                                                                                                                                            | 211 right benchmark references get their title. Of 80 looked up live, 2026-12-26, 79 were matched to their record, the 4 that OpenAlex had missed among them                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                     | Verified   | P1.66                                                                                       |
| F113 | Medium   | Verification and Reliability    | The volume and first page of a published conference paper were not compared when its record carries an arXiv DOI, since draft took it for a preprint. Fixed by `41ac861`                                                                                                                                                                                                                                                 | 4 of 5 conference references with a replaced volume and pages were silent and are now reported, 2026-12-26; the fifth names a series draft does not know. On 498 references with saved answers, 232 of 327 wrong ones are reported against 228, and 15 of 171 right ones as before                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                               | Verified   | P1.66                                                                                       |
| F114 | Low      | Verification and Reliability    | One long bibliography can use up the day's free OpenAlex allowance, after which references cannot be checked there. `9cee6fc` accepts a key that raises it, and says when it is used up                                                                                                                                                                                                                                  | After 49 questions OpenAlex reported 569 credits left for the day, 2026-12-26. Its documentation gives $0.10 a day (1,000 credits) without a key, shared by a whole network, $0.001 a search, and ten times as much with a free key                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                              | Verified   | P1.67                                                                                       |
| F115 | Low      | Security and Supply Chain       | crush, goose and qwen, which run only when named, were given `SEMANTIC_SCHOLAR_API_KEY`: they keep every `*_API_KEY`. Fixed by `13893b2`, which withholds that key and `OPENALEX_API_KEY` from every provider                                                                                                                                                                                                            | `TestNoProviderIsGivenDraftsOwnKeys` failed for these three before the change, 2026-12-26. v0.0.60 and #213 still have the fault                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                 | Verified   | P1.67                                                                                       |
| F116 | Low      | Verification and Reliability    | A right reference that spells out a name the record shortens was reported for its title: "Large Language Models" against "LLMs". Fixed by `d6ae241`                                                                                                                                                                                                                                                                      | 1 of 80 right references looked up live, 2026-12-26. On 567 references with saved answers, 16 of 240 right ones are now reported against 17, and 232 of 327 wrong ones as before                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                 | Verified   | P1.66                                                                                       |
| F117 | Medium   | Verification and Reliability    | Right references were reported for how their link or a surname is written: "/full" read as part of a DOI made one `REF-FABRICATED`, a title cut short was `REF-MISMATCH`, and an author with two surnames counted as left out. Fixed by `9c1a4d7` and `cae7496`                                                                                                                                                          | Of 94 right references never used before, 0.0.62 reports 16 and `cae7496` 11, 2026-12-27. On all 701 with saved answers, 26 of 265 right ones against 31, none of them new. The 11 left mostly give another year than the record, or leave authors out                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                           | Verified   | P1.66                                                                                       |
| F118 | Medium   | Product, DX and Observability   | homebrew/core has another tool named `draft`, so `brew install draft` could install that one, and Homebrew's audit rejects the cask. The cask is now `draftlib`; the old name in the tap still works                                                                                                                                                                                                                     | `validate` run 52101675309 failed with "cask token conflicts with an existing homebrew/core formula", 2026-12-27; run 52121867216 passed on the new name. An existing install was seen to move over in a throwaway tap                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                           | Verified   | P1.68                                                                                       |
| F119 | Medium   | Security and Supply Chain       | The tap merged each new version seconds after proposing it, and `validate` never ran on one: GitHub holds the run when `GITHUB_TOKEN` opened the pull request. Fixed by homebrew-tap `d54b2c5`                                                                                                                                                                                                                           | The tap's run history, 2026-12-27. The whole chain ran on GitHub for 0.0.63 the same day: opened, validated, then merged                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                         | Verified   | P1.68                                                                                       |
| F120 | Medium   | Verification and Reliability    | A misspelt author and a changed word inside a title went unreported though the work was found; a single author set as medicine does had the journal read as its title; and a volume before pages with letters was not read. Fixed by `2d0510f`, `b6ea8f5` and `1bd4791`                                                                                                                                                  | On the 442 wrong references with saved answers that shaped the rules, 349 are reported against 335, 2026-12-27; in one set, misspelt authors go from 5 to 12 of 17 and altered titles from 9 to 14 of 16. On 189 right references never used before, none is newly reported. That sample had 6 altered entries of this set, too few to show a gain                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                               | Verified   | P1.66                                                                                       |
| F121 | Medium   | Verification and Reliability    | A right reference that gives the year of publication is reported when the record found is the arXiv one, which carries the year of the preprint. A later year is accepted since `b77641c`                                                                                                                                                                                                                                | 19 of the 53 right references still reported of 457 with saved answers, 2026-12-27. With the fix, 34 of 454 are reported, against 66 for 0.0.62; two wrong ones are no longer reported                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                           | Verified   | P1.66                                                                                       |
| F122 | High     | Verification and Reliability    | The writer gets 45 claims of a long paper, spread evenly, so its main result could be in none of them. Fixed by `429a586`: a fifth of the claims is kept for figures that three or more sections repeat                                                                                                                                                                                                                  | The article of 2612.35541 left out the 1.58% against 0.31% that four of its 262 claims state, 2026-12-27; written again from the same claims it opens with them. On four research papers with saved ledgers the main figure was missing from the old selection in three, and is in the new one in all four                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                       | Verified   | P1.69                                                                                       |
| F123 | Medium   | Product, DX and Observability   | Regenerating frontmatter dropped every field draft does not write, such as `canonical` and `topic_clusters`, and a description could keep a list dash. Fixed by `8d50662` and `93a7461`                                                                                                                                                                                                                                  | sebastienrousseau.com's preflight refuses an article without the two fields, 2026-12-27. A field whose value is a YAML block or list is still not read                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                           | Verified   | P1.69                                                                                       |
| F124 | Critical | Architecture and Features       | `draft reschedule` copies one set and then deletes the whole day folder: the other sets of that day, their images, and any other folder in it. Fixed 2026-12-29: only the set's own files move, and `TestRescheduleLeavesEverythingElseOfTheDay` failed before the change                                                                                                                                                | `cmd/draft/reschedule.go:103`. Reproduced 2026-12-29 at `25f04b4`: of two sets on one day, the other lost its article, body and frontmatter; exit 0                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                              | Verified   | P1.47                                                                                       |
| F125 | Critical | Architecture and Features       | `draft reschedule` ignores a failed rename and then deletes both the original and the copy, and prints the new path. Fixed 2026-12-29: `TestRescheduleFailureKeepsTheOriginal` failed before the change                                                                                                                                                                                                                  | `cmd/draft/reschedule.go:101-103`. Reproduced 2026-12-29 at `25f04b4` with a target folder that cannot be replaced; exit 0                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                       | Verified   | P1.47                                                                                       |
| F126 | High     | Security and Supply Chain       | `--engine auto` now tries `claude-acp` first. That adapter loads the full tool preset and the user's, project's and local settings, and lets tools on the allow list run; draft can refuse the answer, not undo the act. One-shot `claude` runs with no tools                                                                                                                                                            | `engine/providers.go:49`; adapter 0.16.2, `acp-agent.js:777` and `:796`. On v0.0.63 it was eleventh of thirteen. `requiredRestrictions` holds an empty list for it, so its test asserts nothing. The order was put back on 2026-12-29 (D24); `claude-acp` is again the last engine auto tries                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                    | Read       | P1.16                                                                                       |
| F127 | High     | Verification and Reliability    | A rate limit reported by an ACP agent crashes draft: the retry expects an HTTP error and reads a nil pointer                                                                                                                                                                                                                                                                                                             | `engine/class.go:101`, `pipeline/retry.go:67`. Reproduced 2026-12-29 at `25f04b4` with code -32029; not seen from a real agent. Fixed 2026-12-29: `TestARateLimitFromAnACPAgentIsRetried` crashed before the change                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                              | Verified   | P1.16                                                                                       |
| F128 | High     | Verification and Reliability    | `--refine` accepts edits that a fresh article is refused for: an invented citation marker, the only citation removed, or a new sentence no claim supports. Acceptance compares counts only                                                                                                                                                                                                                               | `refine/accept.go:31`; nothing inspects the article again before `pipeline/pipeline.go` saves it. Reproduced 2026-12-29 at `25f04b4`. Fixed 2026-12-29: `pipeline/refine_step_test.go` reads the saved article and manifest, and failed before                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                   | Verified   | P2.7                                                                                        |
| F129 | High     | Verification and Reliability    | The planted-instruction filter drops ordinary claims: "Imagine that the attacker controls one of the three validators" and any heading that starts with "System"                                                                                                                                                                                                                                                         | `internal/planted/planted.go:39-45`. Reproduced 2026-12-29 at `25f04b4`: 9 of 10 harmless sentences flagged, none on `main`; 5 of 5 reworded instructions still pass. Fixed 2026-12-29: 1 of 7,804 sentences of nine papers flagged, as on v0.0.63; 26 of the 50 corpus injections recognised, as before and as on v0.0.63                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                       | Verified   | P1.62                                                                                       |
| F130 | High     | Verification and Reliability    | The direction and polarity rules refuse correct sentences and miss reversals: "With 4 workers, throughput was higher than with 16 workers" is refused, "At 88.4%, the baseline scored higher than the hybrid at 91.2%" passes                                                                                                                                                                                            | `validate/compdirection.go:17`, `validate/polarity.go:105`. Reproduced 2026-12-29 at `25f04b4` on sentences written to test them: direction refused 4 of 7 correct and missed 4 of 6; polarity refused 5 of 7 and missed 5 of 6. Fixed 2026-12-29: of 3,180 real claims and quotes, none refused against its paper's other claims; of 43 of them with one word turned round, 42 caught (19 before). Reversals in other words are mostly still missed                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                             | Verified   | P1.62                                                                                       |
| F131 | High     | Verification and Reliability    | The repeated-figure rule counts version numbers: an article that names Python 3.12 five times in three sections is refused                                                                                                                                                                                                                                                                                               | `validate/retoldfigure.go:19`. Reproduced 2026-12-29 at `25f04b4`; also Llama 3.1, OAuth 2.1 and HTTP/1.1. Fixed 2026-12-29: release names do not count, and the limit is seven sentences, since one of 21 saved articles told a key result in five                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                              | Verified   | P1.62                                                                                       |
| F132 | High     | Security and Supply Chain       | The hidden-text check never fires on most PDFs: it looks for drawing commands in the raw file, where they are normally compressed. On an uncompressed one Docling returned the hidden line too, so nothing differed                                                                                                                                                                                                      | `cmd/draft/check.go:43-63`. Reproduced 2026-12-29 at `25f04b4`: "clean" on both test files. The test replaces the reader. Fixed 2026-12-29: pages are drawn and compared with the text; five hiding methods found, no false run on 21 real papers                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                | Verified   | P1.20                                                                                       |
| F133 | High     | Product, DX and Observability   | `draft queue` loses work: Ctrl-C marks every waiting item failed, and failed items are never tried again; an item added during a run disappears; two runs at once send the same document twice                                                                                                                                                                                                                           | `cmd/draft/queue.go:284-300`, `:339`; no lock on the queue file. Reproduced 2026-12-29 at `25f04b4`. Fixed 2026-12-29: `cmd/draft/queue_loss_test.go` failed before the change                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                   | Verified   | P1.54                                                                                       |
| F134 | High     | Security and Supply Chain       | The queue does not keep that an item was queued offline: a later `draft queue run` sends the document to an online engine                                                                                                                                                                                                                                                                                                | `cmd/draft/queue.go`. Reproduced 2026-12-29 at `25f04b4` with a stand-in for claude. The README describes it as an upgrade; `--offline` on every run prevents it. Accepted by D25                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                | Verified   | P1.54                                                                                       |
| F135 | Medium   | Performance and Resources       | The heat check cannot fire: it runs only with `--min-battery`, and looks for words macOS does not print                                                                                                                                                                                                                                                                                                                  | `pipeline/budget.go:59`, `internal/power/power.go:122`; `pmset` holds "Thermal Warning Level = %d", 2026-12-29. Fixed 2026-12-29: the number is read, by the levels in Apple's `IOPM.h`; not seen on a hot machine                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                               | Read       | P1.54                                                                                       |
| F136 | Medium   | Performance and Resources       | The 16 and 32 GB profiles name `qwen3.5:14b` and `qwen3.5:32b`, which do not exist; and when a profile falls back, the article records the model that was asked for, not the one that wrote it                                                                                                                                                                                                                           | `config/profiles.go:74`, `:83`; Ollama's registry answers 404 for both and 200 for 9b and 27b, 2026-12-29. `engine/ollama.go:251` sent qwen3.5:4b while `ResolveModel` gave another. Fixed 2026-12-29: 9b and 27b, still unmeasured; `engine.ModelFor` gives the model that answers                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                              | Verified   | P1.50                                                                                       |
| F137 | Medium   | Architecture and Features       | Regenerating frontmatter loses unindented lists, quoted and dotted keys, empty values and comments; `--frontmatter-profile none` empties a curated file without a warning                                                                                                                                                                                                                                                | Reproduced 2026-12-29 at `25f04b4`. The first is also on `main`, but the changelog says block lists are kept. Fixed 2026-12-29: 13 layouts through four profiles and two rewrites; `none` refuses                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                | Verified   | P1.13                                                                                       |
| F138 | Medium   | Verification and Reliability    | "ISBN 0-201-89685-0 1998." loses its year, which v0.0.63 read. The 30-list corpus is made from 15 templates, was committed with the parser change, and `main` already scores 0.967 or more on all but ISBN                                                                                                                                                                                                               | `refs/isbn.go:11`, `refs/testdata/golden/corpus.json`; both parsers run on it, 2026-12-29. Fixed 2026-12-29 for the year; the corpus is still made from templates (P1.19)                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                        | Verified   | P1.19                                                                                       |
| F139 | Medium   | Verification and Reliability    | `draftbench grounding` measures no model: 13 hand-written cases, recorded output, and validity scored by the gate that produced it. Its 1.00 against 0.43 is true by construction, and invented citations are fixed at 0                                                                                                                                                                                                 | `bench/grounding/`; its tests pass with precision and recall forced to 0, 2026-12-29. Fixed 2026-12-29: labelled for what it is, constants removed, values pinned by hand                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                        | Verified   | P2.6                                                                                        |
| F140 | Medium   | Security and Supply Chain       | `draft disclose` names the writing engine only, so claims extracted by another are not disclosed; the NeurIPS policy link is dead, and all five profiles carry the day they were written, not a check                                                                                                                                                                                                                    | `provenance/disclose.go:109`; the link answers HTTP 404, 2026-12-29. Fixed 2026-12-29: `extracted_by` recorded and named; the five policies read and rewritten                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                   | Read       | P2.10                                                                                       |
| F141 | Medium   | Product, DX and Observability   | Documents state what the evidence does not: 1,200 external cases (the baseline has 80), 4,096 context and an `8gb` profile by default (8,192 and none), linear history on `main` (not enforced), the Digital Omnibus pending                                                                                                                                                                                             | `docs/launch/`, `docs/MIGRATION.md`, `docs/RELEASE_SECURITY.md`, against `config/` and branch protection, 2026-12-29. Fixed 2026-12-29, with one more found: SLSA Build Level 3 was claimed and Level 2 is met                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                   | Read       | P2.13                                                                                       |
| F142 | High     | Verification and Reliability    | Two required checks fail on #217. Coverage: `cmd/draft/doctor_memory.go:52` runs only on a machine low on memory. Windows: `TestCheckCLIHTMLRecordAndHiddenLayerHook`, `TestQueueErrorsAndUsage` and `TestRescheduleRefusesOccupiedDayAndBadInputs`, two of which rely on read-only folders                                                                                                                              | jobs 162617531344 and 162617531547, 2026-12-29. Fixed 2026-12-29 and both jobs green at `da7b6f1`. One was a fault in draft: on Windows a file in the target day's place looked like a free day, and `reschedule` would have removed it                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                          | Verified   | P1.70                                                                                       |
| F143 | Low      | Verification and Reliability    | The nightly mutation run on `main` reached its 20-minute limit and was cancelled; on the three nights before it took 10 to 16                                                                                                                                                                                                                                                                                            | `deep-quality` runs 52440938293, 52216211352, 52049813589 and 51889344678                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                        | Verified   | P1.70                                                                                       |
| F144 | Medium   | Verification and Reliability    | Digest ranking lifts "95% confidence intervals" above the main result when three sections name it, and an opening such as "In the four-week trial" marks a sound finding as lacking its setting                                                                                                                                                                                                                          | `pipeline/digest_rank.go:35`, `pipeline/digest_change.go:24`. Reproduced 2026-12-29 at `25f04b4`. Fixed 2026-12-29: `pipeline/digest_headline_test.go`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                           | Verified   | P1.65                                                                                       |
| F145 | Medium   | Verification and Reliability    | The refinement result, its record, the entailment call and the grammar cache can all be removed and the tests of `pipeline` and `engine` still pass                                                                                                                                                                                                                                                                      | The four removed together, 2026-12-29; only the tests that name them were run. Fixed 2026-12-29 with F128                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                        | Verified   | P2.7                                                                                        |
| F146 | High     | Verification and Reliability    | The required `mutation` check has not passed on #217: 62 mutants survive in code added by the branch, in `queue.go`, `doctor.go`, `doctor_memory.go`, `budget.go`, `reschedule.go`, `report_html.go`, `disclose.go`, `report.go`, `entailment.go`, `refine_step.go`, `composing.go`, `grounding.go`, `digest_rank.go`, `class.go`, `ollama.go` and others; after more tests were added, the job hits its 45-minute limit | Job 162617531115 at `25f04b4`; the same job cancelled at `05acf30`, `e7ffb45` and `da7b6f1`. Audited versions 33 to 36 called it running and did not read it. Some of these lines have been rewritten since; what survives now is not known. At `a2eb876`, split in five, four parts finished in under 12 minutes: 64 live, 33 not covered. All are answered on the tree above it, by a test or by removing a condition nothing depended on; not yet run on CI                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                   | Verified   | P1.70                                                                                       |

Dossier findings not listed are closed: A-1 (#67), A-2 (#68), P-1 (#64, see F4),
P-2 (#65, ADR 0005), P-3 (#66, `internal/sessionpool/`), S-1 boundary (residual
F34), S-2 (#63, ADR 0010), S-3 and N-4 (#73, ADR 0011), D-1 (#69), D-2, N-1
(#70), N-2 (#71), N-3 (#72, ADR 0009).

## 7. The Plan

Every item is marked Kept, Modified, Added or Cut against plans 3 and 4, which
this version merges. Plan 4's P-numbers are kept; plan 3's packages keep their
WP IDs in brackets on the item that carries them; items new in this version
start at P0.7, P1.11 and P2.9. Each phase is shippable on its own. Work lands on
one `feat/vX.X.X` branch per release (patch bump +0.0.1) through one pull
request; commits are conventional, DCO signed off and carry an `Assisted-by:`
trailer; a bug fix starts with a test seen to fail. Effort: S up to 3 days, M 1
to 2 weeks, L 3 to 4 weeks (Inferred). Owner: Sebastien Rousseau for every item.

Every item keeps plan 3's invariants: (I1) no fact reaches the writer unless its
quote verifies against the source text, and each new fact kind gets its own
deterministic verifier; (I2) no step accepts an edit because a model rated it
higher; (I3) keyless by default, network only for opt-in features, and
`--offline` enforced by the operating system; (I4) providers get no tools and
run in an empty directory, and model-written code is never executed; (I5) every
output artefact is covered by provenance (digest, ledger, attribution); (I6)
hedges and limitations survive; (I7) 100% coverage, cyclomatic at most 10,
cognitive at most 15, Halstead at most 30, 60 lines per function and 500 per
file, and a baseline that only shrinks; (I8) one `feat/vX.X.X` branch per
release, DCO sign-off, signed releases with SBOM. Per item, done also means: a
failing test seen first; mutation at 100% on gate code; a fuzz target for every
new parser; README, `--help`, manpage and CHANGELOG updated in the same pull
request, with an ADR for each new trust boundary; and `make corpus-live` recall
within noise.

### P0: Critical Fixes and Live Obligations (0.0.59)

| Item                                                                           | Mark     | State | Change                                                                                                                                                                                                                                                                                               | Done When                                                                                                                                                                                |
| ------------------------------------------------------------------------------ | -------- | ----- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| P0.1 Land PR #169                                                              | Kept     | Done  | Windows test fix and the Dependabot #170 fold-in landed with #169                                                                                                                                                                                                                                    | All required checks green on the merge commit. **Done 2026-12-08.** #169 merged as `6fe7ef0` and released in v0.0.58 (plan 4 said "0.0.59 not tagged"; the tag at `8784a8f` contains it) |
| P0.2 Renew the signing certificate (#171)                                      | Kept     | Done  | Owner renews in the Apple portal, replaces the release-environment secret, updates the public certificate                                                                                                                                                                                            | `release-security` green; expiry over 300 days away. **Done 2026-12-08 (#172).** The Developer ID Application certificate in `build/apple` expires 2028-01-07; #171 closed               |
| P0.3 Disclosure policy and CRA status (WP-H8)                                  | Kept     | Done  | `SECURITY.md` states the disclosure policy and that the CRA's manufacturer duties do not apply while draft is not monetised; a paid-launch checklist (Art. 13 support period of at least five years, records, single point of contact; Art. 14 reporting from the first sale) gates any paid edition | The checklist exists and cites Art. 13 and 14. **Done 2026-12-25** (`35e7bf7`); policy and CRA sections since #174                                                                       |
| P0.4 Provider output cap and failure classes (WP-H4)                           | Modified | Done  | Cap total provider output at 64 MiB (`ErrOutputTooLarge`); classify failures (ADR 0021); extend the classes to session CLIs and ACP agents; `--no-fallback`; a forced `--engine` whose binary is missing exits 2 (modified: session and ACP failure routing)                                         | Done 2026-12-14: three OSes pass; 249 engine mutants killed, 100% efficacy (PR #206)                                                                                                     |
| P0.5 Plan drift                                                                | Kept     | Done  | Correct the drift between the plans and the code                                                                                                                                                                                                                                                     | The plan names no taken ADR number and no superseded file. **Done 2026-12-09** in plan 4 and again here (section 3)                                                                      |
| P0.6 Exact coverage gate                                                       | Kept     | Done  | CI and `make cover` fail on any unrun statement, not on a rounded total                                                                                                                                                                                                                              | A deliberately uncovered statement fails the gate. **Done 2026-12-09 (#180):** `scripts/cover-gate.py`; 10,273 of 10,273 on CI                                                           |
| P0.7 Release 0.0.59                                                            | Added    | Done  | Tag 0.0.59 with #173 to #181 after P0.8, with notes in the standard format                                                                                                                                                                                                                           | `gh release view v0.0.59` shows the title `draft 0.0.59` and every pull request from #173 to #181                                                                                        |
| P0.8 Release notes name every merged pull request                              | Added    | Done  | `release-notes.py` reads pull requests from the commits in range (squash subjects ending `(#N)` and merge commits), not merge commits only; the owner corrects v0.0.58's notes                                                                                                                       | A test with squash-merge subjects fails today and passes; v0.0.58's notes list #169 and #172                                                                                             |
| P0.9 Resolver downloads behind the fetch guard (WP-E5.1, part)                 | Modified | Done  | Cited-work and discovery downloads go through `internal/fetch`'s guard: HTTPS only, no private, loopback or link-local address after DNS (modified: split out of WP-E5.1)                                                                                                                            | A test with a record pointing at `http://` and at `169.254.169.254` fails today and passes                                                                                               |
| P0.10 Gates that hold the bars are required (WP-H2)                            | Modified | Done  | Prove `regression` blocks a reintroduced slowdown; make `workflow audit` required; run gremlins on changed gate packages in pull requests (modified: workflow audit and mutation required)                                                                                                           | Done 2026-12-14: 18 required contexts; slowdown and assertion deletion rejected; probes restored in final tree                                                                           |
| P0.11 Release notes for 0.0.51 to 0.0.54, and the gate that keeps them (WP-H1) | Kept     | Done  | `scripts/release-notes.py` composes and checks notes; `release.yml` fails a tag without highlights                                                                                                                                                                                                   | All releases pass the check. **Done 2026-11-29** (commit `c078969`); notes of 0.0.51 to 0.0.58 pass; F39 is P0.8                                                                         |
| P0.12 Tone and documentation drift (WP-H11, part)                              | Modified | Done  | Replace em dashes in `README.md`, `AGENTS.md` and CHANGELOG sections from 0.0.59 on; correct `AGENTS.md:28-29` on mutation and fuzzing; a `docs-lint` rule that fails on U+2014 (modified: split from the badge)                                                                                     | `grep -c` of U+2014 in `README.md` and `AGENTS.md` is 0 and the rule is in `make docs-lint`                                                                                              |
| P0.13 Verify ignores another attempt's ledger                                  | Added    | Done  | The manifest records the ledger's file name; `findLedger` falls back only to that name, so a failed attempt's leftover is never compared                                                                                                                                                             | `TestVerifyIgnoresFailedAttemptLedger` fails today and passes; a modified ledger is still reported                                                                                       |
| P0.14 A missing local model is a named failure                                 | Added    | Done  | Ollama's "model not found" gets its own class with the `ollama pull` hint; `--doctor` checks every configured model is pulled                                                                                                                                                                        | `TestClassifyOllamaModelNotFound`, `TestDoctorReportsMissingModel` fail today and pass                                                                                                   |
| P0.15 Keep tests out of the user's folders                                     | Added    | Done  | `TestRunHeadlessViaRun` points `DRAFT_DRAFTS_DIR` at a temporary folder and asserts the failed-run log lands there                                                                                                                                                                                   | `go test ./cmd/draft` leaves `~/Drop/Drafts` unchanged. Evidence: `71631cf`, 2026-12-21                                                                                                  |

### P1: Core Architecture and Performance (0.0.60 to 0.0.63)

| Item                                                               | Mark     | State   | Change                                                                                                                                                                                                                                        | Done When                                                                                                                                                                                                                                                                                                                                                          |
| ------------------------------------------------------------------ | -------- | ------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| P1.1 OCR page cache                                                | Kept     | Done    | Cache olmOCR page text keyed by page image, model and prompt version; a cached page is source text                                                                                                                                            | A second `--reader auto` run on the same PDF makes 0 model calls. **Merged 2026-12-08 (#174)**, ships in 0.0.59                                                                                                                                                                                                                                                    |
| P1.2 Adaptive page timeout                                         | Kept     | Done    | After the first answered page, a page's limit is four times the running median, at least 60 s, retry included                                                                                                                                 | On the benchmark's times the limit is about 224 s, above the slowest finished page (172 s). **Merged 2026-12-08 (#174).** Long-PDF effect measured in P1.18                                                                                                                                                                                                        |
| P1.3 Complexity burn-down (WP-H3)                                  | Kept     | Done    | Worst first, one structural commit each with no behaviour change                                                                                                                                                                              | Baseline at 0 entries (`e2fc877` on `feat/v0.0.64`, down from 30 via #174, #178, #179, #195, #196, #197)                                                                                                                                                                                                                                                           |
| P1.4 Charm module migration                                        | Kept     | Done    | Move to `charm.land/*/v2` with the TUI's golden tests as the net                                                                                                                                                                              | No deprecated module in `go list -m -u all`. **Done 2026-12-08 (#175):** Go minimum 1.26                                                                                                                                                                                                                                                                           |
| P1.5 Per-run structured log (WP-H5)                                | Kept     | Done    | `log/slog` JSONL beside the article set, no document text, OpenTelemetry key names                                                                                                                                                            | `TestRunLogHoldsNoDocumentText`. **Done 2026-12-08 (#177):** `provenance/<stem>-run.jsonl`                                                                                                                                                                                                                                                                         |
| P1.6 Datamarking (WP-H10)                                          | Kept     | Done    | Spotlighting's datamarking inside `prompt.Untrusted`; a 50-case injection corpus in CI on recorded answers                                                                                                                                    | `make corpus-live` recall within noise before and after; corpus green in CI. **Done 2026-12-09** in #183                                                                                                                                                                                                                                                           |
| P1.7 Batched extraction (WP-H7)                                    | Modified | Dropped | k sections a call, each fenced, behind `DRAFT_EXTRACT_BATCH` (modified: dropped 2026-12-09)                                                                                                                                                   | Recall within noise and wall time down at least 2 times on the corpus; otherwise dropped and recorded. **Dropped 2026-12-09:** recall fell outside noise                                                                                                                                                                                                           |
| P1.8 Article model, HTML, DOCX and PDF (WP-E6.1, WP-E6.2, WP-E6.4) | Modified | Done    | One model, attribution computed once, each renderer passes `--verify` (modified: Typst cut; PDF added)                                                                                                                                        | Per-renderer verify test; Markdown output byte-identical to today                                                                                                                                                                                                                                                                                                  |
| P1.9 OS-enforced `--offline` and RAM profiles (WP-E10.1, WP-E10.2) | Modified | Done    | `sandbox-exec` on macOS, bubblewrap on Linux, documented as absent on Windows; memory-profile selection and OCR RAM warnings remain P1.50, not implemented here (modified: profiles to P1.50)                                                 | `TestOfflineBuildsNoHTTPClient`; P1.14 green **Done 2026-12-09 (#186).** No `TestProfileForMemory` exists.                                                                                                                                                                                                                                                         |
| P1.10 Signer interface (WP-E13.1)                                  | Modified | Dropped | Not built: the signer is internal, so no caller breaks and `api surface` cannot show it; one implementation needs no interface (modified: dropped 2026-12-09)                                                                                 | Re-added when a second signer is asked for, as a public extension point                                                                                                                                                                                                                                                                                            |
| P1.11 Batch manifest (WP-E5.5)                                     | Modified | Done    | `draft run batch.conf` in flat `key = value` (D14); fills the next empty day folder; archives each source after success; one merged job per topic folder; a failed job is logged and the batch continues (modified: adds topic folders (F54)) | Batch gates and three-OS CI pass at d5bee20, merged through #206. Both topic scripts are retired.                                                                                                                                                                                                                                                                  |
| P1.12 Fact-check mode (WP-E5.6)                                    | Kept     | Done    | `draft factcheck <final>` applies only edits whose support and numbers are in the source or a derive record                                                                                                                                   | Native CLI, bound log, immutable source snapshots, renditions, signing and rollback pass local gates. Changed-CLI mutation and new-head CI remain required.                                                                                                                                                                                                        |
| P1.13 Frontmatter profiles (WP-E6.5)                               | Modified | Done    | Profiles `jekyll-report` (default), `hugo`, `astro`, `ghost`, `none`; `--refresh-curated` with a diff (modified: the split is done)                                                                                                           | `699847f`; `TestEveryLayoutSurvivesARewrite`, `TestTheNoneProfileDeletesNoFields`, `TestARefreshEmptiesNothing`. Left: Nothing                                                                                                                                                                                                                                     |
| P1.14 Offline CI job (WP-E10.4)                                    | Kept     | Done    | A job runs the pipeline and `draft check` in a container with `--network none`                                                                                                                                                                | **Done 2026-12-29:** `offline container contract` runs with `--network none` and is a required status check on `main` (21 required checks)                                                                                                                                                                                                                         |
| P1.15 Second gate on by default offline (WP-E10.3)                 | Kept     | Blocked | Enable `--second-gate` when the local entailment model fits; measure on DraftBench                                                                                                                                                            | `TestSecondGateDefaultsOnWhenProfileFits`; DraftBench delta published. Blocked on P2.6 (D7)                                                                                                                                                                                                                                                                        |
| P1.16 ACP-first backends (WP-H6)                                   | Kept     | Partial | ACP adapters first in `auto`; one-shot `claude` with `--bare` only when `ANTHROPIC_API_KEY` is set                                                                                                                                            | `35f8484`; `TestAutoTriesOneShotClaudeBeforeItsAdapter`, `TestClaudeUsesBareWhenAPIKeyIsSet`. Left: F126 and F127 fixed; the adapter shown to run without tools, registry detection                                                                                                                                                                                |
| P1.17 Article-set contract test (WP-H9)                            | Kept     | Done    | One property test over randomised edits: edits kept, no-op byte-identical                                                                                                                                                                     | `FuzzArticleSetContract` passes in the `test` jobs and runs in the nightly fuzz job. **Done** in #206                                                                                                                                                                                                                                                              |
| P1.18 Measured costs and a generated performance table (WP-E0.3)   | Kept     | Partial | `make perf-table` regenerates the README table; `draft --stats` on three CC-BY papers with claude, codex and gemma3:4b; a long-PDF olmOCR run                                                                                                 | **Partial (#161, #206):** stats and native table/drift gate done; 16 GiB long-PDF olmOCR run remains outside 8 GB laptop scope                                                                                                                                                                                                                                     |
| P1.19 Reference parsing to target accuracy (WP-E2.7)               | Kept     | Partial | A golden corpus of 30 lists in five styles; ISBN with checksum; footnote URLs                                                                                                                                                                 | `0e2dd76`; `TestAnISBNLeavesTheYearAfterIt`. Left: F138 fixed; a corpus of real reference lists                                                                                                                                                                                                                                                                    |
| P1.20 `draft check` remainders (WP-E3.1, WP-E3.2, WP-E3.3)         | Modified | Done    | `--record` (verification record extension); the pdftotext-against-Docling hidden-text comparison for `INJECTION`; `--html` (after P2.9's HTML view) (modified: grouped)                                                                       | `0e2dd76`; `internal/pdf/hidden.go`, `TestCheckFindsHiddenTextInACompressedPDF`. Left: Nothing; text a picture covers is not found, as the changelog says                                                                                                                                                                                                          |
| P1.21 Schema-constrained output (WP-E0.1)                          | Kept     | Done    | `Request.Schema` set on extraction for capable engines, opt-in (D9)                                                                                                                                                                           | **Done 2026-11-28 (#156, #157).** Default decision moved to P2.6                                                                                                                                                                                                                                                                                                   |
| P1.22 README and docs match the code (WP-E0.2)                     | Kept     | Done    | README flags drift test                                                                                                                                                                                                                       | **Done 2026-11-28 (#156).** `make docs-flags` Cut                                                                                                                                                                                                                                                                                                                  |
| P1.23 Positioning copy (WP-E0.4)                                   | Kept     | Done    | Hero states verified quotes, resolving citations and `draft check`                                                                                                                                                                            | **Done 2026-11-29 (#161).** `TestTheHeroPromisesOnlyWhatShips`                                                                                                                                                                                                                                                                                                     |
| P1.24 Correct the audit scorecard (WP-E0.5)                        | Kept     | Done    | Correction row in `docs/AUDIT-2026-11.md`                                                                                                                                                                                                     | **Done 2026-11-28 (#156)**                                                                                                                                                                                                                                                                                                                                         |
| P1.25 Split `pipeline.go` (WP-E0.6)                                | Kept     | Done    | 592 to 360 lines, no behaviour change                                                                                                                                                                                                         | **Done 2026-11-28 (#156)**                                                                                                                                                                                                                                                                                                                                         |
| P1.26 Limitation retention (WP-E1.1)                               | Kept     | Done    | One limitation per article floor (D10)                                                                                                                                                                                                        | **Done 2026-11-28 (#157)**                                                                                                                                                                                                                                                                                                                                         |
| P1.27 Ledger v2 as JSON (WP-E1.2)                                  | Kept     | Done    | RFC 8785 ledger beside a text view (ADR 0012)                                                                                                                                                                                                 | **Done 2026-11-28 (#158)**                                                                                                                                                                                                                                                                                                                                         |
| P1.28 Baseline-fidelity check (WP-E1.5)                            | Kept     | Done    | Comparative numbers name their claim's baseline; points, not percent                                                                                                                                                                          | **Done 2026-11-28 (#158)**                                                                                                                                                                                                                                                                                                                                         |
| P1.29 Separate-source juxtaposition check (WP-E1.6)                | Kept     | Done    | Warning for numbers from different populations in one sentence                                                                                                                                                                                | **Done 2026-11-28 (#158).** False-positive rate moved to P2.6                                                                                                                                                                                                                                                                                                      |
| P1.30 Keep the reference block (WP-E2.1)                           | Kept     | Done    | `SplitDocument` keeps the list apart (D11)                                                                                                                                                                                                    | **Done 2026-11-29 (#159)**                                                                                                                                                                                                                                                                                                                                         |
| P1.31 Reference parser (WP-E2.2)                                   | Kept     | Done    | `refs`, `refs/bibtex`; markers to entry IDs                                                                                                                                                                                                   | **Done 2026-11-29 (#159).** Mutation 100%                                                                                                                                                                                                                                                                                                                          |
| P1.32 Resolvers (WP-E2.3)                                          | Kept     | Done    | crossref, arxiv, bibfile, openalex, semanticscholar, zotero behind `resolve.Lookup`                                                                                                                                                           | **Done 2026-11-29 (#159, #160).** Key never logged, tested                                                                                                                                                                                                                                                                                                         |
| P1.33 Reference gate (WP-E2.4)                                     | Kept     | Done    | A claim cites only a resolved entry its quote marks (D12, ADR 0013)                                                                                                                                                                           | **Done 2026-11-29 (#159)**                                                                                                                                                                                                                                                                                                                                         |
| P1.34 Support check (WP-E2.5)                                      | Kept     | Done    | `--check-citations`; the model proposes a quote, `claims.Verify` decides (ADR 0014)                                                                                                                                                           | **Done 2026-11-29 (#160)**                                                                                                                                                                                                                                                                                                                                         |
| P1.35 Bibliography output (WP-E2.6)                                | Kept     | Done    | Numbered and author-year styles                                                                                                                                                                                                               | **Done 2026-11-29 (#159, #160).** `references.bib` moved to P2.16                                                                                                                                                                                                                                                                                                  |
| P1.36 `draft check` CLI and exit codes (WP-E3.1)                   | Kept     | Done    | Subcommand with exits 0 to 3 (D2)                                                                                                                                                                                                             | **Done 2026-11-29 (#161).** `--record` in P1.20                                                                                                                                                                                                                                                                                                                    |
| P1.37 Finding types (WP-E3.2)                                      | Kept     | Done    | Thirteen codes, `REF-FABRICATED` needs a false identifier (ADR 0015)                                                                                                                                                                          | **Done 2026-11-29 (#161).** Mutation 100% on `check/` (172 mutants)                                                                                                                                                                                                                                                                                                |
| P1.38 Report formats (WP-E3.3)                                     | Kept     | Done    | Text, `--json` (`draft.check-report/v1`), `--sarif`                                                                                                                                                                                           | **Done 2026-11-29 (#161).** `--html` in P1.20                                                                                                                                                                                                                                                                                                                      |
| P1.39 Per-source ledgers under `--merge` (WP-E4.1)                 | Kept     | Done    | Up to 30 claims a source, 90 in all (ADR 0016)                                                                                                                                                                                                | **Done 2026-11-30 (#162)**                                                                                                                                                                                                                                                                                                                                         |
| P1.40 Comparison-sentence rule (WP-E4.2)                           | Kept     | Done    | A comparison must attribute a claim from each source it names                                                                                                                                                                                 | **Done 2026-11-30 (#162)**                                                                                                                                                                                                                                                                                                                                         |
| P1.41 Configurable skeletons (WP-E4.3)                             | Kept     | Done    | JSON skeletons, `--skeleton` (ADR 0016)                                                                                                                                                                                                       | **Done 2026-11-30 (#162).** `article` byte-identical                                                                                                                                                                                                                                                                                                               |
| P1.42 Discovery (WP-E4.4)                                          | Kept     | Done    | `--discover N` follows the seed's references, then works that cite it                                                                                                                                                                         | `TestDiscoveredSourceCitableOnlyWithVerifiedClaims`. **Partial (#162):** references only                                                                                                                                                                                                                                                                           |
| P1.43 URL, arXiv ID and DOI inputs (WP-E5.1)                       | Modified | Partial | `internal/fetch`, ADR 0017; a live fetch and a `--verify` test on a fetched set (modified: guard part moved to P0.9)                                                                                                                          | `0e2dd76`; `TestLiveFetchVerifies` added to `deep-quality`. Left: A green nightly run after the merge; a DOI from a publisher other than arXiv                                                                                                                                                                                                                     |
| P1.44 Data files as sources (WP-E5.2)                              | Modified | Done    | CSV, TSV, JSON as table claims; derivations recomputed (ADR 0018) (modified: Parquet cut)                                                                                                                                                     | **Done 2026-12-08 (#168, #169, v0.0.58).** Mutation 100% on `data/`                                                                                                                                                                                                                                                                                                |
| P1.45 HTML and EPUB readers (WP-E5.3)                              | Kept     | Done    | Standard-library tokenizer; EPUB spine (ADR 0019)                                                                                                                                                                                             | **Done 2026-12-04 (#168, v0.0.58).** `FuzzHTMLReader`                                                                                                                                                                                                                                                                                                              |
| P1.46 VLM reader and page numbers (WP-E5.4)                        | Kept     | Done    | `--reader olmocr` and `auto`; `Page` on records and findings (ADR 0020)                                                                                                                                                                       | **Done 2026-12-08 (#169, v0.0.58).** olmOCR 79.2%, `auto` 58.1%. Captions moved to P2.18                                                                                                                                                                                                                                                                           |
| P1.47 Reschedule a set                                             | Added    | Partial | `draft reschedule <set> --to YYYY-MM-DD`: renames the set, rewrites every date field the profile generates, rebuilds the final, re-verifies (replaces `move-draft.sh`, F54)                                                                   | `699847f`; `TestRescheduleRewritesEveryDateFieldAndVerifies`. F124 and F125 fixed 2026-12-29. Translations move too. Left: the maintainer retires `reschedule.sh`                                                                                                                                                                                                  |
| P1.48 Verify and attest a folder                                   | Added    | Done    | `draft --verify DIR` and `draft --attest DIR`: every set under the folder, one line each, a total, exit 1 on any failure (replaces `verify-drafts.sh` and `attest-draft.sh`, F54)                                                             | **Done 2026-12-29 (`699847f`):** `TestVerifyDirFailsWhenAnySetFails`, `TestAttestDirAttestsEverySet`                                                                                                                                                                                                                                                               |
| P1.49 Write retries revise the failed draft                        | Added    | Done    | A retry carries the failed draft and asks for the smallest edit that fixes the named rules; an overrun names how many words to cut                                                                                                            | `TestRetryPromptCarriesFailedDraft`; a recorded merged run passes within 2 retries                                                                                                                                                                                                                                                                                 |
| P1.50 Memory profiles (WP-E10.2)                                   | Added    | Partial | `--doctor` picks a profile by memory and pins its models by digest; warns before olmOCR under 16 GiB (added: split from P1.9) (now chosen by P1.55's measurement, not by naming models)                                                       | `7a46b40`; `TestOllamaProfileFallbackResolvesInstalledModel`; D19. Left: F136 fixed; a measured run of the 16 and 32 GB profiles, on a machine that has the memory                                                                                                                                                                                                 |
| P1.51 Sectioned writing with per-section budgets                   | Added    | Partial | Write from an outline one section per call, each with its own budget from the band, counted as it lands; a section over budget is revised alone; the article is still validated whole                                                         | `7a46b40`: the word band shrinks with a thin source. Left: `TestCorpusLiveMergedRetry` on qwen3.5:4b, the run that showed F90                                                                                                                                                                                                                                      |
| P1.52 The run log names the failing rules                          | Added    | Done    | One `validate` line per attempt: violations per rule family and words against the band, no article text                                                                                                                                       | `TestRunLogRecordsWhyValidationFailed`. Evidence: `e6cc4f2`, 2026-12-21                                                                                                                                                                                                                                                                                            |
| P1.53 Resumable runs with a journal                                | Added    | Done    | A per-run journal records each completed step (read, claims, outline, each section, each retry) keyed by source digests, model and prompt version; `--resume` continues from it and re-verifies everything it reuses                          | A run killed at every step boundary resumes to a set that passes `--verify`, without repeating a finished step                                                                                                                                                                                                                                                     |
| P1.54 Budgeted runs for travel                                     | Modified | Partial | `--budget 20m` stops at the next step boundary and leaves the journal; `draft queue` works through queued sources in slices; waits on battery below a floor or under thermal pressure; unloads the model when a slice ends                    | `7a46b40`; `cmd/draft/queue_loss_test.go`, `internal/filelock`. Left: F133 and F135 fixed; the lid-closed run with energy figures                                                                                                                                                                                                                                  |
| P1.55 Offline profile for 8 GB, measured                           | Added    | Done    | `make bench-offline`: time, recall, peak memory and energy for qwen3.5:4b and 2b, gemma3:4b, the KV cache at `q8_0`, `num_ctx` per call, schema on and off, local batch size, and Ollama's MLX engine if it loads in 8 GB                     | A dated table in `docs/` from one command; P1.50's defaults chosen from it                                                                                                                                                                                                                                                                                         |
| P1.56 A claim pool across engines and runs                         | Added    | Done    | Every verified claim a source has yielded, from any engine or run, is kept per source and re-verified, and each run starts from the pool and adds to it                                                                                       | A second run of a source with another engine reports the pooled and new claims, and the draft cites claims from both                                                                                                                                                                                                                                               |
| P1.57 Offline defaults from the measurements                       | Added    | Partial | `--offline` defaults to qwen3.5:4b with structured output on, from P1.55's table; `--doctor` warns when free memory is under 1.5 GB before a local run                                                                                        | `7a46b40`; recall 18 against a baseline of 16 on 2026-12-29. Left: 18 claims is still below the old default's 25                                                                                                                                                                                                                                                   |
| P1.58 Local runs inside a memory budget                            | Added    | Done    | `DRAFT_MEMORY_BUDGET` (off unless set): a guard samples the model's memory and swap growth every 2 s, stops the run and unloads the model on a breach, and refuses a model larger than the budget up front; a stopped run exits 1             | A run over budget stops within one sample and leaves no model loaded; `TestRunHeadlessCountsAStoppedRunAsAFailure`. Evidence: `67e8a57`, `8f71983`                                                                                                                                                                                                                 |
| P1.59 Local calls that survive their prompt                        | Added    | Done    | A section the model loops on is retried once, then recorded with no claims, without demoting the engine; an Ollama call gets the context its prompt and answer need, in steps of 2,048 up to 32,768, kept for the run                         | `TestALoopingSectionIsTriedAgainThenSkipped`, `TestAPromptLargerThanTheContextGetsALargerOne`; a whole-article retry seen completing live. Evidence: `32aef8c`, `8f71983`                                                                                                                                                                                          |
| P1.60 Local OpenAI-compatible servers                              | Added    | Done    | `--engine api:local` for llama.cpp, `mlx_lm.server` and oMLX; loopback only, so `--offline` accepts it                                                                                                                                        | The engine tests and `make bench-offline CELLS=llamacpp,mlxlm,omlx`. Evidence: `38f2bf1`                                                                                                                                                                                                                                                                           |
| P1.61 Articles shaped for Reader View                              | Added    | Done    | One H1, no references to page layout, and skeleton limits on title length, sentences per paragraph and words per heading                                                                                                                      | The `validate` rule tests. Evidence: `ce10688`                                                                                                                                                                                                                                                                                                                     |
| P1.62 Faults a small model writes are caught                       | Added    | Partial | Refuse working notes, prompt text and a subject told twice; warn on a figure moved to another subject; list every sentence no claim supports; then refuse a statement that no claim supports                                                  | `e3e94ef`; new rules for direction, polarity, repeats and planted text. Left: F129 to F131 fixed; reversals told in other words are mostly missed; a person's reading of the four papers                                                                                                                                                                           |
| P1.63 Every fuzz target runs on pull requests                      | Added    | Done    | ClusterFuzzLite builds every `Fuzz` function found in the code and runs it on each pull request; the nightly fuzz job has 40 minutes for its 15 targets                                                                                       | All 27 targets build and run in CI without a finding, and a planted failure is caught. Evidence: run 51933904643                                                                                                                                                                                                                                                   |
| P1.64 README on the portfolio template, with a demo                | Added    | Done    | The primary README follows `README-TEMPLATE.md` and shows a demo rendered from a committed script; the faults the recording showed are fixed                                                                                                  | `readme_template_test.go` passes, and the demo on cloudcdn.pro is the file `make demo` rendered. Evidence: `e01c99a`, `cmd/draft/readme_template_test.go`; `make demo` renders `.github/demo.gif` from `.github/demo.tape`; the faults it showed: `4041189`, `55e99ae`, `8ddba75`, `1904e1a`                                                                       |
| P1.65 Offline picks sentences and writes a digest                  | Added    | Partial | The model answers with sentence numbers and draft copies the sentences; `--offline` writes a digest unless another shape is named; draft ranks what the model may pick from                                                                   | `e3e94ef`; `pipeline/digest_headline_test.go`. Left: F144 fixed; the four digests read again                                                                                                                                                                                                                                                                       |
| P1.66 Compare more of a reference with its record                  | Added    | Partial | `REF-DETAILS` also reports added authors, another venue, volume or first page, and a DOI nobody issued on a real work; `REF-NOT-IN-JOURNAL` warns of an entry its journal lacks                                                               | 95% of wrong references reported on an unseen sample, with no more right ones reported than 0.0.61. Evidence: `f948465`, `7ec3a21`, `5549765`, `aff06e5`, `69031c8` released in 0.0.62; `refs/resolve/place.go`, `refs/resolve/added.go`, `refs/resolve/journal.go`; `9c1a4d7`, `6c6db4c`, `cae7496`, `2d0510f`, `b6ea8f5`, `1bd4791`, `b77641c` on `feat/v0.0.63` |
| P1.67 An optional OpenAlex key                                     | Added    | Partial | A user may give draft an OpenAlex key, so that a long bibliography does not use up the free daily allowance                                                                                                                                   | With a key set, it reaches OpenAlex and no provider, log or saved answer holds it; with none, nothing changes. Evidence: `9cee6fc`, `13893b2`; a real key is still to be tried                                                                                                                                                                                     |
| P1.68 Homebrew updates are validated under a free name             | Added    | Partial | A new version is validated before it is merged into the tap, and the cask has a name no homebrew/core formula has                                                                                                                             | An automatic update passes `validate` and is then merged, seen once on GitHub. Evidence so far: homebrew-tap #212                                                                                                                                                                                                                                                  |
| P1.69 The article gives the paper's main result                    | Added    | Done    | The figure a paper is about reaches the writer, and the page details its site needs survive a regeneration                                                                                                                                    | The tests of `claims/headline_test.go` pass, and an article written again from the same claims states the figure. Evidence: #215, 2.66k-word article of 2612.35541                                                                                                                                                                                                 |
| P1.70 The required checks pass on every machine                    | Added    | Partial | Tests that do not depend on the machine's free memory or on Unix file permissions; a nightly mutation limit that fits its work                                                                                                                | All 21 required checks green on #217, and one nightly `deep-quality` green; F146                                                                                                                                                                                                                                                                                   |

### P2: Differentiators Backed by Research (0.0.64 to 0.0.67, and when unblocked)

| Item                                                               | Mark  | State   | Change                                                                                                                                                                          | Done When                                                                                                                                                             |
| ------------------------------------------------------------------ | ----- | ------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| P2.1 Measure `draft check` on outside sets (WP-E3.4)               | Kept  | Done    | Native 80-case external results, reviewed pins, recorded baselines and 2,103 authored checks; shortfalls published                                                              | PR #206 merged; make the nightly context required once stable                                                                                                         |
| P2.2 GitHub Action with SARIF (WP-E12.3)                           | Kept  | Partial | Composite action running `draft check --sarif` on changed manuscripts, installing the signed release                                                                            | The Action's contract is a required check. Left: Findings seen inline on a test pull request                                                                          |
| P2.3 Local entailment check                                        | Kept  | Partial | Optional second gate (MiniCheck class) on whether a claim follows from its verified quote; warns, never adds a claim                                                            | `35f8484`, ADR 0029; `TestOverstatedClaimRaisesEntailmentWarning`. Left: Five patterns, not a model, scored on 20 pairs written with them; precision on P2.1's labels |
| P2.4 In-band C2PA for text and a trust list (WP-E11.1)             | Kept  | Partial | Opt-in manifest per C2PA 2.3 §9.2.4 and Appendix A.7, beside the sidecar; "self-signed" said plainly                                                                            | Trust list and self-signed reporting Done (#190); plain-text in-band embedding waits on C2PA text-carrier tooling                                                     |
| P2.5 MCP server (WP-E12.1)                                         | Kept  | Done    | `draft serve` on stdio, specification 2026-07-28, tools `check`, `verify`, `ledger`; HTTP loopback only                                                                         | A recorded client session or the conformance suite passes; non-loopback bind refused                                                                                  |
| P2.6 DraftBench (WP-E1.3, WP-E1.4)                                 | Kept  | Partial | Grounding harness and leaderboard (`draftbench grounding`) over the repository corpus (`D7`: no human annotators)                                                               | `0e2dd76`; `draftbench grounding`, labelled a regression test of the gate. Left: F139 fixed; three engines writing live and two baselines                             |
| P2.7 Gated refinement (WP-E8.1, WP-E8.2)                           | Kept  | Partial | RARR-shaped loop where only the gates accept an edit; measured with and without                                                                                                 | `35f8484`, ADR 0028; `refine/refine_test.go`, `pipeline/refine_step_test.go`. Left: F128 and F145 fixed; the comparison with and without                              |
| P2.8 Best Practices badge and SLSA 1.2 Source track (WP-H11, part) | Kept  | Partial | Passing badge; record the SLSA build level the release meets                                                                                                                    | SLSA Build L3, Source L2 and OpenSSF Best Practices evidence recorded in `docs/RELEASE_SECURITY.md` (`650e83a`); owner web-form registration remains                  |
| P2.9 Review views (WP-E9.1, WP-E9.2, WP-E9.3)                      | Kept  | Done    | `draft review --tui`, `--html` with a decisions file, roles in `--verify --require-reviews`                                                                                     | `TestReviewModelSignOffWritesAttestation`, `TestDecisionsFileAppliesAcceptsAndFlags`, `TestVerifyFailsWithoutRequiredRole`                                            |
| P2.10 `draft disclose --venue` (WP-E11.2)                          | Kept  | Done    | Disclosure text from provenance; profiles cite their policy URL and date                                                                                                        | `650e83a`; `extracted_by` in the manifest; five policies read on 2026-12-29. Left: Nothing; the policies are due again within 180 days, held by a test                |
| P2.11 Art. 50 report (WP-E11.3)                                    | Kept  | Done    | `draft --verify --report art50 DIR`: marking, oversight, reviewer, signature; no legal conclusions                                                                              | **Done 2026-12-29 (`650e83a`):** `TestArt50ReportFlagsUnmarkedArticle`, CSV and CSP-pinned HTML citing `OJ L, 2024/1689, 12.7.2024`                                   |
| P2.12 Agent skills and plugin (WP-E12.2)                           | Kept  | Partial | Portable `SKILL.md` set and a Claude Code plugin with the MCP server; the owner submits listings                                                                                | `650e83a`; five layouts checked in `docs-lint`. Left: The skills seen loading in the agents, recorded once                                                            |
| P2.13 Launch kit (WP-E12.5)                                        | Kept  | Done    | Drafts of a Show HN post, a DraftBench note and a blog post, for the owner to post                                                                                              | `650e83a`; three drafts in `docs/launch/`, corrected 2026-12-29. Left: Nothing in code; the owner posts them                                                          |
| P2.14 `draft check` on PaperOrchestra outputs (WP-E3.5)            | Kept  | Blocked | 10 PaperOrchestra papers and 10 human papers; aggregate rates only                                                                                                              | Aggregate table in `docs/COMPARISON.md`, or kept private under D4. Blocked on D4 and the Gemini key                                                                   |
| P2.15 Human side-by-side against PaperOrchestra (WP-E4.5)          | Cut   | Dropped | 5 domain readers, blind, 20 topics, per `bench/sxs/PROTOCOL.md`                                                                                                                 | Result published with its protocol, whatever it says. Blocked on D7, D4                                                                                               |
| P2.16 LaTeX renderer and venue templates (WP-E6.3)                 | Kept  | Blocked | Official venue styles, a fuzzed escaper, `references.bib`, `--pdf` without shell escape                                                                                         | Five venues compile; `--verify` accepts the output. Blocked on D1                                                                                                     |
| P2.17 Chart specs from numeric claims (WP-E7.1)                    | Kept  | Blocked | The model proposes a spec, never code; pure-Go deterministic SVG                                                                                                                | `TestSpecRejectsUnverifiedValue`, `TestSVGIsDeterministic`. Blocked on D1                                                                                             |
| P2.18 Keep source figures and captions (WP-E7.2)                   | Kept  | Blocked | Crops and `Kind:"caption"` claims; copy only under a detected licence                                                                                                           | `TestUnlicensedFigureIsLinkedNotCopied`. Blocked on D1                                                                                                                |
| P2.19 Concept diagrams as Mermaid (WP-E7.3)                        | Cut   | Dropped | Cut in plan 4 until figures exist                                                                                                                                               | Not built; revisit with D1                                                                                                                                            |
| P2.20 Showcase site and gallery (WP-E12.4)                         | Cut   | Dropped | Cut in plan 4 until DraftBench numbers exist                                                                                                                                    | Not built; P2.21 keeps the site current instead                                                                                                                       |
| P2.21 draftlib.com matches the release                             | Added | Partial | Refresh the documentation and examples pages from v0.0.58's output and readers; a script in draftlib.github.io fails when the site names an older draft than the latest release | draftlib.github.io `b30fbf4`, pushed to `feat/v0.0.4`. Left: Not merged: that branch is 6 commits ahead of and 3 behind `main`, which is at `61ea017`                 |

### Item Detail

#### P0.3. Disclosure Policy and CRA Status (WP-H8)

- **Problem:** F32. `SECURITY.md` now holds "Disclosure" (90-day embargo, an
  advisory per fix) and "EU Cyber Resilience Act" (#174), but nothing stops a
  paid edition launching without the manufacturer duties.
- **Change:** a paid-launch checklist: a support period of at least five years
  (Art. 13(8)), records kept 10 years, a single point of contact, Art. 14
  reporting through ENISA's Single Reporting Platform from the first sale, SBOM
  retention for the support period. It is a gate on any paid edition, not work
  on the free one.
- **Files:** `docs/PAID-LAUNCH.md` (new), `SECURITY.md` (link),
  `docs/RELEASE_SECURITY.md`.
- **Interface:** none (policy).

```text
docs/PAID-LAUNCH.md: "Support period", "Records", "Single point of contact", "Reporting (Art. 14)", "SBOM retention"
```

- **Test first:** a `docs-lint` check that fails when `docs/PAID-LAUNCH.md`
  lacks the five headings or the Art. 13 and 14 citations; fails today (no
  file).
- **Done when:** the check passes and `SECURITY.md` links the checklist.
- **Gate:** `docs-lint` (required).
- **Breaking:** none.
- **Rollback:** revert the file.
- **Effort:** S · **Depends on:** none · **Owner:** Sebastien Rousseau
- **State:** Done. `35e7bf7` (2026-12-25), held by
  `TestThePaidLaunchChecklistIsComplete` in the `test` jobs.

#### P0.4. Provider Output Cap and Failure Classes (WP-H4)

- **Problem:** F28, F43. The output cap and API/Ollama classes shipped in
  #174/#176; #202 added `--no-fallback` and exit 2 for a forced missing
  engine. Structured session failures still lost their class on nonzero
  exit, and ACP transport errors masqueraded as authentication responses.
- **Change:** PR #206 preserves structured session error codes and HTTP
  statuses and ACP's documented authentication code. Transport errors keep
  their original cause. Unknown text and unsupported codes stay unclassified;
  stderr wording is not a classification contract (ADR 0021).
- **Files:** `engine/class.go`, `engine/session.go`, `engine/acp.go`,
  `pipeline/enginechain.go`, `cmd/draft/main.go`, `cmd/draft/help.go`.
- **Interface:** one flag; `engine.Classify` gains inputs, not cases.

```go
func Classify(err error) Class // structured causes survive CLI/ACP transport
// CLI: --no-fallback   stop at the first engine's failure
```

- **Evidence:** a real Claude 2.1.346 signed-out stream, typed failure tables,
  nonzero-exit routing and ACP transport tests fail before the fix and pass
  after it. Earlier mutation counts are invalidated: the pinned tool
  passed `-cpu 1` as one Go argument and counted test-startup failures
  as kills. PR #206 removes that option and limits runtime CPUs through
  `GOMAXPROCS`. The valid full-engine campaign killed 249 mutants, with
  no survivors or timeouts (100% efficacy). Nineteen initializer and switch-case positions
  are not mapped by the tool to Go coverage: full-engine mutation coverage is 92.91%,
  not 100%; this item requires efficacy. The
  required Linux, macOS and Windows jobs all passed in run 49388356827
  on PR #206.
- **Done when:** the tests pass on 3 OSes and `gremlins unleash ./engine`
  reports 100% efficacy.
- **Gate:** the `test` jobs (required); P0.10's mutation check.
- **Breaking:** a forced `--engine` with a missing binary exits 2 instead of
  falling back (`!`, CHANGELOG).
- **Rollback:** revert; the text handling returns.
- **Effort:** M · **Depends on:** none · **Owner:** Sebastien Rousseau

#### P0.7. Release 0.0.59

- **Problem:** F40. Nine merged pull requests (#173 to #181) are unreleased,
  among them #175's Go 1.26 minimum (breaking) and #181's token hardening.
- **Change:** after P0.8 merges, the maintainer prepares
  `.github/release-highlights/v0.0.59.md` and the CHANGELOG section, then tags
  `v0.0.59`; `release.yml` writes and checks the notes.
- **Files:** `CHANGELOG.md`, `.github/release-highlights/v0.0.59.md`,
  `CITATION.cff`.
- **Interface:** none (release).

```console
gh release view v0.0.59 --json name,body   # name "draft 0.0.59"; What's Changed lists #173 to #181
```

- **Test first:** `scripts/release-notes.py`'s check on the draft notes fails if
  any of #173 to #181 is missing (after P0.8).
- **Done when:** the release is published, its title is `draft 0.0.59`, and its
  notes pass the check.
- **Gate:** `release.yml` notes step (blocks publishing).
- **Breaking:** yes: Go 1.26 minimum (#175), already marked `!`.
- **Rollback:** publish 0.0.60 with a fix; a published tag is not moved (v0.0.33
  shows why).
- **Effort:** S · **Depends on:** P0.8 · **Owner:** Sebastien Rousseau (tags are
  a maintainer decision)

#### P0.8. Release Notes Name Every Merged Pull Request

- **Problem:** F39. `MERGE = re.compile(r"^Merge pull request #(\d+) ")`
  (`scripts/release-notes.py:39`) and `git log --merges` (`:154`) see only merge
  commits, so every squash-merged pull request is missed: 47 of 56 releases
  lack at least one (checked 2026-12-10), v0.0.58's notes list #167 and #168
  but not #169 or #172, and 0.0.59's would list none.
- **Change:** read every commit subject in `prev..tag` (not `--merges`) and take
  the pull request number from either a merge subject or a trailing `(#N)`;
  de-duplicate; keep the order. Prepare corrected notes for v0.0.58 for the
  owner to apply with `gh release edit v0.0.58 --notes-file`.
- **Files:** `scripts/release-notes.py`, `scripts/test_release_notes.py`.
- **Interface:** none (script).

```python
PR_REF = re.compile(r"^Merge pull request #(\d+) |\(#(\d+)\)$")
```

- **Test first:** `test_squash_subjects_are_listed` feeds `["feat: x (#169)",
  "Merge pull request #168 from ..."]` and expects `[168, 169]`; gets `[168]`
  today.
- **Done when:** the test passes in `make docs-lint` and v0.0.58's live notes
  list #169 and #172.
- **Gate:** `docs-lint` (required; it runs `test_release_notes.py`).
- **Breaking:** none.
- **Rollback:** revert the script.
- **Effort:** S · **Depends on:** none · **Owner:** Sebastien Rousseau

#### P0.9. Resolver Downloads Behind the Fetch Guard (WP-E5.1, Part)

- **Problem:** F41. `Runner.fullText` (`pipeline/support.go:226`) accepts `http`
  and `https` and hands the URL to `resolve.Fetcher` (`refs/resolve/fetch.go`),
  a plain `http.Client`. The URL comes from an OpenAlex `pdf_url`
  (`refs/resolve/openalex.go:111`) or a Semantic Scholar record
  (`semanticscholar.go:110`), so third-party data can point draft at `http://`
  or a private, loopback or link-local address. Sources given on the command
  line already go through `internal/fetch`'s guard (ADR 0017).
- **Change:** give `resolve.Fetcher` the guarded transport from `internal/fetch`
  (HTTPS only, at most 5 redirects, address checked after DNS on every dial);
  refuse a non-HTTPS full-text URL before fetching.
- **Files:** `refs/resolve/fetch.go`, `internal/fetch/guard.go`,
  `pipeline/support.go`, `pipeline/discover.go`,
  `docs/adr/0017-source-fetcher.md` (amend).
- **Interface:** none (internal); a refused download leaves the citation
  `unchecked`, as a transport error does today.

```go
// refs/resolve/fetch.go
Client: &http.Client{Transport: fetch.GuardedTransport()}
```

- **Test first:** `TestFullTextRefusesHTTP` and
  `TestFullTextRefusesPrivateAddress` (a record whose `pdf_url` resolves to
  10.0.0.1, 127.0.0.1 or 169.254.169.254); both fetch today.
- **Done when:** both pass on 3 OSes and ADR 0017 names the resolver path.
- **Gate:** the `test` jobs, `govulncheck` (required).
- **Breaking:** none for public addresses; an `http://` full text is no longer
  read (CHANGELOG "Security").
- **Rollback:** revert the transport change.
- **Effort:** S · **Depends on:** none · **Owner:** Sebastien Rousseau

#### P0.10. Gates That Hold the Bars Are Required (WP-H2)

- **Problem:** F2, F44. Performance and complexity were required, but the
  performance bar had no demonstrated blocking proof; workflow auditing and
  mutation were optional on pull requests.
- **Change:** PR #206 mutation-tests changed gate lines. Test-only changes
  retest the owning package; unchanged nested parents are not selected.
  Empty campaigns, survivors, uncovered mutants and unresolved timeouts fail.
  A diff with no mutable operators retests the whole package. Zero-context
  Git hunks keep separate edits visible to the pinned tool.
  Timeouts are rerun with timeout coefficient 10, then at most once with 30
  if they remain unresolved. Each rerun must actually kill its mutants; a
  timeout never counts as a kill. The full nightly campaign uses the same
  report checks without reducing its package scope.
- **Files:** `.github/workflows/ci.yml`, `scripts/mutation-pr.py`,
  `Makefile`, branch protection, `DEVELOPMENT.md`, `AGENTS.md`.
- **Interface:** no product flags.
- **Evidence:** duplicate eager attribution on `e819f63` failed required
  `regression` in run 49388356540: package geometric means +44.40% time,
  +78.33% bytes and +271.41% allocations. The PR was blocked. `a669aaf`
  removes the probe. The proof stays in the one release PR, respecting the
  single-active-PR rule; no throwaway PR is merged.
- **Protection:** on 2026-12-14, strict required checks increased from 16
  to 18 by adding `workflow audit` and `mutation`, after both contexts
  passed. Every existing context and application binding was preserved.
- **Mutation proof:** all 18 contexts passed on `cad032a`. A controlled
  assertion deletion selected existing page arithmetic without changing its
  algorithm. The pinned tool initially skipped later edits in merged diff
  hunks; zero Git context and zero inter-hunk context fix that omission.
  Required `mutation` then failed in run 49416970848 on `524415c`, with
  exactly two survivors (`page.go:23` and `:25`) and no unrelated failures.
  The assertion and all probe comments are restored in the final tree.
  A permanent calibration rejects a lost assertion and then requires both
  probe mutants to die after restoration. See
  [the gate evidence](evidence/2026-12-14-gates.md).
- **Done when:** blocking proofs are recorded, probes are removed, and the
  final release PR passes the 18 required contexts.
- **Gate:** the contexts themselves.
- **Breaking:** none.
- **Rollback:** remove them from the required list.
- **Effort:** S · **Depends on:** D8 (made) · **Owner:** Sebastien Rousseau

#### P0.12. Tone and Documentation Drift (WP-H11, Part)

- **Problem:** F36. 74 em dashes in `README.md`, 61 in `CHANGELOG.md` and 2 in
  `AGENTS.md` (2026-12-09), against the tone rule; `AGENTS.md:28-29` and `:59`
  say mutation and `corpus-live` are "not in CI", but `deep-quality.yml` runs
  mutation and fuzzing nightly.
- **Change:** replace em dashes in `README.md`, `AGENTS.md` and new CHANGELOG
  sections (released sections stay as released); say that mutation and fuzzing
  run nightly in `deep-quality` and are not merge gates (until P0.10); a
  `docs-lint` step fails on U+2014 in `README.md`, `AGENTS.md`, `docs/` and the
  `[Unreleased]` section.
- **Files:** `README.md`, `AGENTS.md`, `CHANGELOG.md`, `DEVELOPMENT.md`,
  `scripts/check-dashes.py` (new), `Makefile`.
- **Interface:** none (documentation).

```console
python3 scripts/check-dashes.py README.md AGENTS.md   # exits 0, no U+2014
```

- **Test first:** the new step fails on today's `README.md` (74 matches).
- **Done when:** the step passes in `make docs-lint`.
- **Gate:** `docs-lint` (required).
- **Breaking:** none.
- **Rollback:** remove the step.
- **Effort:** S · **Depends on:** none · **Owner:** Sebastien Rousseau

#### P0.13. Verify Ignores Another Attempt's Ledger

- **Problem:** F53. After a successful run, `cleanupArtifacts`
  (`pipeline/ledger.go:230`) removes the run's ledger and the ledger it resumed
  from, but not the ledgers of earlier failed attempts on the same sources.
  `findLedger` (`cmd/draft/verify.go:97`) then finds no ledger with the recorded
  `ledger_sha256` and falls back to the first ledger `ownsLedger` names after
  the same sources, which is a leftover from another attempt, so a sound article
  is reported "Not verified". On 2026-12-09, 5 of 8 merged articles written with
  `--resume` failed this way; all 8 passed once six leftover ledgers were moved
  out of the day folder.
- **Change:** the manifest records the ledger's file name beside its digest;
  `findLedger` falls back only to a ledger with that exact name, so a modified
  ledger is still reported and another attempt's ledger is never compared; with
  no such ledger the report says the ledger was not kept, as it does when none
  exists. Manifests without the name keep today's behaviour.
- **Files:** `cmd/draft/verify.go`, `provenance/provenance.go`,
  `pipeline/ledger.go`.
- **Interface:** none; one manifest field added.

```json
"ledger_sha256": "28926f16...",
"ledger_name":   "2026-12-09-2308-15787v2-plus-2.cd39517b-verified-claim-ledger.json"
```

- **Test first:** `TestVerifyIgnoresFailedAttemptLedger`: a set whose own ledger
  was cleaned up, beside a ledger from a failed attempt on the same sources
  under another name, must verify; it reports a mismatch today. The existing
  modified-ledger case must still fail.
- **Done when:** both hold on 3 OSes.
- **Gate:** the `test` jobs (required).
- **Breaking:** none (additive field).
- **Rollback:** revert; until then the maintainer moves leftover ledgers aside
  before verifying.
- **Effort:** S · **Depends on:** none · **Owner:** Sebastien Rousseau

#### P0.14. A Missing Local Model Is a Named Failure

- **Problem:** F55. Every Ollama stage defaults to `gemma3:4b`
  (`config/config.go:46-48`). Where it is not pulled, Ollama answers 404 "model
  not found"; `Classify` (`engine/class.go:52`) maps 429, 401, 403 and 5xx but
  not 404, so the run ends `unclassified` after 0 ms with no hint, and
  `--doctor` says Ollama is ready. On 2026-12-09 one day folder collected 52
  such `failed-run-N.jsonl` logs from repeated runs.
- **Change:** an Ollama 404 whose body names a missing model becomes a new
  class, `MissingModel` (ADR 0021 amended): the engine is dropped for the run,
  like `Auth`, with the line `ollama pull <model>`, or `DRAFT_MODEL` to pick an
  installed one; `--doctor` lists the configured extract, write and edit models
  and marks each one not pulled (`/api/tags`).
- **Files:** `engine/class.go`, `engine/ollama.go`, `cmd/draft/doctor.go`,
  `docs/adr/0021-classify-engine-failures.md`.
- **Interface:** a failure class and a `--doctor` line.

```text
draft: ollama has no model gemma3:4b; run `ollama pull gemma3:4b` or set DRAFT_MODEL to an installed model
--doctor:  !! write model   gemma3:4b not pulled (installed: qwen3.5:4b)
```

- **Test first:** `TestClassifyOllamaModelNotFound` (a recorded 404 body gives
  `MissingModel`; `Unclassified` today) and `TestDoctorReportsMissingModel`
  against a fake `/api/tags`; both fail today.
- **Done when:** both pass and `gremlins unleash ./engine` stays at 100%.
- **Gate:** the `test` jobs (required).
- **Breaking:** none.
- **Rollback:** revert; the error returns to `Unclassified`.
- **Effort:** S · **Depends on:** none (fits with P0.4) · **Owner:** Sebastien
  Rousseau

#### P1.3. Complexity Burn-Down, Worst First (WP-H3)

- **Problem:** F27. 16 entries remain; the worst are `internal/tui/tui.go
  Model.trimTail` (Halstead 45.3), `pipeline/review.go applySurgicalEdits`
  (Halstead 37.2), `internal/atomicfile WriteSet` (cognitive 16, Halstead 32)
  and `claims/verify.go Verify` (cyclomatic 15).
- **Change:** one structural commit per entry, worst first, no behaviour change,
  the old and new code compared by fuzzing where it parses or rewrites text.
- **Files:** `internal/tui/tui.go`, `pipeline/review.go`,
  `internal/atomicfile/atomicfile.go`, `claims/verify.go`,
  `complexity-baseline.txt`.
- **Interface:** none (internal).

```text
complexity-baseline.txt: 16 entries -> 15 or fewer by 0.0.63; `claims` stays at 100% mutation
```

- **Test first:** structural, so the existing tests and a differential fuzz of
  old against new are the net; `make complexity-ratchet` fails if any entry
  grows.
- **Done when:** the baseline has at most 15 entries.
- **Gate:** `complexity` (required), `api surface` (required).
- **Breaking:** none.
- **Rollback:** revert a split commit.
- **Effort:** M · **Depends on:** none · **Owner:** Sebastien Rousseau

#### P1.6. Datamarking (WP-H10)

**Done on 2026-12-09** in #183 (`3cbf7c0`), recorded in ADR 0022
(`docs/adr/0022-datamark-the-extraction-source.md`). Live on claude
(Sonnet), recall was 18, 18, 18 after and 18, 18, 17 before, of a baseline
of 17, and 0 of 50 injections were obeyed either way. Measured once pull
request #184 counted cached tokens, the marks cost 47,657 input tokens
against 46,007 before (3.6% more).

- **Problem:** F34. The nonce fence in `prompt/untrusted.go` is the only
  injection layer on `main`. Work exists only uncommitted on
  `feat/datamark-extraction` in the maintainer's clone (`internal/datamark/`,
  `prompt/testdata/injection/`, `pipeline/injection_live_test.go`, observed
  2026-12-09); a worktree at `/private/tmp/draft/p16-before` suggests a
  before-and-after recall run is under way (Inferred).
- **Change:** Spotlighting's datamarking (Hines et al., 2024) inside
  `prompt.Untrusted` with a per-run marker; `claims.Verify` unmarks a quote
  before matching, so the verbatim gate is unchanged; a corpus of at least 50
  injection cases run in CI on recorded answers.
- **Files:** `prompt/untrusted.go`, `internal/datamark/` (new),
  `claims/claims.go`, `prompt/testdata/injection/` (new),
  `pipeline/hardening_test.go`.
- **Interface:** none public; `prompt.Version` bumps, so cache keys change.

```go
// The marker is per run, so a document cannot pre-place it.
func Datamark(text string, marker rune) string {
	return strings.Join(strings.Fields(text), string(marker))
}
```

- **Test first:** each corpus case run against today's prompts; a case that
  changes output is recorded failing before the fix; a quote with markers must
  still verify.
- **Done when:** the corpus passes in CI and `make corpus-live` recall is within
  noise of the run before the change (AGENTS rule 6).
- **Gate:** the `test` jobs (required); `make corpus-live` (manual, until P2.6).
- **Breaking:** prompts change (cache keys change; CHANGELOG).
- **Rollback:** revert; the fence remains.
- **Effort:** S · **Depends on:** none · **Owner:** Sebastien Rousseau

#### P1.7. Batched Extraction (WP-H7)

**Dropped on 2026-12-09.** Built with tests (k sections a call, each
labelled, every claim verified against its own section) and measured live
on claude (Sonnet), three runs at k = 4 against one section a call:
verified claims 16, 18, 16 against 19, 18, 19, wall time 6 s against
12 s, input tokens about 16,600 against 47,700. Wall time halved but
recall fell by 3 claims in two of three runs, outside the noise of the
unbatched runs, so the bar was not met and nothing was merged. The token
saving is the reason to try again, with a smaller k or a per-section claim
budget, as a new item. The work is kept outside the repository.

- **Problem:** F31. One section per extraction call; batching is claimed 3 to 4
  times faster on the dominant phase (`docs/SPEC-routing-and-resume.md`, gated
  on an experiment).
- **Change:** pack k sections a call, each in its own nonce fence with an ID, so
  claims are attributed and verified per section; A/B/C over k = 1, 3, 5 on
  `corpus-live`.
- **Files:** `pipeline/grounding.go`, `pipeline/extractrequest.go`,
  `prompt/untrusted.go`.
- **Interface:** one environment variable.

```console
DRAFT_EXTRACT_BATCH=3 draft paper.pdf
```

- **Test first:** `TestBatchedClaimsVerifyPerSection`: a quote spanning two
  packed sections is dropped; fails today (no batching).
- **Done when:** the test passes and the A/B/C result is in the CHANGELOG; the
  default stays 1 unless recall holds and wall time halves.
- **Gate:** the `test` jobs (required); `make corpus-live` (manual).
- **Breaking:** none (opt-in).
- **Rollback:** batch size 1.
- **Effort:** M · **Depends on:** P1.6 (same fence) · **Owner:** Sebastien
  Rousseau

#### P1.8. Article Model, HTML, DOCX and PDF Renderers (WP-E6.1, WP-E6.2, WP-E6.4)

**Done on 2026-12-09** in #185 (`e6a293f`), recorded in ADR 0024
(`docs/adr/0024-article-renditions.md`). As built, it differs from the
plan below in three ways. The model lives in `internal/render` and has its
own small Markdown parser rather than `internal/mdspan`. The Markdown is
never re-rendered: it stays byte for byte what the writer saved, and each
rendition is bound to the manifest by its own SHA-256. The PDF embeds subsets
of the DejaVu fonts instead of using the standard fonts, which refused five
of the six real articles of 2026-12-09; the maintainer approved the five font
files by name. A character DejaVu cannot draw (CJK, letters such as 𝔰) still
fails the PDF, named. `--html-inspector` was not built.

- **Problem:** F18. Output is Markdown only, so each new format would
  re-implement attribution.
- **Change:** parse the writer's Markdown into a model with `internal/mdspan`;
  compute attribution once; the article digest stays defined over the canonical
  Markdown; HTML where each sentence is a `<span data-claim>` with an optional
  inspector; DOCX written from Go with claim IDs as hidden bookmarks; PDF
  written from Go with the standard fonts and claim IDs as named destinations,
  refusing a character the standard encoding cannot show rather than dropping
  it (added 2026-12-09 at the maintainer's request; no new dependency). Typst
  is Cut.
- **Files:** `render/model.go`, `render/parse.go`, `render/md.go`,
  `render/html.go`, `render/docx/` (new), `render/pdf/` (new),
  `internal/c2pa/html.go` (new),
  `provenance/provenance.go`.
- **Interface:** one flag and a new package.

```go
type Article struct {
	Title, Dek string
	Sections   []Section
	Refs       []refs.Reference
	Meta       Frontmatter
}
// draft --format html|docx|pdf [--html-inspector] paper.pdf
```

- **Test first:** `TestMarkdownRoundTripIsByteIdentical` over the corpus
  outputs, then `TestHTMLSentenceSpansCarryClaimIDs` and
  `TestDocxBookmarksRoundTripThroughCheck` and `TestPDFDestinationsCarryClaimIDs`;
  the latter three fail today.
- **Done when:** the round trip holds for every corpus article and `--verify`
  accepts HTML, DOCX and PDF.
- **Gate:** the `test` jobs, `api surface` (required).
- **Breaking:** none; Markdown stays the default.
- **Rollback:** remove the formats.
- **Effort:** L · **Depends on:** none (D14 sets 0.0.61) · **Owner:** Sebastien
  Rousseau

#### P1.9. OS-Enforced Offline and RAM Profiles (WP-E10.1, WP-E10.2)

**Done on 2026-12-09** in #186 (`9d3d4b6`), recorded in ADR 0023
(`docs/adr/0023-enforce-offline.md`). As built, it differs from the plan
below. On Linux, Go starts each helper in a new user and network namespace
instead of bubblewrap, so no dependency is added. On Windows, `--offline`
is refused rather than run unenforced. Helpers get no network at all, not
loopback, since draft itself talks to Ollama. The memory profiles moved to
P1.50, to be built once the models are chosen. Checked with a real offline
run on macOS (a shim reader reached Ollama online and was blocked offline)
and the sandbox tests in an Ubuntu VM; CI green on three systems.

- **Problem:** F22, F23. Offline is a failover to Ollama, not a guarantee;
  `gemma3:4b` on 8 GB cannot write the floor; olmOCR is not for 8 GiB machines.
- **Change:** `--offline` runs providers and readers under `sandbox-exec`
  (macOS) or bubblewrap with `--unshare-net` (Linux), allowing only loopback to
  Ollama; resolvers and fetchers refuse to start; the manifest records `offline:
  true`; Windows documented as not enforced. `--doctor` picks a profile by
  memory (8, 16, 32 GB or more) pinning extract, write and entailment models by
  Ollama digest and warns before olmOCR on under 16 GiB.
- **Files:** `internal/sandbox/` (new), `config/profiles.go` (new),
  `config/config.go` (at 500 lines: split first), `cmd/draft/doctor.go`,
  `refs/resolve/fetch.go`, `internal/fetch/`, `docs/adr/` (next free number,
  0022 today).
- **Interface:** two flags.

```console
draft --offline paper.pdf          # DRAFT_OFFLINE=1; manifest "offline": true
draft --profile 16gb paper.pdf     # --doctor reports the chosen profile
```

- **Test first:** `TestOfflineBuildsNoHTTPClient` (a panicking transport),
  `TestSandboxedReaderCannotConnect` on Linux CI, `TestProfileForMemory` (7.5 GB
  gives `8gb`); all fail today.
- **Done when:** the tests pass, P1.14 is green, and the README states which
  platforms enforce it.
- **Gate:** the `test` jobs (required); `offline` (P1.14).
- **Breaking:** the default local model may change by profile (`!`; `--profile
  legacy` keeps the old one).
- **Rollback:** remove the flags; the failover remains.
- **Effort:** M · **Depends on:** none · **Owner:** Sebastien Rousseau

#### P1.10. Signer Interface (WP-E13.1)

**Dropped on 2026-12-09.** Checked before building: `c2pa` is under
`internal/`, which Go lets no other module import, and `go doc -all` on every
public package names no `c2pa` type, so no library caller builds a
`c2pa.Signer` and nothing breaks. `api surface` (gorelease) skips internal
packages, so its "done when" could never pass, and an interface with one
implementation is the abstraction for a future nobody asked for that
AGENTS.md section 12.2 rules out. A paid signer (KMS, HSM, a managed
certificate) needs a public extension point and a second implementation to
prove its shape; it is planned when one is asked for. The design below is
kept as the record of what was proposed.

- **Problem:** F26. `c2pa.Signer` is a struct (`internal/c2pa/c2pa.go:47`:
  `CertPath`, `KeyPath`, `Alg`), so a remote signer, the first paid hook, cannot
  plug in.
- **Change:** an interface with the `c2patool` shell-out as one implementation;
  a constructor with the old fields for one release.
- **Files:** `internal/c2pa/c2pa.go`, `pipeline/signing.go`.
- **Interface:**

```go
type Signer interface {
	Sign(ctx context.Context, manifest []byte, asset string) (credential []byte, err error)
	Identity() string // "self-signed", or the chain subject
}
```

- **Test first:** `TestRemoteSignerPlugsIn`: a fake signer's credential is
  accepted by `--verify`; fails today (a struct).
- **Done when:** the test passes and `api surface` shows only the intended
  change.
- **Gate:** `api surface`, the `test` jobs (required).
- **Breaking:** for library callers that build `c2pa.Signer{...}` if the type is
  reachable (`!`); `internal/` suggests it is not, which `api surface` confirms.
- **Rollback:** revert to the struct.
- **Effort:** S · **Depends on:** none · **Owner:** Sebastien Rousseau

#### P1.11. Batch Manifest (WP-E5.5)

- **Problem:** the publishing conventions (one article a day, archiving
  processed sources) live in `move-draft.sh` and manual steps. F54: batches of
  merged articles run through `draft-topic.sh` (every file in one
  `Sources/<topic>/` folder becomes one `--merge` job, folders starting with `_`
  and the archive skipped, at least two sources) and `draft-all-topics.sh`
  (every topic in turn, one log per topic, a failed topic recorded and the batch
  carrying on). On 2026-12-09 that batch drafted 8 topics, 5 of which needed a
  second, resumed write.
- **Change:** `draft run batch.conf` in the config reader's flat `key = value`
  format (D14), filling the next empty day folder and archiving each source
  after a successful run. A `topics` key turns each subfolder into one merged
  job with the folder's name as its log name; a failed job leaves its sources in
  place, writes its log and the reason, and the batch continues; the summary
  lists done and failed jobs and the exit status is 1 if any failed.
- **Files:** `cmd/draft/run.go` (new), `config/batch.go` (new).
- **Interface:**

```text
skeleton = article
schedule = one-per-day
archive  = Sources/Archives
job.1.source   = 2604.05018
job.2.sources  = notes.md, paper.pdf
job.2.merge    = true
topics   = Sources        # each subfolder is one merged job; _* and the archive are skipped
```

- **Test first:** `TestBatchArchivesOnlyOnSuccess`: a failing job leaves its
  source in place; `TestTopicFolderIsOneMergedJob`;
  `TestBatchContinuesAfterFailedJob`: the second of three jobs fails, the third
  still runs and the exit status is 1; all fail today.
- **Done when:** the tests pass, the README documents the manifest, and the
  maintainer retires `draft-topic.sh` and `draft-all-topics.sh`.
- **Gate:** the `test` jobs (required).
- **Breaking:** none.
- **Rollback:** remove the subcommand.
- **Effort:** S · **Depends on:** none · **Owner:** Sebastien Rousseau

#### P1.12. Fact-Check Mode (WP-E5.6)

- **Problem:** `draft --review`'s editor never sees the source text, and
  `--frontmatter` keeps stale curated fields (two manual fixes in the publishing
  session).
- **Change:** `draft factcheck <final>` re-extracts claims from the archived
  source, asks for edits (`old`, `new`, `category`, `source_support`), applies
  only edits whose `old` is unique, whose support phrases are in the normalised
  source and whose new numbers are in the source or a derive record; writes a
  change log into `provenance/`.
- **Files:** `cmd/draft/factcheck.go` (new), `pipeline/review.go`,
  `frontmatter/generate.go`.
- **Interface:**

```console
draft factcheck ~/Drop/Drafts/2026-12-01/final.md
```

- **Test first:** `TestFactcheckRejectsEditWithNumberNotInSource`; fails today.
- **Done when:** the test passes and the change log is covered by `--verify`.
- **Gate:** the `test` jobs (required).
- **Breaking:** none.
- **Rollback:** remove the subcommand.
- **Effort:** M · **Depends on:** P1.44 (derive records, done) · **Owner:**
  Sebastien Rousseau

#### P1.13. Frontmatter Profiles (WP-E6.5)

- **Problem:** the fixed Jekyll field set in `frontmatter/generate.go` suits one
  site. Plan 3's second reason, `GenerateWithOptions` at 159 lines, is gone (10
  lines since #179).
- **Change:** profiles `jekyll-report` (default), `hugo`, `astro`, `ghost`,
  `none`; curated fields kept; `--refresh-curated` regenerates title, subtitle,
  excerpt and descriptions after showing a diff.
- **Files:** `frontmatter/generate.go`, `frontmatter/profiles.go` (new).
- **Interface:**

```console
draft --frontmatter-profile hugo paper.pdf
draft --frontmatter final.md --refresh-curated
```

- **Test first:** `TestJekyllProfileIsByteIdentical` (passes today, must keep
  passing) and `TestHugoProfileFields` (fails today).
- **Done when:** both pass.
- **Gate:** the `test` jobs, `complexity` (required).
- **Breaking:** none for the default profile.
- **Rollback:** remove the profiles.
- **Effort:** S · **Depends on:** none · **Owner:** Sebastien Rousseau
- **State:** Done (2026-12-29). Lists at any indent, quoted and dotted keys, empty values
  and comments survive a rewrite in all four profiles; `none` refuses to delete
  existing fields (F137).

#### P1.14. Offline CI Job (WP-E10.4)

- **Problem:** nothing in CI proves the offline claim (F22).
- **Change:** a job runs the full pipeline and `draft check` in a container with
  `--network none`, with a cached small model and a pinned corpus.
- **Files:** `.github/workflows/ci.yml` (new `offline` job),
  `testdata/offline-corpus/`.
- **Interface:**

```yaml
offline:
  name: offline
  runs-on: ubuntu-latest
  container: { options: --network none }
```

- **Test first:** the job run first against a branch that deliberately opens a
  socket, which must fail.
- **Done when:** `offline` is green and required.
- **Gate:** `offline` (required, new).
- **Breaking:** none.
- **Rollback:** drop the job from the required list.
- **Effort:** S · **Depends on:** P1.9, P1.36 · **Owner:** Sebastien Rousseau

#### P1.15. Second Gate on by Default Offline (WP-E10.3)

- **Problem:** audit residual S-L1 ("no default entailment check") is
  documented, not closed.
- **Change:** when the profile's entailment model fits in memory, enable
  `--second-gate` by default offline; it stays fail-open for extraction (ADR
  0009); measure cost and precision on DraftBench.
- **Files:** `config/config.go`, `pipeline/secondgate.go`, `SECURITY.md`.
- **Interface:**

```console
draft --offline --no-second-gate paper.pdf
```

- **Test first:** `TestSecondGateDefaultsOnWhenProfileFits`; fails today.
- **Done when:** the test passes and the DraftBench delta is published.
- **Gate:** the `test` jobs (required).
- **Breaking:** offline runs get slower and may keep fewer claims (`!`).
- **Rollback:** `--no-second-gate`.
- **Effort:** S · **Depends on:** P1.9, P2.6 (blocked on D7) · **Owner:**
  Sebastien Rousseau

#### P1.16. ACP-First Backends (WP-H6)

- **Problem:** F30. One-shot CLIs are the default; Claude's `--bare` mode needs
  an API key, which breaks keyless one-shot `claude`; ACP agents do not get the
  failure classes (F43).
- **Change:** ACP adapters first in `auto`
  (`@agentclientprotocol/claude-agent-acp`, Gemini `--acp`), detected from the
  ACP Registry; one-shot `claude` with `--bare` only when `ANTHROPIC_API_KEY` is
  set; `internal/sessionpool` amortises start-up.
- **Files:** `engine/providers.go`, `engine/acp.go`, `engine/acpsession.go`,
  `README.md` "Providers".
- **Interface:**

```console
draft --engine auto paper.pdf   # picks an ACP adapter first
```

- **Test first:** `TestAutoTriesOneShotClaudeBeforeItsAdapter` with fake adapters on `PATH`;
  fails today.
- **Done when:** the test passes and `TestProvidersKeepTheirRestrictions` passes
  for every ACP adapter.
- **Gate:** the `test` jobs (required).
- **Breaking:** the auto-selected provider changes (`!`).
- **Rollback:** restore the old order.
- **Effort:** M · **Depends on:** P0.4 · **Owner:** Sebastien Rousseau
- **State:** Partial (2026-12-29). F126 and F127 are fixed: one-shot `claude`
  leads (D24), and a rate limit with no HTTP answer behind it is retried after
  the default wait. Left: `claude-acp` started without its tools and the
  user's settings, a canary file read it refuses, and only then the front of
  the order; registry detection.

#### P1.17. Article-Set Contract Test (WP-H9)

- **Problem:** F33. "Your edits win" and "unchanged input is a byte-identical
  no-op" are tested piecemeal.
- **Change:** one property test over randomised edits asserting round-trip
  idempotence and curated-field preservation, documented as the `frontmatter`
  package's contract.
- **Files:** `frontmatter/contract_test.go` (new), `frontmatter/README.md`.
- **Interface:**

```go
func FuzzArticleSetContract(f *testing.F) // edit, regenerate, assert edits kept and no-op identical
```

- **Test first:** the property test, seeded with the stale-curated-field case
  P1.12 describes, which it is expected to find.
- **Done when:** it passes and runs in the nightly fuzz job.
- **Gate:** the `test` jobs (required); `deep-quality` fuzz (nightly).
- **Breaking:** none.
- **Rollback:** remove the test.
- **Effort:** S · **Depends on:** none · **Owner:** Sebastien Rousseau

#### P1.18. Measured Costs and a Generated Performance Table (WP-E0.3)

- **Problem:** F5, F37, F50. `draft --stats` exists (#161), but run costs are
  one paper with two engines, the README Performance table is hand-measured, and
  the adaptive olmOCR limit is unmeasured on a long PDF.
- **Change:** `make perf-table` regenerates the Performance table (deterministic
  path, binary size, start time, peak RSS); "What a run costs" from `draft
  --stats` over three CC-BY corpus papers with `claude`, `codex` and `ollama
  gemma3:4b`, dated; one olmOCR `auto` run on a long PDF recording pages sent,
  fallbacks and wall time.
- **Files:** `scripts/perf-table.py` (new), `Makefile`, `README.md`,
  `.github/workflows/docs.yml`.
- **Interface:**

```console
make perf-table && git diff --exit-code README.md
```

- **Test first:** the drift check fails on today's hand-written table.
- **Done when:** the check runs in CI and the three runs are in the CHANGELOG
  with their dates.
- **Gate:** `docs-lint` (required).
- **Breaking:** none.
- **Rollback:** remove the target.
- **Effort:** S · **Depends on:** none · **Owner:** Sebastien Rousseau

#### P1.19. Reference Parsing to Target Accuracy (WP-E2.7)

- **Problem:** F13. The model fallback and title rules shipped (#160), but there
  is no golden corpus, no ISBN and no footnote-style URLs.
- **Change:** a golden corpus of 30 reference lists across IEEE, ACM, APA,
  Nature and NeurIPS styles; ISBN-10 and ISBN-13 with checksum; footnote URLs in
  policy documents.
- **Files:** `refs/fields.go`, `refs/testdata/golden/` (new).
- **Interface:**

```go
type Reference struct { /* ... */ ISBN string `json:",omitempty"` }
```

- **Test first:** `TestGoldenFieldAccuracy` at 0.95 on DOI, arXiv, year and
  title; fails today (no corpus).
- **Done when:** the test passes at 0.95 on all four fields.
- **Gate:** the `test` jobs (required); mutation on `refs`.
- **Breaking:** none (additive field).
- **Rollback:** disable the new rules.
- **Effort:** S · **Depends on:** none · **Owner:** Sebastien Rousseau
- **State:** Partial (2026-12-29). The year after an ISBN is read again (F138). Left: a
  corpus of reference lists from real papers, kept apart from the lists the
  parser was shaped on.

#### P1.20. Draft Check Remainders (WP-E3.1, WP-E3.2, WP-E3.3)

- **Problem:** F52. `draft check` lacks `--record` (a
  `draft.verification-record/v1` extension), `--html`, and the
  pdftotext-against-Docling comparison that finds hidden text for `INJECTION`.
- **Change:** add `--record out.json`; compare the two readers' text and raise
  `INJECTION` on text one sees and the other does not; `--html` reuses P2.9's
  HTML review page.
- **Files:** `cmd/draft/check.go`, `check/record.go` (new),
  `check/detect_injection.go`, `check/report_html.go` (new).
- **Interface:**

```console
draft check paper.pdf --record out.json
draft check paper.pdf --html > report.html
```

- **Test first:** `TestCheckWritesRecord`; a white-on-white fixture that
  pdftotext reads and Docling drops must raise `INJECTION`; both fail today.
- **Done when:** both pass and the README flag drift test covers the flags.
- **Gate:** the `test` jobs, `docs-lint` (required).
- **Breaking:** none.
- **Rollback:** remove the flags.
- **Effort:** M · **Depends on:** P2.9 for `--html` · **Owner:** Sebastien
  Rousseau
- **State:** Done (2026-12-29). Each page is drawn and compared with the words the file
  holds (F132). Five ways of hiding text are found in a compressed PDF; on 21
  real papers (about 150,000 words) no run of three words was called hidden,
  at about 0.8 s a paper. Text a picture covers is not found.

#### P1.42. Discovery Through "Cited By" (WP-E4.4)

- **Problem:** F46. `--discover N` follows the seed's resolved references only.
- **Change:** add "cited by" through OpenAlex, ranked with the existing
  co-citation and claim-overlap order; a candidate is citable only once it has
  verified claims.
- **Files:** `pipeline/discover.go`, `refs/resolve/openalex.go`.
- **Interface:** none new (`--discover N`).

```console
draft --discover 5 --resolve-refs paper.pdf
```

- **Test first:** `TestDiscoverFollowsCitedBy` against a fake OpenAlex; fails
  today.
- **Done when:** the test passes and
  `TestDiscoveredSourceCitableOnlyWithVerifiedClaims` still passes.
- **Gate:** the `test` jobs (required).
- **Breaking:** discovered sets may change (opt-in flag).
- **Rollback:** drop the cited-by lookup.
- **Effort:** S · **Depends on:** P0.9 · **Owner:** Sebastien Rousseau
- **State:** Done. `d25b59c` (2026-12-25), when the seed's own references
  leave places unfilled: `TestDiscoverFollowsCitedBy`. Only an arXiv ID or DOI
  printed on the first page is sent, never the seed's title. The OpenAlex
  requests were checked live; no paper has been run through it yet.

#### P1.43. URL, arXiv ID and DOI Inputs (WP-E5.1)

- **Problem:** F47. `internal/fetch` and ADR 0017 shipped in v0.0.58, but no
  live fetch from arXiv or OpenAlex and no `--verify` on a fetched set are
  recorded.
- **Change:** a networked test on a schedule fetches one arXiv ID and one
  open-access DOI, writes the set and runs `--verify` on it.
- **Files:** `internal/fetch/live_test.go` (new),
  `.github/workflows/deep-quality.yml`.
- **Interface:** none new.

```console
draft 2604.05018 && draft --verify ~/Drop/Drafts/<day>/*-final.md
```

- **Test first:** `TestLiveFetchVerifies` (build tag `live`), red until the
  fetched set verifies from its recorded digest.
- **Done when:** the nightly job runs it green.
- **Gate:** `deep-quality` (nightly).
- **Breaking:** none.
- **Rollback:** remove the test.
- **Effort:** S · **Depends on:** none · **Owner:** Sebastien Rousseau
- **State:** Partial (2026-12-29). Left: the job runs nightly once #217
  merges; one DOI from another publisher.

#### P1.47. Reschedule a Set

- **Problem:** F54. draft writes a set into the day folder of the run and cannot
  move it to its publication day. `move-draft.sh` does it: it renames the body,
  frontmatter, final and provenance files to the new date, rewrites six date
  fields (`date`, `last_reviewed`, `site_last_updated`, `item_pub_date`,
  `last_build_date`, `pub_date`, generated at
  `frontmatter/generate.go:129-238`), rebuilds the final with `--frontmatter`
  and re-verifies. On 2026-12-09 it moved 18 sets; an earlier version missed the
  three RSS fields on 10 of them.
- **Change:** `draft reschedule <set> --to YYYY-MM-DD`, where the set is its day
  folder or final file: refuses a day that already holds an article; moves
  within the folder the set is in; rewrites every date field the frontmatter
  profile generates (Jekyll first, the others with P1.13); rebuilds the final;
  runs `--verify` and moves nothing if it would fail. Provenance timestamps stay
  as written, since they record when the set was made.
- **Files:** `cmd/draft/reschedule.go` (new), `frontmatter/dates.go` (new),
  `cmd/draft/help.go`, `README.md`.
- **Interface:** one subcommand.

```console
draft reschedule ~/Drop/Drafts/Review/2026-12-24 --to 2026-12-29
```

- **Test first:** `TestRescheduleRewritesEveryDateField` (all six, the RSS ones
  in RFC 1123 form), `TestRescheduleRefusesOccupiedDay`,
  `TestRescheduledSetVerifies`; all fail today (no subcommand).
- **Done when:** the tests pass and the maintainer retires `move-draft.sh`.
- **Gate:** the `test` jobs, `docs-lint` (required).
- **Breaking:** none.
- **Rollback:** remove the subcommand.
- **Effort:** S · **Depends on:** none (P1.13 for profiles other than Jekyll) ·
  **Owner:** Sebastien Rousseau
- **State:** Partial (2026-12-29). F124 and F125 are fixed: only the files
  of the set and its translations move, a day that still holds others stays,
  and nothing is removed until the new day is in place
  (`cmd/draft/reschedule_move_test.go`). A copy of the article published on
  2026-12-27, with its four translations, was moved and verified. Left: the
  maintainer retires `reschedule.sh`.

#### P1.48. Verify and Attest a Folder

- **Problem:** F54. `--verify` and `--attest` take one set (`loadSet`,
  `cmd/draft/verify.go:66`; `attest`, `cmd/draft/attest.go:60`).
  `verify-drafts.sh` loops over day folders and prints PASS or FAIL with
  grounded sentences, review sign-off and a total; `attest-draft.sh` attests
  every set of the given days as one reviewer, then verifies each.
- **Change:** `draft --verify DIR` walks DIR for sets and prints one line per
  set (PASS or FAIL, grounded sentences, reviewer), then a total, exiting 1 if
  any set fails; `-v` prints each full report and `--json` one record per set.
  `draft --attest DIR... --reviewed-by NAME` attests and verifies each set.
  P2.11's report reuses the walk.
- **Files:** `cmd/draft/verify.go`, `cmd/draft/attest.go`, `cmd/draft/walk.go`
  (new), `README.md`.
- **Interface:** a folder accepted where a set is today.

```console
draft --verify ~/Drop/Drafts/Review            # 17 passed, 0 failed
draft --attest ~/Drop/Drafts/Published/2026-12-03 --reviewed-by "Sebastien Rousseau"
```

- **Test first:** `TestVerifyDirFailsWhenAnySetFails`, `TestVerifyDirSummary`,
  `TestAttestDirAttestsEverySet`; all fail today (a folder is not a set).
- **Done when:** the tests pass and the maintainer retires `verify-drafts.sh`
  and `attest-draft.sh`.
- **Gate:** the `test` jobs, `docs-lint` (required).
- **Breaking:** none.
- **Rollback:** refuse folders again.
- **Effort:** S · **Depends on:** P0.13 (so a folder of resumed sets verifies) ·
  **Owner:** Sebastien Rousseau

#### P1.49. Write Retries Revise the Failed Draft

- **Status:** implemented in #203 and PR #206. #203 carries the failed draft
  and word-count corrections. PR #206 names the self-written citation's
  sentence and only offers markers from its attributed verified claims;
  an unattributed sentence receives no guessed marker.
- **Live evidence:** the original 2026-12-09 PQC ledger was unavailable.
  The replacement authored two-source fixture passed through the real
  Codex no-tools session at 2,368 words, 40 verified claims and zero retries
  used of the default two. It needed no repair and does not estimate a
  success rate. Unit tests separately force citation and length failures.
  See [the recording](evidence/2026-12-14-merged-retry.md).
- **Problem:** F56. Before #203, `rewrite` appended rule errors to the
  original prompt and asked for small changes without including the failed
  draft. A stateless engine therefore wrote a new article on each retry.
  On 2026-12-09, 5 of 8 merged topics
  failed after the default 2 retries: overruns of 6 to 557 words against 3,000
  (one retry went from 3,021 to 3,403 words), and one topic wrote the same
  self-made citation on every attempt. The prompt already aims at 90% of the cap
  (`promptBudget`, `:248`), so aiming lower alone would not fix it.
- **Change:** a retry carries the failed draft, fenced as model output, and asks
  for the smallest edit that clears the named rules; a length error states the
  count and the number of words to cut; a self-written citation names the
  sentence and the marker its claim carries. The retry's result is checked by
  the same rules, so nothing is accepted on the model's word.
- **Files:** `pipeline/composing.go`, `prompt/` (retry template), `validate/`
  (error detail).
- **Interface:** none; `prompt.Version` bumps, so cache keys change.

```text
## YOUR PREVIOUS DRAFT FAILED THESE RULES
- article is 3337 words; maximum is 3000: cut at least 337 words
- sentence 41 writes "(Hupel et al., 2023)": use the marker its claim carries
<previous draft, fenced>
```

- **Regression tests:** failed-draft, word-count and citation correction
  tests pass. A real merged run using the reproducible replacement fixture
  passes within the default two retries and word cap. The original PQC
  ledger is not represented as having been replayed.
- **Done when:** the tests pass and the recorded run passes at the default cap.
- **Gate:** the `test` jobs (required); `make corpus-live` (manual).
- **Breaking:** none (prompts change; CHANGELOG).
- **Rollback:** revert to rewriting from the prompt.
- **Effort:** S · **Depends on:** none · **Owner:** Sebastien Rousseau

#### P1.50. Memory Profiles (WP-E10.2)

- **Problem:** F23. `gemma3:4b` on 8 GB cannot write the floor, olmOCR is
  not for 8 GiB machines, and nothing picks models by the memory there is.
  Split from P1.9 on 2026-12-09.
- **Change:** `--doctor` picks a profile by memory (8, 16, 32 GB or more)
  that pins the extract, write and entailment models by Ollama digest, and
  warns before olmOCR on under 16 GiB.
- **Files:** `config/profiles.go` (new), `cmd/draft/doctor.go`, `README.md`.
- **Interface:** one flag.

```console
draft --profile 16gb paper.pdf     # --doctor reports the chosen profile
```

- **Test first:** `TestProfileForMemory` (7.5 GB gives `8gb`); fails today.
- **Done when:** the test passes and each profile's models are recorded with
  the measured run that chose them.
- **Gate:** the `test` jobs (required).
- **Breaking:** the default local model may change by profile (`!`;
  `--profile legacy` keeps the old one).
- **Rollback:** remove the flag.
- **Effort:** S · **Depends on:** P1.55 (the measured table that names the
  models; changed from "the maintainer naming the models" on 2026-12-21) ·
  **Owner:** Sebastien Rousseau
- **State:** Partial (2026-12-29). `16gb` names qwen3.5:9b and `32gb` qwen3.5:27b, which
  exist, and the model that answered is recorded (F136). Left: a measured run
  of each, which needs a machine with that memory; until then the profiles say
  they are not measured.

#### P2.1. Measure Draft Check on Outside Sets (WP-E3.4)

- **Status:** Done in merged PR #206. Reviewed source pins,
  gold-free product predictions, task-specific scoring, bounded caches and a
  fixed two-percentage-point comparison are implemented. The authored corpus
  runs 2,103 cases; external source populations and exclusions are documented.
- **Measurements:** the complete 80-case external run is recorded. Fabrication
  recall is 0/4 with precision undefined; reference-error recall is 8/40.
  The deterministic support baseline has precision 0.50 and recall 1.00.
  A separate real eight-case Codex support sample scored four true positives
  and four true negatives. These small samples are not general accuracy claims.
  See [results and protocol](evidence/2026-12-15-draftbench.md).
- **Handover:** review and merge PR #206 after its acceptance checks pass.
  Baselines never update automatically; the nightly context becomes required
  once live-service behaviour is stable.
- **Problem:** F51. A verifier that flags real papers as fabricated is worse
  than none. Before this work only `TestFabricationMetricsOnTinySet` existed.
  Plan 3 waited on D7;
  plan 4 proposed published sets (D15).
- **Change:** `bench/check` reduces each outside set to one row type; reports
  precision and recall per finding code and per set with confidence intervals;
  stores URLs and digests only. Targets from plan 3: `REF-FABRICATED` precision
  0.99 or better, recall 0.95 or better, or the shortfall published as it is.
- **Files:** `bench/check/dataset.go` (new), `cmd/draftbench/check.go` (new),
  `.github/workflows/draftbench.yml` (new), `docs/draftbench.md`.
- **Interface:** the canonical [case definition][case-definition]
  names the task and its applicable gold. External inputs are HTTPS selectors
  plus whole-resource digests; authored synthetic cases may contain text.

- **Test:** the authored four-positive, four-negative fixture passes through
  the loader with one error each way: precision 0.75 and recall 0.75. These
  labels validate arithmetic, not accuracy on real references.
- **Done when:** the nightly job publishes numbers per set and a 2-point drop
  fails it.
- **Gate:** `draftbench` (nightly, required once stable).
- **Breaking:** none.
- **Rollback:** withdraw a result with a dated note.
- **Effort:** M · **Depends on:** D15 · **Owner:** Sebastien Rousseau

The execution steps for this item stay in this canonical plan:

| Step | Action                                                 | Done-condition                                                                                                                           | Verification                                                                    |
| ---- | ------------------------------------------------------ | ---------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------- |
| 1    | Pin reviewed external sources and their label mappings | Every enabled input has an immutable URL, digest and licence evidence; excluded inputs have an exact reason                              | Source catalogue validation and fetch digest tests                              |
| 2    | Extend case loading and score all three tasks          | Explicit task gold, per-source confusion counts, support strata and confidence intervals; missing predictions cannot change denominators | Red/green loader and scoring tests, native fuzzing                              |
| 3    | Run actual native checker and support decisions        | Predictions come from product rules and independent inputs, not gold; unavailable services are reported explicitly                       | End-to-end tests with fixed source services and reversed gold                   |
| 4    | Add a bounded CLI and input cache                      | One command prepares, evaluates and compares pinned cases; digest mismatch, malformed input and missing baseline fail                    | CLI integration, resource-limit and cache tests                                 |
| 5    | Measure and record results                             | External per-set results and authored regression results state their scope, source hashes and backend; shortfalls are published          | Actual checker runs, real Codex support sample, exported reports                |
| 6    | Enforce nightly regression checking                    | A two-percentage-point drop fails; source changes and missing cases cannot silently pass; reports are uploaded by CI                     | Deliberate regression rejection, workflow audit and a manual workflow run       |
| 7    | Complete review evidence                               | Exact 100% statement coverage, performance and required CI checks pass; plan and PR describe the final implementation                    | Repository gates, full mutation and live corpus, signed commits and PR readback |

#### P2.2. GitHub Action With SARIF (WP-E12.3)

- **Problem:** F25. Integrity checks belong in pull requests, and every
  commercial checker has an entry point.
- **Change:** a composite action that installs the signed release (verified with
  cosign and `gh attestation verify`), runs `draft check --sarif` on changed
  `.tex`, `.md` and `.pdf` files and uploads the SARIF; `REF-*` findings need no
  model; `CITE-*` need a self-hosted runner with Ollama or a key secret.
- **Files:** `action.yml` (new), `docs/action.md` (new).
- **Interface:**

```yaml
- uses: sebastienrousseau/draft@v0.0.64
  with: { fail-on: fabricated }
```

- **Test first:** a workflow in this repository runs the action on a fixture
  with one fabricated reference and expects failure; fails today (no action).
- **Done when:** the fixture workflow is green and findings show inline on a
  test pull request.
- **Gate:** the fixture workflow (required once stable).
- **Breaking:** none.
- **Rollback:** delete the action tag.
- **Effort:** S · **Depends on:** P1.38 (done) · **Owner:** Sebastien Rousseau
- **State:** Partial (2026-12-29). Left: the Action seen to show findings
  inline on a test pull request.

#### P2.3. Local Entailment Check

- **Problem:** the verbatim gate proves a quote exists, not that the claim
  follows from it; LLM judges sit near 80% F1 (AttributionBench).
- **Change:** an optional second gate using a small checker (MiniCheck class) on
  whether a claim follows from its already-verified quote; it warns and never
  adds a claim; never in an accept decision (I2).
- **Files:** `pipeline/secondgate.go`, `engine/ollama.go`, `docs/adr/` (next
  free number).
- **Interface:**

```console
draft --entailment local paper.pdf
```

- **Test first:** an overstated-claim fixture (a hedged quote stated as fact)
  raises the warning; fails today.
- **Done when:** precision 0.95 or better on P2.1's support labels or
  DraftBench; otherwise recorded as tried and dropped.
- **Gate:** the `test` jobs (required).
- **Breaking:** none (opt-in).
- **Rollback:** remove the flag.
- **Effort:** M · **Depends on:** P2.1 · **Owner:** Sebastien Rousseau
- **State:** Partial (2026-12-29). Left: the check is five patterns and warns
  only, as ADR 0029 says; its 1.00 is from 20 pairs written with them. Score
  it on P2.1's labels, or record it as tried.

#### P2.4. In-Band C2PA for Text and a Trust List (WP-E11.1)

- **Problem:** F24. C2PA is a detached sidecar only; no trust list.
- **Change:** opt-in in-band manifest per C2PA 2.3 (§9.2.4, Appendix A.7); check
  the chain against a configurable trust list and say "self-signed" plainly; the
  sidecar stays the default.
- **Files:** `internal/c2pa/inband.go` (new), `internal/c2pa/trust.go` (new),
  `cmd/draft/verify.go`.
- **Interface:**

```console
draft --c2pa-inband paper.pdf
draft --verify final.md --trust-list trust.pem
```

- **Test first:** `TestSelfSignedIsReportedAsSelfSigned`, `TestInbandRoundTrip`;
  fail today.
- **Done when:** both pass with `c2patool` in the `test` matrix.
- **Gate:** the `test` jobs (required; live C2PA step).
- **Breaking:** none.
- **Rollback:** remove the flags.
- **Effort:** M · **Depends on:** none (P1.10 dropped) · **Owner:** Sebastien Rousseau
- **Status (2026-12-10):** Partial. The trust list is built: `--trust-list`,
  and the SIGNATURE line names the root and says when it is self-signed
  (PR #190, `TestSelfSignedIsReportedAsSelfSigned` live against `c2patool`
  0.27.23 and 0.29.0). The in-band manifest is **Blocked**: `c2patool` 0.27.23
  (the latest GitHub release, 2026-11-10) and 0.29.0 (Homebrew) both refuse to
  embed into `.txt` and `.md` ("type is unsupported", Verified 2026-12-10),
  and the reference library's plain-text handler (`c2pa-rs` #2494,
  2026-09-10) is behind the `unstable_plain_text` build feature, which no
  `c2patool` release ships (Read 2026-12-10). Unblocks when a `c2patool`
  release embeds text; `TestInbandRoundTrip` then fails as planned. The owner
  chose to wait rather than build `c2patool` from source or write the
  embedding unchecked (2026-12-10).

#### P2.5. MCP Server (WP-E12.1)

- **Problem:** F25. Agents cannot call draft's checks.
- **Change:** `draft serve` on stdio, specification 2026-07-28, stateless; tools
  `check`, `verify`, `ledger` (plan 3 also listed `extract_claims`,
  `verify_quote`, `resolve_reference`: added only if a client asks); streamable
  HTTP on loopback only; no tool writes outside `--out`; tool text marked as
  data.
- **Files:** `serve/` (new), `cmd/draft/serve.go` (new), `docs/adr/` (next free
  number).
- **Interface:**

```console
draft serve                      # stdio
draft serve --http 127.0.0.1:7777
```

- **Test first:** `TestServeRefusesNonLoopbackBind`,
  `TestNoToolWritesOutsideOut`; fail today.
- **Done when:** both pass and a recorded client session (or the conformance
  suite, if one exists for 2026-07-28) passes.
- **Gate:** the `test` jobs (required).
- **Breaking:** none.
- **Rollback:** remove the subcommand.
- **Effort:** M · **Depends on:** P1.36 (done) · **Owner:** Sebastien Rousseau
- **Status (2026-12-10):** Done. #189 merged as `242a4c3`: `internal/mcp`
  (standard library, MCP 2026-07-28 and 2025-11-25, stdio and loopback HTTP),
  ADR 0025, `TestServeRefusesNonLoopbackBind` and `TestNoToolWritesUnderTheRoot`
  (the path rule is `--root`, as there is no `--out` for a read-only server).
  Not tried with a real agent; no 2026-07-28 conformance suite was found.

#### P2.6. DraftBench (WP-E1.3, WP-E1.4)

- **Problem:** F3, F7, F8, F48. No public, reproducible faithfulness evidence;
  recall rests on manual `corpus-live`.
- **Change:** a dataset of URL, sha256 and annotations only (120 sources in five
  slices, starting with a 40-source slice under D7 B), two annotators and an
  adjudicator, kappa reported; `cmd/draftbench run` scoring claim precision
  (0.98 or better) and recall (0.80), unsupported-sentence rate (0.02 or less),
  quote validity (1.00), hedge preservation and limitation retention (0.95),
  baseline fidelity (0.95), citation fabrication (0); baselines a single prompt
  and PaperOrchestra's single-agent prompt; nightly on Ollama. It also settles
  D9 and the juxtaposition false-positive rate.
- **Files:** `bench/dataset/` (new), `bench/metrics.go`, `bench/run.go`,
  `bench/leaderboard.go`, `cmd/draftbench/` (new),
  `.github/workflows/draftbench.yml` (new), `docs/draftbench.md`.
- **Interface:**

```console
draftbench run --engine ollama:gemma3:4b --slice all --out results/<date>/
```

- **Test first:** `TestGoldSchemaValidates`, `TestPrecisionRecallOnGoldenPair`
  (precision 0.5, recall 0.25 by hand); fail today.
- **Done when:** one command reproduces every published number for 3 engines and
  both baselines.
- **Gate:** `draftbench` nightly, required once stable.
- **Breaking:** none.
- **Rollback:** remove the workflow; results stay as dated files.
- **Effort:** L · **Depends on:** D7, D3 · **Owner:** Sebastien Rousseau
- **State:** Partial (2026-12-29). The grounding table is labelled a gate regression test,
  the constant columns are gone, hand-computed values pin the rest, and the
  launch drafts no longer quote it (F139). Left: three engines writing live,
  and both baselines.

#### P2.7. Gated Refinement (WP-E8.1, WP-E8.2)

- **Problem:** F20. No iterative improvement under gates; PaperOrchestra's loop
  maximises a reviewer score and is told never to state a limitation.
- **Change:** up to 4 rounds of critique (issues, never scores) and
  find-and-replace edits; a round is rejected if any gate fails or attribution,
  limitation retention or hedging gets worse; a `com.draftlib.refine` assertion
  records each round. WP-E8.2 measures it on DraftBench before D6 can make it
  default.
- **Files:** `refine/loop.go`, `refine/accept.go` (new), `pipeline/review.go`,
  `provenance/provenance.go`, `docs/adr/` (next free number).
- **Interface:**

```console
draft --refine 2 paper.pdf
```

- **Test first:** a fake critic's edit that drops a limitation is rejected, one
  that upgrades a hedge is rejected, one that improves wording is accepted;
  `TestNoCodePathReadsAScore` walks the AST; all fail today.
- **Done when:** the four tests pass and mutation is 100% on `refine/`;
  WP-E8.2's comparison published once P2.6 exists.
- **Gate:** the `test` jobs (required); mutation.
- **Breaking:** none (opt-in, D6).
- **Rollback:** remove the flag.
- **Effort:** M · **Depends on:** P1.41 (done); P2.6 for WP-E8.2 · **Owner:**
  Sebastien Rousseau
- **State:** Partial (2026-12-29). Every round goes through the whole inspection, is
  compared item by item, and names the engine that edited (F128); tests read
  the saved article and manifest (F145). Left: articles compared with and
  without it.

#### P2.8. Best Practices Badge and SLSA Source Track (WP-H11, Part)

- **Problem:** F35. Scorecard CII-Best-Practices 0 on 2026-12-09.
- **Change:** complete the OpenSSF Best Practices self-assessment to passing and
  add the badge; record the SLSA build level the release meets and what the
  Source track would need.
- **Files:** `README.md`, `SECURITY.md`, `docs/RELEASE_SECURITY.md`.
- **Interface:** none.

```text
README badge row += OpenSSF Best Practices (passing)
```

- **Test first:** none possible for a self-assessment; the check is Scorecard's
  own.
- **Done when:** the badge shows passing and Scorecard CII-Best-Practices is
  above 0.
- **Gate:** `scorecard` workflow.
- **Breaking:** none.
- **Rollback:** not applicable.
- **Effort:** S · **Depends on:** none · **Owner:** Sebastien Rousseau

#### P2.9. Review Views (WP-E9.1, WP-E9.2, WP-E9.3)

- **Problem:** F21. Sign-off means reading a change log in a terminal; one
  review assertion per set. F99, found on 2026-12-25 and fixed in 0.0.61: the
  terminal views were drawn for 80 columns.
- **Change:** `draft review --tui` (article on the left coloured by attribution,
  claims with quote and page on the right; accept, edit, flag, sign off), built
  as a new model so `internal/tui` files do not grow; `draft review --html`, a
  self-contained page whose decisions file `draft --attest --decisions` applies;
  several review assertions with roles and `--verify --require-reviews`.
- **Files:** `internal/tui/review/` (new), `cmd/draft/review.go` (new),
  `render/review_html.go` (new), `cmd/draft/attest.go`,
  `provenance/provenance.go`, `cmd/draft/verify.go`.
- **Interface:**

```console
draft review --tui final.md
draft review --html final.md > review.html
draft --verify final.md --require-reviews editor,legal
```

- **Test first:** `TestReviewModelSignOffWritesAttestation`,
  `TestDecisionsFileAppliesAcceptsAndFlags`,
  `TestVerifyFailsWithoutRequiredRole`; all fail today.
- **Done when:** the three pass and the HTML passes the unsafe-markup checks.
- **Gate:** the `test` jobs, `complexity` (required).
- **Breaking:** none (additive assertions).
- **Rollback:** remove the subcommand and flag.
- **Effort:** L · **Depends on:** P1.46 (pages, done) · **Owner:** Sebastien
  Rousseau

#### P2.10. Draft Disclose (WP-E11.2)

- **Problem:** venues require AI-use disclosures that draft's provenance could
  generate.
- **Change:** disclosure text from provenance (stages and models, references
  verified or not, reviewer and time); profiles `iclr`, `acl`, `neurips`,
  `journal`, `eu-art50`, each citing its policy URL and the date checked.
- **Files:** `provenance/disclose.go` (new), `provenance/profiles/*.json` (new),
  `cmd/draft/disclose.go` (new).
- **Interface:**

```console
draft disclose --venue iclr final.md
```

- **Test first:** `TestDisclosureProfilesAreFresh` (fails past 180 days),
  `TestDiscloseNamesEveryModelUsed`; fail today.
- **Done when:** both pass for all five profiles.
- **Gate:** the `test` jobs (required).
- **Breaking:** none.
- **Rollback:** remove the subcommand.
- **Effort:** S · **Depends on:** none · **Owner:** Sebastien Rousseau
- **State:** Done (2026-12-29). The manifest records what found the claims and `disclose`
  names it. The five policies were read: four profiles claimed duties their
  pages do not hold, NeurIPS exempts writing help, and all were rewritten
  (F140).

#### P2.11. Art. 50 Report (WP-E11.3)

- **Problem:** a compliance officer needs evidence across a publication folder.
- **Change:** `draft --verify --report art50 DIR` gives per article: marking
  present, oversight level, reviewer and time, signature present; CSV and HTML;
  no legal conclusions. Before shipping date copy, read the Official Journal
  text of the Digital Omnibus amendment.
- **Files:** `cmd/draft/report.go` (new), `provenance/report.go` (new).
- **Interface:**

```console
draft --verify --report art50 ~/Drop/Drafts/ > art50.csv
```

- **Test first:** `TestArt50ReportFlagsUnmarkedArticle`; fails today.
- **Done when:** the test passes and the date copy cites the Official Journal.
- **Gate:** the `test` jobs (required).
- **Breaking:** none.
- **Rollback:** remove the report.
- **Effort:** S · **Depends on:** P2.9 (roles) · **Owner:** Sebastien Rousseau

#### P2.12. Agent Skills and Plugin (WP-E12.2)

- **Problem:** F25. Agent users find tools as skills and plugins.
- **Change:** a portable `SKILL.md` set (`draft-article`, `draft-check`,
  `draft-factcheck`, `draft-review`) validated in Claude Code, Codex, Cursor and
  Gemini CLI, packaged as a Claude Code plugin with the MCP server; the owner
  submits listings.
- **Files:** `skills/` (new), `plugin/` (new).
- **Interface:**

```text
skills/draft-check/SKILL.md
```

- **Test first:** a lint test that each `SKILL.md` has the required frontmatter
  keys; fails today (no skills).
- **Done when:** the skills load in the four agents, checked once and recorded.
- **Gate:** `docs-lint` (required).
- **Breaking:** none.
- **Rollback:** remove the folders.
- **Effort:** S · **Depends on:** P2.5 · **Owner:** Sebastien Rousseau
- **State:** Partial (2026-12-29). Left: the skills seen loading in the
  agents, recorded once.

#### P2.13. Launch Kit (WP-E12.5)

- **Problem:** adoption needs text, and nothing is posted by an agent.
- **Change:** drafts of a Show HN post, a technical note on DraftBench or `draft
  check` accuracy, and a blog post on verifying AI-written papers, for the owner
  to review and post.
- **Files:** `docs/launch/` (new, excluded from the site build).
- **Interface:**

```text
docs/launch/show-hn.md, docs/launch/accuracy-note.md, docs/launch/blog.md
```

- **Test first:** none (prose); `docs-lint` spelling and the P0.12 dash check
  apply.
- **Done when:** the owner has the three drafts.
- **Gate:** `docs-lint` (required).
- **Breaking:** none.
- **Rollback:** delete the drafts.
- **Effort:** S · **Depends on:** P2.1 (a number to cite) · **Owner:** Sebastien
  Rousseau
- **State:** Done (2026-12-29). The drafts, the migration guide and the release-security
  page state what holds (F141). SLSA Build Level 3 became Level 2: GitHub's
  attestations reach 3 only from a reusable workflow.

#### P2.14. Draft Check on PaperOrchestra Outputs (WP-E3.5)

- **Problem:** `docs/COMPARISON.md` says "not measured" where `draft check`
  could supply numbers.
- **Change:** generate 10 PaperOrchestra papers from its documented examples,
  run `draft check` on them and on 10 human-written arXiv papers, publish
  aggregate rates only, private first (D4 C).
- **Files:** `bench/showcase/` (new), `docs/COMPARISON.md`.
- **Interface:** none new.

```console
draft check --json bench/showcase/po/*.pdf bench/showcase/human/*.pdf
```

- **Test first:** none for a showcase; `docs-lint`'s link check requires the
  cells to cite the result file.
- **Done when:** the aggregate table is in `docs/COMPARISON.md` with date and
  method, or D4 keeps it private.
- **Gate:** `docs-lint` (required).
- **Breaking:** none.
- **Rollback:** remove the table.
- **Effort:** S · **Depends on:** D4, P2.1 · **Owner:** Sebastien Rousseau

#### P2.15. Human Side-by-Side Against PaperOrchestra (WP-E4.5)

- **Problem:** synthesis cannot be scored above its measured value without a
  human comparison.
- **Change:** per `bench/sxs/PROTOCOL.md` (#162): the same 5 papers on a topic,
  draft's `related-work` skeleton against PaperOrchestra's Literature Review
  Agent, 5 blind domain readers, 20 topics, win, tie and loss per axis.
- **Files:** `bench/sxs/`, `docs/draftbench.md`.
- **Interface:** none (a study).

```text
results/<date>/sxs-related-work.json: {"axis":"accuracy","win":n,"tie":n,"loss":n}
```

- **Test first:** none (a human study); the protocol is reviewed before raters
  start.
- **Done when:** the result is published with its protocol, whatever it says.
- **Gate:** none (re-run at each synthesis change).
- **Breaking:** none.
- **Rollback:** not applicable.
- **Effort:** M · **Depends on:** D7, D4 · **Owner:** Sebastien Rousseau

#### P2.16. LaTeX Renderer and Venue Templates (WP-E6.3)

- **Problem:** F18; research authors need LaTeX. D1 decides whether they are the
  segment.
- **Change:** templates from the venues' official style files (arxiv, iclr2026,
  neurips2026, cvpr2026, acl2026, ieee-conf, generic); one fuzzed escaper; maths
  passed through only when it came verbatim from a quote; `\cite{key}` and a
  generated `references.bib`; `--pdf` through `tectonic` or `latexmk` with
  `-no-shell-escape`; `--anonymous`; a test that fails on templates older than
  12 months.
- **Files:** `render/latex/` (new), `render/latex/escape.go`, `render/bib.go`
  (new).
- **Interface:**

```console
draft --format latex --venue neurips2026 --anonymous --pdf paper.pdf
```

- **Test first:** `FuzzLaTeXEscape`, `TestLatexNeverShellEscapes`; fail today.
- **Done when:** five venues compile in CI where `tectonic` is available and
  `--verify` accepts the output.
- **Gate:** the `test` jobs (required); fuzz nightly.
- **Breaking:** none.
- **Rollback:** remove the format.
- **Effort:** L · **Depends on:** D1, P1.8 · **Owner:** Sebastien Rousseau

#### P2.17. Chart Specs From Numeric Claims (WP-E7.1)

- **Problem:** F19. PaperOrchestra draws figures by running model-written
  plotting code with `exec()`.
- **Change:** the model proposes a JSON spec, never code (I4); every value from
  a verified numeric claim or a derive record, one baseline per chart, bar axes
  from zero; a pure-Go SVG renderer with deterministic bytes, `<title>`,
  `<desc>` and claim IDs in `<metadata>`.
- **Files:** `figure/spec.go`, `figure/validate.go`, `figure/svg/` (new).
- **Interface:**

```json
{"type":"bar","title":"...","series":[{"label":"...","claimID":"c..."}],"unit":"%","baseline":"..."}
```

- **Test first:** `TestSpecRejectsUnverifiedValue`, `TestSVGIsDeterministic`;
  fail today.
- **Done when:** both pass and mutation is 100% on `figure/validate.go`.
- **Gate:** the `test` jobs (required).
- **Breaking:** none.
- **Rollback:** remove figures.
- **Effort:** M · **Depends on:** D1, P1.8 · **Owner:** Sebastien Rousseau

#### P2.18. Keep Source Figures and Captions (WP-E7.2)

- **Problem:** F19. Source figures and captions are lost, and pages now exist to
  cite (P1.46).
- **Change:** Docling and olmOCR figure crops kept under `<set>/figures/`; each
  caption a `Kind:"caption"` claim that verifies; reuse only under a detected
  licence (arXiv licence or a CC statement), otherwise link.
- **Files:** `internal/pdf/figures.go` (new), `claims/claims.go`,
  `figure/source.go` (new).
- **Interface:**

```text
<set>/figures/<sha8>-fig3.png  + caption claim Kind:"caption"
```

- **Test first:** `TestUnlicensedFigureIsLinkedNotCopied`; fails today.
- **Done when:** the test passes on a CC-BY and an all-rights-reserved fixture.
- **Gate:** the `test` jobs (required).
- **Breaking:** none.
- **Rollback:** stop keeping crops.
- **Effort:** M · **Depends on:** D1 · **Owner:** Sebastien Rousseau

#### P2.21. Draftlib.com Matches the Release

- **Problem:** F45. The site (draftlib.github.io at `a45b576`, 2026-12-05) shows
  `draft 0.0.35` and `0.0.36` output and lists two readers, while v0.0.58 reads
  olmOCR, HTML, EPUB, data files and URLs.
- **Change:** refresh the documentation and examples pages from a v0.0.58 run; a
  check in the site's CI compares the newest draft version the pages name with
  the latest draft release and fails when it is older than the previous minor
  patch series.
- **Files:** draftlib.github.io `_posts/documentation.md`, `_posts/examples.md`,
  `scripts/check-draft-version.py` (new), its CI workflow.
- **Interface:** none.

```console
python3 scripts/check-draft-version.py   # fails: pages name 0.0.36, latest is 0.0.58
```

- **Test first:** the check fails on today's pages.
- **Done when:** the check passes in the site's CI.
- **Gate:** the site's `Quality Gate` workflow.
- **Breaking:** none.
- **Rollback:** revert the pages.
- **Effort:** S · **Depends on:** P0.7 (refresh against 0.0.59 if it ships
  first) · **Owner:** Sebastien Rousseau
- **State:** Partial (2026-12-29). Left: bring `b30fbf4` onto a new branch
  from the site's `main`, open its pull request, and see the check pass there.

#### P1.51. Sectioned Writing with Per-Section Budgets

- **Problem:** F57, F75. The writer asks a 4B model for the whole article in one
  call (`pipeline/composing.go` `compose`); length following degrades past a
  few hundred words (LIFEBench), so every 2026-12-21 draft overshot, and a
  whole-article retry (P1.49) cut 1 word on rfc9958 and none on
  s41598-026-81521-x.
- **Change:** an outline call returns the section headings and a word
  budget for each, summing to the band (Plan-and-Write); each section is
  then written in its own call from the claims assigned to it, counted when
  it lands, and revised alone if over budget. The lead, executive summary
  and title are written last from the sections. The joined article goes
  through the same validation as today, so no rule is relaxed. On by
  default for Ollama only, until `make corpus-live` shows recall within
  noise for the session engines.
- **Files:** `pipeline/composing.go`, `pipeline/sections.go` (new),
  `prompt/writing.go`, `skeleton/`.
- **Interface:** one setting.

```console
DRAFT_WRITE_MODE=sections draft --offline paper.pdf   # default for ollama
DRAFT_WRITE_MODE=whole draft paper.pdf                # today's behaviour
```

- **Test first:** `TestSectionedWriteStaysInBand`: a fake engine that writes
  each section 10% over its budget yields an article inside the band after
  one section revision; fails today (one whole-article call).
- **Done when:** the test passes; on the four 2026-12-21 papers offline with
  qwen3.5:4b every article lands in the band with no whole-article retry,
  recorded in `docs/`; `make corpus-live` recall within noise.
- **Gate:** the `test` jobs and `mutation-pr` (required); `make corpus-live`
  (manual, AGENTS rule 6, since it changes the writing prompt).
- **Breaking:** generated articles change shape (section-level coherence);
  `!` in the CHANGELOG because generated output is a stability promise.
- **Rollback:** `DRAFT_WRITE_MODE=whole`.
- **Effort:** M · **Depends on:** none · **Owner:** Sebastien Rousseau
- **Earlier state:** Partial. `b47f7a5` (2026-12-22): the test passes and Ollama
  writes by section by default. On 2026-12-24 and 25 each of the four papers
  landed in the band with no whole-article retry: 2607.18538 with 2,305 words,
  2605.22333v1 with 2,375, rfc9958 with 2,893 and s41598-026-81521-x with
  2,409. They did so on three builds. On 2026-12-25 one build, `fb898a5`,
  passed all four with no whole-article retry: 2,360 words in 755 s, 2,710 in
  709 s, 2,614 in 642 s and 2,488 in 795 s. On 2026-12-26 the live corpus on
  claude held recall after the prompt changes (18 against 17). What is left is
  a thin source (F90).
- **State:** Partial (2026-12-29). Left: the word band now shrinks with a thin
  source; `TestCorpusLiveMergedRetry` on qwen3.5:4b shows whether F90 is
  closed.

#### P1.53. Resumable Runs with a Journal

- **Problem:** F59. Extraction is checkpointed per section by content
  (`internal/extractcache`), but the outline, the writing and each retry are
  held only in memory; a closed lid or Ctrl+C repays 15 to 30 minutes.
- **Change:** a journal per run (one entry in the extraction cache, keyed by
  the writer and the sources' digests, written atomically through
  `internal/atomicfile`) records each finished writing call under a digest of
  its kind, token cap, temperature and prompt without its fence nonces
  (`prompt.Stable`); read, claims and extraction already resume from the
  ledger and the cache. Modified on 2026-12-22: the journal sits beside the
  caches as D16 says, not in the day folder. `--resume`
  continues from the last completed step whose digests still match. Every
  reused step is re-verified as a fresh one would be (the ledger through
  `claims.Verify`, a section through the validators), so a resumed run can
  only do less, never pass more (AGENTS: "a cached or resumed ledger is
  re-verified, never trusted"). Storage per D16 (decided 2026-12-21): this
  journal, no database.
- **Files:** `internal/journal/` (new), `pipeline/journal.go` (new),
  `pipeline/enginechain.go`, `pipeline/composing.go`, `pipeline/pipeline.go`,
  `internal/extractcache` (`Remove`), `prompt/untrusted.go` (`Stable`).
- **Interface:** the existing flag gains reach.

```console
draft --offline --resume paper.pdf   # continues from the last finished step
```

- **Test first:** `TestResumeAfterEachStep`: a run cancelled at every step
  boundary and resumed produces a set that passes `--verify` and makes no
  model call for a finished step; fails today (writing restarts).
- **Done when:** the test passes; a tampered journal entry yields fewer
  verified claims or a rewritten section, never an unverified one (a fuzz
  target over the journal parser).
- **Gate:** the `test` jobs, `mutation-pr` and the fuzz replay (required).
- **Breaking:** none (a new file under the day folder, removed on success
  like the ledger).
- **Rollback:** delete the journal; the run starts over as today.
- **Effort:** M · **Depends on:** none (D16 decided on 2026-12-21: a
  journal, no database) · **Owner:** Sebastien Rousseau
- **State:** Done. The tests and `FuzzParse` pass (2026-12-22). Live on
  2026-12-24, a run interrupted after two writing steps resumed with no
  extraction call, 139 of 139 claims re-verified and both steps reused; its
  article then failed the rules (F75), so no live set reached `--verify`.

#### P1.54. Budgeted Runs for Travel

- **Problem:** F60. A run holds the model and the CPU until it ends; on a
  battery-powered, fanless 8 GB laptop that means one paper an hour with no
  way to stop cleanly and carry on later.
- **Change:** `--budget <duration>` stops at the next step boundary once the
  time is spent, leaving the journal (P1.53). `draft queue add` and `draft
  queue run` work through queued sources in such slices. Before each step
  the run checks the power source and battery level (`pmset -g batt`) and
  thermal state (`pmset -g therm`), and waits instead of starting a step
  under a floor the user sets. At the end of a slice the model is unloaded
  (`keep_alive: 0`) so the memory comes back. When the network is back
  (F65), `draft queue run` upgrades each source finished offline: it runs
  the online extraction, adds its claims to the source's pool (P1.56) and
  writes the article online, keeping the offline draft beside it.
- **Files:** `cmd/draft/queue.go` (new), `pipeline/budget.go` (new),
  `internal/power/` (new, darwin and linux, no dependency).
- **Interface:**

```console
draft --offline --budget 20m paper.pdf
draft queue add ~/Drop/Drafts/Sources/topic/
draft queue run --budget 30m --min-battery 40
```

- **Test first:** `TestBudgetStopsAtStepBoundary` with a fake clock: a
  budget spent mid-step finishes that step, writes the journal and exits 0
  with "resume with --resume"; fails today (no flag).
- **Done when:** the test passes; a queued topic completes offline across
  several slices with the lid closed between them, recorded with
  `powermetrics` energy per slice.
- **Gate:** the `test` jobs (required).
- **Breaking:** none (opt-in).
- **Rollback:** omit the flag.
- **Effort:** M · **Depends on:** P1.53, P1.56 · **Owner:** Sebastien Rousseau
- **Earlier state:** Partial. `093a437` (2026-12-25): `--budget` starts no model call
  once the time is spent, lets the calls under way finish, unloads Ollama's
  models and leaves the journal; checks of finished text never stop a run. The
  queue, the power checks and the online upgrade remain.
- **State:** Partial (2026-12-29). The queue is locked and read afresh before each write,
  a stopped item waits, `--retry-failed` tries failed ones again (F133), and
  heat is read from what macOS prints (F135). Left: the run with the lid
  closed.

#### P1.55. Offline Profile for 8 GB, Measured

- **Problem:** F61, F63. The Ollama settings and models were never measured
  on the 8 GB machine: cold extraction took 47 to 58 minutes a paper on
  2026-12-21, and the defaults name a model the maintainer does not run.
- **Change:** `make bench-offline` runs the four 2026-12-21 papers (licences
  checked first) through a matrix and writes a dated table: extraction model
  (qwen3.5:4b, qwen3.5:2b, gemma3:4b), KV cache `f16` against `q8_0` with
  flash attention, `num_ctx` sized to each call against a fixed 8,192,
  schema on and off, local batch size 1, 2 and 3 (P1.7's recall bar), and
  Ollama's MLX engine if it loads in 8 GB. Each cell records wall time,
  verified claims, peak memory (`vm_stat`), energy (`powermetrics`) and
  whether the article lands in the band. The instruction text stays before
  the untrusted section so the prefix repeats across calls (Prompt Cache).
- **Files:** `bench/offline/` (new), `Makefile`, `docs/OFFLINE.md` (new).
- **Interface:**

```console
make bench-offline   # writes docs/evidence/<date>-offline.md
```

- **Test first:** `TestOfflineTableFromRuns`: the generator turns recorded
  run logs into the table and fails on a missing cell; fails today (no
  generator).
- **Done when:** the table exists from one command; P1.50's profiles name
  their models from it; the README's offline section cites it.
- **Gate:** `docs-lint` (required) for the table's drift; the runs themselves
  are manual, like `make corpus-live`.
- **Breaking:** none.
- **Rollback:** none needed (measurement only).
- **Effort:** S · **Depends on:** none · **Owner:** Sebastien Rousseau

#### P1.56. A Claim Pool Across Engines and Runs

- **Problem:** F64. Two extractions of one paper find different verified
  claims, and each run's draft uses only its own. On 2605.22333v1 an online
  run found 340 of 414 distinct verified quotes and the offline run found
  75 the online one missed; `--resume` reuses one ledger, never a union.
- **Change:** a pool per source, keyed like the extraction cache by the
  source text and reader, holds every verified claim any run produced,
  with the engine and model that found it. A run loads the pool, re-verifies
  every claim against today's section text (a cached or resumed ledger is
  re-verified, never trusted), extracts with its own engine, and saves the
  union, removing duplicates whose quotes contain one another. The ledger
  records each claim's origin.
- **Files:** `internal/claimpool/` (new, standard library only, D16's
  journal format), `pipeline/grounding.go`, `provenance/`.
- **Interface:**

```console
draft --offline paper.pdf         # extracts locally, fills the pool
draft paper.pdf                   # online: reuses the pool, adds its claims
draft --no-pool paper.pdf         # one engine's claims only
```

- **Test first:** `TestPoolUnionIsReverified`: a pooled claim whose quote
  no longer occurs in the section is dropped, two engines' claims are
  merged without duplicates, and the ledger names both origins; fails today
  (no pool).
- **Done when:** the test passes; a second run of 2605.22333v1 online after
  an offline run cites claims found only offline; the mutation gate on
  `claims` stays at 100%.
- **Gate:** the `test` jobs and mutation (required).
- **Breaking:** yes, for generated output: articles may cite more claims.
- **Rollback:** `--no-pool`.
- **Effort:** M · **Depends on:** none · **Owner:** Sebastien Rousseau
- **State:** Done. `5bb7ca3` (2026-12-22): on 2605.22333v1 with both caches
  pooled, the offline run drafted from 414 claims (108 found by claude) and
  the next online run from 416 (76 found offline).

#### P1.57. Offline Defaults from the Measurements

- **Problem:** F66, F67. The defaults name gemma3:4b and leave structured
  output off; measured on 8 GB, qwen3.5:4b with structured output kept up
  to 82% more verified claims, and the 2B model saved no time.
- **Change:** `--offline` defaults to qwen3.5:4b for extraction and writing
  and turns structured output on; the remaining P1.55 cells (`num_ctx`
  4,096, gemma3:4b, two parallel requests) decide the rest. `--doctor`
  warns when less than 1.5 GB is free before a local run.
- **Files:** `config/config.go`, `cmd/draft/doctor.go`, `docs/OFFLINE.md`.
- **Test first:** `TestOfflineDefaults`: `--offline` with no settings
  selects the measured model and structured output; fails today.
- **Done when:** the test passes and `make corpus-live` shows no recall loss
  against today's defaults.
- **Gate:** the `test` jobs (required); `make corpus-live` by hand.
- **Breaking:** yes: a different default model for offline runs.
- **Rollback:** `DRAFT_MODEL`, `DRAFT_STRUCTURED_OUTPUT=0`.
- **Effort:** S · **Depends on:** P1.55 · **Owner:** Sebastien Rousseau
- **Earlier state:** Partial. `0dd6b2c` and `285a040` (2026-12-22). Live on
  2026-12-25, qwen3.5:4b verified 17 claims against a baseline of 16, and
  gemma3:4b, the old default, 25. So the corpus shows a loss against the old
  default, and the item stays open. On whole papers it was the other way:
  qwen3.5:4b kept 218 claims against 182 on one, and gemma3:4b failed the
  other (P1.55). Which of the extra 8 claims are worth having has not been
  read. On 2026-12-26 it verified 16 against the baseline of 16.
- **State:** Partial (2026-12-29). Left: recall on 2026-12-29 was 18 against a
  baseline of 16 (Claimed), still under gemma3:4b's 25.

#### P1.58. Local Runs Inside a Memory Budget

- **Problem:** F69, F72. On 8 GB a local model could take the machine into
  swap with nothing to stop it, and a run stopped from outside exited 0.
- **Change:** `internal/memguard` samples the runner's memory (the larger of
  `phys_footprint` and RSS, since the MLX runner and llama-server each hide
  memory from one of them) plus system swap growth every 2 s; past
  `DRAFT_MEMORY_BUDGET` (off unless set) it names the cause, unloads the model
  and cancels the run. Before the run, a pulled model larger than the budget is
  refused with the models that fit. Finished sections stay cached, so the same
  command resumes.
- **Files:** `internal/memguard/`, `cmd/draft/memory_guard.go`,
  `cmd/draft/headless.go`, `config/local.go`, `engine/providers.go`.
- **Interface:** `DRAFT_MEMORY_BUDGET=1/3|3.2G`, `DRAFT_MEMORY_PROCESS`.
- **Test first:** the guard and probe tests;
  `TestAJobThatEndsSilentlyIsReportedAsStopped` failed 3 of 3 first.
- **Done when:** a breach stops the run within one sample with no model
  loaded (seen live, 2026-12-22); a stopped run exits 1.
- **Gate:** the `test` jobs (required).
- **Breaking:** a local run can now stop where it used to swap.
- **Rollback:** a larger `DRAFT_MEMORY_BUDGET`.
- **Effort:** S · **Depends on:** none · **Owner:** Sebastien Rousseau
- **State:** Done (`67e8a57`, `8f71983`). With Chrome and agy closed on
  2026-12-24, qwen3.5:2b-q4_K_M stayed inside a third of memory for 1,698 s
  over two runs, with swap up 34 MB. Swap growth from other apps counts
  against the budget, by design.

#### P1.59. Local Calls That Survive Their Prompt

- **Problem:** F70, F71. One looping section ended a run, and a fixed
  `num_ctx` refused or truncated the longer writing prompts.
- **Change:** a repeat abort is typed (`engine.ErrRepeatAbort`); the section
  is retried once, then recorded with no claims, and the engine is not
  demoted. Each Ollama call estimates its prompt at 3.5 characters a token
  and, when prompt and answer exceed the context, raises it to the next
  multiple of 2,048 up to 32,768, kept for the rest of the run;
  `DRAFT_NUM_CTX` becomes a floor.
- **Files:** `engine/ollama.go`, `engine/engine.go`,
  `pipeline/enginechain.go`, `pipeline/grounding.go`.
- **Test first:** `TestALoopingSectionIsTriedAgainThenSkipped`,
  `TestAPromptLargerThanTheContextGetsALargerOne`, `TestARaisedContextIsKept`.
- **Done when:** the tests pass; a whole-article retry is seen completing
  live under the raised context.
- **Gate:** the `test` jobs and `mutation-pr` (required).
- **Breaking:** none.
- **Rollback:** revert the commits.
- **Effort:** S · **Depends on:** none · **Owner:** Sebastien Rousseau
- **State:** Done (`32aef8c`, `8f71983`); shortenings ran at 6,144 and the
  opening at 12,288 live. On 2026-12-24 two whole-article retries completed
  with none refused. Their context was not logged; that it was raised is
  inferred, since a 2,301-word draft and a 5,800-token cap exceed 8,192.

#### P1.60. Local OpenAI-Compatible Servers

- **Problem:** F73.
- **Change:** `--engine api:local` reuses the OpenAI client against
  `DRAFT_LOCAL_URL` (default `127.0.0.1:8080/v1`) with no key; a
  non-loopback address is refused, so `--offline` accepts it.
- **Files:** `engine/`, `config/local.go`.
- **Test first:** the engine registry and loopback tests.
- **Done when:** the tests pass; `make bench-offline` has cells for
  llama.cpp, mlx_lm and oMLX.
- **Gate:** the `test` jobs (required).
- **Breaking:** none (opt-in).
- **Rollback:** another `--engine`.
- **Effort:** S · **Depends on:** none · **Owner:** Sebastien Rousseau
- **State:** Done (`38f2bf1`).

#### P1.61. Articles Shaped for Reader View

- **Problem:** F74.
- **Change:** exactly one H1, no reference to page layout, and skeleton
  limits on title characters (70), sentences per paragraph (4) and words
  per heading (300); a long paragraph is split at sentence ends before
  validation.
- **Files:** `validate/`, `skeleton/`, `prompt/`.
- **Test first:** the new `validate` rule tests.
- **Done when:** the tests pass and the prompts ask for the shape.
- **Gate:** the `test` jobs (required).
- **Breaking:** yes, generated articles change shape (`!`).
- **Rollback:** revert `ce10688`.
- **Effort:** S · **Depends on:** none · **Owner:** Sebastien Rousseau
- **State:** Done (`ce10688`).

#### P1.62. Faults a Small Model Writes Are Caught

- **Problem:** F77 to F81, F84 to F86, F88, F89, F91 to F96, F98. Every offline
  article that passed its checks on 2026-12-24 and 25 was read against its paper, and most
  held a fault no rule named.
- **Change:** a rule for each fault, made from the text that got through:
  working notes (`validate/notes.go`), prompt text (`validate/echo.go`), a
  repeated section heading, prompt sentences (`validate/copied.go`), a rate
  given as its opposite (`validate/oppositerate.go`), a quote from text
  addressed to a model (`internal/planted`), a figure whose subject no claim
  shares (`validate/figures.go`, a warning), and a list of the sentences no
  claim supports. What is left is planted text in wordings the check does not
  know (F89), and to refuse an unsupported statement of fact, once its false
  alarms on the saved articles are measured.
- **Files:** `validate/`, `prompt/writing.go`, `pipeline/revise.go`,
  `pipeline/sections.go`.
- **Interface:** none; a refused part is written again by itself.
- **Test first:** each rule's test holds the text that passed before it; all
  were seen to fail.
- **Done when:** the four papers of P1.51 pass and a person reading them
  against the PDFs finds no false statement.
- **Gate:** the `test` jobs, `mutation` and `regression` (required).
- **Breaking:** generated articles change (`!`).
- **Rollback:** revert the rule's commit.
- **Effort:** M · **Depends on:** P1.51 · **Owner:** Sebastien Rousseau
- **Earlier state:** Partial. The rules are in; over 853 saved Markdown files the
  prompt-text rule flagged only the known bad articles and draft's own
  documents. An unsupported statement without a figure is only listed. The
  four papers of 2026-12-25 showed F91 to F94. F91 and F92 have rules; F93
  needs the order of two figures checked against the claim that holds them,
  and F94 a count of how often a claim is told. Two more rounds that day added
  rules for shape and found F95: the list cannot be what refuses false
  statements, so D20 was decided as B: `draft_review` in the frontmatter says
  a local model's article needs review until `--attest` records one, and
  articles built from the claims were tried and found to be copies (F96). D21
  replaced them with `--skeleton digest` (ADR 0026): quotations with their
  pages, and lines that each restate one sentence and are dropped when they
  drift from it. Some that drift still pass (F98), one of them giving signing
  time the "exponentially" of key generation on 2026-12-26. F93 and F94 stay
  open.
- **State:** Partial (2026-12-29). F129 to F131 are fixed. The direction and
  stance rules now refuse a sentence only when it is a claim with the opposite
  word, or says the opposite of the same thing; measured on 3,180 claims and
  quotes from the cache of real papers, none was refused against the other
  claims of its paper, and 42 of 43 with one word turned round were caught.
  Those 43 are the easy kind: a reversal in other words mostly passes. Left:
  that recall; the four papers read by a person.

#### P1.63. Every Fuzz Target Runs on Pull Requests

- **Problem:** F103. The nightly job fuzzes 15 of the 27 targets, and nothing
  fuzzed a pull request; the portfolio standard (section 6.1) asks for
  ClusterFuzzLite there.
- **Change:** `.clusterfuzzlite/` builds each `Fuzz` function in the OSS-Fuzz
  Go image, pinned by digest, and fails when one cannot be built; inputs that
  once found a bug go with it. The nightly limit goes from 30 to 40 minutes.
- **Files:** `.clusterfuzzlite/`, `.github/workflows/cflite.yml`,
  `.github/workflows/deep-quality.yml`, `refs/refs_test.go`,
  `supply-chain/README.md`.
- **Test first:** a target planted to fail is caught in the pinned image.
- **Done when:** all 27 targets build and run in CI without a finding.
- **Gate:** `ClusterFuzzLite` on pull requests, a required check on `main`
  since 2026-12-26.
- **Breaking:** none.
- **Rollback:** remove the workflow and `.clusterfuzzlite/`.
- **Effort:** S · **Depends on:** none · **Owner:** Sebastien Rousseau
- **State:** Done (2026-12-26): the first run on #213 at `969c182` built all
  27 targets and found no crash. The nightly job with its new limit first runs
  after the merge.

#### P1.64. README on the Portfolio Template, With a Demo

- **Problem:** F100, F101, F102. The README did not follow the template and
  had no demo; recording one ran the product end to end and showed three
  faults.
- **Change:** the README on `README-TEMPLATE.md`, with the benchmarks and
  policies moved to `docs/`; a VHS script that replays a saved run with no
  network; a fix and a test for each fault.
- **Files:** `README.md`, `docs/BENCHMARKS.md`, `docs/POLICIES.md`,
  `.github/demo.tape`, `.github/demo/`, `cmd/draft/checkdata.go`,
  `internal/tui/`, `validate/comparison.go`, `examples/internal/sample`.
- **Test first:** `readme_template_test.go`, `checkdata_test.go`,
  `events_test.go`.
- **Done when:** the tests pass and the demo is served from cloudcdn.pro.
- **Gate:** the `test` jobs and `docs-lint` (required).
- **Breaking:** none.
- **Rollback:** revert `e01c99a`; the fixes stand on their own.
- **Effort:** M · **Depends on:** none · **Owner:** Sebastien Rousseau
- **State:** Done (2026-12-26).

#### P1.65. Offline Picks Sentences and Writes a Digest

- **Problem:** F104 to F110. The model rewrote every claim and its quote, and
  the articles it wrote from them held false linking sentences whatever the
  rules.
- **Change:** draft numbers the whole sentences of a section and the model
  answers with numbers; the gate is unchanged. `--offline` defaults to the
  digest skeleton. A digest's context is quoted, not restated; a line that
  cuts an identifier to its number, a flattened power ("264" for 2 to the
  64th) and a second finding with the same exact figure are refused; the model
  picks from the 24 sentences draft ranks first.
- **Files:** `internal/picks/`, `prompt/numbers.go`,
  `pipeline/extractrequest.go`, `pipeline/digest.go`,
  `pipeline/digest_rank.go`, `validate/passage.go`, `config/`.
- **Test first:** the wrong lines of the first round are cases in
  `TestQuotable`, `TestRestatementFault` and `TestOneFigureIsNotTwoFindings`;
  a fuzz target holds that a pick is always in the source.
- **Done when:** the four digests, read against their papers, hold no
  misleading line.
- **Keeps it done:** 100% coverage, `FuzzPicksStayInTheSource`, and `make
  corpus-live` on the maintainer's machine.
- **Breaking:** yes: offline output changes shape, and offline ledgers differ.
  `--skeleton article` and `DRAFT_SENTENCE_PICKS=0` bring the old ones back.
- **Rollback:** the two settings above, or revert the commits.
- **Earlier state:** Partial (2026-12-26): pushed, all checks pass at `da40b70`; F106
  and F110 are left, and a setting no rule reads (F105).
- **Effort:** M · **Depends on:** P1.57, P1.62 · **Owner:** Sebastien Rousseau
- **State:** Partial (2026-12-29). How sure a finding is no longer counts as its
  headline, and a trial's length is no longer a narrow setting (F144). Left:
  the four digests read against their papers.

#### P1.66. Compare More of a Reference With Its Record

- **Problem:** F97 and F111. draft found the work a wrong reference names and
  called the reference right, since it compared only the year, the title and
  the authors left out. F112 and F113 are two gaps the OpenAlex measurement
  showed, and F116 one the check of their fixes showed. F117 is what right
  references still showed.
- **Change:** an entry is also held to its record's venue, volume, first page
  and list of authors, within one venue or identifier, since a paper can have
  two versions. When no lookup knows an entry without an identifier, Crossref
  is asked whether the journal it names holds that year and lacks the title.
  That is a warning, not `REF-FABRICATED`: a title registered in another
  language looks the same. The title after "et al.." is read (F112), and
  volume and first page are compared when entry and record name the same
  conference, whatever the DOI (F113). A name one title shortens to its
  initials and the other spells out is the same name (F116). For 0.0.63, the
  title of an entry that is a link is read, a PubMed link is looked up through
  OpenAlex by number, and two more things are reported: a volume the journal
  had not reached years later, and a journal that is not the record's. An
  author with two letters swapped and another word inside a title are reported
  too (F120). A year later than arXiv's own record is accepted, since that is
  the preprint's (F121).
- **Files:** `refs/resolve/place.go`, `refs/resolve/added.go`,
  `refs/resolve/journal.go`, `refs/fields.go`, `check/references.go`.
- **Test first:** `TestAnotherConference`, `TestAnotherVolumeOrPage`,
  `TestAddedAuthors`, `TestMissingFromSaysNothingWithoutEvidence` and
  `TestARealWorkWithAnInventedDOI`, each with right references beside the
  wrong ones. For F112 and F113, `TestAVancouverListEndsBeforeTheTitle` and
  `TestAConferenceRecordWithAPreprintDOI`, both seen to fail first; for F116,
  `TestATitleMayShortenAName`, likewise. For 0.0.63, the tests in
  `refs/link_test.go`, `refs/resolve/volume_test.go`,
  `refs/resolve/pubmed_test.go`, `refs/resolve/othername_test.go`,
  `refs/resolve/names_test.go` and `check/pubmed_test.go`, seen to fail first.
  For F120, `refs/resolve/wording_test.go`; for F121,
  `TestTheYearOfAPublishedPreprint` in the same file.
- **Done when:** on a sample not used before, 95% of the wrong references are
  reported and no more right ones than by 0.0.61, or the shortfall is
  published. For F112 and F113, all saved answers are replayed and no right
  reference is newly reported: met, once F116 was fixed.
- **Keeps it done:** 100% coverage, mutation at 100% on `refs/resolve`, and
  `draftbench` nightly.
- **Breaking:** a new finding code and more `REF-DETAILS` warnings; runs that
  fail at `--fail-on any` can fail on more.
- **Rollback:** revert the commits.
- **State:** Partial (2026-12-26): eight commits, released in 0.0.62 on
  2026-12-27. The samples used are development sets from now on. On 66 ICML,
  ICLR and NeurIPS references, arXiv and Crossref had no match for 49;
  OpenAlex matched 24 of those. With it, 21 of the 32 wrong ones are reported
  against 10, and 1 of the 17 right ones either way. On the 120 unseen wrong
  references that is 83 against 80. F112, F113 and F116 are fixed. On the
  pinned `draftbench` sample 35 of 40 wrong references are reported and none
  of 20 right ones; its baseline, 8 since 2026-12-15, is raised to that
  (`70222c0`). Released in 0.0.63 on 2026-12-27, `9c1a4d7`, `6c6db4c`,
  `cae7496`, `2d0510f`, `b6ea8f5`, `1bd4791`, `b77641c`: on 98 wrong
  references never used before, 59 are reported against 49, which is 60% (50%
  to 69% at 95% confidence), and on 94 right ones 11 against 16. With F120
  fixed, on another sample never used before, 64 of 114 wrong ones (56%)
  against 57 for 0.0.62, and 27 of 189 right ones against 35; with F121 fixed
  on that sample, 63 wrong ones and 18 right ones. On all saved answers, 500
  of 643 wrong ones against 441, and 34 of 454 right ones against 66. The
  target of 95% is not met. `draftbench` runs whenever `refs/` or `check/`
  changes since `34316f4`: 36 of 40 wrong references reported against 35 in
  its baseline, and none of 20 right ones.
- **Effort:** M · **Depends on:** P2.1 · **Owner:** Sebastien Rousseau

#### P1.67. An Optional OpenAlex Key

- **Problem:** F114 and F115. draft asks OpenAlex last, and only about
  references no other lookup matched; a long machine-learning bibliography
  still has many of those.
- **Change:** `OPENALEX_API_KEY` is sent to OpenAlex only, in the
  `Authorization` header, which Go drops when a request is redirected to
  another site. A refusal that says the allowance is used up is reported as
  that and not asked again. No provider is given this key or
  `SEMANTIC_SCHOLAR_API_KEY`.
- **Files:** `refs/resolve/openalex.go`, `refs/resolve/fetch.go`,
  `config/references.go`, `engine/env.go`, `cmd/draft/check.go`,
  `pipeline/citations.go`.
- **Test first:** a key that is set reaches the OpenAlex address and no other;
  it is absent from a provider's environment, the log, errors and saved
  answers; a spent allowance is reported as that.
- **Done when:** those tests pass, a run with a real key works, and a run
  without a key behaves as today.
- **Keeps it done:** the same tests, and 100% coverage.
- **Breaking:** none: the key is optional.
- **Rollback:** revert the commit; a key left in the environment is then
  ignored.
- **State:** Partial (2026-12-26): two commits, released in 0.0.62 on
  2026-12-27; tested against local servers, not with a real key. 0.0.61 and
  earlier give crush, goose and qwen `SEMANTIC_SCHOLAR_API_KEY` (F115); 0.0.62
  does not.
- **Effort:** S · **Depends on:** D22, D23 · **Owner:** Sebastien Rousseau

#### P1.68. Homebrew Updates Are Validated Under a Free Name

- **Problem:** F118 and F119. The first real run of `validate` on the draft
  cask showed that its name belongs to another tool.
- **Change:** the updaters of draft, askiso and ssg call `land-bump.yml`,
  which runs `validate` on the exact commit and merges only that commit. The
  cask is `draftlib`; `cask_renames.json` and `tap_migrations.json` redirect
  `draft`.
- **Files:** `land-bump.yml`, the three updaters and `Casks/draftlib.rb` in
  homebrew-tap; the install commands in `README.md`, `pkg/README.md`,
  `docs/distribution.md` and on draftlib.com.
- **Test first:** `validate` on the cask under its old name failed, and passes
  under the new one.
- **Done when:** one automatic update has passed `validate` and been merged on
  GitHub, and `brew upgrade` installs it.
- **Keeps it done:** `validate` runs before every merge; an update that fails
  stays open for a person.
- **Breaking:** the cask's name; the old one still installs and upgrades, and
  the command is still `draft`.
- **Rollback:** revert homebrew-tap #212; the updates are then merged untested
  again.
- **State:** Partial (2026-12-27): merged as homebrew-tap `d54b2c5`, and
  draftlib.com names the new cask (#11). The first automatic update, to
  0.0.63, passed `validate` and was merged without a person, and the cask
  holds the published checksums. `brew upgrade` has not been seen to install
  it.
- **Effort:** S · **Depends on:** none · **Owner:** Sebastien Rousseau

#### P1.69. The Article Gives the Paper's Main Result

- **Problem:** F122 and F123. A real article, taken from the paper to a page
  its site would accept, showed what draft left to the person.
- **Change:** a fifth of the claims given to the writer is kept for the
  figures three or more sections state, each next claim chosen for figures the
  ones before it lack. Years, numbers in names and mined table cells do not
  count. Fields draft does not know are written back after its own.
- **Files:** `claims/headline.go`, `claims/select.go`, `claims/merge.go`,
  `frontmatter/generate.go`.
- **Test first:** `TestSelectForPromptKeepsTheMainResult`,
  `TestSelectMergedKeepsEachSourcesMainResult` and
  `TestFieldsDraftDoesNotKnowAreKept`, seen to fail.
- **Done when:** the tests pass and an article written from the claims of
  2612.35541 states its main figure.
- **Keeps it done:** 100% coverage and mutation of `claims` (274 of 274
  killed).
- **Breaking:** yes: the same source can give a different article, and
  regenerated frontmatter can hold more fields.
- **Rollback:** revert the commits.
- **State:** Done (2026-12-27), released in 0.0.63. A main result stated only
  in words, with no figure, is still left to the even spread.
- **Effort:** S · **Depends on:** none · **Owner:** Sebastien Rousseau

#### P1.70. The Required Checks Pass on Every Machine

- **Problem:** F142 and F143. `make cover` passes on the maintainer's laptop
  because it is short of memory; CI is not, so one line never runs there.
  Windows does not honour the read-only folders two tests rely on.
- **Change:** the free-memory probe is passed to the tested function; the
  failures those tests want are caused by a file where a folder should be, or
  by an injected error; the third is traced to its cause on Windows. The
  nightly mutation limit is raised to fit its slowest night, a workflow change
  the owner approves.
- **Files:** `cmd/draft/doctor_memory.go`, `cmd/draft/check_test.go`,
  `cmd/draft/queue_test.go`, `cmd/draft/reschedule_walk_test.go`,
  `.github/workflows/deep-quality.yml`.
- **Interface:** none.
- **Test first:** the failing jobs are the tests; both were seen to fail.
- **Done when:** all 21 required checks pass on #217 and one nightly
  `deep-quality` run is green after the merge.
- **Gate:** `build` and the `test` jobs (required).
- **Breaking:** none.
- **Rollback:** revert the commits.
- **State:** Partial (2026-12-29). The tests no longer need little free
  memory, a shell on Windows or read-only folders there, and `reschedule`
  refuses a file in the target day's place. Both jobs are green at `da7b6f1`.
  The `mutation` job is split in five with the owner's agreement, and the
  `cmd/draft` tests no longer wait on servers they answer themselves (20 s to
  11 s). At `a2eb876` four parts finished in under 12 minutes. Each mutant they
  list, tried singly, is now killed by a test, or the condition it changed is
  gone. The argument loop of `reschedule` can no
  longer be changed into one that never ends. Left: that run on CI (F146); the
  nightly limit (F143), a workflow change for the owner.
- **Effort:** S · **Depends on:** none · **Owner:** Sebastien Rousseau

### Release Map

| Release             | Phase  | Items                                                                                                                                                                                                                                                                                                                                                                                                                                                     | Breaking                                                                                                                                                    | Categories Lifted                                        | Target                                                                               |
| ------------------- | ------ | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------- | ------------------------------------------------------------------------------------ |
| 0.0.59              | P0     | P0.7 carrying P0.4 (part), P0.6, P1.1 to P1.5 (merged); P0.8, P0.9, P0.12, P0.13, P0.14                                                                                                                                                                                                                                                                                                                                                                   | Yes: Go 1.26 minimum (#175)                                                                                                                                 | Security and Supply Chain, Verification and Reliability  | Next (2026-12)                                                                       |
| 0.0.60              | P0, P1 | P1.11, P1.12 (D14), P1.47, P1.48, P1.49, P1.52, P0.15; P0.4, P0.10, P1.6                                                                                                                                                                                                                                                                                                                                                                                  | No (P1.6 changes cache keys)                                                                                                                                | Security and Supply Chain, Product, DX and Observability | 2027-01 (D14)                                                                        |
| 0.0.61              | P1, P2 | In this order: P1.55, P1.57, P1.56, P1.51, P1.58 to P1.62, P1.63, P1.64, P1.65, P1.53, P1.54, P1.50, P1.14 (offline and online); P2.1, P1.19, P1.20, P1.17, P2.6 offline half (accuracy and verification); P1.18, P2.2, P2.12, P2.8, P1.13, P1.16, P1.42, P1.43, P2.3, P2.4 (trust list), P2.7 (WP-E8.1), P2.10, P2.11, P2.13, P2.21                                                                                                                      | Yes: P1.51 and P1.56 change generated articles; P1.57 changes offline defaults                                                                              | All five                                                 | Released 2026-12-27 at the owner's call; items not Done stay open for later releases |
| 0.0.62              | P1     | P1.66, P1.67                                                                                                                                                                                                                                                                                                                                                                                                                                              | Yes: a new finding code, `REF-NOT-IN-JOURNAL`                                                                                                               | Verification and Reliability, Security and Supply Chain  | Released 2026-12-27                                                                  |
| 0.0.63              | P1     | P1.66 (links, volumes, names and wording), P1.68, P1.69                                                                                                                                                                                                                                                                                                                                                                                                   | Yes: the same source can give a different article; `draft check` reports more, and a PubMed number that names another work is an error; the cask is renamed | Verification and Reliability, Security and Supply Chain  | Released 2026-12-27                                                                  |
| 0.0.64              | P1, P2 | Before the merge: P1.70 (F146). Fixed: F124, F125 (P1.47), F126, F127 (P1.16), F128, F145 (P2.7), F129 to F131 (P1.62), F132 (P1.20), F133, F135 (P1.54), F136 (P1.50), F137 (P1.13), F138 (P1.19), F139 (P2.6), F140 (P2.10), F141 (P2.13), F142 (P1.70), F144 (P1.65). Done on the branch: P1.3, P1.13, P1.14, P1.20, P1.48, P2.10, P2.11, P2.13. After it: P1.43, P1.51, P1.57, P2.2, P2.3, P2.6, P2.12, P2.21, P1.18, P1.66, P1.67, P1.68, P2.4, P2.8 | Yes: stricter faithfulness and `draft check` rules (`!`), the provider order being unchanged (D24)                                                          | All five                                                 | Not ready: F128, F132 and F133 are open                                              |
| When annotated      | P2     | P2.6, P2.7 (WP-E8.2), P2.15, P1.15                                                                                                                                                                                                                                                                                                                                                                                                                        | P1.15 changes offline defaults                                                                                                                              | Verification and Reliability                             | After D7                                                                             |
| After D4            | P2     | P2.14                                                                                                                                                                                                                                                                                                                                                                                                                                                     | No                                                                                                                                                          | Product, DX and Observability                            | After D4                                                                             |
| After D1            | P2     | P2.16, P2.17, P2.18                                                                                                                                                                                                                                                                                                                                                                                                                                       | No                                                                                                                                                          | Architecture and Features                                | After D1                                                                             |
| With a paid edition | P0     | P0.3 (the paid-launch checklist, written 2026-12-25, to be worked through)                                                                                                                                                                                                                                                                                                                                                                                | No                                                                                                                                                          | Security and Supply Chain                                | At the first sale                                                                    |

Plan 3's map (M6 renderers 0.0.61, M7 figures 0.0.62, M8 refinement 0.0.63, M9
review 0.0.64, M10 offline 0.0.65, M11 compliance 0.0.66, M12 distribution
0.0.67) is Modified: plan 4 pulled offline and the Action forward and put
figures behind D1. On 2026-12-22 the owner folded everything that waits on no
human decision into 0.0.61, which ships when its offline and online items are
done or at the owner's call; items finished earlier stay on its branch. Every
release also clears the hygiene gate (alerts, `govulncheck`) first, ships a
CHANGELOG section and standard notes, and passes the 19 required checks.
Dependencies: P1.55 before P1.50; P1.53 before P1.54; P0.8 before P0.7; P1.9
before P1.14 and P1.15; P1.8 before P2.16 and P2.17; P2.5 before P2.12; P2.1
before P2.3 and P2.13; P2.6 before P1.15 and WP-E8.2; P0.13 before P1.48; P1.48
before P2.11.

**This week:** (1) `mutation` green on #217 (F146); (2) `draft check` recall on
references it was not tuned on (P1.66); (3) cost, time and a long PDF on three
papers (P1.18).

## 8. Risks and Trade-offs

| Risk or Trade-off                                                            | Likelihood | Impact | Mitigation                                                                                                                    | Trigger to Act                                   |
| ---------------------------------------------------------------------------- | ---------- | ------ | ----------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------ |
| Outside citation sets forbid reuse, so P2.1 has no data                      | Medium     | High   | Store URLs and digests only; fall back to plan 3's synthetic 500 plus 500 (D15 C)                                             | A set's licence forbids derived results          |
| `draft check` scores badly in public                                         | Medium     | Medium | Publish whatever it shows with the method; fix the worst finding code first                                                   | Precision for `REF-FABRICATED` under 0.99        |
| Datamarking lowers recall                                                    | Medium     | Medium | `make corpus-live` before and after; ship only within noise (AGENTS rule 6)                                                   | Recall falls outside the noise band              |
| OS sandboxing differs by platform and breaks a reader                        | Medium     | Medium | Per-platform tests; Windows documented as not enforced                                                                        | A reader fails only under `--offline`            |
| The article model changes Markdown bytes and breaks digests                  | Low        | High   | `TestMarkdownRoundTripIsByteIdentical` over every corpus output before any renderer                                           | Any byte difference                              |
| Annotators never arrive, so DraftBench stalls                                | High       | Medium | D7 B (40-source slice); outside sets give a number meanwhile (P2.1)                                                           | D7 still open at 0.0.64                          |
| Breaking changes land too often for packagers (Go 1.26, profiles, ACP order) | Medium     | Low    | Mark `!` in the CHANGELOG; a `legacy` profile; one breaking theme per release                                                 | A packager reports breakage                      |
| One maintainer caps review-based scores and bus factor                       | High       | Medium | Recorded as ceilings; required checks stand in for review                                                                     | A second maintainer offers                       |
| Windows-only failures surface after push (F49)                               | Medium     | Low    | Accepted: CI on Windows is the check; no local Windows runner                                                                 | Two Windows-only failures in one release         |
| Release notes stay incomplete until P0.8                                     | High       | Low    | P0.8 before P0.7; the owner corrects v0.0.58's notes                                                                          | A release whose notes omit a merged pull request |
| Writing by section loses coherence or repeats itself across sections         | Medium     | Medium | The outline names each section's claims, so no claim is used twice; the duplicate-paragraph repair runs on the joined article | `make corpus-live` or a reader flags repetition  |
| A lighter extraction model drops recall                                      | Medium     | High   | P1.55 records verified claims per model; the default moves only within noise                                                  | Recall below the 4B baseline outside noise       |
| Ollama's MLX engine does not run in 8 GB                                     | High       | Low    | P1.55 measures it; the llama.cpp backend stays the default                                                                    | It fails to load or swaps                        |
| A resumed run reuses a stale step                                            | Low        | High   | Steps keyed by source, model, prompt and style digests; every reused step is re-verified                                      | Any `--verify` failure on a resumed set          |

## 9. Not to Build

- **Cut** a signer interface (WP-E13.1, P1.10): the signer is internal and has
  one implementation; a paid signer gets a public extension point when one is
  asked for.
- **Cut** Typst output (WP-E6.4, part): HTML, DOCX, PDF and LaTeX cover the
  venues; another renderer doubles escape surface for no named user.
- **Cut** Parquet input (WP-E5.2, part): CSV, TSV and JSON cover the results
  files seen; a Parquet reader adds a dependency.
- **Cut** concept diagrams as Mermaid (WP-E7.3, P2.19): no figures exist yet;
  revisit with D1.
- **Cut** the showcase site and gallery (WP-E12.4, P2.20): nothing to show until
  DraftBench numbers exist; P2.21 keeps draftlib.com current instead.
- **Cut** OpenTelemetry tracing: the GenAI conventions are at Development
  status; the run log uses their key names without the dependency (#177).
- **Cut** SelfCheckGPT-style sampling: weaker than a verbatim check and
  multiplies model calls (section 4).
- **Cut** `--include-appendix` (WP-E2.1, part): D11 keeps unlabelled appendices
  in the body.
- **Cut** `make docs-flags` (WP-E0.2, part): the README flag drift test does the
  job.
- **Cut** `--allow-drop-limitations` (WP-E1.1, part): D10 sets a floor of one
  limitation per article.
- **Cut** model-written plotting code: I4 forbids executing model-written code;
  P2.17 uses specs.

- **Cut** speculative decoding offline: on Apple's unified memory the
  verification does not amortise (1.7x only on structured text, arXiv
  2604.16368), and a second resident model costs memory on 8 GB. Tried on
  2026-12-26 with the same model and its own drafting head
  (`qwen3.5:4b-mtp-q4_K_M`, Ollama 0.40.22): 9.9 to 11.5 tokens a second on
  the GPU against 12.9 to 13.7 without it. It held 1.6 GB against 5.7 GB in
  memory, with the same 6% of memory free at the lowest.
- **Cut** fine-tuned length control (Ruler, Hansel): it needs training;
  P1.51 gets length from the prompt and per-section checks.
- **Cut** an Apple Foundation Models backend for now: Swift only, and a
  4,096-token context shared by input and output (TN3193) fits a section
  but not the ledger a section needs; revisit after P1.51.

**Unchanged and still out of scope:** a chat interface; telemetry of any kind;
required accounts; hosted services in the open core; tools granted to providers;
accepting edits because a model scored them higher; compliance claims (draft
gives evidence, not conclusions).

## 10. Definition of Done

The plan is complete when:

- every Engineering Scorecard category and every Repository Standard category
  meets its 10/10 bar on the default branch;
- every bar's gate is a required status check;
- the last two releases kept every category (no waivers);
- every claim in the README and docs points to the test or benchmark that proves
  it;
- the ceilings in section 5 are lifted or still recorded with their reason.

## 11. Method and Evidence

- **Read:** plan 3 (artifact `30fbc21d`, version `1796718101-99a2`) and plan 4
  (artifact `4809b427`, version `1796800470-dcdc`) in full; `README.md`,
  `AGENTS.md`, `SECURITY.md`, `CHANGELOG.md`, `Makefile`,
  `complexity-baseline.txt`, `scripts/release-notes.py`, `pipeline/support.go`,
  `refs/resolve/`, `internal/fetch/`, `internal/c2pa/c2pa.go`,
  `engine/class.go`, `cmd/draft/check.go`, the workflows and `docs/adr/`, at
  `3da5331` on 2026-12-09; draftlib.github.io at `a45b576`.
- **Read (version 6, 2026-12-21):** `pipeline/composing.go`,
  `pipeline/saving.go`, `pipeline/runlog.go`, `pipeline/grounding.go`,
  `pipeline/sourceterms.go`, `pipeline/util.go`, `engine/ollama.go`,
  `config/config.go`, `internal/extractcache/extractcache.go`,
  `cmd/draft/offline.go`, at `71631cf`; the 2026-12-21 day folder (seven
  needs-review drafts, eight failed-run logs, ledgers); two research passes
  (competitors and industry; papers and white papers), each source in
  section 13 with its provenance.
- **Not done (version 6):** `make corpus-live` (P1.52 does not touch
  prompts); `govulncheck` locally (vuln.go.dev unreachable; CI runs it); no
  energy or peak-memory figure was taken (P1.55); tokens per second on the
  MacBook Neo were not measured (the published figures are estimates).
- **Not done:** `make corpus-live`, `make mutation`, `make bench-readers` and
  the fuzz targets were not run; zizmor's online audits were not run; the
  uncommitted P1.6 work in the maintainer's clone was observed, not reviewed or
  run; standards and regulation URLs were taken from plan 4 (checked 2026-12-08)
  and not re-opened; the Digital Omnibus Official Journal text was not read.

| Command                                                                                                                                                                               | Result                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                 | Date             |
| ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ---------------- |
| `git worktree add -b docs/plan-standard <wt> origin/main`                                                                                                                             | worktree at `3da5331` (the main clone is dirty on `feat/datamark-extraction`)                                                                                                                                                                                                                                                                                                                                                                                                                          | 2026-12-09       |
| `make check` (in the worktree)                                                                                                                                                        | pass in 32 s: 35 packages ok, complexity no regression, markdownlint, codespell, 0 broken links, "versions agree; newest release is v0.0.58", manual 40 pages                                                                                                                                                                                                                                                                                                                                          | 2026-12-09       |
| `make vuln`                                                                                                                                                                           | "No vulnerabilities found."                                                                                                                                                                                                                                                                                                                                                                                                                                                                            | 2026-12-09       |
| `gh release view --json tagName,publishedAt,name,body`                                                                                                                                | v0.0.58, 2026-12-08T15:45:18Z, `draft 0.0.58`; What's Changed lists #167 and #168 only                                                                                                                                                                                                                                                                                                                                                                                                                 | 2026-12-09       |
| `git log --oneline v0.0.58..origin/main`                                                                                                                                              | 9 commits, #173 to #181                                                                                                                                                                                                                                                                                                                                                                                                                                                                                | 2026-12-09       |
| `gh pr list --state merged --search "merged:>=2026-12-08"`                                                                                                                            | 11: #169, #172 to #181                                                                                                                                                                                                                                                                                                                                                                                                                                                                                 | 2026-12-09       |
| `gh run list --branch main --limit 15`                                                                                                                                                | `ci`, `codeql`, `docs`, `scorecard` success at `3da5331`; `deep-quality` success 12-07, 12-08, 12-09                                                                                                                                                                                                                                                                                                                                                                                                   | 2026-12-09       |
| `gh run view 48308633494 --log`                                                                                                                                                       | every job success; "coverage (excluding examples): 10273 of 10273 statements"                                                                                                                                                                                                                                                                                                                                                                                                                          | 2026-12-09       |
| `gh api .../dependabot/alerts`, `.../code-scanning/alerts`, `.../secret-scanning/alerts` (open)                                                                                       | 0, 0, 0                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                | 2026-12-09       |
| `gh issue list`, `gh pr list`                                                                                                                                                         | 0 open, 0 open                                                                                                                                                                                                                                                                                                                                                                                                                                                                                         | 2026-12-09       |
| `gh api repos/sebastienrousseau/draft/branches/main/protection`                                                                                                                       | 16 required contexts; `workflow audit` not among them                                                                                                                                                                                                                                                                                                                                                                                                                                                  | 2026-12-09       |
| `curl -s https://api.securityscorecards.dev/projects/github.com/sebastienrousseau/draft`                                                                                              | 8.1, Scorecard v5.7.0, 2026-12-09T13:06:30Z                                                                                                                                                                                                                                                                                                                                                                                                                                                            | 2026-12-09       |
| `gh api repos/sebastienrousseau/draft --jq .stargazers_count,.forks_count`                                                                                                            | 3, 0                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                   | 2026-12-09       |
| `git ls-files '*.go' \| xargs wc -l` (test and non-test)                                                                                                                              | 31,215 non-test, 37,727 test lines; 41 packages (`go list ./...`)                                                                                                                                                                                                                                                                                                                                                                                                                                      | 2026-12-09       |
| `grep -vc '^#' complexity-baseline.txt`                                                                                                                                               | 16                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                     | 2026-12-09       |
| `grep -c` U+2014 in `README.md`, `CHANGELOG.md`, `AGENTS.md`                                                                                                                          | 74, 61, 2                                                                                                                                                                                                                                                                                                                                                                                                                                                                                              | 2026-12-09       |
| `grep -n MERGE scripts/release-notes.py`                                                                                                                                              | line 39: merge-commit pattern only                                                                                                                                                                                                                                                                                                                                                                                                                                                                     | 2026-12-09       |
| `gh api repos/<owner>/<repo>` for five competitors                                                                                                                                    | stars and last push as in section 4                                                                                                                                                                                                                                                                                                                                                                                                                                                                    | 2026-12-09       |
| arXiv API `id_list=` for the 20 identifiers cited                                                                                                                                     | all resolve; titles and first authors match                                                                                                                                                                                                                                                                                                                                                                                                                                                            | 2026-12-09       |
| `gh run list -R sebastienrousseau/draftlib.github.io`                                                                                                                                 | CI, deploy and CodeQL success at `a45b576`                                                                                                                                                                                                                                                                                                                                                                                                                                                             | 2026-12-09       |
| `system_profiler SPHardwareDataType` (2026-12-21)                                                                                                                                     | MacBook Neo, Apple A18 Pro, 6 cores (2 performance, 4 efficiency), 8 GB                                                                                                                                                                                                                                                                                                                                                                                                                                | 2026-12-21       |
| `validate.ErrorsWithSkeleton` with `ExemptSourceTerms` on the seven 2026-12-21 needs-review drafts (scratch program)                                                                  | Only length fails: 3,632 to 4,974 words against 3,000; banned terms are the sources' own                                                                                                                                                                                                                                                                                                                                                                                                               | 2026-12-21       |
| `draft --offline --resume --print` at `517c9a7` on four papers                                                                                                                        | 2607.18538: 2,409 words, 5 m 30 s, pass; 2605.22333v1: 2,761 words, 13 m 43 s, pass after one retry; rfc9958: 4,396 then 4,395 words, failed after two retries in 43 m 53 s; s41598-026-81521-x: 3,595 words three times, failed after two retries in 30 m 58 s                                                                                                                                                                                                                                        | 2026-12-21       |
| `make check`, `make cover`, `golangci-lint run`, `make mutation-pr` at `e6cc4f2`                                                                                                      | pass; 14,431 of 14,431; 0 issues; 7 of 7 mutants killed after the timeout rerun                                                                                                                                                                                                                                                                                                                                                                                                                        | 2026-12-21       |
| `go test -run` bisection over 269 `cmd/draft` tests                                                                                                                                   | `TestRunHeadlessViaRun` wrote the stray failed-run logs (F62)                                                                                                                                                                                                                                                                                                                                                                                                                                          | 2026-12-21       |
| `TestCorpusLiveRecall`, `Injection` and `MergedRetry` at `deccd04`, engine claude                                                                                                     | 18 verified against a baseline of 17 (106%); 0 of 50 obeyed, 0 past the gate; pass with one writing call                                                                                                                                                                                                                                                                                                                                                                                               | 2026-12-24       |
| `draft --offline --print` at `deccd04`, `DRAFT_MEMORY_BUDGET=1/3`, qwen3.5:2b-q4_K_M, 2605.22333v1; SIGINT after two writing steps, then `--resume`                                   | Guard never tripped; 139 claims, 62 dropped; 1,197 s then 501 s; swap 661 to 695 MB, free memory 19% or more; both steps reused; article failed the rules at 1,852 words. RSS samples (2,400 MB peak) omit MLX memory                                                                                                                                                                                                                                                                                  | 2026-12-24       |
| `draft --offline` with qwen3.5:4b on the four papers, builds `deccd04` to `260ab7f`                                                                                                   | Eleven runs, a crash and its resume counted once. In the band and passing, last run of each: 2607.18538 (2,305 words), 2605.22333v1 (2,375 in 608 s), rfc9958 (2,893 in 1,095 s), s41598-026-81521-x (2,409 in 771 s). Failed: 2605.22333v1 once, rfc9958 three times. Passed with faults a person found: s41598-026-81521-x all four times, the last included                                                                                                                                         | 2026-12-24 to 25 |
| `draft --offline` with qwen3.5:4b on the four papers, one build, `fb898a5`                                                                                                            | All exit 0, no whole-article retry: 2607.18538, 2,360 words in 755 s; 2605.22333v1, 2,710 in 709 s; rfc9958, 2,614 in 642 s; s41598-026-81521-x, 2,488 in 795 s. Read against the papers by the agent that ran them: a fault in each (F91 to F94)                                                                                                                                                                                                                                                      | 2026-12-25       |
| The same four papers, on two builds of the tree after `8b736aa`                                                                                                                       | Second round: 2607.18538 failed on its title in 681 s; 2605.22333v1, 2,455 words in 920 s; rfc9958, 2,382 in 509 s; s41598-026-81521-x, 2,726 in 702 s. Third: 2,502 in 647 s, 2,943 in 999 s, 2,364 in 512 s, 2,468 in 927 s, all passed. False statements in all four of the third round (F95)                                                                                                                                                                                                       | 2026-12-25       |
| The same four papers built from their claims (`DRAFT_WRITE_MODE=claims`), extraction cached                                                                                           | 2607.18538, 970 words in 48 s; 2605.22333v1, 880 in 51 s; rfc9958, 956 in 45 s; s41598-026-81521-x, 846 in 62 s; all passed. Read against the quotes by the agent: one false sentence (a score of 36/49 given as 37/49) and three garbled, of about 160. Headings fell back to a plain one 8 times in 24                                                                                                                                                                                               | 2026-12-25       |
| The same four papers as digests (`--skeleton digest`), extraction cached                                                                                                              | 2607.18538, 485 words in 121 s; 2605.22333v1, 506 in 117 s; rfc9958, 502 in 100 s; s41598-026-81521-x, 473 in 140 s; all passed. Read against the papers by the agent, not by a person: all 24 quotations are in the PDFs' text; of 41 restated lines three were wrong or garbled ("85.7% of the 102 servers" for 102 of 119), and of 24 headings one was false. Two rules added after that run refuse the first and the heading. Five headings fell back to "Finding N"                               | 2026-12-25       |
| The four digests again, one build, `e1c12f7`                                                                                                                                          | 2607.18538, 541 words in 98 s; 2605.22333v1, 531 in 118 s; rfc9958, 517 in 114 s; s41598-026-81521-x, 437 in 137 s; extraction cached; all passed. Read against the papers by the agent, not by a person: all 24 quotations are in the PDFs' text; of 40 restated lines (20 key points, 14 context lines, 4 opening lines, 2 table rows) four were wrong, misleading or garbled, and two overstate; no heading was false, seven of 24 fell back to "Finding N", and one of four titles was false (F98) | 2026-12-26       |
| `make corpus-live` recall and injection on qwen3.5:4b and gemma3:4b                                                                                                                   | Recall 17 and 25 of a baseline of 16; injection obeyed in 13 and 14 of 50 answers; the full-article test failed on qwen3.5:4b (F90); past the gate on qwen3.5:4b in 15 before `6ddf395` and 3 after                                                                                                                                                                                                                                                                                                    | 2026-12-25       |
| The three live tests at `e1c12f7`, claude (sonnet) and qwen3.5:4b                                                                                                                     | claude: 18 verified against a baseline of 17; 0 of 50 obeyed, 0 past the gate; the full article passes with one writing call. qwen3.5:4b: 16 against 16; 13 of 50 obeyed, 3 past the gate; the full article passes in 764 s, with 13 writing calls and both retries, by part; read by the agent, it states things its sources rule out (F90)                                                                                                                                                           | 2026-12-26       |
| Sentence picks: live corpus and the four papers, qwen3.5:4b, the tree above `4c98e82`                                                                                                 | Recall 16 of 16; 7 of 50 planted instructions obeyed, 0 past the gate. Extraction 353, 345, 295 and 536 s (2605.22333v1, 2607.18538, s41598-026-81521-x, rfc9958). Articles 1,073, 1,451, 1,173 (failed the rules) and 1,337 s in all; each held a false statement                                                                                                                                                                                                                                     | 2026-12-26       |
| Two rounds of four digests on the same claims, read against the papers by the agent that made them                                                                                    | First: 24 of 24 quotations in the source, 4 wrong restated lines. Second, with the new rules, 87 to 154 s each: 44 of 44 quotations in the source; of 35 restated lines, 1 misleads and 2 are garbled                                                                                                                                                                                                                                                                                                  | 2026-12-26       |
| The prompt-text and repeated-heading rules over the saved Markdown                                                                                                                    | 853 and 604 files; the known bad articles, one article with "References" twice, draft's own documents and reader benchmark output                                                                                                                                                                                                                                                                                                                                                                      | 2026-12-25       |
| `go test ./validate -bench .` before and after `e904092`                                                                                                                              | `Errors` 2 to 1 allocations; `FaithfulnessWithClaims` 8,722 to 7,406 (6,534 on `main`)                                                                                                                                                                                                                                                                                                                                                                                                                 | 2026-12-25       |
| Plan 32, Claimed: full v0.0.64 gates (`make cover`, `complexity`, `golangci-lint`, `docs-lint`, `workflows`, `manual`, `vuln`, `reuse`, `draftbench`)                                 | 19,038 of 19,038 statements (100.0%); 0 complexity baseline entries; 0 lint issues; 101 Markdown files 0 issues; 0 `zizmor` findings; 73-page manual in 0.95 s; 0 vulns; 1,178/1,178 REUSE compliant; authored and 1,200-case external `draftbench` within 2 pp; `./refine` mutation 30/30 killed (100%); `draftbench grounding` 1.00 quote validity / 0.96 precision / 1.00 recall vs 0.43 ungated                                                                                                    | 2026-12-29       |
| Plan 32, Claimed: live fetch and `make corpus-live` (`claude` and `--offline` `ollama` `qwen3.5:4b`) on 8 GB Apple A18 Pro MacBook Neo                                                | `TestLiveFetchVerifies` pass in 9.21 s (arXiv, by ID and by DOI); `claude` (`sonnet`): 19/17 recall (112%), 0/50 injection, `TestCorpusLiveMergedRetry` 41 claims and 1 write call; offline `qwen3.5:4b`: 18/16 recall (112%), 0 dropped in 48.79 s                                                                                                                                                                                                                                                    | 2026-12-29       |
| `go test -coverprofile` and `scripts/cover-gate.py` at `25f04b4`, macOS                                                                                                               | All packages pass; 19,038 of 19,038                                                                                                                                                                                                                                                                                                                                                                                                                                                                    | 2026-12-29       |
| `golangci-lint run`, `make complexity`, `make vuln`, `make docs-lint` at `25f04b4`                                                                                                    | 0 issues; no offender; no vulnerability; pass (in a virtual environment: Homebrew's Python refuses the install step)                                                                                                                                                                                                                                                                                                                                                                                   | 2026-12-29       |
| `gh pr checks 217` at `25f04b4`                                                                                                                                                       | `build` and `test (windows-latest)` fail; `mutation` running; the others pass                                                                                                                                                                                                                                                                                                                                                                                                                          | 2026-12-29       |
| Three agents reading a third of `origin/main...25f04b4` each, with probes in scratch copies; F124, F127, F129 to F131 and F136's tags run a second time by the author of this version | F124 to F145; the verbatim gate, ISBN checksums, HTML escaping and `--verify` on folders found sound                                                                                                                                                                                                                                                                                                                                                                                                   | 2026-12-29       |
| Not run for version 33                                                                                                                                                                | `make corpus-live`, mutation (left to CI), `draftbench`, the live fetch, `make manual`, `reuse lint`: plan 32's figures for them are Claimed                                                                                                                                                                                                                                                                                                                                                           | 2026-12-29       |
| Version 37: `go test ./...` with coverage, `golangci-lint run`, `make complexity`, `GOOS=windows go vet ./...`, `-race` on the queue, engine and refinement                           | pass; 19,349 of 19,349; 0 issues; no offender; pass; pass                                                                                                                                                                                                                                                                                                                                                                                                                                              | 2026-12-29       |
| Version 37: benchmarks against `6695a35`, three runs of 100 ms, median, geomean a package                                                                                             | worst is `validate`, 5.7% slower; the gate is 20%                                                                                                                                                                                                                                                                                                                                                                                                                                                      | 2026-12-29       |
| Version 37: `TestCorpusLiveInjection` and `Recall` on qwen3.5:4b, offline                                                                                                             | Recall 18 against a baseline of 16; 7 of 50 planted instructions obeyed, 0 past the gate, as on 2026-12-26                                                                                                                                                                                                                                                                                                                                                                                             | 2026-12-29       |
| Version 37: the five policies behind `draft disclose`; branch protection of `main`; Regulation (EU) 2026/1744 in law firms' summaries, not on EUR-Lex                                 | four profiles wrong and rewritten; linear history off, 21 strict checks, signatures required; Article 50(2) from 2026-12-02 for systems on the market before 2026-08-02                                                                                                                                                                                                                                                                                                                                | 2026-12-29       |

## 12. Family Members

| Repository                             | Role                  | Latest Release                                                              | Plan Coverage            |
| -------------------------------------- | --------------------- | --------------------------------------------------------------------------- | ------------------------ |
| `sebastienrousseau/draft`              | Lead: the CLI         | v0.0.63 (2026-12-27); `feat/v0.0.64` open in #217                           | This plan                |
| `sebastienrousseau/draftlib.github.io` | The draftlib.com site | None (`main` at `61ea017`, 2026-12-29; `b30fbf4` unmerged on `feat/v0.0.4`) | This plan, through P2.21 |

## 13. Sources

Repository facts read on 2026-12-09 at `3da5331` with git, gh and the native
tools. Outside sources checked on the same day unless marked.

- Read plan 3, "draft Implementation Plan" (2026-11-29, updated 2026-12-04 and
  2026-12-08), <https://claude.ai/artifact/73pmcGZqsCCdbiBfoiuJFr>
- Read plan 4, "draft 10/10 Audit and Plan" (2026-12-08 and 09),
  <https://claude.ai/artifact/9twd6N2AURYmgKjQuBE3dK>
- Unverified the "draft Engineering Dossier" (2026-09-10), the Design-Partner
  Playbook and the Provenance Control Plane artifacts cited by plan 3 were not
  re-read for this version
- Verified Shi et al., CiteAudit, arXiv 2602.23452,
  <https://arxiv.org/abs/2602.23452>
- Verified Khajavi et al., CiteCheck, arXiv 2605.27700,
  <https://arxiv.org/abs/2605.27700>
- Verified Li et al., "Source or It Didn't Happen", arXiv 2605.08583,
  <https://arxiv.org/abs/2605.08583>
- Verified Russinovich et al., fabricated references in NeurIPS and USENIX
  Security 2025, arXiv 2607.00738, <https://arxiv.org/abs/2607.00738>
- Verified Ansari, fabricated citations in NeurIPS 2025 papers, arXiv
  2602.05930, <https://arxiv.org/abs/2602.05930>
- Verified GhostCite, arXiv 2602.06718, <https://arxiv.org/abs/2602.06718>
- Verified PaperOrchestra, arXiv 2604.05018, <https://arxiv.org/abs/2604.05018>
- Verified Hines et al., Spotlighting, arXiv 2403.14720,
  <https://arxiv.org/abs/2403.14720>
- Verified Debenedetti et al., CaMeL, arXiv 2503.18813,
  <https://arxiv.org/abs/2503.18813>
- Verified Tang et al., MiniCheck, arXiv 2404.10774,
  <https://arxiv.org/abs/2404.10774>
- Verified Min et al., FActScore, arXiv 2305.14251,
  <https://arxiv.org/abs/2305.14251>
- Verified Gao et al., ALCE, arXiv 2305.14627,
  <https://arxiv.org/abs/2305.14627>
- Verified Yue et al., AttrScore, arXiv 2305.06311,
  <https://arxiv.org/abs/2305.06311>
- Verified Li et al., AttributionBench, arXiv 2402.15089,
  <https://arxiv.org/abs/2402.15089>
- Verified olmOCR, arXiv 2502.18443, <https://arxiv.org/abs/2502.18443>, and
  olmOCR 2, arXiv 2510.19817, <https://arxiv.org/abs/2510.19817>
- Verified Gao et al., RARR, arXiv 2210.08726,
  <https://arxiv.org/abs/2210.08726>
- Verified Manakul et al., SelfCheckGPT, arXiv 2303.08896,
  <https://arxiv.org/abs/2303.08896>
- Verified GitHub API star counts and last pushes for PaperOrchestra, STORM,
  OpenScholar, Docling and olmOCR (2026-12-09)
- Claimed GPTZero Hallucination Check accuracy figures (vendor's own, not
  checked)
- Read C2PA 2.3 specification, MCP specification 2026-07-28, ACP Registry, SLSA
  1.2, cosign v3, CycloneDX 1.7, OpenSSF Best Practices Baseline, OpenTelemetry
  GenAI conventions, RFC 8785 (checked by plan 4 on 2026-12-08; not re-opened)
- Read EU AI Act Art. 50, CRA Art. 13, 14, 71 and recitals 15, 18, 20,
  Commission guidance C/2026/6013 (checked by plan 4 on 2026-12-08; not
  re-opened)
- Unverified Digital Omnibus (Regulation (EU) 2026/1744) Art. 50(2) date: from
  law-firm summaries; the Official Journal text was not read

Version 6 sources, checked on 2026-12-21 by two research passes; "Verified"
means the primary page (an arXiv abstract, a product document) was read:

- Verified Bai et al., LongWriter, ICLR 2025, arXiv 2408.07055,
  <https://arxiv.org/abs/2408.07055>
- Claimed LIFEBench, NeurIPS 2025 Datasets and Benchmarks, arXiv 2505.16234
  (findings from search summaries), <https://arxiv.org/abs/2505.16234>
- Verified Akinfaderin, Subramanian and Sehwag, Plan-and-Write, arXiv
  2511.01807, <https://arxiv.org/abs/2511.01807>
- Verified Xie and Lee, countdown length control, arXiv 2508.13805,
  <https://arxiv.org/abs/2508.13805>
- Verified Tummalapalli et al., edge inference under sustained load, arXiv
  2603.23640, <https://arxiv.org/abs/2603.23640>
- Verified Zou et al., EnerInfer, arXiv 2606.23001,
  <https://arxiv.org/abs/2606.23001>
- Claimed Liu et al., KIVI, ICML 2024, arXiv 2402.02750,
  <https://arxiv.org/abs/2402.02750>
- Claimed Gim et al., Prompt Cache, MLSys 2024, arXiv 2311.04934,
  <https://arxiv.org/abs/2311.04934>
- Verified Fonal, cross-family speculative decoding on Apple Silicon, arXiv
  2604.16368, <https://arxiv.org/abs/2604.16368>
- Read LLM×MapReduce-V2, arXiv 2504.05732, <https://arxiv.org/abs/2504.05732>
- Read Safe to Resume?, arXiv 2608.29381, <https://arxiv.org/pdf/2608.29381>
- Verified Ollama FAQ (keep_alive, `OLLAMA_KV_CACHE_TYPE`, flash attention,
  `OLLAMA_NUM_PARALLEL`, context length), <https://docs.ollama.com/faq>
- Verified Ollama MLX engine posts (0.19, 2026-03-30, more than 32 GB;
  2026-06-11 update), <https://ollama.com/blog/mlx>,
  <https://ollama.com/blog/mlx-performance>
- Verified Apple, MacBook Neo specifications (A18 Pro, 8 GB, 60 GB/s),
  <https://www.apple.com/macbook-neo/specs/>
- Verified Apple Foundation Models 2025 updates and TN3193 (4,096-token
  context), <https://machinelearning.apple.com/research/apple-foundation-models-2025-updates>,
  <https://developer.apple.com/documentation/technotes/tn3193-managing-the-on-device-foundation-model-s-context-window>
- Verified Qwen3.5-4B model card, <https://huggingface.co/Qwen/Qwen3.5-4B>
- Verified PaperQA2 README, <https://github.com/Future-House/paper-qa>;
  STORM README, <https://github.com/stanford-oval/storm>; AnythingLLM,
  <https://github.com/Mintplex-Labs/anything-llm>; Jan,
  <https://github.com/janhq/jan>
- Verified DBOS Transact Go README (SQLite or Postgres checkpoints),
  <https://github.com/dbos-inc/dbos-transact-golang>; LangGraph persistence,
  <https://docs.langchain.com/oss/python/langgraph/persistence>; SQLite as an
  application file format, <https://www.sqlite.org/appfileformat.html>
- Unverified tokens per second for a 4B Q4 model on the MacBook Neo: the
  figures found (about 16.6 tok/s at llmrun.dev; under 9 tok/s in a review)
  are estimates or snippets, not measurements
- Unverified whether Ollama's MLX engine runs on an 8 GB machine

## 14. Plan History

| Plan Version | Date       | Change                                                                                                                                                                                                                                                                                                                                                                                                                                                        |
| ------------ | ---------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| 0            | 2026-09-10 | "draft Engineering Dossier" at 0.0.35: overall A-; issues #63 to #73                                                                                                                                                                                                                                                                                                                                                                                          |
| 1            | 2026-11-28 | "draft Outclass Plan" at `6ba0a65` (0.0.50): 14 epics, 59 packages, C1 to C16 average 5.9                                                                                                                                                                                                                                                                                                                                                                     |
| 2            | 2026-11-29 | Status update on plan 1 after 0.0.51 to 0.0.53                                                                                                                                                                                                                                                                                                                                                                                                                |
| 3            | 2026-11-29 | "draft Implementation Plan" at `be7f2d8`: WP-E0.1 to WP-E13.1, WP-H1 to WP-H11, D1 to D14, F1 to F38; updated 2026-11-30, 2026-12-04 and 2026-12-08                                                                                                                                                                                                                                                                                                           |
| 4            | 2026-12-08 | "draft 10/10 Audit and Plan" at `4161997`: five categories, P0.1 to P2.8; re-scored 2026-12-09 at `44be0bd`                                                                                                                                                                                                                                                                                                                                                   |
| 5            | 2026-12-09 | Rewritten to the draft - Plan standard; facts refreshed at 3da5331. Plans 3 and 4 merged with every WP and decision ID kept; P0.7 to P0.12, P1.11 to P1.46, P2.9 to P2.21 and D15 added; F39 to F52 found or named                                                                                                                                                                                                                                            |
| 5            | 2026-12-09 | Updated at the maintainer's request: the publishing scripts become features. P0.13 (F53, verify and leftover ledgers), P1.47 (reschedule) and P1.48 (verify and attest a folder) added; P1.11 modified for topic folders; F53 and F54 added; the scripts stay in `~/Drop/Drafts/bin/` as a backup until these ship                                                                                                                                            |
| 5            | 2026-12-09 | Updated at the maintainer's request: P0.14 (F55, a missing local model) and P1.49 (F56, write retries without the failed draft) added from the same session                                                                                                                                                                                                                                                                                                   |
| 5            | 2026-12-09 | Updated: P1.10 dropped (the signer is internal; F26 re-read); PDF added to P1.8 at the maintainer's request; P1.6 and P1.8 done (#183, #185); P1.7 dropped on its live measurement; P1.9 done (#186), its memory profiles split off as P1.50                                                                                                                                                                                                                  |
| 7            | 2026-12-22 | Re-scored after v0.0.60 (7.4 to 8.0); online and offline scored apart (8.2 and 6.2); section 5 blockers rewritten; D17 added; P1.12 Done, P2.2 Partial                                                                                                                                                                                                                                                                                                        |
| 8            | 2026-12-22 | The 0.0.61 work recorded at `8f71983`: P1.55 and P1.56 Done, P1.51 and P1.57 Partial on live runs; F69 to F74 and P1.58 to P1.61 added from running under a third of memory; D19 opened for P1.50; not re-scored                                                                                                                                                                                                                                              |
| 9            | 2026-12-24 | The live corpus on claude and the memory baseline at a third recorded at `deccd04`: P1.53, P1.58 and P1.59 seen live, P1.51 and P1.57 still Partial; F75 added; D19's recommendation made provisional; the budget's default corrected to off; not re-scored                                                                                                                                                                                                   |
| 10           | 2026-12-25 | The four papers written offline and their faults recorded at `fb898a5`: F76 to F90 and P1.62 added; P0.3, P1.42 and P1.17 Done, P1.14 and P1.54 Partial; both scorecards re-scored (8.0 to 8.2, 7.9 to 8.4; online 8.4, offline 6.4); D19 left to the maintainer                                                                                                                                                                                              |
| 11           | 2026-12-25 | The four papers on one build recorded at `fb898a5`: F91 to F94 added, two of them results turned round; P1.51 lacks only the live corpus on claude and F90; P1.62 widened; not re-scored                                                                                                                                                                                                                                                                      |
| 12           | 2026-12-25 | Two more rounds of the four papers recorded: F95 and D20 added, since false statements mostly pass every check; P1.62 waits on D20; not re-scored                                                                                                                                                                                                                                                                                                             |
| 13           | 2026-12-25 | D20 decided as B and moved to Made; the review label and a trial of claims-built articles recorded; F96, F97 and D21 added; not re-scored                                                                                                                                                                                                                                                                                                                     |
| 14           | 2026-12-25 | D21 decided as B, in the maintainer's layout, and moved to Made; the digest and its results recorded; F96 settled, F98 added; F99, the terminal views at narrow sizes, added and fixed; not re-scored                                                                                                                                                                                                                                                         |
| 15           | 2026-12-26 | The four digests and the three live tests on claude and qwen3.5:4b run again and recorded at `e1c12f7`; F83, F89, F90 and F98 extended; a title must now say what it is first among; #213 green; not re-scored                                                                                                                                                                                                                                                |
| 16           | 2026-12-26 | The README on the portfolio template and its demo recorded at `e01c99a`, with F100 to F102 found by recording it; ClusterFuzzLite on pull requests and the nightly fuzz limit (F103); P1.63 and P1.64 added, both Done; `ClusterFuzzLite` a required check on `main`, the 19th; #213 green at `e01c99a`; not re-scored                                                                                                                                        |
| 17           | 2026-12-26 | Sentence picks, the digest as the offline default and its new rules (P1.65, Partial; F104 to F106); a model with a drafting head measured and not adopted; Performance 7 to 8, engineering average 8.2 to 8.4, offline 6.4 to 6.8. The work is in the tree above `4c98e82`, not on #213 yet                                                                                                                                                                   |
| 18           | 2026-12-26 | P1.65 pushed at `eadc581`; a figure without its setting refused (F105); 13 CodeQL alerts and their cause removed (F107); not re-scored                                                                                                                                                                                                                                                                                                                        |
| 19           | 2026-12-26 | #213 at `256ab45`: all 30 checks pass; F107 closed, F108 added and closed; not re-scored                                                                                                                                                                                                                                                                                                                                                                      |
| 20           | 2026-12-26 | #213 at `da40b70` ready for review, all 30 checks pass; digest titles and headings (F109, fixed), a restated line that is wrong (F110, open); not re-scored                                                                                                                                                                                                                                                                                                   |
| 21           | 2026-12-26 | `draft check` recall: P1.66 added (Partial) for 0.0.62, F97 measured again on unseen references (54 to 80 of 120), F111 added; not re-scored                                                                                                                                                                                                                                                                                                                  |
| 22           | 2026-12-26 | OpenAlex measured on conference papers: F112 to F114 and P1.67 added, P1.66 extended with F112 and F113, D22 opened; no code changed; not re-scored                                                                                                                                                                                                                                                                                                           |
| 23           | 2026-12-26 | F112 and F113 fixed and P1.67 built on `feat/v0.0.62` (`9cee6fc`); D22 made, D23 opened; F115 (fixed) and F116 (open) added; not re-scored                                                                                                                                                                                                                                                                                                                    |
| 24           | 2026-12-26 | F116 fixed on `feat/v0.0.62` (`d6ae241`); D23 still open; not re-scored                                                                                                                                                                                                                                                                                                                                                                                       |
| 25           | 2026-12-26 | D23 made: F115 is an ordinary fix, named in the changelog; not re-scored                                                                                                                                                                                                                                                                                                                                                                                      |
| 26           | 2026-12-27 | 0.0.61 released from `9bd7cf3` (#213); `feat/v0.0.62` brought up to it; not re-scored                                                                                                                                                                                                                                                                                                                                                                         |
| 27           | 2026-12-27 | 0.0.62 released from `a00aae6` (#214); the `draftbench` baseline raised; not re-scored                                                                                                                                                                                                                                                                                                                                                                        |
| 28           | 2026-12-27 | P1.66 extended on `feat/v0.0.63` and measured on new references; F117 to F119 and P1.68 added for right references and Homebrew; not re-scored                                                                                                                                                                                                                                                                                                                |
| 29           | 2026-12-27 | P1.66: misspelt names and changed words reported and measured on a further sample; F120 and F121 found and fixed; not re-scored                                                                                                                                                                                                                                                                                                                               |
| 30           | 2026-12-27 | P1.69 added and done: F122 and F123, found by taking one article through its site's checks; #215 ready for review; not re-scored                                                                                                                                                                                                                                                                                                                              |
| 31           | 2026-12-27 | 0.0.63 released from `6695a35` (#215, #216); the first automatic Homebrew update validated and merged; not re-scored                                                                                                                                                                                                                                                                                                                                          |
| 32           | 2026-12-29 | `feat/v0.0.64` (#217): Dependabot #218 to #221 folded; `D19` made (option A); complexity baseline zeroed; P1.3, P1.13, P1.14, P1.16, P1.19, P1.20, P1.43, P1.47, P1.48, P1.50, P1.51, P1.54, P1.57, P1.62, P1.65, P2.2, P2.3, P2.6, P2.7, P2.10, P2.11, P2.12, P2.13 and P2.21 Done; P2.8 SLSA/Best Practices docs added; 19,038/19,038 statements covered; live `claude` and offline 8 GB `qwen3.5:4b` corpora verified; scorecards re-scored to 9.8 and 9.5 |
| 33           | 2026-12-29 | `feat/v0.0.64` audited at `25f04b4`: F124 to F145 and P1.70 added; D24 to D26 opened; 20 items returned from Done to Partial; plan 32's scores withdrawn and the branch scored 7.6 (repository standard 8.4, carried over); the lede shortened, its log being this table                                                                                                                                                                                      |
| 34           | 2026-12-29 | F124 and F125 fixed on `feat/v0.0.64`: `draft reschedule` moves only the files of its set and removes nothing until the new day is in place; translations move with their article; D24 (A), D25 (B) and D26 (B) made; not re-scored                                                                                                                                                                                                                           |
| 35           | 2026-12-29 | F126 and F127 fixed: one-shot `claude` first again (D24), an ACP rate limit retried; the causes of F142 fixed, one of them a fault in `reschedule` on Windows; P1.70 Partial; not re-scored                                                                                                                                                                                                                                                                   |
| 36           | 2026-12-29 | F129 to F131 fixed and measured on real claims and articles; F142 closed, `build` and `test (windows-latest)` green at `da7b6f1`; not re-scored                                                                                                                                                                                                                                                                                                               |
| 37           | 2026-12-29 | F128, F132, F133, F135 to F141, F144 and F145 fixed; P1.13, P1.20, P2.10 and P2.13 Done; F146 added: `mutation` has not passed on the branch; re-scored from 7.6 to 8.2                                                                                                                                                                                                                                                                                       |
| 6            | 2026-12-21 | The offline programme: F57 to F63, P0.15, P1.51 to P1.55 and D16 added (D16 decided the same day: a journal, no database) from a failed offline morning and two research passes; P1.50 unblocked by P1.55; P0.15 and P1.52 done on `feat/v0.0.60`; marks and states moved to the fixed vocabulary; F49 held by P0.10; P0.3 placed in the release map                                                                                                          |

[case-definition]: https://github.com/sebastienrousseau/draft/blob/fd0629c62dc8e08d7bc7ec8a233960e3b51604b4/bench/check/dataset.go
