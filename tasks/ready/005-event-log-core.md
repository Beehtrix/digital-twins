# 005: Event log core

Depends on: 001, 002

## Goal

The event log: event types for the pull request domain, the one append function, and loading and saving the log as JSONL.

## Context

See "Architecture rules" in [AGENTS.md](../../AGENTS.md): events record causes, never effects; one append function for every source; every event has a sequence number and an actor; references are validated on load. The events come from the causes in [domain.md](../../docs/domain.md).

## In scope

- An event envelope: sequence, timestamp, actor, type, payload.
- Event types for the causes in domain.md (repo created, PR opened, comment posted, review submitted, reaction added, and so on).
- The append function: assigns the sequence, stamps the timestamp from a clock passed in, validates, records. For now the clock can be a minimal interface; card 006 builds the real one.
- Validation against the log so far: references exist, the actor exists, the cause is allowed (e.g. no review on a closed PR, if GitHub forbids it), timestamps never decrease as the sequence rises.
- JSONL round trip, with load failing loudly on invalid events.
- Deterministic IDs derived from the sequence (database IDs, and node IDs in GitHub's format per domain.md).

## Out of scope

- The projection and SQLite (card 007), the clock modes (card 006), HTTP.

## Done when

- [ ] Event types cover the causes in domain.md, or the Outcome lists what's deferred.
- [ ] Tests cover append, validation failures, JSONL round trip, and ID determinism.
- [ ] `devbox run check` passes.
