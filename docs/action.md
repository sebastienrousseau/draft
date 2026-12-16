# Check manuscripts in GitHub Actions

The repository-root composite Action installs an authenticated release of
`draft`, checks changed `.md`, `.tex` and `.pdf` files, uploads SARIF to GitHub
code scanning, then enforces the native verdict. It supports Linux, macOS and Windows,
on amd64 and arm64. Python 3.11+, `gh` and Bash must already be installed.
The Action installs cosign through the same pinned installer as the release
workflow. PDF inputs also require Poppler's `pdftotext`.

The Action is available on `feat/v0.0.60` for testing. It is not part of the
published 0.0.59 source. After release, pin this Action to the reviewed commit
SHA rather than a moving branch. `version` selects the application release,
not the Action's own source revision.

```yaml
name: Manuscript integrity
on: [pull_request]
permissions:
  contents: read
  security-events: write
jobs:
  manuscript:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1
        with:
          fetch-depth: 0
          persist-credentials: false
      - uses: sebastienrousseau/draft@feat/v0.0.60
        env:
          GH_TOKEN: ${{ github.token }}
        with:
          version: v0.0.59
          fail-on: fabricated
```

Changed-file selection requires both fetched pull-request commit SHAs. Deleted
files and other extensions are omitted. `files` accepts exact newline-separated
workspace paths for push or manual workflows. Filenames with spaces work;
symlinks, paths outside the workspace and missing input files are refused.
Project and user Draft configuration are disabled for these checks.

An empty `version` resolves the latest release once and records the exact tag
in the `version` output. Before extracting or executing a binary, the Action
verifies the checksum manifest's Sigstore signature against the exact
`release.yml@refs/tags/vVERSION` identity, the archive's SHA-256, and its build
attestation from that same repository, workflow and tag. Any failed check stops
installation. No model or provider credentials are requested by default.

Reference checks use online registration lookups and send identifiers and
reference metadata to those services. This is not offline operation. Set
`offline: 'true'` with optional `bib: path/to/references.bib` to use local
evidence only; that cannot establish whether an agency issued an unknown DOI.
Support checking is disabled by default. `support: 'true'` opts into local
Ollama on a self-hosted runner; `model` names an already installed model. No
model is pulled. This Action does not provision hosted API keys.

`exit-code` is zero for a completed clean check, one for findings at `fail-on`,
and three for an incomplete check. An incomplete resolver run fails rather
than appearing clean. Invalid inputs and unusable reports fail immediately.
The report is uploaded before enforcing a findings or incomplete verdict.
With no selected files, `checked-files` is zero and no SARIF upload is made.

Fork pull requests can lack permission to upload SARIF. Do not switch to
`pull_request_target` or grant secrets to untrusted code to work around that
restriction. Use a trusted maintainer run with the original content treated as
untrusted input. Local unit contracts establish helper behaviour; a successful
live upload and inline findings on a test PR are separate acceptance evidence.
