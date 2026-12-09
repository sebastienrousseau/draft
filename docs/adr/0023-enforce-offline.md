# 0023. Enforce `--offline` with the operating system

- **Status:** Accepted
- **Date:** 2026-12-09

## Context

Offline was a failover, not a guarantee: when a session call failed, the
chain moved to Ollama (finding F22 in the plan). Nothing stopped a run
reaching the network. `auto` picks an installed session provider,
`--resolve-refs` looks references up, a source can be a URL, and any
helper draft starts could connect wherever it liked.

draft talks to Ollama itself, over HTTP on loopback. The helpers it
starts (`pdftotext`, `pdftoppm`, `textutil`, Docling, `sqlite3` for
Zotero, `c2patool`) need no network at all. So the question splits: what
draft itself asks for, and what its helpers can do.

## Decision

`--offline` (or `DRAFT_OFFLINE=1`) is refused unless it can be kept.

- **draft's own requests.** `auto` becomes Ollama for every stage. A
  named engine that is not Ollama, an Ollama or OCR host that is not
  loopback, and `--resolve-refs` are each refused, all named at once
  (`config.OfflineConflicts`). A source that is not a local file is
  refused rather than downloaded. The pipeline's reference client
  refuses every request, so a path the checks miss still sends nothing.
- **Helpers.** Every helper is built by `sandbox.Command`, which
  confines it when the run is offline: on macOS, `sandbox-exec` with
  `(deny network*)`, which also blocks loopback and the resolver's
  socket; on Linux, a new user and network namespace, whose only
  interface is its own loopback, down. Elsewhere `--offline` exits 2.
  `TestEveryHelperIsBuiltByCommand` fails on any other `exec.Command`,
  except in the engine files, which start providers an offline run
  refuses and `ollama serve`.
- **Before any work**, `sandbox.Check` runs a confined probe, so a
  machine that cannot confine (Windows, a Linux that forbids
  unprivileged user namespaces) refuses at once. `--doctor` reports it.
- **The manifest** records `"offline": true`, so a reader of the set can
  see how it was made.

## Alternatives considered

- **bubblewrap on Linux**, as the plan first said. It is an external
  tool users would have to install, a new dependency (AGENTS.md
  section 11). Go's `SysProcAttr` makes the same two namespaces with
  none. The maintainer chose this on 2026-12-09.
- **Run unenforced on Windows**, documented. A flag that says offline
  and does not enforce it is worse than no flag; the maintainer chose to
  refuse on 2026-12-09.
- **Confine draft itself**, by re-running under `sandbox-exec` with only
  Ollama's port allowed. That works on macOS only: on Linux a network
  namespace would cut draft off from Ollama too, so it would be two
  designs where one does.
- **A dial guard in every HTTP client.** Five clients to keep in step,
  each a place to forget. Refusing the settings that build them, plus a
  reference client that refuses everything, covers the same paths with
  one check each.

## Consequences

- draft's own process is not confined by the kernel: it must reach
  Ollama. Its requests are held by the configuration checks and the
  refusing reference client, which tests pin, not by the sandbox.
- Ollama is the user's own server and is not confined, including an
  `ollama serve` that draft starts.
- `sandbox-exec` is marked deprecated in its manual page. If a macOS
  release removes it, `sandbox.Check` fails and `--offline` is refused,
  not run unenforced. Confining a helper costs about 9 ms a start here
  (12.4 ms against 3.1 ms for `true`, 50 runs each, 2026-12-09).
- Linux distributions that forbid unprivileged user namespaces cannot
  use `--offline`. It was checked working on Ubuntu's 6.8 kernel with
  `apparmor_restrict_unprivileged_userns=1` (a Colima VM, 2026-12-09).
- On Linux a helper can still reach a Unix socket by its path, since the
  filesystem is shared; on macOS those are denied too.
- A helper that needs the network on first use, such as Docling
  fetching its models, fails offline; run it online once first.
- `draft check --offline` keeps its narrower meaning (look references up
  locally only) and does not confine its helpers.
- The memory profiles first planned with this item (pinned models for 8,
  16 and 32 GB) are a separate item, built once the models are chosen.
