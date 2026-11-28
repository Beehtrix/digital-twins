# 015: Boundary story set

Depends on: 009, 012, 013

## Goal

Small targeted stories, layered on the base world, that put the twin (and its consumers) at the boundaries where syncs break.

## Context

See "Seeding" in [AGENTS.md](../../AGENTS.md) and the boundary list in the [initial brief](../../docs/initial-brief.md).

## In scope

- Page boundaries: exactly 100 and 101 items, top level and in nested connections.
- Sync window edges: PRs updated just either side of an edge; many updates in the same second.
- Backfill: PRs spread across hourly windows with empty windows between.
- Pagination under change: update an item on an earlier page mid-pagination.
- Commits with old author or committer dates.
- Each story with tests of the twin's behaviour through both APIs.

## Out of scope

- Running a real consumer against them (backlog: consumer end to end).

## Done when

- [ ] Each story exists, is named, and has tests.
- [ ] `devbox run check` passes.
