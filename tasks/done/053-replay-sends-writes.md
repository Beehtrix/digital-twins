# 053: The replay sends writes

Depends on: 052

## Goal

The fidelity replay sends every recorded write to the twin at its recorded time and scores the answer, and the lab world stops telling the writes the twin can do itself, so implementing a write operation removes lab code instead of adding it.

## Context

[Fidelity replay](../../docs/fidelity.md): writes are skipped and the lab story holds each as an event at GitHub's time. Card 052 records why that changes. No write is implemented yet, so this card builds the mechanism; the milestone cards then switch operations over one at a time.

## In scope

- Send each write step and compare its answer like a read's (placeholders bind IDs, node IDs and SHAs the twin creates, so later reads that use them match).
- For an operation the twin doesn't implement, its 501 explains the step as "not implemented", and the lab still tells the event, so state is unchanged. For one it does, the lab's act for that step must not also be told. Design how a lab act names the step or operation it stands for, so the switch is automatic and a double write or a missing one fails loudly.
- Report write fidelity separately from read fidelity as well as in the total, so the drop when writes start counting is visible and explained.
- Update [fidelity.md](../../docs/fidelity.md).

## Out of scope

- Implementing write operations.

## Done when

- [x] Write steps are sent, compared and counted, with `mise run fidelity` green.
- [x] A test shows that implementing an operation (a test-only stub is enough) moves its steps from the lab to the replay with no other change, and that telling it in both places fails.

## Outcome

The replay now sends every recorded write (375 steps) to the twin as the recorded persona at the recorded time and scores the answer like a read's. No write is implemented, so each answers 501 and is explained as "not implemented"; `mise run fidelity` stays green with 0 unexplained.

**Numbers (values compared).** Before: total 95.4% over 1,529 reads (231,627 values). After: total 87.3% over 1,909 steps (262,365 values), reads 95.4% (1,534 steps), writes 25.9% (375 steps, 30,614 values, all 22,700 diverged values explained by 501). The drop is writes counting. The report prints reads and writes under the total, writes per scenario, and "of which writes" in each milestone's values line.

**Design (recorded in [fidelity.md](../../docs/fidelity.md#writes)).** A lab act names no step. The link is the event the write causes: `WriteEffects` (`internal/fidelity/writes.go`) lists, per implemented write operation (REST `operationId` or `Mutation.field`), the event types its handler appends. `lab.NewPlan` tells the whole lab once and records each act's events; `Plan.Without(scenario, claimed)` leaves out each act of that scenario's chapter (chapters are now named for their scenarios) whose events are all claimed. So a card implementing a write adds one line to `WriteEffects` and the lab's act for it disappears. Loud failures: an implemented write with no line, or a line for an unimplemented one (`TestWriteEffects`); a line while the server still answers 501 (the replay fails naming the operation, `World.Implements`); a double (the twin refuses the lab's second event); a miss (the lab's later events that refer to the missing write's IDs are refused). `TestWriteMovesToReplay` shows all four with a test-only stub for `issues/lock` and `issues/unlock`.

**Found on the way.**

- Events refer to what they create by sequence number, and the twin numbers events on admission, so a live write in the middle of a scheduled seed shifts every later ID. A seed without an act also fails the twin's load-time dry run. So when a scenario has an act left out, the replay holds back the seed's later lines and appends them through `/_twin/events` between steps (`World.Feed`), one time-ordered stream; the left-out act's events keep the IDs of the full telling. Appending costs a rehearsal each, so a scenario with nothing left out keeps the scheduled seed and the replay stays 4 s.
- Consequence for milestone cards: switching an operation over needs its lab act's time to equal the step's `at` (the response's `Date`), not `created_at`, or something else in that second ordered differently moves the numbers; and an operation whose event others refer to (a comment's creation, then its edit) has to move together with its dependents, or the later acts fail to feed. Both fail loudly. Card 056 and the milestone cards plan operations in that order (a chain at a time, leaves first).
- `isWrite` called every POST to `/graphql` without a mutation a write (validation's malformed bodies). They are reads now (`RecordingVersion` 4, every recording's header line changed, 5 steps changed kind: 380 writes became 375).
- Sending the validation scenario's steps for real found a twin bug: a 400 from `/graphql` answered `X-GitHub-Media-Type: github.v3`, GitHub's is `github.v4`. Fixed in `internal/server/headers.go`.
- A write that needs an ID from an earlier unimplemented write can't be built; the replay asks with 1 and explains the step by "not implemented" if the twin says so, else it is `unbound`.
