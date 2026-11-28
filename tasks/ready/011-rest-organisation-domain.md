# 011: REST organisation domain

Depends on: 008, 009

## Goal

Serve the same organisation domain over REST from the same projection, with GitHub's pagination, representations and viewer-dependent answers.

## Context

See [domain.md](../../docs/domain.md) for the REST side of each entity, how it differs from GraphQL, and the visibility matrix. Consumers may move between GraphQL and REST, so this is as important as card 010.

## In scope

- The REST endpoints for the entities in domain.md, such as:
  - `GET /user`, `/users/{user}`, `/orgs/{org}`
  - `/orgs/{org}/repos`, `/users/{user}/repos`, `/repos/{owner}/{repo}`
  - `/orgs/{org}/members`, `/orgs/{org}/public_members`, `/orgs/{org}/memberships/{user}`, `/user/memberships/orgs/{org}`
  - `/repos/{owner}/{repo}/collaborators` and `.../collaborators/{user}/permission`
  - `/installation/repositories`
- Viewer-dependent responses: the `permissions` object, private repos and memberships hidden from those who can't see them, and 404 rather than 403 where GitHub does that.
- `per_page` (max 100) and `page`, `Link` headers, and `sort`/`direction`/`type` where GitHub supports them.
- Database IDs, node IDs and URLs consistent with GraphQL.
- Tests against the base world from several viewers.

## Out of scope

- Rate limit headers (backlog), conditional requests and ETags unless trivial.
- The pull request domain (card 019).

## Done when

- [ ] Every REST endpoint listed in domain.md responds, or the Outcome lists what's deferred.
- [ ] Each row of the visibility matrix that REST covers has a test.
- [ ] `mise run check` passes.
