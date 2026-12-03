# 052: Decide that the twin takes writes

Depends on: none

## Goal

The project's docs say the twin takes writes now, why, and how a write works, so later cards don't trip over "v1 is read-only".

## Context

AGENTS.md says "v1 is read-only", and the architecture already plans writes as command handlers (validate against the projection, append an event stamped with the clock's now, apply it). On 2026-12-03 Jack decided to start on writes, because read-only now slows fidelity work down:

- The replay skips every recorded write (371 of about 1,700 steps), so write responses are never scored.
- Every writing capture needs a hand-written lab chapter that tells its writes again as story events (about 1,200 lines in `internal/fidelity/lab`), and writes the twin has no event for are declared instead of modelled.
- With writes, the replay can send the recorded request at the recorded time, and the [scenario recording tool](../backlog/scenario-recording-tool.md) can run one script against both GitHub and the twin.

## In scope

- A short decision note in `docs/` (like [organisation-domain-first](../../docs/organisation-domain-first.md)): the decision, the evidence above, the milestone order ([milestones](../milestones.md)), and what stays out for now (webhooks, Actions).
- AGENTS.md: replace "v1 is read-only" and the "Writes, later" paragraph with how writes work now, and link the note. Keep webhooks as later.
- Split [writes-and-webhooks](../backlog/writes-and-webhooks.md) so the backlog keeps only webhooks.
- What a write handler must do, in [event-log.md](../../docs/event-log.md) or [server.md](../../docs/server.md): permission checks per viewer, validation errors in GitHub's 422 shape, the event it appends, `Location` and status codes, secondary rate limits, and that seeded and API-made events are the same event.

## Out of scope

- Implementing any write (milestone cards) or the replay change (card 053).

## Done when

- [ ] AGENTS.md and the note agree, and nothing in `docs/` still says the twin is read-only.
