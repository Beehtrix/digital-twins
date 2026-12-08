# 065: Organisation reads

Depends on: 063

Needs test org: to confirm the believed rules below with recordings: a failed invitation; `?filter=2fa_disabled` as an owner; `since` and `before` on `/user/repos` as a viewer who owns repositories and one who reaches them only by direct grants, with values on either side of `updated_at` and `pushed_at`, and `affiliation` alongside; a read-only member's 404 on a private repository's collaborators (`org-reads` has the private case only); an outside collaborator who isn't also a pending invitee; the order of `/user/memberships/orgs` and `/user/orgs` with more than one row; and a member's GraphQL invitation lists. `org-writes.sh` and `org-users.sh` hold some of these; add the rest there.

## Goal

The organisation reads that milestone 1 lacks are served, and the implemented ones match `org-users` where they don't yet: REST's remaining organisation lists, the four `causeM1` rules, and the GraphQL invitation and organisation fields.

## Context

- Recorded in `org-users` (both versions): `orgs/list` (`GET /organizations`, all of GitHub's organisations from ID 1), `orgs/list-for-user`, `orgs/list-failed-invitations`, `orgs/list-org-roles` (the owner gets 200 with GitHub's predefined roles on the Free plan; members and others get 404), `orgs/get-org-role` (404 for every persona with `organization-roles/1`).
- `internal/fidelity/declarations_049_milestone1.go` declares four `causeM1` rules, each a twin bug in an implemented read:
  - **pending**: a pending invitee (`charlie`) reading their own membership gets 200 `state: pending`; the twin answers 403 (steps 110, 711).
  - **collab**: a non-member's collaborator check or permission read is 403 on GitHub, 404 on the twin (steps 549, 550, 1150, 1151).
  - **scopes**: `X-Accepted-OAuth-Scopes` is missing from the twin's 404 for a private repository's forks and invitations (steps 560, 567, 1161, 1168).
  - **anonRepos**: anonymous repository lists carry `permissions` on the twin, not on GitHub (steps 581, 1182).
- [Domain model](../../docs/domain.md#membership), [REST organisation](../../docs/rest-organisation.md), [GraphQL organisation](../../docs/graphql-organisation.md), [visibility matrix](../../docs/domain.md#visibility-matrix).
- Backlog folded in here (deleted): `user-repos-since-before` (`since` and `before` on `GET /user/repos`, which answer 501 today; card 036's `org-reads` steps 41 to 45 show no time rule: with either, whatever the value, even `nope`, alpha got only `private-collab`, the one repository it reaches only through the organisation's base permission, against all four without them) and the read parts of `record-rest-organisation` (the 2FA filter, a pending invitee's views).

## In scope

- REST: `orgs/list` (the lab tells GitHub's first organisations as recorded, as card 067 does for users: the records the list pages through, no more), `orgs/list-for-user` (public memberships only, except to the user themselves, believed from the docs; check against the recording), `orgs/list-failed-invitations` (empty until card 076 makes failures), `orgs/list-org-roles` and `orgs/get-org-role` (the Free plan's predefined roles as constants from the recording, owner only, 404 to everyone else).
- The four `causeM1` rules fixed in the projection or handlers, with the declarations removed. Check the agreement suite's declared differences (`internal/github/agreement`) for any that encoded the old answer.
- `GET /user/repos?since=&before=`: serve what `org-reads` shows (either parameter keeps only the repositories reached through organisation membership, believed: no time comparison was seen), never a guessed time rule, and say in [REST organisation](../../docs/rest-organisation.md#query-parameters) that it is believed. `GET /orgs/{org}/members?filter=2fa_disabled` (`2fa_insecure` too, if the description has it), believed, from a per-user two-factor state the lab tells (every persona has two-factor on, as far as the test org shows).
- GraphQL: `Organization.repository`, `websiteUrl`, `twitterUsername`, `descriptionHTML`, `isVerified`, `webCommitSignoffRequired`, `viewerCanCreateRepositories`, `viewerCanCreateTeams`, `newTeamUrl` and `newTeamResourcePath`, `teamsUrl` and `teamsResourcePath`, `projectsUrl` and `projectsResourcePath`, `ipAllowList*Setting` and `notificationDeliveryRestrictionEnabledSetting` (constants for the Free plan, documented as such), `OrganizationMemberEdge.hasTwoFactorEnabled`, and the `OrganizationInvitation*` and `RepositoryInvitation*` types reached from `Organization.pendingMembers`/`Repository` where the schema has them. Add each to `fields.txt` and [GraphQL organisation](../../docs/graphql-organisation.md).
- The agreement suite covers what both APIs now serve ([api-agreement](../../docs/api-agreement.md#adding-a-domain)).

## Out of scope

- A page beyond 100 rows of a REST list (needs more than the test org's repositories: `random-world-generator`).
- Writes to membership and invitations (card 076). `Organization.memberStatuses` (card 080, with statuses). Teams (cards 070, 077). The settings fields in `X-Twin-Omitted-Fields` (card 066).

## Done when

- [ ] The five REST operations are implemented in both versions and match `org-users`.
- [ ] No `causeM1` declaration is left.
- [ ] The GraphQL fields above are in `fields.txt`, and the agreement suite compares them.
- [ ] This card's share of milestone 1's divergences is fixed or declared, no new unexplained divergence appears, and `mise run verify` passes.
