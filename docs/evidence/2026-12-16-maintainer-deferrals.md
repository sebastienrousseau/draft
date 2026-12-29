# Maintainer verification deferrals, 16 December 2026

The maintainer has deferred the work below. This changes the execution
schedule; it does not turn an unverified result into a pass, raise a score
or establish a Gold badge.

| Work                                                                   | Next environment or prerequisite                                                             | Current evidence                                                                                                     |
| ---------------------------------------------------------------------- | -------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------- |
| Fresh local-engine runs on three papers, long-PDF OCR and RAM profiles | Maintainer's M1, with its actual RAM, model digests and configuration recorded               | Current laptop trials remain recorded failures; no successful RAM profile is certified                               |
| Authenticated Cursor verification                                      | Maintainer's M1 and an authenticated native session                                          | Current laptop's native request returned `Authentication required`                                                   |
| Remaining native ecosystem and Nix verification                        | Maintainer's M1 or a suitable environment selected there, with named tool approvals retained | Six Linux/macOS/Windows architecture jobs already pass; native Arch/Nix and the source vendor hash remain unverified |
| Independent human and security review                                  | Maintainer finds a genuine reviewer                                                          | The full-release review packet is prepared; no human approval or security certification is supplied                  |
| Gold participation and assessment completion                           | Genuine contributors, maintainer continuity, review history and applicable owner actions     | The 145 criterion assessments remain evidence dispositions, not an awarded badge                                     |

No new deadline or release version is assigned to these deferred activities.
Do not repeat the failed laptop inference campaign merely to satisfy the
old schedule. Preserve its source, input and model identities when comparing
it with a later M1 run; the M1's performance and RAM capacity remain unknown.

The [acceptance record](2026-12-16-acceptance.md) and
[scorecard](2026-12-15-scorecard.md) retain the unmet results. Branch coverage
is separate from the 100% application statement gate. The maintainer approved
gobco at source commit `7a099954a61f3955163d5cef03e884c2e72622dd` for
measurement in a disposable checkout. The subsequent
[branch-coverage record][branch-coverage] measures
7,084/7,236 outcomes (97.90%) across 44 native packages. Its platform and
unmeasured branch-kind limits remain explicit; this is not Gold certification.
Public distribution tracking still needs its own identity and publication
evidence; a generated recipe or an unrelated same-name listing is insufficient.

## Release decision

The maintainer explicitly permits **0.0.60 to ship with these documented
deferrals**. This supersedes the earlier requirement that every scorecard
category reach nine before this release. The nine-point goal and the actual
scores remain recorded; the exception does not satisfy unmet criteria.

The maintainer explicitly selected **existing connection defaults** for
0.0.60. The prepared HTTPS migration is not selected for this version.
Loopback HTTP remains an unmet Gold protocol criterion; it is not described
as encrypted.

This scope decision does not merge PR 207, waive automated checks, change
branch protection, certify a badge or authorise other new dependencies.
The separately approved gobco revision above is the sole new verification
tool approved here. Publication and personal certifications remain the
maintainer's actions. A specific merge instruction for PR 207 is still needed.

[branch-coverage]: https://github.com/sebastienrousseau/draft/blob/v0.0.60/docs/evidence/2026-12-16-branch-coverage.json
