# 079: Stars, watching and follows: writes

Depends on: 068, 069, 072

Needs test org: to record the writes. `org-writes.sh` has "watching, starring and following" over REST and "stars, subscription and follows" over GraphQL, not yet run.

## Goal

Starring, watching and following can be done through the API: six REST operations and seven mutations, appending card 068's and 069's events.

## Context

- Unrecorded: `activity/star-repo-for-authenticated-user`, `unstar-repo-for-authenticated-user`, `set-repo-subscription`, `delete-repo-subscription`, `users/follow`, `users/unfollow`; `addStar`, `removeStar`, `updateSubscription`, `followUser`, `unfollowUser`, `followOrganization`, `unfollowOrganization`.
- GitHub's documented answers (believed): star, unstar, follow and unfollow answer 204 and are idempotent; following yourself is refused; `PUT /repos/{o}/{r}/subscription` answers the subscription; a viewer who can't see the repository gets 404. `addStar` and `removeStar` take any `Starrable` node ID (a repository, a topic, a gist); topics are card 074's, gists are out.
- Card 078's blocks refuse some of these, if it is done first.

## In scope

- The six REST operations and seven mutations, with permission (who may star a private repository: anyone who can read it), validation, idempotence, the GraphQL payloads, `updatedAt` effects (a star doesn't bump a repository's `updated_at`, believed: check `pr-bumps` and `reads` for what was seen), and `WriteEffects` lines.

## Out of scope

- Notifications from watching (later).

## Done when

- [ ] The six operations and seven mutations are implemented, believed, each read back through both APIs in the agreement suite.
- [ ] This card's share of milestone 1's divergences is fixed or declared, no new unexplained divergence appears, and `mise run verify` passes.
