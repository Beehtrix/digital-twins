# 025: Rate limits and conditional requests

Depends on: 008, 020, 021

Needs test org: recording a 304 exchange, a budget being spent, and GraphQL query costs. Header shapes are already in every capture.

## Goal

Every response carries GitHub's rate-limit and caching headers from a modelled budget on the simulated clock. GraphQL answers `rateLimit` and charges each query's cost. A conditional request gets a 304 that costs nothing. A consumer's throttling and caching logic then behaves against the twin as it does against GitHub.

## Context

These are the two largest cross-cutting divergences in the [fidelity replay](../../docs/fidelity.md): "rate limits are not modelled" (every `X-RateLimit-*` header is missing on every step) and "conditional requests are not modelled" (`ETag`, `Last-Modified`, `Cache-Control`). AGENTS.md lists rate-limit headers among the behaviour written by hand. [Faults](../../docs/faults.md) already injects rate-limit errors with GitHub's shapes, but with no budget behind them. This card merges the backlog cards `rate-limit-modelling` and `conditional-requests`.

## In scope

- A budget per viewer and resource (`core`, `graphql`, `search`, ...), with GitHub's limits per kind of viewer (anonymous, user, App installation), reset windows on the twin's clock, and the `X-RateLimit-Limit/Remaining/Used/Reset/Resource` headers on REST and GraphQL.
- `GET /rate_limit` and GraphQL `rateLimit { limit cost remaining used resetAt nodeCount }`, with GitHub's query cost rule.
- Running out: GitHub's primary-limit error once the budget is spent, joined with the fault control plane's rate-limit effects so the two agree.
- REST `ETag` (weak, changing exactly when the representation does), `Last-Modified` on single resources, `Cache-Control` as captured, `Vary`, and 304 on `If-None-Match` / `If-Modified-Since` without spending budget (if recorded so).
- Budgets are state derived from requests, so say how replay handles them (as faults do).
- Record whatever isn't captured yet, then narrow the fidelity declarations.

## Out of scope

Secondary limits beyond the scripted faults; search's own caps; token scopes (`X-OAuth-Scopes`, a separate declared divergence).

## Done when

- [x] The rate-limit and conditional-request declarations are gone from the replay, or narrowed to named, recorded root causes.
- [x] Tests cover spending, reset on the clock, running out, the GraphQL cost, and 304s through both APIs where they apply.
- [x] A doc says how it works and what evidence each rule has.

## Outcome

- **Captured** with `scripts/capture/limits.sh` (`captures/20261201T083900Z-limits`, replayed as `limits`; `lib.sh` gained `HEADER=` for one extra request header). It recorded REST spending, GraphQL cost probes at the rounding edge, the node limit both ways, dry runs, and conditional requests by tag, list, `*`, `W/` and date, for a token and anonymously. The rules and their evidence are in [rate limits](../../docs/rate-limits.md).
- **Budgets** (`internal/ratelimit`, `internal/github/budget`): one per caller (anonymous by address, user, installation) and resource, with GitHub's 15 resources and order, windows opened by the first spend on the simulated clock, and `X-RateLimit-*` on every REST and GraphQL answer. A request the budget can't pay for gets the primary limit's shape from `faults.WritePrimary`, which scripted faults share. `GET /rate_limit` is written by hand, with each caller's key order and `rate` only for `2022-11-28`. `twin.Config.RateLimits` overrides limits; the package and agreement tests raise them.
- **GraphQL cost** (`graphql/cost.go`): GitHub's request and node rule, free `rateLimit`-only queries, dry runs that answer only `rateLimit`, 1 for invalid queries, and `MAX_NODE_LIMIT_EXCEEDED` with both messages. That limit made the agreement tests nest pages of 100 then 40, as GitHub requires.
- **Conditional requests** (`rest/conditional.go`): a strong ETag per representation and viewer, `Last-Modified` on pull requests, their files and repositories, GitHub's `Cache-Control`, `Vary` and anonymous `Accept-Ranges`, and 304s. A token's 304 is free and an anonymous one costs 1. A 304 drops `Link` and, for a token, the types.
- **Found on the way**: `authorAssociation` hides a concealed membership from a viewer who can't see it. An anonymous viewer read `COLLABORATOR` for a concealed member with a grant.
- **Replay**: bodies are compared before headers, so a lagging `Last-Modified` diverges alone. ETags are keyed, and the recorded `If-None-Match` and `If-Modified-Since` send the twin's own values. `RecordingVersion` is 2. The "rate limits" and "conditional requests" declarations are gone. What's left is narrowed to recorded causes: GitHub's counts include outside traffic, weak ETags on streamed bodies, `Last-Modified` lag at 11 `pr-bumps` steps, Go dropping `Content-Type` from a 304, and the anonymous `/rate_limit` from the edge. Fidelity went from 84.5% to 88.3%, with 0 unexplained.
- **Tests**: the limiter (spend, reset, exhaustion, alias, overrides), REST (headers, exhaustion after 60 anonymous calls, `/rate_limit` bodies for both versions, 304s by tag and date, free and costly 304s, no `Link`), GraphQL (cost and rounding, `nodeCount`, free and dry-run queries, the node limit, `RATE_LIMITED`), `TestRateLimitAgrees` (GraphQL against REST), and the association rule.
- Left in the backlog: [app-rate-limits](../backlog/app-rate-limits.md) (an App capture, scaling, a flag or control for budgets) and [edge-error-headers](../backlog/edge-error-headers.md).
