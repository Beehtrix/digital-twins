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

- [ ] A test scripts each effect, calls the twin as an unmodified client would, and sees the fault exactly where it was scripted, and normal answers before and after.
- [ ] A seed carrying fault rules replays to the same answers.
- [ ] Every error shape cites a capture or is marked believed.
- [ ] `mise run check` passes.
