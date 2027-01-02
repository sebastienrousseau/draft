# 0025. Serve the checks to agents over MCP, read-only and confined

- **Status:** Accepted
- **Date:** 2026-12-10

## Context

An agent that writes or edits a paper cannot call draft's checks: it would
have to run the CLI and parse text meant for people. Plan item P2.5 (the
November audit's F25) asks for a Model Context Protocol server. The current
revision, 2026-07-28, has no handshake: every request carries its version
and client capabilities in `_meta`, results carry `resultType`, and a
server must implement `server/discover`. Agents released before it open
with `initialize` (2025-11-25 and earlier). The specification lets a
"dual-era" server serve both: "A request carrying modern per-request _meta
is served statelessly according to this revision. An initialize request
selects legacy semantics, scoped to the stdio process (stdio) or the
session (HTTP)." The maintainer chose to serve both revisions, and both
transports, in one change.

What the server hands an agent is text from documents the user did not
write, and the agent may itself be following instructions from such a
document.

## Decision

`draft serve` speaks MCP 2026-07-28 and 2025-11-25 over stdio, or over
Streamable HTTP with `--http`, through `internal/mcp`, written for draft
with the standard library (no SDK). It offers three tools, all read-only:

- `check`: `draft check --json` on a manuscript, model support off unless
  asked for, the network off when `offline` is set.
- `verify`: `draft --verify --json` on a set, the verification record.
- `ledger`: the kept claim ledger whose SHA-256 the set's manifest
  records; a ledger the digest does not name is never returned, even one
  named for the set.

The rules that bound it:

- **Confined.** Every path is resolved, links included, and refused unless
  it lies under `--root` (the current folder by default); for `verify` and
  `ledger` the set's day folder must lie there too, since they read beside
  the file.
- **Read-only.** No tool writes under `--root`; `check` uses draft's own
  cache, as the CLI does. Tested by comparing the folder before and after.
- **Loopback only over HTTP.** `--http` refuses any address that is not
  loopback, there being no authentication; a request whose `Origin` is
  not loopback gets 403, against DNS rebinding, as the specification
  requires. POST only; no session IDs are minted.
- **Results are data.** Every tool's description says its text is quoted
  from documents and must not be taken as instructions.
- **Strict on the wire.** A 2026-07-28 request without its `_meta`, or
  over HTTP without `MCP-Protocol-Version`, `Mcp-Method` and `Mcp-Name`
  matching the body, is refused; batches, unknown tools and unknown
  arguments are refused rather than guessed at. A tool call can be
  cancelled; its reply is then not sent.

## Alternatives considered

- **The official Go SDK.** A new dependency and its tree, for a protocol
  this narrow: three methods a revision, JSON-RPC over lines or POSTs. The
  repository adds no dependency without the maintainer's approval (AGENTS
  section 11), and none was sought.
- **2026-07-28 only.** Smaller, but agents still on 2025-11-25 could not
  connect; the maintainer chose both.
- **Return the ledger `--verify` would compare.** `findLedger` also
  returns a ledger named for the set so that verify can report a modified
  one. A tool's answer is taken as the article's own, so it returns only
  the digest-bound one.
- **More tools** (`extract_claims`, `verify_quote`, `resolve_reference`,
  listed by plan 3): left until a client asks.

## Consequences

- An agent can check a manuscript, verify an article and read its claims
  without parsing CLI output.
- `check` without `offline` sends each reference entry to arXiv, Crossref,
  OpenAlex, PubMed and `doi.org`, and opens the pages entries link, as the CLI
  does; the tool says so, and is marked `openWorldHint`.
- A file outside `--root` cannot be read through the server; to check one,
  serve its folder.
- The server has no authentication. On stdio only the agent that started
  it can reach it; over HTTP anything on the machine that can reach the
  loopback port can call the tools.
- Two revisions are maintained. When agents have moved to 2026-07-28, the
  legacy path (`initialize`, `ping`) can be removed as its own change.
- Not checked against a real agent: no conformance suite was found for
  2026-07-28, and the tests are this repository's own transcripts.
