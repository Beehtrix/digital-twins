# 083: The remaining Organization, User and Query GraphQL fields

Depends on: 065, 067, 068, 070, 080, 081

## Goal

Every `Organization`, `User`, `Query` and `ActorLocation` field in milestone 1's GraphQL list resolves, so milestone 1's GraphQL field count reads all implemented.

## Context

- After cards 065 to 081, what is left of milestone 1's list should be roughly: `Query.resource`, `Query.relay`, `Query.id`; sponsors fields on `Organization` and `User` (`hasSponsorsListing`, `isSponsoredBy`, `isSponsoringViewer`, `viewerCanSponsor`, `viewerIsSponsoring`, `estimatedNextSponsorsPayoutInCents`, `monthlyEstimatedSponsorsIncomeInCents`, `totalSponsorshipAmountAsSponsorInCents`); pinned items (`anyPinnableItems`, `pinnedItemsRemaining`, `viewerCanChangePinnedItems`); `User.repositoriesContributedTo`, `topRepositories`, the `viewerCopilotAgent*Channel` fields; `ActorLocation`; `ActorConnection` and `Edge`. Check `docs/scope/graphql.txt` against `fields.txt` when starting.
- [GraphQL organisation](../../docs/graphql-organisation.md).

## In scope

- `Query.resource` (a URL to the repository, user, organisation or team it names), `Query.relay` (the query root again) and `Query.id`.
- Sponsors and pinned items as documented constants for an account with no sponsors listing and no pins (the lab has none, and no event makes one): each named with its reason, guarded by the reviewed-events list so a later event can't leave them stale.
- `repositoriesContributedTo` and `topRepositories` from what the projection knows (commits, issues and pull requests in milestones 2 to 4; until then the repositories the user owns or was given, believed), with the rule written down; the Copilot channels as "not implemented" if they are subscription channels the twin can't serve, with milestone 1's rules moved to say so.
- `ActorLocation` (from the user's `location`, believed) and `ActorConnection`.

## Out of scope

- Sponsors and pins as modelled entities (no consumer, and no milestone yet).

## Done when

- [x] Milestone 1's GraphQL fields read all implemented in `mise run fidelity`, or each one left is moved out of scope in `internal/scope/graphql.rules` with its reason.
- [x] This card's share of milestone 1's divergences is fixed or declared, no new unexplained divergence appears, and `mise run verify` passes.

## Outcome

Done 2026-12-09, offline from `captures/` and the specs. Only `Query.resource` of an organisation's URL was recorded (`org-users` 1215 to 1257, which now match); everything else is believed, documented in [GraphQL organisation: accounts](../../docs/graphql-organisation.md#accounts) and labelled in [`resolver_account.go`](../../internal/github/graphql/resolver_account.go).

- **The card's list, as found.** `ActorLocation` is reached only from audit log entries, so it can't come "from the user's location"; `ActorConnection` and `ActorEdge` only from `Repository.suggestedActors`, which is card 082's, so they are left to it, so that the two branches don't both add them to `fields.txt` (whose union merge would refuse the duplicate lines).
- **Served** (`fields.txt`'s card 083 block, 29 fields):
  - `Query.id` (`MDU6UXVlcnk=`, believed), `Query.relay` and `Query.resource(url)`. `resource` finds a user or organisation, a repository or a pull request from a GitHub URL or path, as the viewer may see it. It is null for one that isn't there or is hidden, and for another host. Any other GitHub path is `NOT_IMPLEMENTED` (issues, commits, Apps, and teams, which aren't `UniformResourceLocatable`).
  - Pins on `Organization` and `User`: `pinnedItemsRemaining` 6 (GitHub's limit; nothing pins). `anyPinnableItems` is whether the account has a public repository it could pin (its own, or for a user one they were given), and false for gists and every other type. `viewerCanChangePinnedItems` is true for the user themselves or the organisation's owners, and never for a bot.
  - Sponsors on both: `hasSponsorsListing`, `isSponsoringViewer`, `viewerIsSponsoring`, `viewerCanSponsor` and `isSponsoredBy` are false (`isSponsoredBy` of an unknown login is `NOT_IMPLEMENTED`). The estimated payout and monthly income are 0. `totalSponsorshipAmountAsSponsorInCents` is 0 for the user themselves or the organisation's owners and null for anyone else.
  - `User.projectsUrl` and `projectsResourcePath` (`/users/<login>/projects`, believed).
  - `User.repositoriesContributedTo` and `topRepositories` follow the card's believed rule: a direct grant counts as a contribution (`User.repositories`' `COLLABORATOR` affiliation, with the viewer rule of `User.repositories`), and own repositories count with `includeUserRepositories`, and always in `topRepositories`, which is in `orderBy`'s order. `contributionTypes` and `since` are `NOT_IMPLEMENTED`. **Questionable:** a grant isn't a contribution on GitHub. The pull request domain already knows pull request authors and reviewers, but the card put contributions in milestones 2 to 4. That is now the new backlog idea [user contributions](../backlog/user-contributions.md).
  - Each constant is one function in `convert.go` or `resolver_account.go`. REST's `TestConstantsNameTheirLimit` event list (`constants.go`'s `accountSafe` comment) now names them, so whoever adds a pin, gist or sponsorship cause makes them read the projection.
- **Out of milestone 1** (`graphql.rules`, each with its reason): `ActorLocation` (only audit log entries reach it), `UserEmailMetadata` (only SAML and SCIM identities, card 067's finding) and `User.viewerCopilotAgent*Channel` (live-update channels for Copilot agent sessions). Milestone 1 now has 489 fields in scope, not 501. `docs/milestones-scope.md`'s counts table says so; **milestone 1's row in `tasks/milestones.md` still says 501**, which is left for the orchestrator.
- **Viewers and installation tokens.** The viewer-dependent fields answer false or null for an App's bot. No field needs a `fieldPermissions` entry: they expose nothing a permission guards, and `resource`'s pull requests go through `typePermissions` (pull_requests) via `reachable`, as everywhere else.
- **New SQL reads: none.** Every read goes through an existing reader method: `Owner` and `Org` (accounts), `OwnerRepos` and `UserRepos` (which bind `orgproj.AccessKey` through `ViewerJoin`), `Repo` and `prproj.Pull` (viewer-scoped).
- **Agreement.** `gqlUnmatched` gains the 29 fields, each declared GraphQL-only with where it is tested (`internal/github/graphql/account_test.go`). **Selection, sampling and skips are unchanged:** no entity, column, shard, sampler or skip was added. mutants: run by the orchestrator at the end.
- **Left in milestone 1's GraphQL list, owned by neither 082 nor 083** (for card 084): `Team.avatarUrl`, `invitations`, `memberStatuses`, `newTeamUrl` and `newTeamResourcePath`, and `TeamMemberEdge.memberAccess*`; `OrganizationInvitation*` (only `Team.invitations` reaches it) and `RepositoryInvitation*` (only enterprises reach it); `Topic.relatedTopics`, `repositories`, `stargazerCount`, `stargazers` and `viewerHasStarred` (card 074's deferrals); `UserStatus.emojiHTML` (card 080); and the three settings payloads' `message`. Card 082's are `RepositoryContactLink`, `FundingLink` and `ActorConnection` and `ActorEdge`.
- **Fidelity** (`mise run fidelity`, exit 0), milestone 1:
  - before: GraphQL 376 of 501 fields, as in the milestones row;
  - after: REST 139 of 139 (recorded 93 and 84), GraphQL 405 of 489 fields, 19 of 19 mutations;
  - values: 155,492 compared, 154,221 matched, 0 not implemented (the 8 were the `Resource` captures), 420 fixable, 851 nothing to fix, 0 unexplained;
  - `org-users` 99.2%, total 78.2%;
  - not MET.
- **Checks.** `mise run check` ran once and found two lint issues (`nilerr`, `prealloc`), which were fixed. `mise run verify` passes and changed nothing.
