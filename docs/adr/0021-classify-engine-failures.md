# 0021. Route an engine failure by what it says about the backend

- **Status:** Accepted
- **Date:** 2026-12-08
- **Amended:** 2026-12-12, adding `ModelMissing` (plan item P0.14)

## Context

The engine chain treated every failure that was not a refusal the same
way: it moved to the next engine and tried the failed one again after 15
minutes. A rate limit, a user who is not signed in, a gateway error and a
crashed CLI all took that path (finding "No error classification" in
[the November audit](../AUDIT-2026-11.md)). So a single 429 sent the rest
of the queue to the fallback for 15 minutes, and a missing API key was
tried again every 15 minutes although waiting could never fix it.

Only the HTTP backends, the API engines and Ollama, report failures in a
form a program can read: a status code and, for a rate limit, a
`Retry-After` header. Session CLIs and ACP agents report free text.

## Decision

`engine.Classify` puts a failure in one of six classes, from typed errors
only:

| Class          | From                      | The chain                                                                            |
| -------------- | ------------------------- | ------------------------------------------------------------------------------------ |
| `Transient`    | HTTP 502, 503, 504        | tries once more after 2 s, then falls back                                           |
| `RateLimited`  | HTTP 429                  | tries once more after `Retry-After` (10 s if none); falls back at once past a minute |
| `Auth`         | HTTP 401, 403; no API key | falls back, says to sign in, never returns this run                                  |
| `ModelMissing` | Ollama's HTTP 404         | falls back, names the `ollama pull` that fixes it, never returns this run            |
| `Refused`      | `ErrRefused`              | unchanged: offers the prompt to the engines behind                                   |
| `Unclassified` | everything else           | unchanged: falls back, tries again after 15 minutes                                  |

The HTTP backends return an `engine.HTTPError` whose message is the one
they printed before, so logs and users see no change in wording.

## Alternatives considered

- **Classify the CLIs' text as well.** Matching "rate limit" or "log in"
  in a CLI's output would cover the default backends, but it routes the
  queue on wording each CLI may change in any release, and a wrong match
  is silent. Their failures stay `Unclassified` until a CLI reports a
  typed error.
- **Stop the run on `Auth`.** Plan v3 asked for it. The maintainer chose
  to keep the queue going on the next engine instead, with the sign-in
  warning, since a fallback the user configured is still their choice.
- **Retry with exponential backoff.** More than one retry holds the whole
  queue on one backend; one retry catches the blip, and the chain exists
  for the rest.

## Consequences

- A blip on an HTTP backend no longer demotes the queue, at the cost of up
  to a minute's wait for one call.
- The default session CLIs gain nothing until they report typed errors.
- 500 is `Unclassified`. It says only that the server failed: Ollama,
  for one, answers 500 when it aborts an answer that repeats itself
  ([ADR 0020](0020-vlm-reader.md)), and the same request would repeat it.
