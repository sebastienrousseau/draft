# Correcting an article set

```console
draft factcheck --engine codex path/to/final/article-final.md
```

The command re-reads the set's archived sources, verifies extracted claims and
asks the edit engine for individual corrections. Existing provider selection,
fallback and offline restrictions apply. `DRAFT_EDIT_ENGINE` and
`DRAFT_EDIT_MODEL` select the editing route. The command prints its outcome as
JSON on stdout and warnings on stderr.

Each correction needs a unique old span, a nonoverlapping replacement and a
support quotation from the fresh verified ledger. Introduced numbers must
occur in that support or a calculation checked against current data values.
The response is limited to one MiB and 64 edits, with each field limited to
16,384 UTF-8 bytes. The full article must fit the existing review context.
An invalid proposal rejects the complete edit set.

These checks establish quotation and number traceability. They do not prove
semantic entailment or truth. A correction records machine involvement and
does not retain an earlier human approval as approval of the new text. The
previous manifest is preserved in the correction log for inspection.

## What changes

An accepted correction updates the body, final Markdown, attribution, manifest
and every recorded HTML, DOCX or PDF rendition. Curated frontmatter and the
publishing date are preserved. If body and final text disagree, or YAML and
final metadata disagree, the command refuses to choose between those versions.
Unrecorded or edited renditions are also preserved by refusing the correction.

The new manifest binds a private correction log and a fresh canonical claim
ledger in `provenance/`. A missing or changed correction log fails both human
and JSON `--verify`. Original sources must exist and match their recorded
digests before checking. A private snapshot preserves each basename and the
exact bytes used; those snapshots are retained after successful publication.
Keep them for future fact-checking. Ordinary verification can report missing
sources without failing, as for other article sets.

A no-op writes no corrected files or log. Malformed responses, invented
support, unsupported numbers and signing failures leave the old set untouched.
Concurrent changes to the article set or its source files cause a refusal.

## Signing and recovery

A set with an existing signed credential requires a configured certificate,
key and `c2patool`; its original credential must verify. A fresh credential is
signed and verified over staged corrected text before publication. A signing
failure never downgrades the set to unsigned.

Fact-check runs reserve a per-set lock and stage outputs before publishing.
Private flushed backups precede the final file renames. A publication failure
restores old files and removes newly created outputs. A rollback that encounters
another edit preserves it rather than overwriting it.

Several renames cannot be one portable filesystem transaction. Do not run other
writers against the set during the short publication window. If rollback also
fails, the error names a private `.draft-recovery-*` directory: `index.json`
maps each original destination to its backup bytes and permissions, and records
which files did not exist. Preserve that directory, stop other writers and
inspect those versions before restoring. An interrupted process can leave that
recovery directory and a stale fact-check lock; establish that no run is active
before removing the lock. Nothing silently discards the recoverable originals.
