---
name: draft-factcheck
description: "Apply source-backed corrections to a saved draft article set with a verification-bound correction log. Use for factual corrections to native sets; not for a general rewrite or a reference-only audit."
license: "MIT OR Apache-2.0"
metadata:
  maturity: "draft"
---

# Correct a saved article

1. Confirm the user requested corrections to this saved set. Inspect
   `draft --help` for `factcheck`; older releases may not provide the command.
   If it is missing, report that capability gap rather than substituting an
   unverified rewrite or installing a binary automatically.
2. Run `draft --json --verify SET-FILE` and inspect body, source, signature and
   existing correction-log status. The archived sources must be available for
   correction. Preserve discrepant body/final or YAML/final versions instead
   of choosing which editorial changes to discard.
3. Run `draft factcheck SET-FILE` using the requested provider/network policy.
   The native gate requires unique nonoverlapping edits, fresh verified support
   and introduced numbers backed by quotes or current checked calculations.
   Do not edit the set, manifest or change log directly to bypass a refusal.
4. Keep stdout and warnings separate. A no-op changes no article bytes. On
   publication or signing failure, read the native recovery outcome before
   retrying. Preserve any named recovery directory and stop other writers.
5. Verify the returned set and its recorded renditions with native `--verify`.
   Report the changes and private correction-log path. The new text has machine
   involvement; do not carry forward an old human approval as approval of it.

Quotations and numeric support establish traceability, not semantic entailment
or truth. Do not invent support, reduce limits, remove signatures, grant tools
to providers, publish the article or attest human review.

Use `draft-check` for an unrelated manuscript's citation audit and
`draft-review` for a human review view.
