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

## Outcome

Done 2026-12-08, offline from `captures/` and the specs: no capture has a star, subscription or follow write, so every answer is believed (`org-writes.sh`'s passes would record them). `RecordingVersion` is unchanged.

- **REST, both versions** (`service_social_write.go`): `activity/star-repo-for-authenticated-user`, `unstar-repo-for-authenticated-user`, `set-repo-subscription`, `delete-repo-subscription`, `users/follow` and `users/unfollow`, appending card 069's `RepoStarred`, `RepoUnstarred`, `RepoSubscriptionSet` and card 068's `UserFollowed`, `UserUnfollowed`. GitHub's idempotence comes from the domain's refusals: a second star, an unstar of nothing, the state a subscription has, a follow twice and an unfollow of whom one doesn't follow (or oneself) answer 204 (or the subscription) with nothing appended. The PUT subscription answers the subscription as `GET` reads it (`subscriptionBody`, now shared). `{"subscribed": true}` watches and `{"ignored": true}` ignores. Neither (no body included) or both is 501, because the twin's subscription is watching, ignoring or none. Following oneself is 422 "You can't follow yourself". An organisation's login on `/user/following/{u}` is a 404 (the operation follows a user; conservative, believed). A block's refusal is 403 "Forbidden" (believed). A repository the viewer can't read, a missing user and a token without the scope are 404s. Scopes are believed to be the reads': `public_repo, repo`, `notifications, repo` and `user, user:follow`.
- **GraphQL** (`mutation_social.go`): `addStar`, `removeStar`, `updateSubscription`, `followUser`, `unfollowUser`, `followOrganization` and `unfollowOrganization`, each answering its repository, user or organisation read back. A no-op is the payload with nothing appended. A node the viewer can't see, or of the wrong kind, is `NOT_FOUND`. A topic's star and a pull request's, commit's or team's subscription are `NOT_IMPLEMENTED` (by node-ID prefix, as those IDs aren't `[0, id]`). A gist's ID is `NOT_FOUND` (gists are out). Following oneself is `UNPROCESSABLE`, a block `FORBIDDEN` "You can't perform that action at this time." (believed). `fieldScopes` mirror REST.
- **Apps.** All 13 refuse an installation token: `botWrites` `refused` and `mutationWrites` `BotRefused`. `accepted_permissions.txt` follows the reads (permissionless for stars and follows, `metadata=read` for subscriptions).
- **`updatedAt`.** Unchanged from card 069: a star bumps the repository's `updated_at` (believed); a subscription and a follow bump nothing. The card's context believed a star doesn't bump; no capture settles it, and the first recorded star write will (`GET /repos/{o}/{r}` before and after).
- **Lists.** `operations.txt`, `accepted_scopes.txt`, `accepted_permissions.txt`, `botWrites`, `fields.txt` (the 7 mutations and their payload fields), `mutationWrites`, `fieldScopes` and `WriteEffects` (13 lines), each in its own card-079 block.
- **SQL.** No new SQL read. Idempotence uses the append's refusals. The read-backs use existing viewer-scoped readers (`Reader.Repo`/`RepoByID`, `ViewerSubscription`, `OrgByID`) or public account lookups (`User`, `AccountByID`).
- **Tests.** `rest/social_write_test.go` (writes, no-ops and 23 refusals), `graphql/mutation_social_test.go` (each mutation, no-ops and 12 refusals), and agreement `writes_social_test.go`. That last one sends all six REST writes and all seven mutations, and after each compares the stargazers, count, viewer's star, watchers, viewer's subscription, viewer's starred and watched lists, the repository, the follow lists and checks, and the organisation follow flag, as erin, bob and owen. No `restUnmatched`/`gqlUnmatched` line was added.
- **Agreement selection.** The card doesn't change what the suite selects, samples or skips (a standalone write test only; no new entity, column, shard or change step). Mutants: run by the orchestrator after merge.
- **Docs.** [REST organisation](../../docs/rest-organisation.md#stars-watching-and-follows-writes), [GraphQL organisation](../../docs/graphql-organisation.md#stars-watching-and-follows), [domain](../../docs/domain.md#stars-and-watching) (and its blocks notes) and [fidelity](../../docs/fidelity.md#writes).
- **Fidelity, milestone 1:**
  - before (main at 077): REST 125 of 139 implemented, GraphQL 343 of 501 fields, 11 of 19 mutations; values 154,213 of 155,492 matched, 8 not implemented, 420 fixable, 851 nothing to fix, 0 unexplained;
  - after: REST 131 of 139 (recorded 93 and 84), GraphQL 357 of 501 fields, 18 of 19 mutations; values unchanged (154,213 matched, 8 not implemented, 420 fixable, 851 nothing to fix, 0 unexplained), as no scenario records these writes;
  - not MET.
- **Checks.** `mise run check`'s first run passed every test, and lint found a `goconst` and a `gofmt` issue, now fixed. `mise run verify` passes (0 lint issues, full `go test ./...`). `mise run fidelity` exits 0 with the numbers above. mutants: run by the orchestrator after merge.
- **Believed, to record:** every status and wording above, in particular the block answers (403 and `FORBIDDEN`), the follow-self 422, REST's refusal to follow an organisation, a subscription body asking for neither or both, a 404 for dropping a subscription on a repository one can no longer read (the domain allows it), the scopes, and whether a star bumps `updated_at`.
