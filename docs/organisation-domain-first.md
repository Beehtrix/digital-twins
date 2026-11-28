# Decision: organisation domain first

> The first domain is organisations, repositories, actors, membership and repository permissions. Pull requests come second. Decided 2026-11-28.

## What changed

The [initial brief](initial-brief.md) and the first task cards started with the pull request domain, with organisations and repositories as context for PRs. The organisation domain is now a domain in its own right, and comes first:

- **Card 001** models it.
- **Cards 010 and 011** serve it over GraphQL and REST.
- **Cards 016 to 019** add pull requests on top, and the PR-specific cards (013 to 015) depend on those.

## Why

- **The test org can record all of it now.** The organisation domain needs only the viewers that already exist: an owner, a member, the App, non-members and anonymous callers. Pull requests need reviewers who aren't the author, and those accounts are still being set up (see [test-org.md](test-org.md)).
- **It's a real test of both APIs** on a small surface: node IDs and database IDs, connections and `Link` pagination, and fields that exist on only one side.
- **It brings the hardest cross-cutting rule forward: answers depend on the viewer.** Examples:
  - a 404 rather than a 403 for private repos
  - hidden private memberships
  - a `permissions` object that depends on the viewer
  - App access that depends on the App's permissions

  Every later domain inherits these rules, so it's better to get them right on a small domain first.

- **Every domain hangs off it, and consumers use it.** A sync finds its repos before anything else.

## What it costs

- The twin serves no pull requests until card 018. The first consumer's main use case waits.
- The 100-versus-101 page boundary can't easily be recorded in this domain. There aren't 101 members, and bulk-creating repos risks spam flags. It waits for the PR domain.
- The server must know who is calling from the start (card 008), rather than accepting any token.
