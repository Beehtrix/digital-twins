# 019: REST pull requests

Depends on: 011, 017

## Goal

Serve the same pull request domain over REST from the same projection, with GitHub's pagination and representations.

## Context

Builds on the organisation domain's REST (011). See [domain.md](../../docs/domain.md) for the REST side of each entity and how it differs from GraphQL. Consumers may move between GraphQL and REST, so this is as important as card 018.

## In scope

- The REST endpoints for the PR entities in domain.md: pulls (list and get), files, issue comments, reviews, review comments, reactions, commits.
- `sort`/`direction`/`since` where GitHub supports them, on top of 011's pagination.
- Database IDs, node IDs and URLs consistent with GraphQL.
- Agreement: add PR entities to card 012's agreement tests (with 018).
- Tests against the base world.

## Out of scope

- Rate limit headers (backlog), conditional requests and ETags unless trivial.

## Done when

- [ ] Every REST PR endpoint listed in domain.md responds, or the Outcome lists what's deferred.
- [ ] `mise run check` passes.
