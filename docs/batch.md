# Batch drafting

`draft run batch.conf` drafts one article per manifest job or topic folder,
uses the next empty publishing day, and archives inputs after a successful
job. One failing job does not stop the remaining jobs. The command exits 1
when any job fails and writes a JSON summary with `done`, `failed` and the
private log directory.

## Manifest

Paths are relative to the manifest's directory, rather than the shell's current
directory. The format is flat `key = value`, not TOML. Unknown keys, duplicate
keys, malformed quotes and ambiguous jobs are rejected before drafting.

```text
skeleton = article
schedule = one-per-day
out = Drafts
archive = Sources/Archives
topics = Sources
job.1.source = 2604.05018
job.2.sources = notes.md, paper.pdf
job.2.merge = true
```

`archive` is mandatory. `out` and `skeleton` override their configured defaults;
omitting them retains those defaults. `schedule` may be omitted or set to
`one-per-day`. `topics` and numbered jobs may be combined. Numbered jobs run in
numeric order, then topics in filename order.

`source` names one input, including a filename containing a comma. `sources`
is a comma-separated list and requires `merge = true` when it has more than
one input. Use topic folders for merged inputs whose names contain commas.
Numbers identifying jobs must be canonical integers from 1 to 1000.

Use single or double quotes for a value containing spaces or a comment marker.
Quotes are literal delimiters, with no interpolation or escape processing.
A quoted value may be followed only by whitespace or a comment. Unquoted
comments begin with a whitespace-separated `#` or `;`; a URL fragment remains
part of the URL. Settings do not execute shell commands.

## Topic folders

Each immediate subfolder of `topics` becomes one merged job. Names starting
with `_` or `.`, the configured archive folder and nondirectory entries are
skipped. Each topic needs at least two regular source files. Files starting
with `_` or `.` and nested directories are excluded. A topic with insufficient
inputs is reported as a failed job; the others continue.

Every selected regular file is an input, so keep unrelated files outside the
topic or prefix their names with `_`. Source symlinks and special files are
refused. A source path shared by multiple jobs is rejected in preflight,
because moving it after the first job would break the later job.

## Provider selection and preview

Batch drafting shares `--engine`, `--extract-engine`, `--write-engine`,
`--reader`, `--model`, `--offline` and `--no-fallback` with ordinary drafting.
Other runtime settings use the existing environment and config layers.
No provider gains tools, permissions or a different model default.
Online providers receive the selected source text. Use `--offline` for local
processing.

```console
draft run --dry-run batch.conf
draft run --engine codex --no-fallback batch.conf
```

A dry run checks the manifest and topic plan without fetching inputs, starting
a model, creating outputs or moving files. Invalid topic plans are included
with an `error` and produce exit 1. An explicit provider must be installed;
`--no-fallback` retains a provider failure rather than switching engines.
An offline batch refuses remote inputs and retains the operating-system
confinement of ordinary offline drafting.

## Archiving and recovery

Each job first creates a private source snapshot in a unique folder under the
archive, with a 64 MiB total byte budget and at most 256 inputs. The pipeline
reads those exact paths, so its source hashes and signed provenance still
resolve after originals leave the topic. Originals remain in place throughout
generation. The snapshots and logs are private files, not public uploads.

Snapshot filenames carry the one-based manifest position, such as
`001-paper.pdf` and `002-paper.pdf`. Equal filenames from different source
folders stay distinct, and their archive positions preserve manifest order.

After a job produces its article and provenance, every original is checked
against its snapshot digest before any original is removed. An original
edited during generation is preserved and reported as an error. The saved
article retains its snapshot inputs. A generation failure removes unused
snapshots and leaves originals in place. If an output was already saved before
an interruption, its snapshots remain available for verification and recovery.

A failure during final archiving or log writing is reported; existing outputs
and archived bytes are retained. Inspect the named log and archive before
retrying such a job. Multiple filesystem removals are not one transaction, and
external writers must not modify inputs during final archiving.

An exclusive marker coordinates day reservations between batch processes.
Existing day contents are never overwritten. Later jobs advance beyond an
attempted day, preserving failed-job evidence. The publishing date is used in
folders, filenames and frontmatter; provenance retains the actual generation
time. Ordinary jobs also keep the day on which they started across midnight.

## Logs and limits

Each job has a JSON Lines record under `out/batch-logs/run-*/`. Records use the
same schema as ordinary `--json` runs, with batch name, publishing date,
original inputs and archive path added. They include the actual engine,
provider warnings, timing, reported usage and provenance. `draft --stats` can
read these files. Unknown cost is not recorded as a measured free run.

Manifests are limited to one MiB, planning to 1000 jobs/directory entries, and
each topic to 256 entries. Directory reads and snapshot reads are bounded.
The publishing-day search is limited to 3660 days. No model is installed and
no external service registration is performed by this command.
