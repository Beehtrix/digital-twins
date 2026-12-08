# 064: Meta and rate limit

Depends on: none

## Goal

Milestone 1's `meta` and `rate-limit` operations are implemented and counted: `GET /meta`, `/octocat`, `/versions`, `/zen` and `GET /rate_limit`, in both API versions, matching `org-users` and the earlier scenarios.

## Context

[Milestone scopes](../../docs/milestones-scope.md#milestone-1-organisations-and-users) puts `meta/meta` and `rate-limit` in milestone 1. `meta/root` is done. Recorded in `org-users` (`captures/20261203T131638Z-org-users`) as every persona, both versions:

- `GET /versions` answers `["2026-03-10", "2022-11-28"]`: derived from the versions the twin serves, newest first.
- `GET /zen` answers a different phrase on every call. GitHub picks it at random from a fixed list, so the twin picks from the seeded random source (`internal/rng`), never `math/rand`.
- `GET /octocat` answers ASCII art with the zen phrase in its speech bubble (the bubble's width follows the phrase), and `?s=` sets the phrase.
- `GET /meta` answers GitHub's IP ranges, SSH key fingerprints and domains: GitHub-wide constants, pinned from the recording.
- `GET /rate_limit` is already served by hand (`writeRateLimit` in `internal/github/rest/conditional.go`, [rate limits](../../docs/rate-limits.md)) but isn't in `internal/github/rest/operations.txt`, so the milestone counts it as not implemented ([how a milestone is scored](../../docs/milestones-scope.md#how-a-milestone-is-scored)).

## In scope

- `meta/get`, `meta/get-octocat`, `meta/get-all-versions`, `meta/get-zen` through ogen (or by hand, where ogen can't serve a `text/plain` or `application/octocat-stream` body; say which and why in [REST codegen](../../docs/rest-codegen.md)).
- The zen phrases: GitHub's list, from every phrase recorded across the captures (nine so far); a phrase never seen recorded isn't invented. A declared nothing-to-fix cause for the phrase's value (`causeGitHubRandom`, added to `nothingToFix` with its reason: GitHub's own random choice, so no twin can match it), with the format (a string from the list) still compared.
- `/meta`'s body as a pinned constant with its source capture named, served to every viewer as recorded (anonymous included).
- `rate-limit/get` counted as implemented: list it in operations.txt and serve it through ogen, or teach the milestone scorer that a hand-served operation counts (whichever keeps one source of truth; say which in [fidelity](../../docs/fidelity.md#milestones)).
- The edge's differences on anonymous `/rate_limit` belong to card 063; check they still hold.

## Out of scope

- Rate-limit budgets themselves ([rate limits](../../docs/rate-limits.md); `causeBudgets` is nothing to fix).

## Done when

- [ ] The five operations are implemented in both versions and their `org-users` steps match, or differ only by the declared random choice.
- [ ] `rate-limit/get` counts as implemented in the milestone 1 block.
- [ ] No new unexplained divergence in any scenario, and `mise run verify` passes.
