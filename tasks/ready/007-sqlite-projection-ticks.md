# 007: SQLite projection ticks

Depends on: 005, 006

## Goal

The SQLite projection of the organisation domain, updated one event per tick, with derived state computed by systems in the same tick. Later domains add their own tables and systems (pull requests in card 017).

## Context

See "Events and projection" and "Ticks, sequence and clock" in [AGENTS.md](../../AGENTS.md). Use `modernc.org/sqlite` (pure Go). The schema follows the entities and core fields in [domain.md](../../docs/domain.md), shaped for serving both GraphQL and REST, not either one alone.

## In scope

- Schema for the entities in domain.md.
- Applying each event type, then running the tick's systems. Start with the organisation domain's derived state: each viewer's effective permission on each repo, counts, and timestamps. Leave clear places for later systems: the `updatedAt` bump rules (013) and `reviewDecision` (014).
- Full rebuild from the log, and a test that applying events one by one and rebuilding give identical databases.
- Reads see only what's visible at the clock's now.

## Out of scope

- The pull request domain (card 017), the full `updatedAt` bump rules (013) and `reviewDecision` (014).
- HTTP.

## Done when

- [ ] Every event type from card 005 applies, or the Outcome lists what's deferred.
- [ ] Incremental apply and rebuild agree.
- [ ] `mise run check` passes.
