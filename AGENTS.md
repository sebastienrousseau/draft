# AGENTS.md

Invariants for AI-assisted contributions. Read this before changing anything;
it is shorter than the diff you were about to write.

Everything here also applies to humans. It is addressed to agents because
agents are fast enough to violate all of it before anyone notices.

## The one thing that must not break

**A claim reaches the writing prompt only if its quote occurs verbatim in the
source section it came from.** Every other rule in this file exists to protect
that one. A change that lets an unverified fact reach the writer is not a
trade-off to discuss; it is the product ceasing to be the product.

Related invariants, each pinned by a test, are listed in
[`docs/ARCHITECTURE.md`](docs/ARCHITECTURE.md#invariants). Do not weaken one to
make a test pass. If a test is in your way, the test is probably right.

## Before you claim to be done

The repository has gates, and "it compiles" is not one of them:

```console
make check          # fmt, vet, test, complexity, docs-lint
make cover          # the 100% coverage gate CI applies
golangci-lint run   # must be zero issues
make corpus-live    # live recall and injection; needs a backend, not in CI
```

**Leave mutation campaigns to CI.** Do not run `make mutation` or
`make mutation-pr` over every package on a developer's machine: repeated
campaigns wrote about 550 GB in one morning on an 8 GB laptop. Push the branch
and read the pull request's `mutation` job, which tests changed lines in gate
packages; the full campaign runs nightly in `deep-quality`. To work on a mutant
CI reported, test its package alone, one run at a time:
`make mutation MUTATION_PACKAGES=./claims`. Local runs use two workers;
`MUTATION_WORKERS=1` lowers that. This is stricter than any shared guidance to
run slow gates locally. Say in your report that mutation was left to CI.

A mutant gremlins reports as timed out is not a kill: rerun with
`--timeout-coefficient 10` to confirm none lives. The wrapper makes one final
bounded rerun at coefficient 30 if needed; an unresolved timeout still fails.
Run the live corpus locally, since CI does not: `make corpus-live` costs a
provider call per case; if you have no backend to run it against, say so rather
than skipping it silently.

State what you ran and what you observed. If you skipped something, say so.
A benchmark delta inside noise is not a win, a test that was never seen to
fail proves nothing, and "green on my machine" is not the full gate.

## Rules with teeth

1. **Never edit generated output.** Manpages, shell completions and the manual
   are generated from the source of truth. If the output is wrong, the
   generator is wrong. `.gen/`, `bin/` and `dist/` are not source.
2. **Do not hand-write a second copy of anything.** The completion flag list is
   derived from the help table, the manual from the repository's Markdown, the
   manpage from the CLI definitions. A comment promising two lists agree is not
   a mechanism; deriving one from the other is.
3. **`build/` is tracked** and holds release signing certificates. It is not a
   scratch directory. `rm -rf build` deletes real files.
4. **Coverage is a floor, not a target.** New code arrives with the test that
   would fail without it, in the same commit. "I'll add tests later" means no.
5. **The mutation gate on `claims` must stay at 100% efficacy.** A surviving
   mutant is a missing assertion, not a flaky tool.
6. **Editing `prompt.Claim` means running `make corpus-live`.** A reworded
   extraction instruction can cost most of the recall without changing a single
   test, because every test replays recorded output. The live corpus is the
   only thing that measures it, and it is not in CI, so it is on you.
7. **Comments say why, not what.** The codebase is written this way throughout;
   match it. A comment restating the line below it is noise.
8. **British English** in prose and comments.

## Security rules

`draft` puts text from documents the user downloaded into a prompt for an agent
running on their machine with their credentials.

- **Never add a flag that grants a provider tools.** `TestNoProviderGrantsTools`
  pins this. Not `--allow-all-tools`, not `--force`, not `--yolo`. `draft` only
  ever asks for text.
- **Never drop a provider's restrictions.** Passing no tool-granting flag is
  not the same as granting no tools: a CLI left to its defaults loads the
  user's own tools, hooks and MCP servers. `TestProvidersKeepTheirRestrictions`
  pins the flags that take them away, and an ACP turn that runs a tool fails
  with `ErrToolUse`.
- **Never remove the sandbox.** Providers run in an empty temporary directory,
  with `DRAFT_*` and every credential but their own removed from their
  environment. Give a provider only the `Credentials` it signs in with. See
  [ADR 0004](docs/adr/0004-no-tools-granted-to-providers.md).
- **Untrusted text stays fenced.** Source documents, the ledger and the draft
  under review go through `prompt.Untrusted`.
- **A cached or resumed ledger is re-verified, never trusted.**

## Versioning and releases

- Conventional commits. A breaking change is marked `!` and explained.
- A change to *generated output* is breaking even when no signature moves; see
  [Stability guarantees](README.md#stability-guarantees).
- Do not tag a release, publish anything, or push to `main`. Open a pull
  request. Releases are a maintainer decision.
- Update `CHANGELOG.md` under `[Unreleased]` in the same change.

## Where to look first

| Question                           | File                                                     |
| ---------------------------------- | -------------------------------------------------------- |
| How does this work?                | [`docs/ARCHITECTURE.md`](docs/ARCHITECTURE.md)           |
| Why is it like this?               | [`docs/adr/`](docs/adr/)                                 |
| How do I run the gates?            | [DEVELOPMENT.md](DEVELOPMENT.md)                         |
| What is deliberately out of scope? | [When not to use draft](README.md#when-not-to-use-draft) |
| What is already known to be wrong? | [`docs/AUDIT-2026-11.md`](docs/AUDIT-2026-11.md)         |

## If you are unsure

Say so in the pull request instead of guessing. An honest "I could not verify
this on macOS" is worth more than a confident claim that turns out to be
untested, and the reviewer can check it in a minute.
