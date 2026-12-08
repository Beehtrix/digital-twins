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

- [x] The five operations are implemented in both versions and their `org-users` steps match, or differ only by the declared random choice.
- [x] `rate-limit/get` counts as implemented in the milestone 1 block.
- [x] No new unexplained divergence in any scenario, and `mise run verify` passes.

## Outcome

Done 2026-12-08, offline from `captures/` and the specs.

- **All five through ogen.** `meta/get`, `meta/get-octocat`, `meta/get-all-versions`, `meta/get-zen` and `rate-limit/get` are in `operations.txt`. Four of the bodies are written past ogen's encoder with the existing `errTextBody` path (`textBody` now carries the whole Content-Type). [REST codegen](../../docs/rest-codegen.md#bodies-written-past-the-encoder) says why for each. `GET /versions` uses the generated encoder. Its versions come from the clock, asked as `selectVersion` asks it.
- **`rate-limit/get` counts** because it is in `operations.txt`, the one source of truth, so the scorer has no exceptions ([fidelity](../../docs/fidelity.md#milestones)). Its hand-written body is unchanged (`rateLimitBody`), and so are its free cost and headers. The fasthttp front on anonymous `/rate_limit` from card 063 still holds: `reads` 049, `limits` 035 and `root` 002 replay with no new divergence.
- **Zen.** There are eleven phrases, not nine: `/zen` recorded nine, and `/octocat` added two. They are drawn from a new fork of the twin's seeded source, `twin.Draws`, which marks the read trace incomplete. The new nothing-to-fix cause `causeGitHubRandom` is declared on the 10 zen steps and the 8 octocat steps (`body`, value only).
- **Octocat.** The art is checked against all 18 captured octocat bodies (`TestOctocatArt`). Its body lives in `octocat.txt`: golangci-lint's dupword `--fix` rewrote the Octocat's legs when it was a Go string.
- **Plain text.** `/zen` and `/octocat` send no `X-GitHub-Media-Type`, OAuth headers, ETag or cache headers. Their `Vary` is the encoding's, and anonymous callers get `Accept-Ranges` (captured). The server no longer adds its default media type to `text/plain` or octocat-stream.
- **Octocat's budget.** `/octocat` spends nothing and reports an unspent core budget whose window starts now (captured).
- **`/meta`.** The body is `meta.json`, pinned from `org-users` 183. Every viewer and version recorded it byte for byte the same. GitHub's key order is kept: no `dependabot`, no `SHA256_DSA`. The capture library redacted GitHub's IPv4 ranges, so each one is `192.0.2.0` with its real prefix length. The backlog card `meta-ipv4-ranges.md` re-captures them.
- **A normaliser bug.** The normaliser took digits in `/meta`'s keys, host names and IPv6 ranges for IDs (for example `pipelinesghubeus2` beside user 2). `/meta`'s body now keeps everything but the `<client ip>` redaction (`constants`, `RecordingVersion` 6, recordings regenerated).
- **Anonymous `/meta`'s weak ETag** (steps 598 and 1199) joins the existing `causeWeakETag` declaration.
- **Believed, not captured.** Each would be confirmed by a capture of:
  - `?s=` setting the octocat's words: `GET /octocat?s=...` as any persona;
  - an anonymous caller's `/octocat` (headers and budget): `GET /octocat` without a token;
  - a multi-line or very long `s`: the same capture with such words.
- **Fidelity, milestone 1:**
  - before: REST 25 of 139 implemented; values 156,998 compared, 43,680 matched, 111,594 not implemented, 1,258 fixable, 466 nothing to fix, 0 unexplained;
  - after: REST 30 of 139 implemented; values 156,908 compared, 138,563 matched, 16,602 not implemented, 1,258 fixable, 485 nothing to fix, 0 unexplained;
  - not MET.
- **Checks.** `go test` fails only in the known `TestGhCLI` and `TestGhDifferential` (gh 2.106.0 against the pinned 2.105.0). Run by hand: gen, `golangci-lint fmt`, `go mod tidy`, golangci-lint (0 issues) and oxfmt all pass, and `mise run fidelity` exits 0. The agreement suite's coverage list names the five operations with the tests that cover them (`rate-limit/get` is compared with `Query.rateLimit` by `TestRateLimitAgrees`). Its selection, sampling and skips are unchanged, so no mutants run.

For later cards:

- `rest.New` takes a `Random` (`twin.Draws`) after the clock.
- A body that ogen can't encode as GitHub sends it now goes through `textBody`, with its whole Content-Type.
