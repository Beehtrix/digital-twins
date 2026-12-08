# 070: Teams: model and reads

Depends on: 063

Needs test org: to confirm teams with members, children, repositories and pending invitations. The lab has no teams, so `org-users` records only empty lists and 404s; `graphql-shape` created and deleted a team; `org-writes.sh` makes a team with a child, a member and a repository.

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

- [ ] The 11 reads are implemented in both versions and match `org-users`; `check-permissions-for-repo-in-org` is believed, with a `Needs test org:` line naming its capture.
- [ ] Permissions through teams hold in the base world, both APIs agree, and a projection test pins the inheritance rule.
- [ ] This card's share of milestone 1's divergences is fixed or declared, no new unexplained divergence appears, and `mise run verify` passes.
