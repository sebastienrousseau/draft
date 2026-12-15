# Provider failure fixtures

`claude-auth.jsonl` is the assistant error and final result from Claude Code
2.1.346 on 2026-12-14, called with `--bare`, no credentials, no tools, no MCP
servers and an isolated config directory. It exited 1 without a model call.
Only the error-routing fields remain; session IDs and unrelated fields were
removed. The human message is retained to check that routing does not depend
on its wording.

The typed fields follow the [Agent SDK reference][sdk]. ACP authentication
uses the protocol's [authentication-required code][acp], not a CLI message.
Synthetic cases in the Go tests exercise other schema-defined values and are
not represented as captured failures.

[sdk]: https://code.claude.com/docs/en/agent-sdk/typescript#sdkassistantmessage
[acp]: https://agentclientprotocol.com/protocol/v1/authentication
