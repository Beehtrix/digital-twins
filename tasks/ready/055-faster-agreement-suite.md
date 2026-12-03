# 055: A faster agreement suite

Depends on: none

## Goal

`mise run check` runs in well under a minute after a typical change, without the agreement tests losing what they catch, so agents and Jack's laptop stop spending four minutes per loop.

## Context

Measured on 2026-12-03 (`go test -count=1 ./...`): the suite takes 236 s wall, and `internal/github/agreement` alone takes 234 s. The next slowest package is `internal/gitmodel` at 48 s. Inside agreement, run in parallel:

| Test                              | Time      |
| --------------------------------- | --------- |
| `TestAgreementUnderChange`        | 221 s     |
| `TestAgreementAtTheSameClockTime` | 167 s     |
| `TestBaseWorldAgrees`             | 108 s     |
| everything else                   | under 6 s |

They ask the real server over both APIs, as every viewer, for every entity and subject, at every step ([API agreement](../../docs/api-agreement.md)). Almost any change to the twin invalidates the package, so it runs on nearly every `check`.

## In scope

- Profile first: is the time in starting twins or rebuilding projections, in HTTP round trips, in GraphQL execution, in the comparison, or just the size of the matrix? Record what you find in the Outcome.
- Fix what's wasteful (sharing a server between read-only subtests, batching GraphQL, rebuilding less), without dropping coverage.
- If it's still slow, a sampled matrix under `-short` for `mise run check`, with the full matrix in `mise run verify`. The sample must be deterministic (a seeded choice through `internal/rng`, printed so a failure replays) and still cover every entity, viewer kind and step at least once.
- `internal/gitmodel`'s 48 s, if the same approach applies cheaply.
- Keep the [mutation check](../backlog/agreement-mutation-check.md)'s spirit: a deliberately broken field must still fail `check`.

## Out of scope

- Codegen caching (card 054).

## Done when

- [ ] `go test ./internal/github/agreement/` (or the `check` variant) takes under 30 s, with before and after timings in the Outcome.
- [ ] A deliberate disagreement (one REST field changed) still fails `mise run check`.
