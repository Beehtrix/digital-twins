# 023: Consistency delay toggles

Depends on: 013, 019, 020

## Goal

A harness can turn on GitHub's captured delays, a late and coalescing `updatedAt` bump and `mergeable` reading `null` after a change, so a consumer's sync can be tested against the inconsistencies that make it miss data. By default the twin stays consistent.

## Context

AGENTS.md: "consistent by default, inconsistent on request", and "async" behaviour is a visibility rule, not a background job. The captures ([raw captures](../../docs/raw-captures.md)) show reviews, replies, dismissals and review comment deletes bumping the PR about 10 s late, with a second delayed bump dropped while one is pending, and `mergeable` reading `null` after an open, a push or a reopen ([pull request domain](../../docs/domain-pull-requests.md)). The fidelity replay declared both as divergences. This card merges the backlog cards `delayed-updatedat-bumps` and `mergeable-timing-toggles`.

## In scope

- Settings as harness events, served at `/_twin/consistency` and set by the story builder.
- The delayed bump with coalescing, sorting and cursors on the readable value.
- The `mergeable` window after an open, a reopen and a head move.
- The lab world running GitHub's values, with the fidelity declarations narrowed to what is still left.

## Out of scope

- The push lag (a push reaching the PR about 1 s late), search lag, REST issues including PRs, and a base move resetting `mergeable`.

## Done when

- [x] Delays are off by default, and existing tests and seeds are unchanged.
- [x] With them on, the timing matches the captures, and a rebuild equals the projection built event by event.
- [x] The fidelity replay passes with fewer declared steps, and turning a delay off in the lab fails it.

## Outcome

- **Settings are events.** `consistdomain` adds `consistency_set` (harness only, unstepped, each value 0 to 3600 s). `consistproj` holds one row of it. `POST /_twin/consistency` sets the values and `GET` reads them; `World.Delays` sets them in a story. The settings are `updated_at_delay`, `mergeable_delay` and `mergeable_push_delay` ([consistency](../../docs/consistency.md)).
- **Fixed in the tick, hidden at read time.** A system reads the settings in the tick of the event it delays and writes down when the value becomes readable: `pulls.pending_updated_at`/`pending_visible_at` and `mergeable_hidden_until`. `Projection.Read` now stamps a temporary `read_clock` with the clock's now (`Bind`'s function returns it), and reads compare against `projection.ReadNow`. Nothing runs when a delay ends, so a manual clock moved past one shows the value.
- **Coalescing.** A delayed bump while one is pending is dropped. A bump at once supersedes it. Lists ordered by `updated` sort and build cursors on the readable value.
- **Two `mergeable` windows.** The captures don't fit one window: `null` for about 2 s after an open or a reopen, but 2 to 6 s after a push, because the push reaches the PR about 1 s late. So a head move has its own setting. The lab uses 10, 2 and 7.
- **Fidelity.** Total 84.3% to 84.4% (`review-decision` 81.3% to 82.0%). The `pr-bumps` lag declaration went from 18 steps to 3, and `review-decision`'s from 20 to 3. Four `mergeable` reads stay declared: three read in the second before a push reached the PR (async), and one known again at 5 s. Setting either lab delay to 0 fails the replay (79 and 5 unexplained).
- **Not modelled: the sort key's partial lag** (`ties` steps 18 and 19, one of three PRs sorting stale). No deterministic rule picks which one lags, so it stays declared.
- **New backlog:** [push visibility lag](../backlog/push-visibility-lag.md). `mergeable-timing-toggles` is now [more consistency toggles](../backlog/more-consistency-toggles.md) (search lag, REST issues including PRs, a base move).
