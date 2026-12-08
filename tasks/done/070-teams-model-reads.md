# 070: Teams: model and reads

Depends on: 063

Needs test org: to confirm teams with members, children, repositories and pending invitations. The lab has no teams, so `org-users` records only empty lists and 404s; `graphql-shape` created and deleted a team; `org-writes.sh` makes a team with a child, a member and a repository. `teams/check-permissions-for-repo-in-org` and the rest of what is believed below wait on the team pass of [`org-writes.sh`](../../scripts/capture/org-writes.sh) (`team_pass`), which reads the permission check as the admin and a member, with the grant at push and then admin, and after it is removed.

## Goal

Teams exist in the twin: events, projection, the 11 REST reads and GraphQL's `Team`, and repository permissions granted through a team are part of every permission rule.

## Context

- Recorded in `org-users`, both versions: `teams/list`, `get-by-name`, `list-members-in-org`, `get-membership-for-user-in-org`, `list-pending-invitations-in-org`, `list-repos-in-org`, `list-child-in-org`, `list-for-authenticated-user`, `repos/list-teams`, `orgs/list-invitation-teams`. `teams/check-permissions-for-repo-in-org` has no recording.
- `graphql-shape` (card 043) recorded `teams/create`, `delete-in-org` and `add-or-update-repo-permissions-in-org`, and a team requested as a reviewer (`causeTeams`).
- [Milestone scopes](../../docs/milestones-scope.md#milestone-1-organisations-and-users): the `/orgs/{org}/teams/...` operations are in; the legacy `/teams/{id}` ones are out.
- Backlog `teams-domain`: its review-request half stays for milestone 4 (keep that card, trimmed to the pull request part).
- [Repository permissions](../../docs/domain.md#repository-permissions): today from the base role, direct collaborators and ownership only.

## In scope

- Events: `team_created`, `team_changed` (name, description, privacy, notification setting, parent), `team_deleted`, `team_member_added` (member or maintainer), `team_member_removed`, `team_repo_added` (with a permission), `team_repo_removed`. Validation on load: parents in the same organisation, no cycles, a secret team can't have a parent or children. Slugs derived from names as GitHub does (believed from docs and `graphql-shape`).
- Permissions: a repository permission is the highest of the base role, direct grants and every team's grant, parents' grants inherited by children. Every read that shows `permissions`, `role_name` or `viewerPermission` uses it. Visibility of secret and closed teams per viewer, from the docs.
- The 11 REST reads, with `repos/list-teams` and `orgs/list-invitation-teams` (empty until card 076's invitations carry teams).
- GraphQL: `Organization.team`, `teams`, `Team*` fields in scope, `TeamConnection`, `TeamEdge`, `TeamMemberConnection` and `Edge` (`role`), `TeamRepositoryConnection` and `Edge` (`permission`). Into `fields.txt` and the agreement suite; teams in the base world.
- A teams section in [domain](../../docs/domain.md) and [REST organisation](../../docs/rest-organisation.md).

## Out of scope

- Team writes (card 077). Teams as requested reviewers (milestone 4, `teams-domain`). Team discussions, synchronisation and external groups.

## Done when

- [x] The 11 reads are implemented in both versions and match `org-users`; `check-permissions-for-repo-in-org` is believed, with a `Needs test org:` line naming its capture.
- [x] Permissions through teams hold in the base world, both APIs agree, and a projection test pins the inheritance rule.
- [x] This card's share of milestone 1's divergences is fixed or declared, no new unexplained divergence appears, and `mise run verify` passes.

## Outcome

Done 2026-12-08, offline from `captures/` and the specs.

- **Events.** The card's seven team events are in `orgdomain/events_team.go` and the story's `team.go`. On load, the domain checks the following.
  - A parent is in the same organisation, and nesting can't make a cycle.
  - A secret team has no parent or children.
  - A slug is derived from the name, and a name whose slug clashes is refused.
  - An actor may create a team if they are an owner, or a member while card 066's `members_can_create_teams` is on (the default); `viewerCanCreateTeams` follows the same rule. They may change one if they are an owner or one of its maintainers.
  - The creator becomes a maintainer (believed, from GitHub's docs: "the person creating the team is automatically added as a maintainer").
  - Deleting a team deletes its child teams.
- **Projection.** There are tables for teams, team members and team repositories (`schema_team.go`, `apply_team.go`). Teams are a new input to the permissions system (`system_team.go`). The grants that teams give are the highest grant from a user's teams and from those teams' ancestors. They join the base role, direct grants and ownership in every rule: `permissions`, `role_name`, the collaborator permission, `viewerPermission`, the visibility of private repositories, and the collaborator lists. `permissionSources` gains a `Team` source. `TestTeamGrantsInherit` and `TestTeamGrantsFollowNesting` pin the rule. Bumps work as follows (`bump_team.go`, pinned by `bump_team_test.go`):
  - `team_created` and `team_changed` bump the team;
  - a member or repository change bumps nothing;
  - deletion removes the team.
- **Visibility** (believed, from the docs). An owner sees every team. A member sees the closed teams and the secret teams they belong to. Anyone else sees none: REST lists answer 403 and GraphQL gives an empty connection (captured: `org-users` 1255). A team that can't be seen is 404 or `null`.
- **The 11 REST reads, both versions** (`service_team.go`, `rep_team.go`), with `X-Accepted-OAuth-Scopes` from the recordings in `accepted_scopes.txt`. `orgs/list-invitation-teams` is owner only, 404s an unknown invitation, and is empty until card 076. `list-pending-invitations-in-org` is always `[]`. The repository media type on the permission check is 501 (media.go), and so is any media type GitHub knows that the twin doesn't. A team's `/organizations/{id}/team/{id}` URLs, as used in `Link` headers, are served by `alias.go`. See [REST organisation](../../docs/rest-organisation.md#teams).
- **GraphQL.** The changes are in `resolver_team.go`:
  - `Organization.team` and `teams`, with their filters and the NAME order;
  - `Team`'s scalar fields and URLs, `organization`, `parentTeam`, `ancestors`, `childTeams`, `members` (with `membership`, `role`, `query` and the LOGIN order), and `repositories`;
  - edge `role` and `permission`;
  - `node(id:)` for `T_` IDs.

  `ldapMapped`, the `role` filter on teams, `CREATED_AT` order on members, and the order or query arguments on child teams and repositories are NOT_IMPLEMENTED. All of these are in `fields.txt`. See [GraphQL organisation](../../docs/graphql-organisation.md#teams).

- **Base world** (see [base world](../../docs/base-world.md#teams)):
  - `engineering` is closed, with alice as maintainer, bob as member, and write on `acme/api`;
  - `platform` is engineering's child, with mia as member and triage on `acme/billing`;
  - `security` is secret, with notifications off, mia as maintainer, and read on `acme/ops`.

  The only effective permission that changed is mia's on billing, which is now triage. The world tests and the org matrix were updated to match. Tests that used `/orgs/acme/teams` as an operation the twin doesn't serve now use `/orgs/acme/hooks`.

- **Agreement.** I added seven team entities (`org_entities_team.go`) on a new `teams` shard (ten packages, nine shards):
  - teams, team, members (three variants), repositories, child teams, the viewer's teams, and a repository's teams;
  - one declared difference, `nonMembersSeeNoTeams`;
  - the coverage list names the four reads the suite can't pair with tests.

  The selection changed, so I ran mutants. Their text had drifted since card 065, and I updated two of them in `scripts/mutants/mutants.go`:
  - `proj-viewer-repos-pending` matched twice, so its text was made unique;
  - `proj-membership-self` described a bug that 065 had fixed in the real code, so it now removes the self-read instead. Nothing in the agreement suite kills that (a pending invitee's own membership has no GraphQL counterpart), so it is a listed gap, `gapSelfMembership`; rest's `TestMembership` and fidelity's `TestReplay` kill it.

  `mise run mutants` (two at a time, 15m36s; [`scores.txt`](../../scripts/mutants/scores.txt)) passes the gate. The matrix grew from 309,268 to 320,784 cells; requests after a change are exhaustive 757,170, verify 206,359, check at seed 1 44,016.

  | Killed        | exhaustive | verify | check, seed 1 | check, 200 seeds |
  | ------------- | ---------- | ------ | ------------- | ---------------- |
  | 30 realistic  | 26         | 26     | 26            | 26.0             |
  | 3 adversarial | 3          | 2      | 2             | 2.0              |

  The four survivors are the listed gaps: `rest-needs-push-readers`, `proj-fork-count-public`, `proj-shared-private-fork` and now `proj-membership-self` (27 of 30 before, with the old self-membership mutant killed).

- **Rebased onto 066, 067 and 072.** The WIP was saved before them; what the merge needed:
  - card 066's `members_can_create_teams` now gates `team_created` (it was a read-only setting), and `Organization.viewerCanCreateTeams` reads it (`TestTeamCreationFollowsSetting`, `TestOrganizationViewerCanCreate`);
  - a team's grant counts in 066's and 072's rules through `effective` and `repo_permissions`, as a direct grant does: a team admin may delete a repository while `members_can_delete_repositories` is on (`TestTeamAdminFollowsOrgSettings`), and sees `security_and_analysis` and the merge settings as an admin. Deleting a repository drops its team grants (`team_repos` cascades). 066's collaborators count stays direct grants only;
  - `teamTables()` joins 066's `orgTables`/`reposTable` split; `repoModel` takes the viewer; `tellTeams` comes after 067's `tellProfiles`, so the seeds shifted again;
  - `role_name` is `minimal-repository`'s (a team's repositories serve it), so `X-Twin-Omitted-Fields` no longer names it on the organisation's lists, which still leave it out as their recordings do; 066's shape test checks `subscribers_count` there instead;
  - generated files, seeds and recordings were taken from main and regenerated (`mise run -f gen`; `RecordingVersion` stays 7).
- **Rebased onto 075 and the review fixes for 066, 067 and 072.** Only `operations.txt` and the agreement suite's `restUnmatched` conflicted by hand (both lists kept, in file order); the generated files were main's, regenerated. What it needed in meaning:
  - a team's grant is never a direct grant. 075's `Reader.Standing` reads `collaborations` only, so an add-collaborator for a member whose access is a team's appends `CollaboratorAdded`, and a remove of them is 204 with nothing appended; a direct grant below the team's doesn't lower the permission. 072's creator grant is a direct admin, and a team's lower grant on the creator's repository doesn't lower it. `TestTeamGrantIsNotDirect` pins all three, and [domain](../../docs/domain.md#repository-permissions) says so under the rule;
  - 075's admin checks (`repoAdmin`, `requireRepoAdmin`) read the effective permission, so a team's admin may manage collaborators and invitations, as a direct admin may;
  - a team's repositories read `repoColumns`, so they take the review fix's derived `has_wiki` (`wikiShown`); no team route takes `argScopes` or `Declared.Request`;
  - lint: `pull` is `permPull` beside 075's `permPush`, and the projection test's `story` splits out `teamSteps`.
- **Fidelity.** `causeTeams` (graphql-shape) now reads "the twin's teams can't be requested reviewers yet". No `org-users` team step diverges beyond what was declared.
- **Fidelity, milestone 1:**
  - before (main after 066, 067, 072 and 075): REST 49 of 139 implemented, GraphQL 182 of 501 fields, 1 of 19 mutations; values 156,632 compared, 145,316 matched, 10,217 not implemented, 396 fixable, 703 nothing to fix, 0 unexplained;
  - after: REST 60 of 139 implemented, recorded 93 (`2022-11-28`) and 84 (`2026-03-10`); GraphQL 231 of 501 fields, 1 of 19 mutations; values 156,532 compared, 145,712 matched, 9,721 not implemented, 396 fixable, 703 nothing to fix, 0 unexplained. `org-users` is at 93.1%, the total over every scenario 76.4% (from 76.3%);
  - not MET.
- **Believed, not captured.** Each is confirmed by `org-writes.sh`'s `team_pass` on a machine with the test org:
  - who sees secret and closed teams;
  - the members of child teams, and the creator as maintainer;
  - `members_count` and `repos_count`;
  - the team's repositories' `permissions` and `role_name`;
  - the permission check, at push, at admin and once removed;
  - a repository's teams and the viewer's teams with real members;
  - the order of the lists;
  - the scopes on the team routes when they answer 2xx;
  - the `Link` URL form.

  `Team` in `permissionSources`, and `Organization.team` for a hidden team, need a GraphQL read in the same pass.

- **Checks.** `mise run verify` passes every step (gen, fmt, `go mod tidy`, golangci-lint 0 issues, oxfmt, `go test ./...` with `TestGhCLI` and `TestGhDifferential` on the pinned `gh` 2.105.0). `mise run fidelity` exits 0 with the numbers above.

For later cards:

- **077** (team writes): the events and their checks are already here, so 077 needs only the REST and GraphQL writes. Its open questions:
  - whether a plain member may create a team (`team_pass` tries alpha), and whether the creator becomes a maintainer;
  - whether a member or repository change bumps the team's `updated_at`;
  - the team review delegation fields, which aren't stored.
- **076**: `orgs/list-invitation-teams` and `list-pending-invitations-in-org` wait on invitations that carry teams.
- **083** and the milestone check: the `/organizations/{id}/team/{id}` alias and the team routes' believed 2xx scopes.
- The backlog's `teams-domain` is trimmed to teams as requested reviewers (milestone 4).
