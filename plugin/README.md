# Draft agent workflows

These four draft skills use the installed `draft` CLI to create research
articles, check manuscript references, correct saved article sets and present
human review views. Install Draft and the provider required by your workflow
separately. The package does not install binaries, models or credentials.

`draft-article` starts a new research draft. `draft-check` audits an existing
manuscript. `draft-factcheck` corrects a native article set against its archived
sources and preserves verification evidence. `draft-review` prepares a human
review view; it does not impersonate an independent reviewer.

The Claude plugin also declares a stdio MCP server, `draft serve --root .`.
Its root is the host process's current working directory. Load it only in the
workspace whose article files you intend to expose. The host controls whether
to enable that server. The other packages contain skills only and do not
modify MCP configuration. No package adds hooks or grants provider tools.

Use the native `draft --help` and `draft --doctor` to check capabilities before
running a workflow. Check that help lists `factcheck` before using the
saved-set correction workflow. A development package identifies its source commit
and dirty state; its version is not evidence that a release was published.

All skills retain draft maturity. Static validation and loader discovery do
not establish an improvement in quality, cost or completion rate. Keep model
output untrusted and obtain human approval before publishing or attesting a
review. Quote traceability does not prove factual truth.

The accompanying `draft-agent-package.json` inventories copied bytes and their
SHA-256 digests. It detects drift against those recorded bytes; it is not a
cryptographic signature or proof of who produced the package.
