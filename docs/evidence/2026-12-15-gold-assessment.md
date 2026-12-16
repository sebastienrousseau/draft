# Silver and Gold assessment, 2026-12-15

This assessment extends the [67 passing criteria](2026-12-15-best-practices.md)
through all 55 Silver and 23 Gold entries. The [official criteria source][criteria]
is pinned to its inspected commit. These are evidence dispositions for review,
not submitted portal answers or a claim that any badge has been awarded.

## Verified blockers

GitHub reports one human contributor (`sebastienrousseau`, 290 contributions),
one bot (`dependabot[bot]`, 11 contributions), and one collaborator with
administrative access. Bots and coding agents do not establish the required
second significant unassociated contributor or maintainer continuity.

The current release PR has no independent human approval. Requiring one
approving review enforces a gate; it does not establish Gold’s historical
two-person review ratio. The last inspected external Scorecard is 8.5.

Exact Go statement coverage is 14,419/14,419. The installed native Go coverage
tool exposes set, count and atomic statement modes; it does not supply an
80% branch-coverage observation. Mutation efficacy does not substitute for
branch coverage. The published Linux/amd64 executable has now been independently
rebuilt byte-for-byte from its exact source; other artifact scopes remain unverified.

Personal expertise, account/2FA configuration, legal terms and certifications
remain for the human to confirm. No portal session is connected.

## Evidence dispositions

## Silver

| Criterion | Class | Evidence | Disposition |
| --- | --- | --- | --- |
| `achieve_passing` | MUST | No verified passing badge | Unmet prerequisite |
| `contribution_requirements` | MUST | CONTRIBUTING.md and AGENTS.md | Evidence prepared |
| `dco` | SHOULD | DCO and signed-off commit trailers | Evidence prepared |
| `governance` | MUST | GOVERNANCE.md | Evidence prepared |
| `code_of_conduct` | MUST | CODE_OF_CONDUCT.md | Evidence prepared |
| `roles_responsibilities` | MUST | Review the documented implementation and operational history | Unverified: exact criterion review required |
| `access_continuity` | MUST | Only one human collaborator observed | Owner action required |
| `bus_factor` | SHOULD | One human collaborator observed | Unmet: appoint and establish a second capable maintainer |
| `documentation_roadmap` | MUST | docs/IMPLEMENTATION-PLAN.md | Evidence prepared |
| `documentation_architecture` | MUST | docs/ARCHITECTURE.md and docs/adr | Evidence prepared |
| `documentation_security` | MUST | SECURITY.md and docs/RELEASE_SECURITY.md | Evidence prepared |
| `documentation_quick_start` | MUST | README.md | Evidence prepared |
| `documentation_current` | MUST | Strict manual and docs-lint CI checks | Evidence prepared |
| `documentation_achievements` | MUST | Review the documented implementation and operational history | Unverified: exact criterion review required |
| `accessibility_best_practices` | SHOULD | Review the documented implementation and operational history | Unverified: exact criterion review required |
| `internationalization` | SHOULD | Review the documented implementation and operational history | Unverified: exact criterion review required |
| `sites_password_security` | MUST | Review the documented implementation and operational history | Unverified: exact criterion review required |
| `maintenance_or_update` | MUST | Review the documented implementation and operational history | Unverified: exact criterion review required |
| `report_tracker` | MUST | Review the documented implementation and operational history | Unverified: exact criterion review required |
| `vulnerability_report_credit` | MUST | Review the documented implementation and operational history | Unverified: exact criterion review required |
| `vulnerability_response_process` | MUST | Review the documented implementation and operational history | Unverified: exact criterion review required |
| `coding_standards` | MUST | AGENTS.md and CONTRIBUTING.md | Evidence prepared |
| `coding_standards_enforced` | MUST | Required lint, format and complexity jobs | Evidence prepared |
| `build_standard_variables` | MUST | Review the documented implementation and operational history | Unverified: exact criterion review required |
| `build_preserve_debug` | SHOULD | Review the documented implementation and operational history | Unverified: exact criterion review required |
| `build_non_recursive` | MUST | Review the documented implementation and operational history | Unverified: exact criterion review required |
| `build_repeatable` | MUST | Review the documented implementation and operational history | Unverified: exact criterion review required |
| `installation_common` | MUST | Native install and published-package CI contracts | Evidence prepared |
| `installation_standard_variables` | MUST | GNUmakefile staged install contract | Evidence prepared |
| `installation_development_quick` | MUST | Review the documented implementation and operational history | Unverified: exact criterion review required |
| `external_dependencies` | MUST | Review the documented implementation and operational history | Unverified: exact criterion review required |
| `dependency_monitoring` | MUST | Dependabot, native vulnerability and workflow checks | Evidence prepared |
| `updateable_reused_components` | MUST | Review the documented implementation and operational history | Unverified: exact criterion review required |
| `interfaces_current` | SHOULD | Review the documented implementation and operational history | Unverified: exact criterion review required |
| `automated_integration_testing` | MUST | Native CLI, offline-container, Action and package jobs | Evidence prepared |
| `regression_tests_added50` | MUST | Review the documented implementation and operational history | Unverified: exact criterion review required |
| `test_statement_coverage80` | MUST | 14,419/14,419 statements | Evidence prepared |
| `test_policy_mandated` | MUST | AGENTS.md and exact-coverage gates | Evidence prepared |
| `tests_documented_added` | MUST | Review the documented implementation and operational history | Unverified: exact criterion review required |
| `warnings_strict` | MUST | Lint and strict manual gate | Evidence prepared |
| `implement_secure_design` | MUST | Review the documented implementation and operational history | Unverified: exact criterion review required |
| `crypto_weaknesses` | MUST | Review the documented implementation and operational history | Unverified: exact criterion review required |
| `crypto_algorithm_agility` | SHOULD | Review the documented implementation and operational history | Unverified: exact criterion review required |
| `crypto_credential_agility` | MUST | Review the documented implementation and operational history | Unverified: exact criterion review required |
| `crypto_used_network` | SHOULD | Loopback local services and guarded HTTPS fetches | Review default protocols against the exact Gold criterion |
| `crypto_tls12` | SHOULD | Go TLS clients and signing verification | Verify every relevant client minimum before answering Met |
| `crypto_certificate_verification` | MUST | Review the documented implementation and operational history | Unverified: exact criterion review required |
| `crypto_verification_private` | MUST | Review the documented implementation and operational history | Unverified: exact criterion review required |
| `signed_releases` | MUST | Verified checksum signatures and build attestations | Evidence prepared |
| `version_tags_signed` | SUGGESTED | Verified annotated v0.0.59 SSH signature | Evidence prepared |
| `input_validation` | MUST | Guarded fetch, source fencing and parser fuzz tests | Evidence prepared |
| `hardening` | SHOULD | Review the documented implementation and operational history | Unverified: exact criterion review required |
| `assurance_case` | MUST | Review the documented implementation and operational history | Unverified: exact criterion review required |
| `static_analysis_common_vulnerabilities` | MUST | Review the documented implementation and operational history | Unverified: exact criterion review required |
| `dynamic_analysis_unsafe` | MUST | Review the documented implementation and operational history | Unverified: exact criterion review required |

## Gold

| Criterion | Class | Evidence | Disposition |
| --- | --- | --- | --- |
| `achieve_silver` | MUST | No verified Silver badge | Unmet prerequisite |
| `bus_factor` | MUST | One human collaborator observed | Unmet: appoint and establish a second capable maintainer |
| `contributors_unassociated` | MUST | One human contributor observed | Unmet: needs real significant independent contribution |
| `copyright_per_file` | MUST | REUSE checks, including per-file sidecars where applicable | Owner must check exact Gold applicability |
| `license_per_file` | MUST | REUSE checks, including per-file sidecars where applicable | Owner must check exact Gold applicability |
| `repo_distributed` | MUST | Public Git repository | Evidence prepared |
| `small_tasks` | MUST | No open issues; no new-contributor task catalogue verified | Unverified |
| `require_2FA` | MUST | Personal repository and account settings | Human confirmation and enforcement evidence required |
| `secure_2FA` | SHOULD | Account authentication method | Human confirmation required |
| `code_review_standards` | MUST | AGENTS.md and CONTRIBUTING.md; one required approval | Evidence prepared; reviewer must confirm practice |
| `two_person_review` | MUST | No independent human review recorded for PR 207 | Unmet: demonstrate the actual review ratio |
| `build_reproducible` | MUST | Published Linux/amd64 binary independently rebuilt byte-for-byte with Go 1.27.5 | Evidence prepared for this target; other artifacts unverified |
| `test_invocation` | MUST | make check and native Go tests | Evidence prepared |
| `test_continuous_integration` | MUST | Required GitHub Actions checks | Evidence prepared |
| `test_statement_coverage90` | MUST | 14,419/14,419 statements | Evidence prepared |
| `test_branch_coverage80` | MUST | Native statement coverage and mutation tests | Unverified: requires a branch-coverage measurement |
| `crypto_used_network` | MUST | Loopback local services and guarded HTTPS fetches | Review default protocols against the exact Gold criterion |
| `crypto_tls12` | MUST | Go TLS clients and signing verification | Verify every relevant client minimum before answering Met |
| `hardened_site` | MUST | Approved preview returns HTTP 200, exact built bytes and CSP/HSTS/`nosniff` headers | Preview evidence prepared; production endpoint remains unverified |
| `security_review` | MUST | Security boundary docs and automated analysis | Unverified: qualified review and dated report required |
| `hardening` | MUST | Review the documented implementation and operational history | Unverified: exact criterion review required |
| `dynamic_analysis` | MUST | Race, fuzz and mutation evidence | Evidence prepared; verify criterion scope |
| `dynamic_analysis_enable_assertions` | SHOULD | Go test assertions and race/fuzz runs | Evidence prepared; verify criterion scope |

## Completion path

1. Resolve every Passing and Silver prerequisite with evidence before claiming
   Gold. Human confirmations and genuine contributors cannot be manufactured.
2. Fill the authenticated portal only with substantiated answers. Keep unknown
   and unmet fields explicit and leave personal certifications for the owner.
3. Verify the live awarded badge and public project URL after submission.

[criteria]: https://github.com/coreinfrastructure/best-practices-badge/blob/ec0a6922e30f64ed4cafd65db31073bba67754b2/criteria/criteria.yml

## Independently rebuilt release executable

The verified published 0.0.59 Linux/amd64 executable and an independent rebuild
have SHA-256 `830021e4b29233bc260b8463834ca0fea69b9de61efa3d867bb8fd4cfeacad41`.
Both files compare byte-for-byte. Source commit is
`8e4cee5fa2b45f38826d3173073be30aa0bc7c11`; the rebuilt target is Linux/amd64,
with Go 1.27.5, `CGO_ENABLED=0`, `-trimpath` and linker flags
`-s -w -X main.version=0.0.59`. The rebuild host was macOS/arm64.
The [raw proof record][repro-proof] retains the exact scope and metadata.

This verifies one executable. It does not establish reproducibility of tar/zip
compression, the Windows builds or signed/notarised macOS artifacts.

[repro-proof]: https://github.com/sebastienrousseau/draft/blob/feat/v0.0.60/docs/evidence/2026-12-16-reproducibility.json

## Live preview security evidence

[Website deployment run 49739645959][preview-proof] verifies the approved
preview at signed source `b817f461e37e3ceb701ea9d261cd791c8fa3ccc1`.
Both `/` and `/llms.txt` return HTTP 200 and match the built files exactly.
The homepage supplies CSP, HSTS and `X-Content-Type-Options: nosniff`.
Their SHA-256 digests are:

```text
ab76412d7e75b04c3cc8b3e93fc24a158917fd7c1097e1c6c353e59af262d314  /
c37c4c1cb0ad835801831d7f3eb5a5ee493d7cc8c89f4dc74844c197fe107232  /llms.txt
```

This evidence covers the approved preview. It does not verify the production
endpoint or establish that every Gold site-hardening condition is satisfied.
The preceding request returned HTTP 403; the next run succeeded with a declared
verification user agent. Its cause remains unconfirmed; no access control was
changed or bypassed.

[preview-proof]: https://github.com/sebastienrousseau/draftlib.github.io/actions/runs/49739645959
