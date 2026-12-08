# 077: Teams: writes

Depends on: 070, 072

Needs test org: to record every write here in both versions (`graphql-shape` recorded create, delete and a repository permission in `2022-11-28`). `org-writes.sh` makes a team, a child, a member and a repository, then removes them.

## Goal

Teams can be created, changed and deleted, and their members and repositories managed, through REST, with GraphQL's `updateTeamsRepository` and `updateTeamReviewAssignment`.

## Context

- Recorded in `graphql-shape` (`2022-11-28`): `teams/create`, `teams/delete-in-org`, `teams/add-or-update-repo-permissions-in-org`. Unrecorded: `teams/update-in-org`, `teams/add-or-update-membership-for-user-in-org`, `teams/remove-membership-for-user-in-org`, `teams/remove-repo-in-org`.
- Card 070's events and permission rules.

## In scope

- The seven REST operations: permission (an owner, or a team maintainer for their team, believed from the docs; members may create teams if the organisation allows, as recorded), validation (duplicate names, a parent in another organisation, a secret team with a parent), adding a non-member to a team (GitHub invites them: needs card 076's invitation, or "not implemented" for that case if 076 is not done), deleting a team with children (children are deleted too, believed).
- `updateTeamsRepository` and `updateTeamReviewAssignment` (the assignment settings stored, the assignment algorithm itself is milestone 4's).
- `WriteEffects` lines; `graphql-shape`'s team steps replay as writes.

## Out of scope

- Review requests to teams (milestone 4). Team sync, discussions, legacy `/teams/{id}` operations.

## Done when

- [ ] The seven REST operations and two mutations are implemented; `graphql-shape`'s team writes replay and match.
- [ ] This card's share of milestone 1's divergences is fixed or declared, no new unexplained divergence appears, and `mise run verify` passes.
