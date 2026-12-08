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

- [x] The seven REST operations and two mutations are implemented; `graphql-shape`'s team writes replay and match.
- [x] This card's share of milestone 1's divergences is fixed or declared, no new unexplained divergence appears, and `mise run verify` passes.

## Outcome

Done 2026-12-08, offline from `captures/` and the specs. Nothing new was recorded: the create's 201, `Location`, deprecation headers and scopes, the repository permission's 204 and scopes, and the delete's 204 and scopes are captured (`graphql-shape` 002, 003, 070); everything else is believed and labelled so in the code.

- **Domain** (`events_team.go`, new `events_team_writes.go`).
  - `TeamCreated` gains `Maintainers` (active members) and `Repos` (the organisation's, given at read; an actor who isn't an owner needs admin on each, as `TeamRepoAdded`), for REST's create body as one event.
  - New `TeamsRepoGranted` (`teams_repo_granted`): one permission on one repository for up to ten teams, each checked as `TeamRepoAdded`; GraphQL's `updateTeamsRepository` is one write, so one event.
  - New `TeamReviewAssignmentChanged` (`team_review_assignment_changed`): owner or the team's maintainer; every setting, unset ones at the input's defaults (round robin, 1, every flag on); excluded members must be in the team or a child team. The domain keeps nothing of it.
  - No bot rules: every team write is "unmodelled" for an installation token, so none reaches the domain as a bot (`CheckActing` runs as for every event).
- **Projection.** Review settings are columns on `teams` (off with the defaults until set) plus `team_review_excluded`; `Team.Review` carries what GraphQL shows. New reads: `TeamGrant` (a team's own grant on a repository, by IDs) and `TeamInvitationTo` (a pending invitation with the team). Neither joins `ViewerJoin`: both take a team and repository the caller has already read as the viewer, and `teamColumns`' added columns need no binds. No existing visibility join changed. Both new events bump nothing (believed, `bump_team.go`).
- **REST, both versions** (`service_team_write.go`; [REST organisation: team writes](../../docs/rest-organisation.md#team-writes)): `teams/create`, `update-in-org`, `delete-in-org`, `add-or-update-membership-for-user-in-org`, `remove-membership-for-user-in-org`, `add-or-update-repo-permissions-in-org`, `remove-repo-in-org`, through `writeGate` and `command`.
  - 404 for a team or repository the viewer can't see, 403 unless an owner or the team's maintainer (a member may remove themselves), 404 for a token with none of the accepted scopes.
  - Create: 422s for a name taken ("Name must be unique for this org"), a bad or secret parent, a secret child, a maintainer who isn't a member, another account's repository; 403 for a member giving a repository they don't administer, or when members may not create teams.
  - Edit: only what differs appends; nothing left appends nothing (the PATCH rule); a rename reads back by the new slug.
  - Memberships: an active member is added (the same role again appends nothing). An owner adding a non-member invites them with the team (card 076's `MemberInvited` with `Teams`, its rate limit and `invitationRefusals`), answered `pending`; GET membership now answers `pending` for such an invitee. A maintainer who isn't an owner adding a non-member is 403; an organisation 422.
  - Repositories: `pull`/`push` and the role names; none sent is `pull`; the same again, or removing one the team hasn't, appends nothing; another account's is 422.
  - `teams/create` sends Deprecation/Sunset/Link on `2022-11-28` (captured; added to `deprecatedOps`).
  - `accepted_scopes.txt` (create/delete captured, the rest believed), `accepted_permissions.txt` (`members=write`, believed), `botWrites` (all unmodelled).
- **GraphQL** (`mutation_team.go`; [GraphQL organisation: team writes](../../docs/graphql-organisation.md#team-writes)): `updateTeamsRepository` (teams that already have the permission are skipped; nothing appended if all do) and `updateTeamReviewAssignment`. `Team.reviewRequestDelegationEnabled`, `NotifyTeam`, and while on `Algorithm` and `MemberCount` (null while off, believed) are served. `mutationWrites` has both as unmodelled for bots with `members=write`; `fieldScopes` gives them REST's accepted scopes. `teamByNode` is factored out of `teamNode`.
- **Replay.** `WriteEffects` lines for all nine. `graphql-shape`'s team had no lab act, so its three steps are now the twin's own writes; "setup: a team with read on sandbox-a" matches 100% (102 of 102 values), once the create sends `2022-11-28`'s deprecation headers as captured. `causeTeams` still explains the team as a requested reviewer (milestone 4).
- **Agreement.** `writes_team_test.go` sends every new write (REST and both mutations) and compares, after each, the team, its members, repositories and child teams, the organisation's teams, the viewer's teams, a repository's teams and the pending members, for owen, alice, bob, mia and erin. Bump cases for both new event types. No `restUnmatched`/`gqlUnmatched` line was added. **The card doesn't change what the suite selects, samples or skips** (a standalone write test and bump cases; no new entity, column or shard). Mutants: run by the orchestrator after merge.
- **Fidelity** (`mise run fidelity`, exit 0): total 78.2%, 0 unexplained; `graphql-shape` 49.6%, `org-users` 99.2%. Milestone 1: REST 125 of 139 implemented (from 118), recorded 93 and 84; GraphQL 343 of 501 fields, 11 of 19 mutations (from 9); values 155,492 compared: 154,213 matched, 8 not implemented, 420 fixable, 851 nothing to fix, 0 unexplained (no `org-users` step is a team write, so these values are main's). Not MET.
- **Checks.** `mise run check` passes (its first run passed every test and failed lint, which was then fixed; golangci-lint reports 0 issues). `mise run verify` passes. `mise run fidelity` exits 0 with 0 unexplained values (154,213 matched, 420 fixable, 851 nothing to fix, 8 not implemented). mutants: run by the orchestrator after merge.
- **Believed, not captured** (`org-writes.sh`'s `team_pass` records most of it): every refusal's status and wording; the edit, memberships and repository removal's scopes; that a member may create a team (the script expects alpha refused); the invitation of a non-member and its `pending` read; that removing someone not in the team, or a repository the team hasn't, is 204; the review assignment's reads while off; both mutations entirely; all writes but the create in `2026-03-10`.
- **Deferred** to the new [team write extras](../backlog/team-write-extras.md): a non-member as maintainer, a pending invitee and another team (501), a team's default permission other than `pull`, `moderate` and custom roles (501), maintainers who aren't members (422 here, GitHub may invite), the bump questions, and the wording.
- **Questionable.** The create's 403 for a member giving a repository they don't administer, and the 422 for a non-member maintainer, are the twin's choices; GitHub may silently drop either. `org-writes.sh` has no GraphQL team mutations yet.
