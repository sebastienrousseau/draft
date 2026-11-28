# 0012. Bind provenance to a canonical JSON claim ledger

- **Status:** Accepted
- **Date:** 2026-11-28

## Context

The claim ledger was a Markdown-like text file (audit 2026-09, item D4), and
a manifest's `ledger_sha256` was the digest of that text. Nothing but this
program's own renderer could produce those bytes, so a third party could not
recompute the digest from the claims, and the text carried no section, kind
or claim id. Later work (sections for the separate-source check, references,
a benchmark that scores ledgers) needs a machine-readable record.

## Decision

A run writes `<date>-<stem>.<token>-verified-claim-ledger.json`: schema 2,
serialised as RFC 8785 canonical JSON (`internal/jcs`), and `ledger_sha256`
is the SHA-256 of those bytes. The text ledger is still written beside it, as
a view for a person, and is not what the manifest binds. `--resume` reads
either form and re-verifies every record against the sections, as before, so
a JSON file is no more trusted than a text one. `--verify` looks for both.

## Alternatives considered

- **Keep the text ledger as the record and add fields to it.** Lost because
  its digest still depends on one renderer's line layout, and every new field
  is another line format to parse safely.
- **Plain `encoding/json` output.** Lost because its key order follows struct
  declaration and it escapes `<`, `>` and `&`; a digest of it names this
  encoder's choices, not the data. JCS is a published standard anyone can
  implement.
- **A JSON ledger only, with no text view.** Lost because fact-checking a
  draft means reading the ledger, and the text form is the readable one.

## Consequences

- Two files per kept ledger instead of one; cleanup removes both.
- Manifests written from v0.0.53 name a JSON ledger. Earlier manifests name a
  text ledger and still verify, because `--verify` compares file bytes.
- The page number planned for each record is not in schema 2: the readers do
  not yet keep page breaks (`NormaliseSpace` strips form feeds). It needs
  reader work first.
