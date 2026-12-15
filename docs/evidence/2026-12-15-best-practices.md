# Draft OpenSSF passing-assessment packet

This is a review packet, not a submitted assessment or a passing badge.
The criterion identifiers come from the [official criteria source](https://github.com/coreinfrastructure/best-practices-badge/blob/main/criteria/criteria.yml).
The owner must inspect each criterion, confirm actual practice and submit the
answers through their own account. No account terms, legal certification or
human expertise statement has been accepted on their behalf.

Current source: `d3e3573fd01b4663edfc85affc41fabefe611b79`. The local
Go 1.26 development-image repair is a subsequent change requiring its CI proof.
The native application gate covers 14,419/14,419 statements. The Action and
packaging helper gates also require every executable line to run.

The latest inspected [Scorecard run][scorecard] reports **8.5**. It still
reports zero
for historical code review, the public badge and contributing organisations.
Requiring one approving review improves enforcement; it does not manufacture
historical reviews or additional contributors.

No portal field below is pre-certified as met. Evidence links are proposals
for owner inspection, including requirements that code cannot establish.
Use the full criterion text in the portal before selecting Met, Unmet or N/A.

## Basics

| Criterion | Requirement class | Evidence to inspect | Remaining confirmation |
| --- | --- | --- | --- |
| `description_good` | MUST | README.md; CONTRIBUTING.md; LICENSE-MIT; LICENSE-APACHE; docs/ARCHITECTURE.md | Repository evidence prepared; owner confirms the portal answer. |
| `interact` | MUST | README.md; CONTRIBUTING.md; LICENSE-MIT; LICENSE-APACHE; docs/ARCHITECTURE.md | Repository evidence prepared; owner confirms the portal answer. |
| `contribution` | MUST | README.md; CONTRIBUTING.md; LICENSE-MIT; LICENSE-APACHE; docs/ARCHITECTURE.md | Repository evidence prepared; owner confirms the portal answer. |
| `contribution_requirements` | SHOULD | README.md; CONTRIBUTING.md; LICENSE-MIT; LICENSE-APACHE; docs/ARCHITECTURE.md | Repository evidence prepared; owner confirms the portal answer. |
| `floss_license` | MUST | README.md; CONTRIBUTING.md; LICENSE-MIT; LICENSE-APACHE; docs/ARCHITECTURE.md | Repository evidence prepared; owner confirms the portal answer. |
| `floss_license_osi` | SUGGESTED | README.md; CONTRIBUTING.md; LICENSE-MIT; LICENSE-APACHE; docs/ARCHITECTURE.md | Repository evidence prepared; owner confirms the portal answer. |
| `license_location` | MUST | README.md; CONTRIBUTING.md; LICENSE-MIT; LICENSE-APACHE; docs/ARCHITECTURE.md | Repository evidence prepared; owner confirms the portal answer. |
| `documentation_basics` | MUST | README.md; CONTRIBUTING.md; LICENSE-MIT; LICENSE-APACHE; docs/ARCHITECTURE.md | Repository evidence prepared; owner confirms the portal answer. |
| `documentation_interface` | MUST | README.md; CONTRIBUTING.md; LICENSE-MIT; LICENSE-APACHE; docs/ARCHITECTURE.md | Repository evidence prepared; owner confirms the portal answer. |
| `sites_https` | MUST | README.md; CONTRIBUTING.md; LICENSE-MIT; LICENSE-APACHE; docs/ARCHITECTURE.md | Repository evidence prepared; owner confirms the portal answer. |
| `discussion` | MUST | README.md; CONTRIBUTING.md; LICENSE-MIT; LICENSE-APACHE; docs/ARCHITECTURE.md | Repository evidence prepared; owner confirms the portal answer. |
| `english` | SHOULD | README.md; CONTRIBUTING.md; LICENSE-MIT; LICENSE-APACHE; docs/ARCHITECTURE.md | Repository evidence prepared; owner confirms the portal answer. |
| `maintained` | MUST | README.md; CONTRIBUTING.md; LICENSE-MIT; LICENSE-APACHE; docs/ARCHITECTURE.md | Repository evidence prepared; owner confirms the portal answer. |

## Change Control

| Criterion | Requirement class | Evidence to inspect | Remaining confirmation |
| --- | --- | --- | --- |
| `repo_public` | MUST | Git history, signed tags, CHANGELOG.md and docs/RELEASE_SECURITY.md | Repository evidence prepared; owner confirms the portal answer. |
| `repo_track` | MUST | Git history, signed tags, CHANGELOG.md and docs/RELEASE_SECURITY.md | Repository evidence prepared; owner confirms the portal answer. |
| `repo_interim` | MUST | Git history, signed tags, CHANGELOG.md and docs/RELEASE_SECURITY.md | Repository evidence prepared; owner confirms the portal answer. |
| `repo_distributed` | SUGGESTED | Git history, signed tags, CHANGELOG.md and docs/RELEASE_SECURITY.md | Repository evidence prepared; owner confirms the portal answer. |
| `version_unique` | MUST | Git history, signed tags, CHANGELOG.md and docs/RELEASE_SECURITY.md | Repository evidence prepared; owner confirms the portal answer. |
| `version_semver` | SUGGESTED | Git history, signed tags, CHANGELOG.md and docs/RELEASE_SECURITY.md | Confirm how the documented pre-1.0 breaking-change policy satisfies this criterion. |
| `version_tags` | SUGGESTED | Git history, signed tags, CHANGELOG.md and docs/RELEASE_SECURITY.md | Repository evidence prepared; owner confirms the portal answer. |
| `release_notes` | MUST | Git history, signed tags, CHANGELOG.md and docs/RELEASE_SECURITY.md | Repository evidence prepared; owner confirms the portal answer. |
| `release_notes_vulns` | MUST | Git history, signed tags, CHANGELOG.md and docs/RELEASE_SECURITY.md | Repository evidence prepared; owner confirms the portal answer. |

## Reporting

| Criterion | Requirement class | Evidence to inspect | Remaining confirmation |
| --- | --- | --- | --- |
| `report_process` | MUST | SECURITY.md, SUPPORT.md and GitHub issue/PR history | Owner confirms response history and policy practice. |
| `report_tracker` | SHOULD | SECURITY.md, SUPPORT.md and GitHub issue/PR history | Owner confirms response history and policy practice. |
| `report_responses` | MUST | SECURITY.md, SUPPORT.md and GitHub issue/PR history | Owner confirms response history and policy practice. |
| `enhancement_responses` | SHOULD | SECURITY.md, SUPPORT.md and GitHub issue/PR history | Owner confirms response history and policy practice. |
| `report_archive` | MUST | SECURITY.md, SUPPORT.md and GitHub issue/PR history | Owner confirms response history and policy practice. |
| `vulnerability_report_process` | MUST | SECURITY.md, SUPPORT.md and GitHub issue/PR history | Owner confirms response history and policy practice. |
| `vulnerability_report_private` | MUST | SECURITY.md, SUPPORT.md and GitHub issue/PR history | Owner confirms response history and policy practice. |
| `vulnerability_report_response` | MUST | SECURITY.md, SUPPORT.md and GitHub issue/PR history | Owner confirms response history and policy practice. |

## Quality

| Criterion | Requirement class | Evidence to inspect | Remaining confirmation |
| --- | --- | --- | --- |
| `build` | MUST | AGENTS.md, CONTRIBUTING.md, Makefile and .github/workflows/ci.yml | Automated evidence prepared; owner confirms the portal answer. |
| `build_common_tools` | SUGGESTED | AGENTS.md, CONTRIBUTING.md, Makefile and .github/workflows/ci.yml | Automated evidence prepared; owner confirms the portal answer. |
| `build_floss_tools` | SHOULD | AGENTS.md, CONTRIBUTING.md, Makefile and .github/workflows/ci.yml | Automated evidence prepared; owner confirms the portal answer. |
| `test` | MUST | AGENTS.md, CONTRIBUTING.md, Makefile and .github/workflows/ci.yml | Automated evidence prepared; owner confirms the portal answer. |
| `test_invocation` | SHOULD | AGENTS.md, CONTRIBUTING.md, Makefile and .github/workflows/ci.yml | Automated evidence prepared; owner confirms the portal answer. |
| `test_most` | SUGGESTED | AGENTS.md, CONTRIBUTING.md, Makefile and .github/workflows/ci.yml | Automated evidence prepared; owner confirms the portal answer. |
| `test_continuous_integration` | SUGGESTED | AGENTS.md, CONTRIBUTING.md, Makefile and .github/workflows/ci.yml | Automated evidence prepared; owner confirms the portal answer. |
| `test_policy` | MUST | AGENTS.md, CONTRIBUTING.md, Makefile and .github/workflows/ci.yml | Automated evidence prepared; owner confirms the portal answer. |
| `tests_are_added` | MUST | AGENTS.md, CONTRIBUTING.md, Makefile and .github/workflows/ci.yml | Automated evidence prepared; owner confirms the portal answer. |
| `tests_documented_added` | SUGGESTED | AGENTS.md, CONTRIBUTING.md, Makefile and .github/workflows/ci.yml | Automated evidence prepared; owner confirms the portal answer. |
| `warnings` | MUST | AGENTS.md, CONTRIBUTING.md, Makefile and .github/workflows/ci.yml | Automated evidence prepared; owner confirms the portal answer. |
| `warnings_fixed` | MUST | AGENTS.md, CONTRIBUTING.md, Makefile and .github/workflows/ci.yml | Automated evidence prepared; owner confirms the portal answer. |
| `warnings_strict` | SUGGESTED | AGENTS.md, CONTRIBUTING.md, Makefile and .github/workflows/ci.yml | Automated evidence prepared; owner confirms the portal answer. |

## Security

| Criterion | Requirement class | Evidence to inspect | Remaining confirmation |
| --- | --- | --- | --- |
| `know_secure_design` | MUST | SECURITY.md; docs/RELEASE_SECURITY.md; internal/sandbox; internal/fetch; internal/c2pa | Name a qualified human and confirm their relevant knowledge; no agent self-attestation. |
| `know_common_errors` | MUST | SECURITY.md; docs/RELEASE_SECURITY.md; internal/sandbox; internal/fetch; internal/c2pa | Name a qualified human and confirm their relevant knowledge; no agent self-attestation. |
| `crypto_published` | MUST | SECURITY.md; docs/RELEASE_SECURITY.md; internal/sandbox; internal/fetch; internal/c2pa | Owner/security reviewer must confirm applicability and practice. |
| `crypto_call` | SHOULD | SECURITY.md; docs/RELEASE_SECURITY.md; internal/sandbox; internal/fetch; internal/c2pa | Owner/security reviewer must confirm applicability and practice. |
| `crypto_floss` | MUST | SECURITY.md; docs/RELEASE_SECURITY.md; internal/sandbox; internal/fetch; internal/c2pa | Owner/security reviewer must confirm applicability and practice. |
| `crypto_keylength` | MUST | SECURITY.md; docs/RELEASE_SECURITY.md; internal/sandbox; internal/fetch; internal/c2pa | Owner/security reviewer must confirm applicability and practice. |
| `crypto_working` | MUST | SECURITY.md; docs/RELEASE_SECURITY.md; internal/sandbox; internal/fetch; internal/c2pa | Owner/security reviewer must confirm applicability and practice. |
| `crypto_weaknesses` | SHOULD | SECURITY.md; docs/RELEASE_SECURITY.md; internal/sandbox; internal/fetch; internal/c2pa | Owner/security reviewer must confirm applicability and practice. |
| `crypto_pfs` | SHOULD | SECURITY.md; docs/RELEASE_SECURITY.md; internal/sandbox; internal/fetch; internal/c2pa | Owner/security reviewer must confirm applicability and practice. |
| `crypto_password_storage` | MUST | SECURITY.md; docs/RELEASE_SECURITY.md; internal/sandbox; internal/fetch; internal/c2pa | Assess applicability explicitly; do not choose N/A merely to pass. |
| `crypto_random` | MUST | SECURITY.md; docs/RELEASE_SECURITY.md; internal/sandbox; internal/fetch; internal/c2pa | Owner/security reviewer must confirm applicability and practice. |
| `delivery_mitm` | MUST | SECURITY.md; docs/RELEASE_SECURITY.md; internal/sandbox; internal/fetch; internal/c2pa | Owner/security reviewer must confirm applicability and practice. |
| `delivery_unsigned` | MUST | SECURITY.md; docs/RELEASE_SECURITY.md; internal/sandbox; internal/fetch; internal/c2pa | Owner/security reviewer must confirm applicability and practice. |
| `vulnerabilities_fixed_60_days` | MUST | SECURITY.md; docs/RELEASE_SECURITY.md; internal/sandbox; internal/fetch; internal/c2pa | Review historical alerts and remediation dates; current zero-open counts alone do not prove history. |
| `vulnerabilities_critical_fixed` | SHOULD | SECURITY.md; docs/RELEASE_SECURITY.md; internal/sandbox; internal/fetch; internal/c2pa | Review historical alerts and remediation dates; current zero-open counts alone do not prove history. |
| `no_leaked_credentials` | MUST | SECURITY.md; docs/RELEASE_SECURITY.md; internal/sandbox; internal/fetch; internal/c2pa | Review historical alerts and remediation dates; current zero-open counts alone do not prove history. |

## Analysis

| Criterion | Requirement class | Evidence to inspect | Remaining confirmation |
| --- | --- | --- | --- |
| `static_analysis` | MUST | .github/workflows/codeql.yml; .github/workflows/ci.yml; .github/workflows/deep-quality.yml | Automated evidence prepared; owner confirms findings and remediation history. |
| `static_analysis_common_vulnerabilities` | SUGGESTED | .github/workflows/codeql.yml; .github/workflows/ci.yml; .github/workflows/deep-quality.yml | Automated evidence prepared; owner confirms findings and remediation history. |
| `static_analysis_fixed` | MUST | .github/workflows/codeql.yml; .github/workflows/ci.yml; .github/workflows/deep-quality.yml | Automated evidence prepared; owner confirms findings and remediation history. |
| `static_analysis_often` | SUGGESTED | .github/workflows/codeql.yml; .github/workflows/ci.yml; .github/workflows/deep-quality.yml | Automated evidence prepared; owner confirms findings and remediation history. |
| `dynamic_analysis` | SUGGESTED | .github/workflows/codeql.yml; .github/workflows/ci.yml; .github/workflows/deep-quality.yml | Automated evidence prepared; owner confirms findings and remediation history. |
| `dynamic_analysis_unsafe` | SUGGESTED | .github/workflows/codeql.yml; .github/workflows/ci.yml; .github/workflows/deep-quality.yml | Assess applicability explicitly; do not choose N/A merely to pass. |
| `dynamic_analysis_enable_assertions` | SUGGESTED | .github/workflows/codeql.yml; .github/workflows/ci.yml; .github/workflows/deep-quality.yml | Automated evidence prepared; owner confirms findings and remediation history. |
| `dynamic_analysis_fixed` | MUST | .github/workflows/codeql.yml; .github/workflows/ci.yml; .github/workflows/deep-quality.yml | Automated evidence prepared; owner confirms findings and remediation history. |

## Owner completion

1. Sign in to the [OpenSSF portal](https://www.bestpractices.dev/) and create
   or select the entry whose repository URL is exactly
   `https://github.com/sebastienrousseau/draft`.
2. Review the criteria above against the linked source files and actual
   operational practice. Supply the required justifications and evidence URLs.
3. Resolve unmet requirements in code or practice, then submit the assessment.
4. Retain the public project URL and inspect the live badge and subsequent
   Scorecard result. Add a badge only when the public status warrants it.

A registration, draft answer set or submitted form is not a passing badge.

[scorecard]: https://github.com/sebastienrousseau/draft/actions/runs/49658952204
