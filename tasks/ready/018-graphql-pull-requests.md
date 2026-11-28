# 018: GraphQL pull requests

Depends on: 010, 017

## Goal

Serve the pull request domain over GraphQL from the projection: the core fields from domain.md and their connections, with GitHub's pagination, ordering and caps.

## Context

Builds on the organisation domain's GraphQL (010): the same cursors, caps and viewer rules, applied to PRs. See "API layer" in [AGENTS.md](../../AGENTS.md) and [domain.md](../../docs/domain.md). Fields outside the core stay "not implemented".

## In scope

- `repository.pullRequests` (with `orderBy`, `states` and so on), `repository.pullRequest`, and PRs through `node`/`nodes`.
- The PR's connections: labels, files, comments, reviews, review threads and their comments, reactions and reactors, commits.
- Visibility: PRs follow their repo's visibility for each viewer.
- Agreement: add PR entities to card 012's agreement tests.
- Tests against the base world, including paging through a nested connection while events are appended between pages.

## Out of scope

- Rate limit and query cost headers and fields (backlog), and the full bump rules (013).

## Done when

- [ ] Every core PR field and connection in domain.md resolves, or the Outcome lists what's deferred.
- [ ] A realistic incremental-sync query (PRs windowed on `updatedAt`, with nested reviews, comments, review threads and commits, as in the [initial brief](../../docs/initial-brief.md)) runs against the twin without errors.
- [ ] `mise run check` passes.
