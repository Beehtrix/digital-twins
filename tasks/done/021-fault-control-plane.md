# 021: Fault control plane

Depends on: 008

Needs test org: only to record error shapes that aren't in `captures/` yet (secondary rate limits, 502, 503, timeouts). The control plane, matching and effects don't need it.

## Goal

A harness can script faults through `/_twin/faults` so that an unmodified consumer meets GitHub's real failures at exactly the points a test chooses.

## Context

See "Fault injection" in [AGENTS.md](../../AGENTS.md): faults are explicit and scripted, never random, never triggered by special request headers. The [server](../../docs/server.md#control-plane) lists `/_twin/faults` as not yet built. The `reads` [raw captures](../../docs/raw-captures.md) already hold some real error shapes: the anonymous primary rate limit (403), rate-limit headers, bad credentials, and GraphQL validation errors.

## In scope

- **Control endpoints.** `POST /_twin/faults` to add a rule, `GET` to list rules with how often each has fired, `DELETE` to clear them. Follow the existing control plane's conventions: JSON, atomic, its status codes.
- **Matching.** HTTP method and path pattern, or GraphQL operation name; then the nth matching call, the next N calls, or every call from a point onward. Calls are counted in the order the twin serialises them, so a run replays exactly.
- **Effects:**
  - primary and secondary rate limits, with GitHub's status, body and headers (`x-ratelimit-*`, `retry-after`);
  - 502 and 503;
  - timeouts returned instantly in GitHub's real shape, without waiting on the wall clock.
- **Fault rules are events.** They go through the one append function and are part of the event log, so `GET /_twin/events` rebuilds a twin with its faults, and so a seed can carry them. Record that decision in `docs/` if it's taken, or why not if it isn't.
- **Evidence.** Each shape names its source: a capture file, or GitHub's docs, marked "believed" until recorded.
- Tests through both APIs, and a doc linked from AGENTS.md.

## Out of scope

- GraphQL `errors` inside a 200 with partial `data`, and the node-count size rule (backlog: `graphql-error-faults`).
- Rate-limit headers on every response and a real request budget (backlog: `rate-limit-modelling`).
- Git clone faults (until git serving exists; backlog: `git-clone-serving`).

## Done when

- [x] A test scripts each effect, calls the twin as an unmodified client would, and sees the fault exactly where it was scripted, and normal answers before and after.
- [x] A seed carrying fault rules replays to the same answers.
- [x] Every error shape cites a capture or is marked believed.
- [x] `mise run check` passes.

## Outcome

Built, described in [docs/faults.md](../../docs/faults.md):

- **Control plane.** `POST /_twin/faults` scripts a rule, `GET` lists the rules in force with `matched` and `fired`, `DELETE` clears them. A rule matches `path` (a pattern: `{name}` or `*` for one segment, a final `**` for the rest, case-insensitive literals, query string ignored) with an optional `method`, or a GraphQL `operation` name (its `operationName`, or the document's only operation). `after` and `times` give the window: nth, next N, or from a point on. Effects: `primary_rate_limit`, `secondary_rate_limit`, `timeout`, `bad_gateway`, `service_unavailable`, with `status` (429, 504), `retry_after` and `reset_after`.
- **Rules are events** (decision recorded in faults.md): `fault_scripted` and `faults_cleared` in a new `faultdomain`, caused only by the harness, projected into `fault_rules` (`faultproj`). A seed carries them, `GET /_twin/events` saves them, and a future `at` schedules a rule like any event. Firings are not in the log: they depend on requests, so the twin counts them in memory, under the lock, in the order it serialises requests. Replay means the same seed, clock moves and requests give the same answers; a twin rebuilt from saved events starts the counts at zero. Rules are `eventlog.Unstepped`, so scripting one doesn't move a step clock (a rule isn't a GitHub write); each still takes a sequence number, so later IDs shift by one per rule, as with `token_issued`.
- **Matching** runs in `exclusive`, before the handler, so a fault replaces the request. Every matching rule counts a call, and the oldest rule whose window holds it fires. The GraphQL body is read before the lock to find the operation name.
- **Shapes** are in `internal/github/faults`, each with its source. Captured: the anonymous GraphQL 403 (the twin's own anonymous answer now uses the same function) and `X-RateLimit-Limit: 5000` for a token. Believed, from GitHub's docs and well-known messages: everything else (REST primary limits, the GraphQL 200 `RATE_LIMITED`, secondary limits, timeouts, 502, 503). No capture was made: none would settle a shape without provoking a failure.
- **Tests**: every effect through both APIs, with normal answers before and after the fault (`TestFaultEffects`); windows, patterns, methods, operation names, oldest-wins (`TestFaultWindowsAndMatching`); a scheduled rule; control-plane errors; a bot named by its installation; and `TestSeedCarryingFaultsReplays`, where a twin rebuilt from saved events gives the same answers in the same order. `fidelity.World.Faults` scripts rules before a replay: `TestReplayScriptedFault` checks the fault on the anonymous `Private` and `Anonymous` calls of `reads` replays exactly as GitHub's captured 403 does, and that moved one call later it diverges there and nowhere else. Breaking the window, the method match or oldest-wins fails tests.

**Twin bug found**: `GET /repos/{owner}/{repo}` answers 500 for a repository with no push (null `pushed_at`, which the REST description requires). The base and lab worlds auto-initialise every repository, so nothing had caught it. Backlog: `empty-repository-reads`. The fault tests read pull request lists instead.

**Deferred**: errors beside partial data and the size rule (`graphql-error-faults`, now noting what 021 built); rate-limit headers on every response (`rate-limit-modelling`); a `search` resource (every REST limit reports `core`); git clone faults; matching on the viewer or query parameters.

**Lint**: contextcheck flags the two callers of `twin.New` that have a context in scope (`cmd/github-twin`, the fidelity replayer). Its chain is `twin.New` → `Projection.Rebuild` → `Projection.Observe`, which has no context to take because `eventlog.Observer` has none. A nolint in the doc comment of `projection.New` or `Observe` doesn't suppress it for callers (nolintlint reports the directive as unused), so the suppressions stay on the two calls, each with its reason.
