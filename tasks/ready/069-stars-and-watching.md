# 069: Stars and watching: reads

Depends on: 063

Needs test org: to confirm the auto-watch rule and a non-empty subscription read. `org-writes.sh` stars, watches and unwatches.

## Goal

The 10 REST reads of stars and watching are served from events, `stargazers_count`, `watchers_count` and `subscribers_count` are derived from them, and GraphQL's star and watch fields agree.

## Context

- Recorded in `org-users`, both versions: `activity/list-stargazers-for-repo` (the only non-empty one: `sandbox-a` has a stargazer), `get-stargazer-count-for-repo`, `get-stargazer-history-for-repo`, `list-repos-starred-by-authenticated-user`, `check-repo-is-starred-by-authenticated-user`, `list-repos-starred-by-user`, `list-watchers-for-repo`, `get-repo-subscription`, `list-watched-repos-for-authenticated-user`, `list-repos-watched-by-user`.
- GitHub's REST `watchers_count` is the star count; watchers are subscribers (`subscribers_count`), a long-standing GitHub naming quirk ([domain](../../docs/domain.md#repository)). The `application/vnd.github.star+json` media type adds `starred_at`.
- Believed from GitHub's docs: a repository's creator, and a user given push to it, may be subscribed automatically. The lab's watcher lists show what GitHub did; take the rule from them.
- No event exists for these yet.

## In scope

- Events: `repo_starred`, `repo_unstarred`, `repo_subscription_set` (subscribed, ignored, or removed). Derived: stargazer and subscriber counts, `starred_at`, and the automatic subscriptions the recordings show, as a system in the tick, not stored in events. Story builder methods; base world stars and watches.
- The lab tells `sandbox-a`'s stargazer.
- The 10 REST reads, the star media type, and `subscribers_count` on `repos/get` (removed from the omitted fields).
- GraphQL: `Repository.stargazers`, `StargazerConnection` and `StargazerEdge` (`starredAt`), `User.starredRepositories`, `StarredRepositoryConnection` and `Edge`, `Repository.viewerHasStarred`, `viewerSubscription`, `viewerCanSubscribe`, `Repository.watchers`, `User.watching`. Into `fields.txt` and the agreement suite.

## Out of scope

- Star, unstar and subscription writes (card 079).

## Done when

- [ ] The 10 operations are implemented in both versions and match `org-users`.
- [ ] The counts are derived, not constants, and both APIs agree on them in the base world.
- [ ] This card's share of milestone 1's divergences is fixed or declared, no new unexplained divergence appears, and `mise run verify` passes.
