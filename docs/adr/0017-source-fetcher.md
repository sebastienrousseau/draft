# 0017. Fetch a named source over HTTPS, from public addresses only

- **Status:** Accepted
- **Date:** 2026-12-04

## Context

Every source was a local file. A paper on arXiv, or one with an
open-access DOI, had to be downloaded by hand before `draft` could read
it. Reaching the network for a source is a new trust boundary: the
address comes from the user's command line, often pasted from a document
someone else wrote, and `draft` runs on the user's machine, inside their
network. A URL that names `169.254.169.254`, a router's admin page or a
port on localhost must not become a request from that machine.

`draft` already downloads full texts for `--check-citations` and
`--discover`, through `refs/resolve.Fetcher`, but only behind
`--resolve-refs`, and that path neither refuses plain HTTP nor private
addresses.

## Decision

A source argument that is not an existing file, and reads as an `https`
URL, an arXiv identifier (`2604.05018`, `arxiv:hep-th/9901001`) or a DOI
(`doi:10.…`, `https://doi.org/10.…`), is downloaded by `internal/fetch`
into the Sources directory as `<slug>-<sha8>.pdf`, and then read like any
local file. The fetcher:

- fetches over HTTPS only, and follows at most five redirects, each to
  HTTPS;
- resolves the host itself and dials only a global unicast address
  outside the private, shared (RFC 6598) and unique-local ranges, so the
  check applies to the address connected to, not to the name;
- never uses a proxy, which would make that check meaningless;
- reads at most `pdf.MaxSourceBytes` (256 MiB) and keeps the body only if
  it is a PDF;
- maps an arXiv DOI to arXiv, and any other DOI to the open-access PDFs
  OpenAlex lists for it, tried in order until one answers with a PDF; with
  none, it stops and says so. A copy in PubMed Central is read from its
  open-access collection on Amazon S3, since its pages answer a program with a
  check for people (2026-12-31: PLOS, eLife and JMIR records name no other
  PDF). It never fetches from behind a paywall.

The address the bytes came from is recorded in the manifest: as `url` on
the source in the `com.draftlib.grounding` assertion, and as the
ingredient's `document_id`.

## Alternatives considered

- **Reuse `refs/resolve.Fetcher`.** It is built for small bibliographic
  records (a 4 MiB cap, a response cache, retries) and has no address
  guard. Adding the guard there would change `--check-citations` and
  `--discover`, which tests serve from loopback, in the same change.
- **Check the host name against the address list before the request.**
  A name can resolve to a public address for the check and a private one
  for the connection. Dialling the checked address closes that gap.
- **Record the retrieval time.** It would make two runs over the same
  bytes produce different manifests, breaking the guarantee that
  unchanged input is a byte-identical no-op. The digest already pins
  what was read.
- **Accept any content type the readers handle.** HTML and EPUB readers
  do not exist yet (WP-E5.3); until then a URL that does not answer with
  a PDF is refused rather than guessed at.

## Consequences

- Naming a remote source is the opt-in to the network for that source.
  A run over local files makes no request it did not make before.
- A local file always wins: an argument that names an existing file is
  that file, even when it also reads as an arXiv identifier.
- A source on a private network (an intranet report) cannot be fetched;
  download it and pass the file.
- `refs/resolve.Fetcher`'s full-text downloads still accept HTTP and
  private addresses. Moving them onto this guard is its own change.

## Amendment, 2026-12: cited works' full texts go through the guard

A cited work's full text is downloaded at an address a bibliographic
record gives (an OpenAlex `pdf_url`, a Semantic Scholar entry): someone
else's data, as much as a URL in a document is. `--check-citations`,
`--discover` and `draft check` now download it with `fetch.Guarded()`,
the client a named source uses, and accept `https` addresses only. A
plain `http` address is refused before any request, and a refusal by the
guard is not retried, since the same address is refused again.

Bibliographic lookups (Crossref, OpenAlex, arXiv, Semantic Scholar) keep
their own client: their hosts are fixed in the code, not read from a
record. A test that serves a full text from loopback passes its own
client, as an offline run does.
