# Source-backed corrections

`factcheck` checks correction proposals against records that the caller has
freshly verified through `claims.Verify` or the structured-data reader. It does
not extract claims, call a model or write an article.

`Parse` accepts one bounded JSON array. `Apply` requires unique, nonoverlapping
targets, a quote from the verified evidence and support for introduced numbers.
Computed results need checked arithmetic whose operand IDs and values match
the current verified data records. Any invalid proposal rejects the entire set
and returns the original body unchanged. Accepted changes retain byte offsets
into that original body for an audit log.

These checks establish quote and number traceability. They do not prove
semantic entailment, truth, or human review. Callers must pin source bytes,
record the correction log in provenance and preserve existing articles if
publication fails. The pipeline's `ProposeFactcheck` performs extraction and
validation without publishing a corrected article set.
