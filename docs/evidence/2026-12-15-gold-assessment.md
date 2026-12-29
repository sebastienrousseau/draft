# Silver and Gold assessment, 2026-12-15

This assessment extends the [67 passing criteria](2026-12-15-best-practices.md)
through all 55 Silver and 23 Gold entries. The [official criteria source][criteria]
is pinned to its inspected commit. These are evidence dispositions for review,
not submitted portal answers or a claim that any badge has been awarded.

The [maintainer's release exception](2026-12-16-maintainer-deferrals.md)
permits 0.0.60 with the documented verification and human/Gold deferrals.
Existing connection defaults are explicitly retained. That decision does not
satisfy unmet Gold criteria or change the actual scorecard ratings.

## Verified blockers

GitHub reports one human contributor (`sebastienrousseau`, 290 contributions),
one bot (`dependabot[bot]`, 11 contributions), and one collaborator with
administrative access. Bots and coding agents do not establish the required
second significant unassociated contributor or maintainer continuity.

The current release PR has no independent human approval. Requiring one
approving review enforces a gate; it does not establish Gold’s historical
two-person review ratio. The last inspected external Scorecard is 8.5.

Latest local macOS Go statement coverage is 14,423/14,423 after the empty-OCR repair.
Linux CI at signed checkpoint `4b1140a` covers 14,428/14,428; platform-specific
files account for the different statement count.
The installed native Go coverage tool exposes statement modes. The separately
approved [gobco measurement][branch-proof] records 7,084/7,236 instrumented
outcomes (97.90%) across 44 native macOS/arm64 packages. It does not measure
select outcomes or every control-flow edge, and does not establish coverage
on other platforms. Mutation efficacy does not substitute for branch coverage.
The published Linux/amd64 executable has now been independently
rebuilt byte-for-byte from its exact source; other artifact scopes remain unverified.

Personal expertise, account/2FA configuration, legal terms and certifications
remain for the human to confirm. No portal session is connected.

## Evidence dispositions

## Silver

| Criterion                                | Class     | Evidence                                                                                                  | Disposition                                                                                                                                                    |
| ---------------------------------------- | --------- | --------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `achieve_passing`                        | MUST      | No verified passing badge                                                                                 | Unmet prerequisite                                                                                                                                             |
| `contribution_requirements`              | MUST      | CONTRIBUTING.md and AGENTS.md                                                                             | Evidence prepared                                                                                                                                              |
| `dco`                                    | SHOULD    | DCO and signed-off commit trailers                                                                        | Evidence prepared                                                                                                                                              |
| `governance`                             | MUST      | GOVERNANCE.md                                                                                             | Evidence prepared                                                                                                                                              |
| `code_of_conduct`                        | MUST      | CODE_OF_CONDUCT.md                                                                                        | Evidence prepared                                                                                                                                              |
| `roles_responsibilities`                 | MUST      | GOVERNANCE.md names Sebastien Rousseau and the maintainer decision, security-response and release duties  | Evidence prepared; one-person continuity remains separately unmet                                                                                              |
| `access_continuity`                      | MUST      | Only one human collaborator observed                                                                      | Owner action required                                                                                                                                          |
| `bus_factor`                             | SHOULD    | One human collaborator observed                                                                           | Unmet: appoint and establish a second capable maintainer                                                                                                       |
| `documentation_roadmap`                  | MUST      | docs/IMPLEMENTATION-PLAN.md                                                                               | Evidence prepared                                                                                                                                              |
| `documentation_architecture`             | MUST      | docs/ARCHITECTURE.md and docs/adr                                                                         | Evidence prepared                                                                                                                                              |
| `documentation_security`                 | MUST      | SECURITY.md and docs/RELEASE_SECURITY.md                                                                  | Evidence prepared                                                                                                                                              |
| `documentation_quick_start`              | MUST      | README.md                                                                                                 | Evidence prepared                                                                                                                                              |
| `documentation_current`                  | MUST      | Strict manual and docs-lint CI checks                                                                     | Evidence prepared                                                                                                                                              |
| `documentation_achievements`             | MUST      | README links CI and measured results; no badge award is verified                                          | Unverified: audit recognition dates and the required 48-hour linking history                                                                                   |
| `accessibility_best_practices`           | SHOULD    | Website axe and contrast checks pass; CLI has text output                                                 | Partial: manual screen-reader cases and TUI accessibility remain unverified                                                                                    |
| `internationalization`                   | SHOULD    | User-facing CLI and manual text are English; no translation catalogue verified                            | Unmet: no demonstrated localisation-ready interface                                                                                                            |
| `sites_password_security`                | MUST      | Static project website stores no user passwords; GitHub hosts repository authentication                   | Evidence prepared for this scope; no personal authentication certification                                                                                     |
| `maintenance_or_update`                  | MUST      | Stability guarantees, CHANGELOG.md and docs/MIGRATING.md document upgrade changes                         | Evidence prepared; older immutable releases are not rewritten                                                                                                  |
| `report_tracker`                         | MUST      | Public GitHub issue tracker; current hygiene inventory has zero open issues                               | Evidence prepared; zero open issues does not mean no tracker exists                                                                                            |
| `vulnerability_report_credit`            | MUST      | SECURITY.md requires reporter credit unless anonymity is requested                                        | Unverified: reconcile every resolved report in the preceding 12 months                                                                                         |
| `vulnerability_response_process`         | MUST      | SECURITY.md specifies private reporting, acknowledgement, mitigation and disclosure                       | Evidence prepared; actual response-SLA history is a separate observation                                                                                       |
| `coding_standards`                       | MUST      | AGENTS.md and CONTRIBUTING.md                                                                             | Evidence prepared                                                                                                                                              |
| `coding_standards_enforced`              | MUST      | Required lint, format and complexity jobs                                                                 | Evidence prepared                                                                                                                                              |
| `build_standard_variables`               | MUST      | Makefile now preserves environment LDFLAGS; a real version override and retained symbols pass locally     | Evidence prepared; new native CI must pass                                                                                                                     |
| `build_preserve_debug`                   | SHOULD    | An explicit unstripped LDFLAGS build retains main.main symbols; GNUmakefile installs without stripping    | Evidence prepared; normal release defaults remain stripped                                                                                                     |
| `build_non_recursive`                    | MUST      | Go builds the module dependency graph; the separate complexity tool is an independent module              | Evidence prepared; no recursive cross-dependent subdirectory build found                                                                                       |
| `build_repeatable`                       | MUST      | Published Linux/amd64 0.0.59 executable independently matches byte-for-byte                               | Partial: other executable and archive scopes remain unverified                                                                                                 |
| `installation_common`                    | MUST      | Native install and published-package CI contracts                                                         | Evidence prepared                                                                                                                                              |
| `installation_standard_variables`        | MUST      | GNUmakefile staged install contract                                                                       | Evidence prepared                                                                                                                                              |
| `installation_development_quick`         | MUST      | Documented Go setup and digest-pinned devcontainer exist; compiler contract passes                        | Partial: a fresh complete support-environment bootstrap is not timed or verified here                                                                          |
| `external_dependencies`                  | MUST      | go.mod/go.sum, hashed Python requirements, container manifests and machine-readable agent inventories     | Evidence prepared; native optional tools remain documented separately                                                                                          |
| `dependency_monitoring`                  | MUST      | Dependabot, native vulnerability and workflow checks                                                      | Evidence prepared                                                                                                                                              |
| `updateable_reused_components`           | MUST      | Standard Go modules and hashes; Dependabot and advisory audits; no forced private fork identified         | Evidence prepared for the inspected component graph                                                                                                            |
| `interfaces_current`                     | SHOULD    | Supported minimum Go matrix and native CLI contracts exist                                                | Unverified: complete deprecated API inventory across external tools remains necessary                                                                          |
| `automated_integration_testing`          | MUST      | Native CLI, offline-container, Action and package jobs                                                    | Evidence prepared                                                                                                                                              |
| `regression_tests_added50`               | MUST      | Current repairs have failing-first regressions and required tests                                         | Unverified: map all bugs fixed in the preceding six months to tests and calculate the actual ratio                                                             |
| `test_statement_coverage80`              | MUST      | 14,423/14,423 local macOS statements                                                                      | Evidence prepared                                                                                                                                              |
| `test_policy_mandated`                   | MUST      | AGENTS.md and exact-coverage gates                                                                        | Evidence prepared                                                                                                                                              |
| `tests_documented_added`                 | MUST      | AGENTS.md requires new behaviour with its failing-first test; CONTRIBUTING.md defines verification        | Evidence prepared                                                                                                                                              |
| `warnings_strict`                        | MUST      | Lint and strict manual gate                                                                               | Evidence prepared                                                                                                                                              |
| `implement_secure_design`                | MUST      | docs/assurance-case.md maps threat boundaries to fail-closed controls and tests                           | Evidence prepared; qualified independent review remains required                                                                                               |
| `crypto_weaknesses`                      | MUST      | SHA-256 integrity, modern Go TLS and exact Sigstore verification; C2PA uses its configured signing helper | Partial: assurance-case source inventory covers hashes, signatures and network boundaries; external-tool algorithms and the independent assessment remain open |
| `crypto_algorithm_agility`               | SHOULD    | Integrity formats pin SHA-256; signing-helper algorithms are a separate configuration                     | Unverified: no demonstrated migration across every affected format                                                                                             |
| `crypto_credential_agility`              | MUST      | Direct API keys come from provider environment; signing certificate/key paths are configurable            | Evidence prepared; replacement needs no application recompilation                                                                                              |
| `crypto_used_network`                    | SHOULD    | Loopback local services and guarded HTTPS fetches                                                         | Unmet: maintainer explicitly retained loopback HTTP defaults for 0.0.60; the release exception does not make them encrypted                                    |
| `crypto_tls12`                           | SHOULD    | Go TLS clients and signing verification                                                                   | Evidence prepared: Go net/http supports TLS 1.2; complete the external-tool protocol inventory                                                                 |
| `crypto_certificate_verification`        | MUST      | Go net/http clients use certificate verification; no InsecureSkipVerify production override found         | Evidence prepared for inspected Go clients; external provider TLS remains separately operated                                                                  |
| `crypto_verification_private`            | MUST      | Standard Go HTTPS handshake precedes HTTP requests; direct API rejects cross-origin credential redirects  | Evidence prepared for inspected Go clients; external provider internals not audited                                                                            |
| `signed_releases`                        | MUST      | Verified checksum signatures and build attestations                                                       | Evidence prepared                                                                                                                                              |
| `version_tags_signed`                    | SUGGESTED | Verified annotated v0.0.59 SSH signature                                                                  | Evidence prepared                                                                                                                                              |
| `input_validation`                       | MUST      | Guarded fetch, source fencing and parser fuzz tests                                                       | Evidence prepared                                                                                                                                              |
| `hardening`                              | SHOULD    | Go runtime bounds checks, response/archive limits and production website CSP/HSTS/nosniff                 | Partial: six published executable headers inventoried; applicable mitigation gaps and all-site scope still need security review                                |
| `assurance_case`                         | MUST      | docs/assurance-case.md states threats, trust boundaries, controls, evidence and residual risks            | Evidence prepared; an assurance argument is not the required independent review                                                                                |
| `static_analysis_common_vulnerabilities` | MUST      | Required CodeQL vulnerability queries; staticcheck/govet, advisory and workflow analysis complement them  | Evidence prepared; advisory scanning alone is not source analysis                                                                                              |
| `dynamic_analysis_unsafe`                | MUST      | Project application source is Go; race/fuzz tests run and external parsers remain separate tools          | Candidate N/A for memory-unsafe source produced by this project; reviewer must confirm boundary                                                                |

## Gold

| Criterion                            | Class  | Evidence                                                                                                  | Disposition                                                                                                                                                             |
| ------------------------------------ | ------ | --------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `achieve_silver`                     | MUST   | No verified Silver badge                                                                                  | Unmet prerequisite                                                                                                                                                      |
| `bus_factor`                         | MUST   | One human collaborator observed                                                                           | Unmet: appoint and establish a second capable maintainer                                                                                                                |
| `contributors_unassociated`          | MUST   | One human contributor observed                                                                            | Unmet: needs real significant independent contribution                                                                                                                  |
| `copyright_per_file`                 | MUST   | REUSE checks, including per-file sidecars where applicable                                                | Evidence prepared for inspected code extensions after adding the existing REUSE licence metadata inline to Makefile; non-code/fixture scope needs reviewer confirmation |
| `license_per_file`                   | MUST   | REUSE checks, including per-file sidecars where applicable                                                | Evidence prepared for inspected code extensions after adding the existing REUSE licence metadata inline to Makefile; non-code/fixture scope needs reviewer confirmation |
| `repo_distributed`                   | MUST   | Public Git repository                                                                                     | Evidence prepared                                                                                                                                                       |
| `small_tasks`                        | MUST   | CONTRIBUTING.md identifies bounded screen-reader, native Arch and CLI-example tasks                       | Evidence prepared; no invented issue, contributor or completed work is claimed                                                                                          |
| `require_2FA`                        | MUST   | Personal repository and account settings                                                                  | Human confirmation and enforcement evidence required                                                                                                                    |
| `secure_2FA`                         | SHOULD | Account authentication method                                                                             | Human confirmation required                                                                                                                                             |
| `code_review_standards`              | MUST   | AGENTS.md and CONTRIBUTING.md; one required approval                                                      | Evidence prepared; reviewer must confirm practice                                                                                                                       |
| `two_person_review`                  | MUST   | No independent human review recorded for PR 207                                                           | Unmet: demonstrate the actual review ratio                                                                                                                              |
| `build_reproducible`                 | MUST   | Published Linux/amd64 binary independently rebuilt byte-for-byte with Go 1.27.5                           | Evidence prepared for this target; other artifacts unverified                                                                                                           |
| `test_invocation`                    | MUST   | make check and native Go tests                                                                            | Evidence prepared                                                                                                                                                       |
| `test_continuous_integration`        | MUST   | Required GitHub Actions checks                                                                            | Evidence prepared                                                                                                                                                       |
| `test_statement_coverage90`          | MUST   | 14,423/14,423 local macOS statements                                                                      | Evidence prepared                                                                                                                                                       |
| `test_branch_coverage80`             | MUST   | Approved gobco records 7,084/7,236 instrumented outcomes, 97.90%, on macOS/arm64                          | Scoped measurement exceeds 80%; unmeasured branch kinds and other platforms remain explicit, without a Gold certification claim                                         |
| `crypto_used_network`                | MUST   | Loopback local services and guarded HTTPS fetches                                                         | Unmet: maintainer explicitly retained loopback HTTP defaults for 0.0.60; the release exception does not make them encrypted                                             |
| `crypto_tls12`                       | MUST   | Go TLS clients and signing verification                                                                   | Evidence prepared: Go net/http supports TLS 1.2; complete the external-tool protocol inventory                                                                          |
| `hardened_site`                      | MUST   | Website 0.0.3 primary files return HTTP 200, exact released bytes and all four required hardening headers | Header evidence prepared, including X-Frame-Options DENY; GitHub hosting is recognised by the official criterion                                                        |
| `security_review`                    | MUST   | Security boundary docs and automated analysis                                                             | Unverified: qualified review and dated report required                                                                                                                  |
| `hardening`                          | MUST   | Go runtime bounds checks, response/archive limits and production website CSP/HSTS/nosniff                 | Partial: six published executable headers inventoried; applicable mitigation gaps and all-site scope still need security review                                         |
| `dynamic_analysis`                   | MUST   | Race, fuzz and mutation evidence                                                                          | Evidence prepared; apply and retain the current release campaign before publication                                                                                     |
| `dynamic_analysis_enable_assertions` | SHOULD | Production input/bounds checks and race/fuzz runs                                                         | Partial: test assertions alone are not production runtime assertions                                                                                                    |

## Exact criterion review, 16 December 2026

Every former generic Silver/Gold placeholder now has a criterion-specific
inspection result or a concrete missing observation. Descriptions were checked
against the English criteria at the same pinned official commit. An evidence
packet is not a declaration that all requirements are met. In particular,
loopback HTTP defaults, per-file metadata scope, accessibility, localisation,
review ratios and personal account requirements must not be waved through.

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

[repro-proof]: https://github.com/sebastienrousseau/draft/blob/v0.0.60/docs/evidence/2026-12-16-reproducibility.json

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

This earlier evidence covers the approved preview. Production verification
subsequently passed in [run 49760004067][production-proof] after PR 8 merged
and website 0.0.3 was published. That run verifies both files and the headers
above against the merged source. It does not establish that every Gold
site-hardening condition is satisfied.
The preceding request returned HTTP 403; the next run succeeded with a declared
verification user agent. Its cause remains unconfirmed; no access control was
changed or bypassed.

[preview-proof]: https://github.com/sebastienrousseau/draftlib.github.io/actions/runs/49739645959

[production-proof]: https://github.com/sebastienrousseau/draftlib.github.io/actions/runs/49760004067

## Complete primary-site header probe

The [16 December production probe][site-headers] fetches both `/` and
`/llms.txt` over HTTPS, matches the released 0.0.3 bytes and verifies CSP,
HSTS, `nosniff` and `X-Frame-Options: DENY`. It changes no deployment or
edge setting. This supplies the previously unmeasured fourth header. The
criterion's official details recognise GitHub repository/download hosting;
this observation does not award a badge or certify the remaining criteria.

[site-headers]: https://github.com/sebastienrousseau/draft/blob/v0.0.60/docs/evidence/2026-12-16-site-hardening.json

## Published executable header inventory

The [six-binary inventory][native-hardening] reads authenticated 0.0.59
archives without executing their contents. Both macOS headers set PIE and
omit the executable-stack allowance. Both Linux headers are `ET_EXEC`, not
PIE; GNU stack flags permit read/write without execution, and no GNU RELRO
segment is present. Both Windows headers set dynamic-base, high-entropy-VA
and NX compatibility; neither sets Guard CF. These are observed header
properties, not a complete mitigation assessment or proof of exploit resistance.
The qualified security review must assess relevant compiler/linker protections
and the external PDF/model-service boundary. No released bytes were modified.

[native-hardening]: https://github.com/sebastienrousseau/draft/blob/v0.0.60/docs/evidence/2026-12-16-native-hardening.json

[branch-proof]: https://github.com/sebastienrousseau/draft/blob/v0.0.60/docs/evidence/2026-12-16-branch-coverage.json
