# 085: Milestone 1's last GraphQL fields

Depends on: 076, 077, 079, 080, 083

Needs test org: no. Everything here is believed from the schema and the docs unless a capture selects it; label it so in the code.

## Goal

Every GraphQL field in milestone 1's scope is in `fields.txt`, so milestone 1's GraphQL line reads 489 of 489.

## Context

After card 083, 44 in-scope fields were owned by no card (`docs/scope/graphql.txt` against `internal/github/graphql/fields.txt`):

- `OrganizationInvitation` (createdAt, email, id, invitationSource, invitationType, invitee, inviterActor, organization, role), its connection and edge. Card 076's invitations are the model.
- `RepositoryInvitation` (email, id, invitee, inviter, permalink, permission, repository), its connection and edge. Card 075's repository invitations are the model.
- `Team.avatarUrl`, `Team.invitations` (pending organisation invitations naming the team, card 077), `Team.memberStatuses` (card 080's statuses, limited to the team's members), `Team.newTeamResourcePath`, `Team.newTeamUrl`; `TeamMemberEdge.memberAccessResourcePath`, `memberAccessUrl`.
- `Topic.relatedTopics`, `repositories`, `stargazerCount`, `stargazers`, `viewerHasStarred` (card 074's topics; the twin doesn't star topics, card 079 answers that as not implemented).
- The `message` of `UpdateOrganizationAllowPrivateRepositoryForkingSettingPayload`, `UpdateOrganizationWebCommitSignoffSettingPayload`, `UpdateRepositoryWebCommitSignoffSettingPayload` (cards 073 and 066).
- `UserStatus.emojiHTML` (card 080).

Check the list against the files when starting: it may have moved.

## In scope

- Resolve each field. Which type reaches each one (`Organization.pendingMembers`? `Repository.invitations`? the viewer's own invitations?) decides who may see it: follow the visibility rules REST already applies to the same data (an organisation's invitations to owners; a repository's invitations to admins; the invitee their own), with `fieldPermissions`/`typePermissions` for installation tokens and `fieldScopes` for OAuth scopes, as in [write-pattern](../../docs/graphql-organisation.md).
- Any new SQL read binds `orgproj.AccessKey` or is keyed only off an entity already read through a viewer-scoped read.
- Where the twin can't know an answer (a topic's related topics, a stargazer count of topics nobody can star), answer the documented constant or empty list GitHub would give the test org, with a stale-constant guard if an event could change it, or "not implemented" for the arguments that need what isn't modelled.
- Agreement: compare against REST where REST serves the same data (organisation and repository invitations), otherwise a `gqlUnmatched` line with its reason.

## Out of scope

- Starring topics, team avatars uploaded through the web.

## Done when

- [x] Milestone 1's GraphQL line in `mise run fidelity` reads 489 implemented.
- [x] `mise run verify` and `mise run fidelity` pass.

## Outcome

Done 2026-12-09, offline from `captures/` and the specs. Nothing recorded selects these fields, so every answer is believed and labelled so in the code; the reads are in [GraphQL organisation](../../docs/graphql-organisation.md#invitations) (Invitations, Teams, Topics, Status, Mutations).

- **The list, as found.** The 44 fields the card names, unchanged since 083. `fields.txt`'s card 085 block has all of them, so milestone 1's GraphQL line reads 489 of 489.
- **Invitations** (`resolver_invitation.go`). Who sees one follows REST for the same data:
  - `Team.invitations` (pending invitations to the organisation naming the team, oldest first) goes to whoever sees the team, as the twin's `teams/list-pending-invitations-in-org`. It needs one of that list's scopes (`fieldScopes`) and, for an App, `members` read (the `Team*` `typePermissions`). A viewer who can't see the team gets no team, so nothing leaks to an outsider, the invitee or a secret team's non-members.
  - `node(id:)` of an `OrganizationInvitation` (`OI_`) is the organisation's owners' only, as `orgs/list-pending-invitations` (pending only). Everyone else gets `NOT_FOUND`: a team maintainer, a member, the invitee, an outsider, the App. So do a cancelled invitation and an ID naming another organisation.
  - `node(id:)` of a `RepositoryInvitation` (`RI_`) is the repository's admins' (an App only where it administers the repository, as REST's `repos/list-invitations` in the twin) and the invitee's. A writer, a triager, a reader, another invitee, an outsider, the read-only App and a token narrowed away from the repository get `NOT_FOUND`. Its `repository` is null to an invitee who can't read it yet. **Departure from REST, conservative:** REST names it, but a `Repository` behind `RepositoryInfo` would let a fragment read the private repository's other fields.
  - `typePermissions`: `OrganizationInvitation*` need `members` read, `RepositoryInvitation*` `administration` read.
- **Team.** `avatarUrl(size)` is `https://avatars.githubusercontent.com/t/<id>?s=<size>&v=4`, 400 by default (`urls.TeamAvatar`). `newTeamUrl` and `newTeamResourcePath` are the organisation's `/orgs/<org>/new-team`: the schema's descriptions are the same. `memberStatuses` is `Organization.memberStatuses` kept to the team's members, child teams' included as `members` counts them (`StatusQuery.Team`). `TeamMemberEdge.memberAccess*` is `/orgs/<org>/people/<login>`. All believed.
- **Topic.**
  - `repositories` lists those that have the topic now and that the viewer can see, by ID unless `orderBy`. Affiliations other than the defaults, `isLocked`, `sponsorableOnly: true` and the stargazers order are `NOT_IMPLEMENTED`.
  - `relatedTopics` is `[]` (GitHub relates its curated topics; the lab's topics aren't curated).
  - `stargazerCount` 0, `stargazers` empty, `viewerHasStarred` false.
  - The stale-constant guard is `TestTopicStarsAreNone`: it fails once `addStar` on a topic stops being `NOT_IMPLEMENTED`.
- **UserStatus.emojiHTML** is null without an emoji, and `NOT_IMPLEMENTED` with one: GitHub's emoji rendering isn't modelled, as with the descriptions' HTML.
- **The settings payloads' `message`** is believed wording, in the form of GitHub's enterprise setting mutations: "Web commit signoff setting was successfully updated." and "Allow private repository forking setting was successfully updated.". It is the same whatever was set.
- **New SQL reads**, each scoped:
  - `Reader.TopicRepos` goes through `listRepos`, which binds `AccessKey`.
  - `StatusQuery.Team`'s condition on `MemberStatuses` is keyed off a team already read as the viewer (`teamResolver.load`). The rest of that read keeps its `seesConcealedMembers` (binds `AccessKey`).
  - `Reader.OwnersInvitation` reads `OrgByID` as the viewer and checks ownership, then reads by the organisation's ID.
  - `Reader.VisibleRepoInvitation` reuses `RepoInvitationByID` (`ViewerJoin` with `AccessKey`) and `RepoByID` (viewer-scoped). Its invitee rule is off for an installation credential.
  - `TeamInvitations` is card 076's, keyed off the viewer-read team.
- **Agreement.**
  - A new **team invitations** entity (shard `teams`) compares `teams/list-pending-invitations-in-org` with `Team.invitations`: node ID, invitee login, email, role, `created_at` (REST's local time read as UTC), inviter and source. Its `restUnmatched` line is gone.
  - `TestMembershipWritesReadBackAcrossAPIs` compares it after each write for owen, alice, dana and erin. "Inviting frank to a team" is no longer quiet, so a team-carrying invitation is compared.
  - The repository invitation `restUnmatched` reasons now point at the node tests.
  - A card 085 block in `gqlUnmatched` names the GraphQL-only fields (on types `gqlChecked` doesn't check).
  - **Selection changed:** one new entity, plus one more comparison step in the membership writes test. Sampling and skips are unchanged. mutants: run by the orchestrator at the end.
- **Tests** (`internal/github/graphql`): `invitation_test.go` covers owners, maintainers, members, the invitee, outsiders, a `gist` token, an App with and without `members`, an App with administration, and a narrowed token. `last_fields_test.go` covers the rest.
- **For the test org.** `org-writes.sh` reads a lab topic's related topics, stars and repositories. The invitation types, team avatars and payload messages still need a capture.
- **Questionable, left:**
  - Who sees a team's invitations, here as in REST (now in [membership write extras](../backlog/membership-write-extras.md)).
  - The `RI_` invitee's null repository.
  - The payload wording.
  - The team avatar URL.
  - A `node(id:)` fragment on an invitation isn't scope-checked. This is GitHub's rule for fragments that narrow an interface (`scopes.go`), so an invitee's token without `repo:invite` still finds their own invitation.
- **Fidelity** (`mise run fidelity`, exit 0), milestone 1:
  - before: GraphQL 445 of 489 fields (489 less this card's 44);
  - after: REST 139 of 139 (recorded 93 and 84), GraphQL 489 of 489 fields, 19 of 19 mutations;
  - values unchanged, since no recording selects the new fields: 155,492 compared, 154,221 matched, 0 not implemented, 420 fixable, 851 nothing to fix, 0 unexplained;
  - `org-users` 99.2%, total 78.2%;
  - not MET.
- **Checks.** `mise run check` found two `goconst` issues (scope strings), fixed with the shared `teamScopes`. `mise run verify` passes and changed nothing.
