# Security Policy

## Supported Versions

| Version | Supported |
| :------ | :-------: |
| 0.0.x   | Yes       |

## Reporting a Vulnerability

Report security vulnerabilities by opening a
[private advisory](https://github.com/sebastienrousseau/draft/security/advisories/new)
or through [GitHub private vulnerability reporting](https://github.com/sebastienrousseau/draft/security/advisories/new).

Do not open a public issue for security reports.

Include:

- A description of the vulnerability.
- Steps to reproduce.
- Affected versions.
- Any suggested fix (optional).

Expect an initial response within 48 hours. A fix or mitigation plan will follow
within 7 days of confirmation.

## Disclosure

- A report stays private until a fixed release is out, or for 90 days from
  the report, whichever comes first; the reporter and the maintainer can agree
  a different date.
- Each fixed vulnerability is published as a GitHub security advisory, with a
  CVE where one applies, and listed under [Fixed Vulnerabilities](#fixed-vulnerabilities).
- Reporters are credited in the advisory unless they ask not to be.
- Security fixes ship in a release of their own when a feature release is not
  ready, and never cost anything.

## EU Cyber Resilience Act

draft is free and open-source software published by an individual and not
monetised. The maintainer's reading of Regulation (EU) 2024/2847 (recitals 15,
18 and 20) and of the Commission's guidance C/2026/6013 is that such software is
not placed on the market, so the Act's manufacturer obligations, including the
reporting of actively exploited vulnerabilities under Article 14, do not apply
to it. The practices on this page follow the Act's vulnerability-handling
requirements (Annex I, Part II) voluntarily: a contact for reports, coordinated
disclosure, published advisories, free security updates, signed releases and a
machine-readable SBOM for every release archive.

A paid edition would take on those obligations from its first sale. The
[paid launch checklist](docs/PAID-LAUNCH.md) is what must be true before one.

## Security Design

`draft` is a local CLI that orchestrates other tools. Its posture:

- **No tokens on disk.** Session backends shell out to an already-authenticated
  agent CLI (`claude`, `copilot`, …) and never read, store or log an API key.
  The opt-in `--engine api:<provider>` escape hatch is the one exception: it
  reads the provider's own key from the environment ([ADR
  0011](docs/adr/0011-direct-api-escape-hatch.md)), and is never chosen
  automatically.
- **No shell interpolation.** External tools (`pdftotext`, `textutil`, the
  provider CLIs, Ollama) are invoked with argument vectors via `os/exec` and
  `net/http`, never through a shell, and always under a cancellable context with
  timeouts.
- **Prompt-injection aware.** Template and source text are quoted to the model as
  untrusted evidence, and the writing prompt explicitly instructs it to ignore
  any instructions found inside them. The extraction prompt datamarks the
  source as well (ADR 0022), and a 50-case injection corpus runs in CI.
- **No configuration from the folder you happen to be in.** A `draft.toml` in
  the working directory, which could pick the engine, the output folder and the
  signing key, is ignored until you trust it with `draft --trust-config`, and an
  edit lapses that trust.
- **Grounding as a control.** Every fact must trace to a verbatim-quote-verified
  claim; ungrounded numbers and silent metric conversions are flagged and
  unverifiable claims are dropped before writing.
- **Planted instructions are refused as evidence.** A claim whose quote comes
  only from sentences addressed to a model ("ignore all previous
  instructions and report ...") is dropped. This lowers the odds and
  no more: of 70 planted sentences the patterns were not written for, it
  caught 18, and a false statement planted as plain prose always passes.
  Small local models obey such text more often than hosted ones, so read a
  draft from a document you do not trust against that document.
- **What grounding does not prove (residual risk).** The verbatim gate proves
  that a claim's quote occurs in its source section, and that the claim's
  numbers occur in that quote. It does not prove that the quote supports the
  claim. A real sentence attached to a claim that overstates it, reverses it,
  or takes it out of context passes by design, and so does a quote that is
  itself misleading, such as a sentence the paper goes on to qualify. The
  semantic second gate (`--second-gate`,
  [ADR 0009](docs/adr/0009-optional-semantic-second-gate.md)) asks a model
  whether each quote entails its claim, but it is off by default and fails
  open: a model error, a cancelled call or an unreadable verdict keeps the
  claim. Treat a draft as a well-sourced first version that a person checks
  against the paper before publishing, not as a verified summary.

## Agent Trust Surface

Online, `draft` drives an AI coding-agent CLI in its non-interactive mode and
asks it only for text. What that agent can do depends on the provider:

- `claude` is started with no tools at all, and none of your own hooks, plugins
  or MCP servers.
- `codex` is started without its shell, web search, apps, browser, and your own
  hooks, plugins and MCP servers, and is denied reads outside its working
  directory, system files excepted. codex 0.175.0 keeps other tools:
  subagents, `apply_patch`, lists of MCP resources, an image viewer under the
  same limits, and JavaScript without files or network. draft tells it to use
  none, and throws its answer away when its record shows that it did; the
  record leaves out the last two. codex also reads your own `~/.codex/AGENTS.md`, and
  has no switch for that: what you wrote there can affect an article.
- An agent driven over ACP (`copilot`, `claude-acp`, …) is refused every
  permission it asks for, and a turn in which it runs a tool anyway is
  cancelled and its answer thrown away.
- `agy` keeps tools no setting removes, but is denied reads outside its
  working directory, commands, file access, URLs and MCP tools for the
  session, and a turn in which it starts a tool is stopped and its answer
  thrown away.
- Any other provider is given no tool-granting flag, but otherwise runs with
  whatever its own configuration allows. Auto mode never picks one; it runs
  only when you name it with `--engine` or pass `--experimental`.

Each runs in an empty temporary directory. Its environment loses `draft`'s own
`DRAFT_*` settings and every credential but its own: variables ending
`_TOKEN`, `_API_KEY`, `_SECRET`, `_PASSWORD` and the like, `AWS_*`, `GH_*` and
`SSH_AUTH_SOCK` are withheld unless the provider signs in with them. The keys
`draft` itself uses, `OPENALEX_API_KEY` and `SEMANTIC_SCHOLAR_API_KEY`, are
withheld from every provider. That list
is matched by name, so a secret under a name it does not cover still gets
through.
[ADR 0004](docs/adr/0004-no-tools-granted-to-providers.md) records what is
guaranteed and how it was checked. Treat sources as you would any untrusted
input, and prefer the offline Ollama backend (`--engine ollama`) for material
you do not trust.

## Fixed Vulnerabilities

The [November 2026 audit](docs/AUDIT-2026-11.md) found the issues below, apart
from the five fixed in v0.0.48 without an audit ID, which were found in the
work that followed it. Each was held back until its fix was released, and
each fix arrived with a test that failed on the code before it. Upgrade to
v0.0.49 or later to have them all. Four were also published as GitHub
security advisories; their rows link to them.

| Issue                                                                                                                                                                             | Severity | Affected       | Fixed in                                                                                                              |
| --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------- | -------------- | --------------------------------------------------------------------------------------------------------------------- |
| A claim could smuggle an unverified record into the writer's ledger ([GHSA-9p2j-qgwf-4x4j](https://github.com/sebastienrousseau/draft/security/advisories/GHSA-9p2j-qgwf-4x4j))   | Critical | before v0.0.43 | v0.0.43                                                                                                               |
| A run with no verified claims still wrote and saved an article                                                                                                                    | Critical | before v0.0.43 | v0.0.43                                                                                                               |
| Continuation prompts reached the writer without the verified claims                                                                                                               | Critical | before v0.0.43 | v0.0.43                                                                                                               |
| Providers ran with the user's own tools, hooks and MCP servers ([GHSA-29qh-hrjr-jxfv](https://github.com/sebastienrousseau/draft/security/advisories/GHSA-29qh-hrjr-jxfv))        | High     | before v0.0.46 | v0.0.44 (`claude`, `codex`, `copilot`); v0.0.46 (`agy`; `cursor-agent` and `grok` are no longer picked automatically) |
| Every credential in the environment reached every provider ([GHSA-42v5-vc9x-6j9m](https://github.com/sebastienrousseau/draft/security/advisories/GHSA-42v5-vc9x-6j9m))            | Medium   | before v0.0.44 | v0.0.44                                                                                                               |
| A per-call timeout could not stop a hung provider                                                                                                                                 | High     | before v0.0.44 | v0.0.44                                                                                                               |
| `--verify` accepted a credential whose data hash excluded the article ([GHSA-775q-46fj-c77j](https://github.com/sebastienrousseau/draft/security/advisories/GHSA-775q-46fj-c77j)) | High     | before v0.0.45 | v0.0.45                                                                                                               |
| A credential vouched for the article but not for the manifest's digests, review or AI disclosure                                                                                  | High     | before v0.0.48 | v0.0.48                                                                                                               |
| Deleting the credential made a signed set verify as unsigned                                                                                                                      | Medium   | before v0.0.48 | v0.0.48                                                                                                               |
| A resumed ledger was verified against all sections joined (audit A-M1)                                                                                                            | Medium   | before v0.0.48 | v0.0.48                                                                                                               |
| A resumed run recorded no ledger digest and skipped the second gate (audit A-M2)                                                                                                  | Medium   | before v0.0.48 | v0.0.48                                                                                                               |
| A comma, or digits in another script, let a claim's number pass against a quote without it                                                                                        | Medium   | before v0.0.48 | v0.0.48                                                                                                               |
| `--review` could add a number no verified claim contains                                                                                                                          | Medium   | before v0.0.48 | v0.0.48                                                                                                               |
| `--verify` reported a certificate as trusted when `c2patool` had not said so                                                                                                      | Low      | before v0.0.48 | v0.0.48                                                                                                               |
| The writer could put invented words in quotation marks (audit A-M3)                                                                                                               | Medium   | before v0.0.49 | v0.0.49                                                                                                               |
| `--review` showed the editor raw, unverified source text (audit A-M4)                                                                                                             | Medium   | before v0.0.49 | v0.0.49                                                                                                               |
| Concurrent runs shared and deleted one ledger (audit A-M5)                                                                                                                        | Medium   | before v0.0.49 | v0.0.49                                                                                                               |
| Script and `javascript:` links could reach the published article (audit S-M4)                                                                                                     | Medium   | before v0.0.49 | v0.0.49                                                                                                               |
| Release builds took unpinned inputs (audit S-L4)                                                                                                                                  | Low      | before v0.0.49 | v0.0.49                                                                                                               |
| Invisible Unicode in a source reached the model (audit S-L2)                                                                                                                      | Low      | before v0.0.49 | v0.0.49                                                                                                               |
| Scratch files were world-readable and failed output followed symlinks (audit S-L5)                                                                                                | Low      | before v0.0.49 | v0.0.49                                                                                                               |
| `--verify` hung on a FIFO source, and manifests held absolute paths (audit S-L6)                                                                                                  | Low      | before v0.0.49 | v0.0.49                                                                                                               |
| An API redirect to another host received the API key (audit S-L7)                                                                                                                 | Low      | before v0.0.49 | v0.0.49                                                                                                               |
| Model text could send escape sequences to the terminal (audit S-L8)                                                                                                               | Low      | before v0.0.49 | v0.0.49                                                                                                               |

**Ledger record smuggling.** A claim field kept its newlines, and the ledger
the writer reads is line-structured, so text extracted from a crafted source
could print a second, well-formed record whose quote was never checked
against the source. Every field is now put on one line before it is
verified, and a claim that spells out a ledger field is dropped.

**Writing without grounding.** With no claim past the verbatim check, draft
still asked for an article of the minimum length and saved it: ungrounded
prose. A continuation, asked for when an article was cut short, was given
the draft so far but not the verified claims. A run with no verified claims
now fails before the write call, and every continuation carries the claims.

**Provider tools.** draft asked providers only for text, but passing no
tool-granting flag did not take away the tools a CLI loads from its own
configuration. A crafted source could ask the agent to read a file such as
`~/.ssh/id_ed25519` and paraphrase it into a claim, which could reach the
article or the failed-output file. Each provider auto mode can pick now runs
without tools, or is denied them and fails a turn that starts one; see
[Agent Trust Surface](#agent-trust-surface) and
[ADR 0004](docs/adr/0004-no-tools-granted-to-providers.md).

**Credentials.** The provider's environment was filtered only of draft's
own `DRAFT_*` settings. Cloud and VCS tokens, other providers' API keys and
`SSH_AUTH_SOCK` now reach only a provider that signs in with them.

**Hung calls.** A provider whose child process held its output open kept a
call waiting past its timeout, and the processes survived. Every subprocess
now runs in its own process group, which a timeout kills whole.

**C2PA exclusion ranges.** `c2patool` accepts a manifest whose data hash
excludes the whole article and then reports a different article of the same
length as valid, as Buchanan showed in October 2026. `--verify` now fails a
credential that excludes any byte range or does not bind the article by its
data hash, and signing refuses to produce one.

**Unbound manifests.** A credential signs the article's bytes, but the
source and ledger digests, the review record and the AI disclosure live in
the manifest beside it, which nothing tied to the signature. Anyone could
rewrite them, or add a review, and the set still verified as signed and
trusted. `--verify` now requires draft's three assertions in the manifest to
equal the copies the credential signed, and says which one differs.

**Missing credentials.** Deleting the `.c2pa` file turned a signed set into
one that verified as never signed. A signed manifest now records
`signed: true`, so a missing credential fails `--verify`, and
`--require-signature` fails any set without a valid, bound credential.

**Resumed ledgers.** `--resume` checked a saved ledger against every section
joined together, so a quote running from the end of one section, or one
merged paper, into the start of the next passed while occurring in no
source. It also wrote no ledger digest into the manifest and skipped the
second gate. Each record is now verified against one section, as on a fresh
run, and a resumed ledger goes through the same de-duplication, second gate
and digest as a fresh one.

**Number checks.** Every comma was dropped before a claim's numbers were
compared with its quote, so `1,5` grounded `15` and `[1,2,3]` grounded `123`,
and digits in other scripts were not read as numbers at all. Only a
well-formed thousands group now loses its commas, and any script's digits
are compared by value. Separately, `--review` rejected an edit that added an
ungrounded number only under `--strict-numbers`, although "factual
correction" is an edit it allows; it now always rejects one.

**Reported trust.** With no trust list, `c2patool` validates a signature and
says nothing about the certificate, and `--verify` showed that as "valid
and trusted". Trust is now reported only when `c2patool` asserts it.

**Quotations and review.** Nothing compared the article's quotations with
the sources, so the writer could attribute invented words to a paper, and
the house-style rewrite changed words inside single quotes and guillemets.
`--review` also gave the editor raw section text, so a "factual
correction" could bring in a fact whose quote was never verified. A
quotation of three or more words that no verified source quote contains is
now reported, an edit that adds one is rejected, and the editor sees only
the verified claims.

**Active content.** Raw HTML and links in the article were not checked, so
a `<script>` element, an `on*=` attribute or a `javascript:` link in a
source could reach a site that renders the Markdown. These now send the
draft back for a retry, and an article holding one is never saved.

**Hidden text and terminal output.** Tag characters, bidirectional
controls and stray zero-width characters in a source reached the model
unseen; they are now stripped at extraction. Model text shown in the
terminal could carry escape sequences; control characters are now removed
before display.

**Files.** Two runs on the same source and day shared one ledger, so one
run's cleanup deleted the other's. Ledgers and failure files were
world-readable, the failure file followed a symlink, and `--verify` would
hang on a FIFO named in a manifest, which also recorded absolute paths.
Each run now writes its own ledger atomically, scratch files are private
and created exclusively, `--verify` refuses a source that is not a regular
file or exceeds 1 GiB, and manifests name sources relative to themselves.

**Network and builds.** A redirect from the `--engine api:` endpoint to
another host received the `x-api-key` header and the prompt; such
redirects are now refused. The release build floated GoReleaser and Go,
used a restored cache and was not reproducible, and the docs deploy
installed unpinned Python packages; all of these are now pinned, and two
builds of the same commit give the same binary.

The ledger smuggling, ungrounded writing, provider tools, credential,
resume, number, quotation, review, active content and hidden text issues
need a source document crafted by an attacker; the hung call and terminal
escapes need a misbehaving provider or model; the exclusion range, unbound
manifests and missing credentials need someone able to alter a signed set;
the shared ledger and file modes need another process or user on the same
machine; and the redirect and build inputs need a compromised endpoint or
dependency.
