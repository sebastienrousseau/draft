# 0021. Route an engine failure by what it says about the backend

- **Status:** Accepted
- **Date:** 2026-12-08
- **Amended:** 2026-12-24, a lost Ollama model process is `Transient`;
  2026-12-14, structured session and ACP failures (P0.4);
  2026-12-12, adding `ModelMissing` (P0.14)

## Context

The engine chain treated every failure that was not a refusal the same
way: it moved to the next engine and tried the failed one again after 15
minutes. A rate limit, a user who is not signed in, a gateway error and a
crashed CLI all took that path (finding "No error classification" in
[the November audit](../AUDIT-2026-11.md)). So a single 429 sent the rest
of the queue to the fallback for 15 minutes, and a missing API key was
tried again every 15 minutes although waiting could never fix it.

The HTTP backends report a status and, for a rate limit, `Retry-After`.
Claude also reports structured assistant error codes and a final
`api_error_status`; ACP reserves -32000 for authentication. Other CLI
text and extension codes have no common routing contract.

## Decision

`engine.Classify` puts a failure in one of six classes, from typed errors
only:

| Class          | From                                                                 | The chain                                                                            |
| -------------- | -------------------------------------------------------------------- | ------------------------------------------------------------------------------------ |
| `Transient`    | HTTP 502, 503, 504, 529; an Ollama model process that ended mid-call | tries once more after 2 s, then falls back                                           |
| `RateLimited`  | HTTP 429                                                             | tries once more after `Retry-After` (10 s if none); falls back at once past a minute |
| `Auth`         | HTTP 401, 403; absent credentials; ACP -32000                        | falls back, says to sign in, never returns this run                                  |
| `ModelMissing` | Ollama's HTTP 404                                                    | falls back, names the `ollama pull` that fixes it, never returns this run            |
| `Refused`      | `ErrRefused`                                                         | unchanged: offers the prompt to the engines behind                                   |
| `Unclassified` | everything else                                                      | unchanged: falls back, tries again after 15 minutes                                  |

The HTTP backends return an `engine.HTTPError` whose message is the one
they printed before, so logs and users see no change in wording.

## Alternatives considered

- **Classify the CLIs' text as well.** Matching "rate limit" or "log in"
  in a CLI's output would cover the default backends, but it routes the
  queue on wording each CLI may change in any release, and a wrong match
  is silent. Failures without a structured code stay `Unclassified`.
- **Stop the run on `Auth`.** Plan v3 asked for it. The maintainer chose
  to keep the queue going on the next engine instead, with the sign-in
  warning, since a fallback the user configured is still their choice.
- **Retry with exponential backoff.** More than one retry holds the whole
  queue on one backend; one retry catches the blip, and the chain exists
  for the rest.

## Consequences

- A blip on an HTTP backend no longer demotes the queue, at the cost of up
  to a minute's wait for one call.
- Claude assistant `authentication_failed` and `oauth_org_not_allowed` map
  to `Auth`; `rate_limit` maps to 429 and `overloaded` to 529. An explicit
  terminal HTTP status takes precedence. A successful result overrides an
  earlier error. The original diagnostic remains the error message.
- ACP process/pipe failures preserve their actual cause in a local-only
  field; they never manufacture an authentication response. Unknown ACP
  codes and text-only providers remain `Unclassified`.
- The Claude fixture was captured from 2.1.346 without credentials or a
  model call. Other structured cases derive from the vendor schema, not
  invented message matching. Sources: [Claude Agent SDK][claude] and
  [ACP authentication][acp], checked 2026-12-14.
- 500 is `Unclassified`. It says only that the server failed: Ollama,
  for one, answers 500 when it aborts an answer that repeats itself
  ([ADR 0020](0020-vlm-reader.md)), and the same request would repeat it.
  The one exception is Ollama's 500 for a model process that ended during
  the call. Ollama starts another on the next request, so it is retried.
  It is recognised by the `net/http` error Ollama passes on for its
  loopback request, not by its prose; if that form changes, the failure is
  `Unclassified` again. On 2026-12-24 one such loss ended a 43-minute
  offline run (Ollama 0.40.22, qwen3.5:4b on 8 GB).

[claude]: https://code.claude.com/docs/en/agent-sdk/typescript#sdkassistantmessage
[acp]: https://agentclientprotocol.com/protocol/v1/authentication
