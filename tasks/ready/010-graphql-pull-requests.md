# 010: GraphQL pull requests

Depends on: 008, 009

## Goal

Serve the pull request domain over GraphQL from the projection: the core fields from domain.md and their connections, with GitHub's pagination, ordering and caps.

## Context

See "API layer" in [AGENTS.md](../../AGENTS.md) and [domain.md](../../docs/domain.md). Fields outside the core stay "not implemented".

## In scope

- `organization`, `repository`, `pullRequests` (with `orderBy`, `states` and so on), `node`/`nodes` by ID, and the PR's connections: labels, files, comments, reviews, review threads and their comments, reactions and reactors, commits.
- Keyset cursors (sort key + ID), `first`/`last`/`after`/`before`, `pageInfo`, `totalCount`, and the 100-node cap with GitHub's error when exceeded.
- Same-second ties ordered by ID.
- Tests against the base world, including paging through a connection while events are appended between pages.

## Out of scope

- Rate limit and query cost headers and fields (backlog), and the full bump rules (013).

## Done when

- [ ] Every core field and connection in domain.md resolves, or the Outcome lists what's deferred.
- [ ] A realistic incremental-sync query (PRs windowed on `updatedAt`, with nested reviews, comments, review threads and commits, as in the [initial brief](../../docs/initial-brief.md)) runs against the twin without errors.
- [ ] `devbox run check` passes.
