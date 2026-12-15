# P2.1 execution, 2026-12-15

Deliver reproducible checker measurements, support scoring and a nightly
regression gate on the existing `feat/v0.0.60` branch and PR #206.

## Baseline

The branch starts at `2e96c21`; PR #206 is open and unmerged. Repository health
has zero issues, dependency PRs or security alerts. `make check` and lint pass.
The native vulnerability audit passes against the official database mirrored
locally to work around a Go HTTPS connection failure. No dependencies are added.

## Decisions

- Each case names its task: fabrication, reference error or contextual support.
  A wrong year or identifier is not automatically a nonexistent publication.
- Preserve the initial fabrication loader API. Extend its JSONL format with
  explicit task and gold fields; unsupported source labels fail closed.
- Commit source URLs, revisions, digests, labels and attribution, without
  redistributing external source text. Keep downloaded inputs in verified caches.
- CiteAudit currently has no repository licence. Record it as unavailable for
  reuse; use the plan's authored fallback rather than inventing permission.
- Nightly CI measures keyless bibliographic checking and a deterministic
  verbatim-proposal support baseline. A real Codex support comparison runs
  locally and is reported separately, with its backend and scope stated.
- This work prepares reviewable code and results. PR merge and software release
  remain maintainer actions.

## Steps

| Step | Action | Done-condition | Verification |
| --- | --- | --- | --- |
| 1 | Pin reviewed external sources and their label mappings | Every enabled input has an immutable URL, digest and licence evidence; excluded inputs have an exact reason | Source catalogue validation and fetch digest tests |
| 2 | Extend case loading and score all three tasks | Explicit task gold, per-source confusion counts, support strata and confidence intervals; missing predictions cannot change denominators | Red/green loader and scoring tests, native fuzzing |
| 3 | Run actual native checker and support decisions | Predictions come from product rules and independent inputs, not gold; unavailable services are reported explicitly | End-to-end tests with fixed source services and reversed gold |
| 4 | Add a bounded CLI and input cache | One command prepares, evaluates and compares pinned cases; digest mismatch, malformed input and missing baseline fail | CLI integration, resource-limit and cache tests |
| 5 | Measure and record results | External per-set results and authored regression results state their scope, source hashes and backend; shortfalls are published | Actual checker runs, real Codex support sample, exported reports |
| 6 | Enforce nightly regression checking | A two-percentage-point drop fails; source changes and missing cases cannot silently pass; reports are uploaded by CI | Deliberate regression rejection, workflow audit and a manual workflow run |
| 7 | Complete review evidence | Exact 100% statement coverage, performance and required CI checks pass; plan and PR describe the final implementation | Repository gates, full mutation and live corpus, signed commits and PR readback |

## Verification constraints

Retain the existing complexity ceilings, 100% unit statement coverage and
performance limits. Do not convert timeouts into mutant kills, add suppressions,
change licensing notices or reduce existing gate scope. Dataset results are
measurements of the stated task and backend, not a general accuracy claim.
