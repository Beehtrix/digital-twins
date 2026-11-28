# 011: REST pull requests

Depends on: 008, 009

## Goal

Serve the same pull request domain over REST from the same projection, with GitHub's pagination and representations.

## Context

See [domain.md](../../docs/domain.md) for the REST side of each entity and how it differs from GraphQL. Consumers may move between GraphQL and REST, so this is as important as card 010.

## In scope

- The REST endpoints for the entities in domain.md: repositories in an org, pulls (list and get), files, issue comments, reviews, review comments, reactions, commits.
- `per_page` (max 100) and `page`, `Link` headers, `sort`/`direction`/`since` where GitHub supports them.
- Database IDs, node IDs and URLs consistent with GraphQL.
- Tests against the base world.

## Out of scope

- Rate limit headers (backlog), conditional requests and ETags unless trivial.

## Done when

- [ ] Every REST endpoint listed in domain.md responds, or the Outcome lists what's deferred.
- [ ] `devbox run check` passes.
