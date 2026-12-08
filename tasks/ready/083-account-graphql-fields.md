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

- [ ] Milestone 1's GraphQL fields read all implemented in `mise run fidelity`, or each one left is moved out of scope in `internal/scope/graphql.rules` with its reason.
- [ ] This card's share of milestone 1's divergences is fixed or declared, no new unexplained divergence appears, and `mise run verify` passes.
