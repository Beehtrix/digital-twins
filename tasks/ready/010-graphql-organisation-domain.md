# 010: GraphQL organisation domain

Depends on: 008, 009

## Goal

Serve the organisation domain over GraphQL from the projection: the core fields from domain.md and their connections, with GitHub's pagination, ordering and caps, and answers that depend on the viewer.

## Context

See "API layer" in [AGENTS.md](../../AGENTS.md) and [domain.md](../../docs/domain.md), including its visibility matrix. Fields outside the core stay "not implemented".

## In scope

- `viewer`, `organization`, `user`, `repositoryOwner`, `repository`, and `node`/`nodes` by ID.
- Connections: an org's and a user's `repositories` (with `orderBy`, `privacy` and so on), `membersWithRole`, a repository's `collaborators` (with `affiliation`), and the viewer-dependent fields (`viewerPermission`, `viewerCanAdminister` and the like) that domain.md marks as core.
- Visibility: what each viewer can see, per domain.md, including GitHub's `NOT_FOUND` error for repos the viewer can't see.
- Keyset cursors (sort key + ID), `first`/`last`/`after`/`before`, `pageInfo`, `totalCount`, and the 100-node cap with GitHub's error when exceeded.
- Same-second ties ordered by ID.
- Tests against the base world from several viewers, including paging through a connection while events are appended between pages.

## Out of scope

- Rate limit and query cost headers and fields (backlog).
- The pull request domain (card 018).

## Done when

- [ ] Every core field and connection in domain.md resolves, or the Outcome lists what's deferred.
- [ ] Each row of the visibility matrix that GraphQL covers has a test.
- [ ] `mise run check` passes.
