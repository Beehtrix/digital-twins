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

- [ ] The rate-limit and conditional-request declarations are gone from the replay, or narrowed to named, recorded root causes.
- [ ] Tests cover spending, reset on the clock, running out, the GraphQL cost, and 304s through both APIs where they apply.
- [ ] A doc says how it works and what evidence each rule has.
