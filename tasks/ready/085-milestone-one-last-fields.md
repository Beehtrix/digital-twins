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

- [ ] Milestone 1's GraphQL line in `mise run fidelity` reads 489 implemented.
- [ ] `mise run verify` and `mise run fidelity` pass.
