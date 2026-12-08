# GraphQL organisation domain

> How the twin serves the organisation domain over GraphQL: which fields resolve, what each viewer sees, how connections, cursors and errors behave, and which of it was observed on real GitHub (card 010).

The resolvers are in [`internal/github/graphql`](../internal/github/graphql/resolver.go). They turn arguments into a call on [`orgproj.Reader`](projection.md), which REST uses too, and the result into models. Who may see what is decided in the Reader, once. [domain.md](domain.md) is the model, and its visibility matrix is the spec the tests follow (`org_matrix_test.go`, one test per GraphQL row).

```mermaid
flowchart LR
  q[POST /graphql] --> a[auth: token to viewer]
  a --> g{gate: in fields.txt?}
  g -- no --> ni[NOT_IMPLEMENTED]
  g -- yes --> r[resolver]
  r --> rd["orgproj.Reader<br/>(viewer-aware reads)"]
  rd --> p[(projection)]
  r --> m[models: only the fields in fields.txt]
```

## What resolves

Every field in [`fields.txt`](../internal/github/graphql/fields.txt), nothing else. The rest answer `NOT_IMPLEMENTED`, including arguments the twin can't honour ([below](#not-implemented)).

| Type | Fields |
| --- | --- |
| `Query` | `viewer`, `organization`, `user`, `repositoryOwner`, `repository`, `node`, `nodes` |
| `Organization` | `id`, `databaseId`, `login`, `name`, `description`, `email`, `location`, `url`, `resourcePath`, `avatarUrl(size)`, `createdAt`, `updatedAt`, `archivedAt`, `viewerIsAMember`, `viewerCanAdminister`, `requiresTwoFactorAuthentication`, `membersCanForkPrivateRepositories`, `repositories`, `repository(name)`, `membersWithRole`, `pendingMembers`, and from card 065 `websiteUrl`, `twitterUsername`, `descriptionHTML`, `isVerified`, `webCommitSignoffRequired`, `viewerCanCreateRepositories`, `viewerCanCreateTeams`, `newTeamUrl`, `teamsUrl`, `projectsUrl` and their `*ResourcePath`, `ipAllowListEnabledSetting`, `ipAllowListForInstalledAppsEnabledSetting`, `notificationDeliveryRestrictionEnabledSetting`, and from card 066 `organizationBillingEmail`, and from card 070 `team(slug)` and `teams` ([Teams](#teams)), and from card 068 `viewerIsFollowing` |
| `PublicKey` | `id`, `key`, `fingerprint`, `isReadOnly`, `createdAt`, `updatedAt`, `accessedAt` (card 068) |
| `SocialAccount` | `provider`, `url`, `displayName` (card 068) |
| `Team` | `id`, `databaseId`, `name`, `slug`, `combinedSlug`, `description`, `privacy`, `notificationSetting`, `createdAt`, `updatedAt`, `url`, `resourcePath`, the edit, members, repositories and teams pages' `*Url` and `*ResourcePath`, `viewerCanAdminister`, `organization`, `parentTeam`, `ancestors`, `childTeams`, `members`, `repositories`, and from card 077 the four `reviewRequestDelegation*` |
| `User` | `id`, `databaseId`, `login`, `name`, `email`, `url`, `resourcePath`, `avatarUrl(size)`, `createdAt`, `updatedAt`, `isSiteAdmin`, `repositories`, `organizations`, and from card 067 `bio`, `bioHTML`, `company`, `companyHTML`, `location`, `websiteUrl`, `twitterUsername`, `pronouns`, `isHireable`, `isViewer`, `userViewType`, `isEmployee`, `isBountyHunter`, `isCampusExpert`, `isDeveloperProgramMember`, `isGitHubStar`, `organization(login)`, `repository(name)`, `organizationVerifiedDomainEmails(login)`, `canReceiveOrganizationEmailsWhenNotificationsRestricted(login)`, and from card 068 `followers`, `following`, `isFollowingViewer`, `viewerIsFollowing`, `viewerCanFollow`, `publicKeys`, `socialAccounts`, and from card 069 `starredRepositories(orderBy, ownedByViewer)`, `watching` |
| `Bot` | `id`, `databaseId`, `login`, `url`, `resourcePath`, `avatarUrl(size)`, `createdAt`, `updatedAt` |
| `Repository` | `id`, `databaseId`, `fullDatabaseId`, `name`, `nameWithOwner`, `owner`, `visibility`, `isPrivate`, `description`, `homepageUrl`, `isFork`, `parent`, `forkCount`, `forks`, `isArchived`, `isDisabled`, `isEmpty`, `isTemplate`, `defaultBranchRef { name }`, the five `has*Enabled`, `createdAt`, `updatedAt`, `pushedAt`, `url`, `resourcePath`, `sshUrl`, `viewerPermission`, `viewerCanAdminister`, `collaborators`, and for gh (card 041) `stargazerCount`, `mergeCommitAllowed`, `rebaseMergeAllowed`, `squashMergeAllowed`, and from card 066 `forkingAllowed`, `webCommitSignoffRequired`, `pullRequestCreationPolicy`, `autoMergeAllowed`, `deleteBranchOnMerge`, `allowUpdateBranch`, `mergeCommitTitle`, `mergeCommitMessage`, `squashMergeCommitTitle`, `squashMergeCommitMessage`, `diskUsage`, `tempCloneToken`, `templateRepository`, and from card 069 `stargazers(orderBy)`, `viewerHasStarred`, `viewerSubscription`, `viewerCanSubscribe`, `watchers` |
| Connections | `edges`, `nodes`, `pageInfo`, `totalCount` (and `totalDiskUsage` on a repository connection), and each edge's `cursor`, `node` (`starredAt` on a stargazer's and a starred repository's, `isOverLimit` on a starred list, always false; `role` and `hasTwoFactorEnabled` on a member, `permission` and `permissionSources` on a collaborator, `role` on a team member, `permission` on a team's repository) |
| `PermissionSource` | `permission`, `source` (the `Organization`, the `Repository` or a `Team`) |

Implement a type's non-null fields together: one unimplemented non-null field nulls its parent. `Organization.membersCanForkPrivateRepositories` is non-null and owner-only, so it nulls the organisation for everyone else, as on GitHub.

Two fields are constants, on purpose: `User.isSiteAdmin` is always false and `Organization.archivedAt` always null. Each is the true value for every account the model can produce, since the twin has no site-admin cause and no cause that archives an organisation. They are derived in one place each (`isSiteAdmin` and `archivedAt` in `convert.go`), and `TestNoSiteAdminOrArchiveCause` fails when an event type that could change either is added, so whoever adds the cause makes them read the projection. `repository(followRenames:)` is ignored for the same reason: no rename is modelled, so both values find the same repository.

Card 041 adds three more, for gh, in the same way (`stargazerCount` was a fourth, 0, until card 069 counted the stars): `mergeCommitAllowed`, `rebaseMergeAllowed` and `squashMergeAllowed` are true, GitHub's defaults (`orgproj.Repo.MergeMethods`: REST showed all three true on every repository a persona with push read, captured; no event changes them). GraphQL gives them to every viewer who can read the repository (believed: `gh repo clone` reads them and works for anyone who can read). REST's `allow_merge_commit`, `allow_squash_merge` and `allow_rebase_merge` are served from the same method, but only to a viewer with push, as GitHub does (captured). The agreement tests declare that difference. Card [066](../tasks/done/066-settings-fields.md) serves the rest of the merge group below. `TestNoMergeMethodCause` fails when an event could change its merge methods.

Card 066's fields come from the same projection as REST's ([REST organisation](rest-organisation.md), "Settings"), and the agreement suite compares each with its REST twin. All are believed for GraphQL (no capture asked for them):

- `forkingAllowed`, `webCommitSignoffRequired` and `pullRequestCreationPolicy` (REST's value upper-cased) go to everyone who can read the repository; `Organization.webCommitSignoffRequired` now reads the organisation's setting.
- `autoMergeAllowed`, `deleteBranchOnMerge`, `allowUpdateBranch` and the four merge commit title and message fields go to every reader, where REST gives them to push only (the declared `mergeSettingsBelowPush`, now listing these fields).
- `diskUsage` is REST's `size`, and `RepositoryConnection.totalDiskUsage` sums it over the whole connection, not the page (`projection.Paged.Sum`).
- `tempCloneToken` is REST's `temp_clone_token` (`""` for a public repository).
- `templateRepository` is null: no event makes a template.
- `organizationBillingEmail` is the owner's `billing_email`, null for anyone else.

**Stars and watching** (card 069, [domain](domain.md#stars-and-watching)). `stargazerCount` counts every star, as REST's `stargazers_count`. `stargazers` lists them oldest first (cursors by the star's ID); `orderBy: {field: STARRED_AT}` orders by when, either direction. `starredRepositories` is the user's stars the viewer can see, in the same orders, `ownedByViewer` keeping the viewer's own. `viewerHasStarred` is false for the App's bot; `viewerSubscription` is `SUBSCRIBED`, `IGNORED` or `UNSUBSCRIBED`, and null for the bot, and `viewerCanSubscribe` is true for a user and false for the bot (both believed). `watchers` is the subscribers, by subscription; `watching` the user's watched repositories with the repositories filters and orders, `affiliations` and any `ownerAffiliations` but the default `NOT_IMPLEMENTED` (believed: the default filters nothing a user watches).

Card 065's fields, all believed (no capture asked for them):

- `websiteUrl` and `twitterUsername` are null and `isVerified` false, as REST's `blog`, `twitter_username` and `is_verified` (the agreement suite compares them); `webCommitSignoffRequired` is false, GitHub's default. No event sets any of them; REST's `TestConstantsNameTheirLimit` guards the event list.
- `descriptionHTML` is null with no description, else the description HTML-escaped in a `<div>`, as GitHub renders a profile's text. GitHub also links mentions, URLs and references and renders emoji, which the twin doesn't, so a description holding `@`, `#`, `:`, `/`, `<`, `>`, `&` or `www.`, or an empty one, is `NOT_IMPLEMENTED`.
- `viewerCanCreateRepositories`: an owner, or a member when `members_can_create_repositories` is on. `viewerCanCreateTeams`: an owner, or a member when `members_can_create_teams` is on (the default), as `team_created` checks (believed).
- `newTeamUrl`, `teamsUrl` and `projectsUrl` are `https://github.com/orgs/<login>/new-team`, `/teams` and `/projects`.
- The IP allow list and notification restriction settings are `DISABLED`, their only value on the Free plan, and owner-only like the other settings (`FORBIDDEN` to anyone else).
- `repository(name:)` is `Query.repository` for the organisation's login: one the viewer can't read is `NOT_FOUND`.
- `OrganizationMemberEdge.hasTwoFactorEnabled` is the member's two-factor state (`user_two_factor_set`; SMS counts as on) to an owner, and null to anyone else, as the schema allows ("null if information is not available to viewer"; which viewers is taken from REST's owner-only `2fa_*` filters).

Card 067's User fields, all believed (no GraphQL capture asked for them; REST's `GET /users/{user}` gives the same profile, and the agreement suite compares `bio`, `company`, `location`, `websiteUrl`, `twitterUsername`, `isHireable` and `userViewType` with it):

- The profile is `user_profile_changed`'s: `bio` the account's description, `location` the account's, `company`, `websiteUrl` (REST's `blog`), `twitterUsername`, `pronouns` and `isHireable` the user's row in `profiles`. Unset, each is null and `isHireable` false. A website without an `http` or `https` scheme is `NOT_IMPLEMENTED` (GitHub's normalising isn't known).
- `bioHTML` and `companyHTML` render as `descriptionHTML` does, with the same `NOT_IMPLEMENTED` for an empty text or one GitHub would link (a company's `@org` mention is the usual case).
- `isViewer` is whether the user is the viewer (false for an App's bot). `userViewType` is `PUBLIC` and the programme flags (`isEmployee`, `isBountyHunter`, `isCampusExpert`, `isDeveloperProgramMember`, `isGitHubStar`) false: no cause sets them, as REST's `user_view_type`.
- `organization(login:)` is the organisation if the viewer may see the user in it, as `organizations` decides, else null. `repository(name:)` is `Query.repository` for the user's login.
- `organizationVerifiedDomainEmails` is `[]` and `canReceiveOrganizationEmailsWhenNotificationsRestricted` false: no organisation on Free verifies a domain. An unknown organisation is `NOT_FOUND`.

Card 068's fields, all believed (no GraphQL capture asked for them; the agreement suite compares the lists and the flags with REST's reads, [follows, keys and social accounts](rest-organisation.md#follows-keys-and-social-accounts)):

- `User.followers` and `following` (`FollowerConnection`, `FollowingConnection`) are REST's lists, by cursor; `following` holds users only, so an organisation followed is in neither. `isFollowingViewer` and `viewerIsFollowing` are false for an anonymous viewer or an App's bot. `viewerCanFollow` is true for a signed-in user but on themselves and on a user who has blocked them (card 078's blocks). `Organization.viewerIsFollowing` is whether the viewer follows it.
- `User.publicKeys` are the authentication keys (`PublicKey`, node ID prefix `PK_`): `key` without its comment and `fingerprint` (`SHA256:` and the unpadded base64 of the blob's SHA-256, as `ssh-keygen -l -E sha256`) to anyone; `isReadOnly`, `createdAt` and `updatedAt` (its `createdAt`: a key is never edited) to its owner and null to others, as the schema says; `accessedAt` always null, as nothing uses a key. Signing keys aren't in it: GraphQL has no type for them.
- `User.socialAccounts` (`SocialAccount`): `provider` is REST's in upper case, `url` the URL told, and `displayName` `@name` for Twitter, `@name@host` for Mastodon, and otherwise the URL without scheme, `www.` or trailing slash (believed from GitHub's profile pages).

`UserEmailMetadata` isn't served: only SAML and SCIM identities (`ExternalIdentity`, Enterprise Cloud) reach it.

The organisation invitation types (`OrganizationInvitation`, `RepositoryInvitation`) aren't reachable from anything the twin serves: the schema reaches them only from `Team.invitations` (not served: [backlog](../tasks/backlog/membership-write-extras.md)), enterprises, the audit log and SAML identities.

### Teams

Card 070; the rules are [domain.md's Teams](domain.md#teams), decided by the Reader for both APIs ([`resolver_team.go`](../internal/github/graphql/resolver_team.go)).

- `Organization.teams` lists the teams the viewer may see, by ID, or by name with `orderBy: {field: NAME}`; `privacy`, `notificationSetting`, `rootTeamsOnly`, `query` (name or slug, ignoring case) and `userLogins` (teams any of them is in, themselves) filter it. A non-member gets an empty list, no error (captured: `org-users` 1255). `ldapMapped: true` and `role` are `NOT_IMPLEMENTED`.
- `Organization.team(slug:)` is null, without an error, for a team that doesn't exist or the viewer can't see (believed).
- A team's web pages are under `https://github.com/orgs/<org>/teams/<slug>`: the team, then `/edit`, `/members`, `/repositories`, `/teams` (believed, from the schema's descriptions); `combinedSlug` is `<org>/<slug>`. `privacy` is `VISIBLE` for REST's `closed`. `viewerCanAdminister` is an owner or the team's maintainer.
- `members` includes child teams' members unless `membership: IMMEDIATE` (`CHILD_TEAM` is those only through a child team); the edge's `role` is the role in the team, else the highest in its child teams. `role` and `query` filter; `orderBy: LOGIN` orders, `CREATED_AT` is `NOT_IMPLEMENTED`.
- `repositories` are the team's own grants the viewer can see, the edge's `permission` the team's; `orderBy` and `query` are `NOT_IMPLEMENTED`. `childTeams` is the children, or every descendant with `immediateOnly: false` (`orderBy` and `userLogins` `NOT_IMPLEMENTED`); `ancestors` the teams above, by ID.
- A team's node ID is `T_` and `[0, organisation ID, team ID]` (captured); `node(id:)` finds it for a viewer who can see the team.
- `permissionSources` adds a `Team` source, at its grant, for each team whose grant reaches the collaborator, after the organisation's and the repository's (believed); a secret team the viewer can't see is left out.
- `reviewRequestDelegationEnabled`, `reviewRequestDelegationNotifyTeam`, and, while it is on, `reviewRequestDelegationAlgorithm` and `reviewRequestDelegationMemberCount` (null while off, believed) are what `updateTeamReviewAssignment` stored (card 077); off, notifying, until set.
- Not served: `avatarUrl`, the `newTeam*` links, `memberStatuses`, `invitations`, projects, discussions and subscriptions.

### Team writes

Card 077, in [`mutation_team.go`](../internal/github/graphql/mutation_team.go); believed, none recorded.

- `updateTeamsRepository` gives every team the permission on the repository in one `teams_repo_granted` (teams that have it already are left alone; if all do, nothing is appended), and answers the repository and the teams. A team or repository the viewer can't see is `NOT_FOUND`; a viewer who isn't an owner or each team's maintainer, or who isn't an owner and not the repository's admin, `FORBIDDEN`; a team of another organisation, none or more than ten `UNPROCESSABLE`. Scopes: REST's repository permission's.
- `updateTeamReviewAssignment` stores the settings (the schema's defaults fill what isn't sent) and answers the team. An owner or the team's maintainer; an excluded user who isn't in the team or a child team is `UNPROCESSABLE`. Scopes: `admin:org` or `repo`, as REST's team edit.
- Both are `NOT_IMPLEMENTED` for an App's installation token.

Not served: `avatarUrl` beyond `size`, `Ref` beyond `name`, `orderBy` on `organizations`, the `STARGAZERS` order, `isLocked`.

## The viewer

`viewer` is the token's user. An App's bot isn't a user and `viewer` is `User!`, so it is `FORBIDDEN` "Resource not accessible by integration" with `data` null (believed). Anonymous callers never get here: `/graphql` refuses them before the query is read ([server](server.md#callers)).

An installation token is gated per field before it resolves (`installationGate` in [`apps.go`](../internal/github/graphql/apps.go)): a field whose permissions the token lacks (`membersWithRole`, `pendingMembers`, `teams` and `team` need `members`; `pullRequests` `pull_requests`; `labels` `issues` or `pull_requests`) is `FORBIDDEN` "Resource not accessible by integration" with the rest of the data served. What it resolves to is gated by its type too (`typePermissions`), so `node(id:)`, `nodes` and nested fields can't get round the entry field: a team or its connections need `members`, a pull request and its parts `pull_requests`, a label or issue comment `issues` or `pull_requests`. A team the token's own permissions don't show is `NOT_FOUND`. The projection reads as the token, so it reaches only its installation's organisation's repositories, narrowed as it was: another account's private repository, or one outside the narrowing, is `NOT_FOUND`, a mutation on a public one it doesn't reach `FORBIDDEN`, and every list across repositories holds only what it reaches. `node(id:)` of an App (`A_` ID) resolves to its `App` fields. Believed (card 081).

| Read | Rule |
| --- | --- |
| `repository(owner:, name:)`, `node` of a repository, `repositories` | The viewer's effective permission decides: a repository the viewer can't read is `NOT_FOUND` with the message of a missing one. |
| `viewerPermission` | The effective permission, `READ` at least; null for an App's bot. |
| `Organization.viewerIsAMember`, `viewerCanAdminister` | An active member; an active owner. An invitee and an outside collaborator are neither. |
| `Organization.membersCanForkPrivateRepositories`, `requiresTwoFactorAuthentication` | Owners only; `FORBIDDEN` "`<login>` does not have the right permission to view `<field>`." |
| `membersWithRole` | A member sees everyone. Anyone else sees public memberships. An App's bot sees everyone with the `members` permission on its installation. Ordered by user ID. |
| `pendingMembers` | Needs `admin:org`: a user's token without it is refused before the query runs, with `INSUFFICIENT_SCOPES` ([token scopes](server.md#token-scopes)). Past the check (behind a fragment on an interface), a user who isn't an owner gets the list (captured: a connection, not an error; that it is the owner's list is believed). An App's bot that isn't an owner gets `FORBIDDEN` (believed). |
| `Repository.collaborators` | Write access or above; otherwise the field is `null` with `FORBIDDEN` "You do not have permission to view repository collaborators." and the repository is still served. |
| `User.organizations` | A user's active memberships the viewer may see: public ones, their own, and those of an organisation the viewer is a member of. |

`collaborators` lists, with `affiliation: ALL` (the default), the direct collaborators, and for an organisation's repository its owners and the members its base permission lets in, each at their effective permission, ordered by user ID. `DIRECT` lists the direct grants only, `OUTSIDE` the direct grants of non-members (none on a user's repository), `login` matches one login and `query` a part of a login or name. Public read isn't collaboration.

`permissionSources` (card 036, captured on `org-reads`) needs `admin:org`, as does its `permission`: without it the query is refused with `INSUFFICIENT_SCOPES` ([token scopes](server.md#token-scopes)). An organisation owner's sources are the organisation's `ADMIN` then the repository's `ADMIN`; a member's are the base permission from the organisation (when it isn't none), then any direct grant from the repository; an outside collaborator's, and anyone's on a user's repository, the direct grant (the owner of a user's repository: its `ADMIN`, believed). `TRIAGE` and `MAINTAIN` show as `READ` and `WRITE` (believed: the field's enum has only `ADMIN`, `WRITE`, `READ` and `NONE`).

## Connections

[domain.md](domain.md#graphql-connections-observed-not-yet-a-recording) lists what was observed; the code follows it.

- **Arguments** are checked in `connArgs.page`: first and last together, below zero, above 100, neither when a page of nodes is selected, bad cursors. The text is GitHub's, down to which connections name themselves.
- **Cursors** are GitHub's `cursor:v2:` plus MessagePack: `[id]` with no `orderBy`, `[key, id]` with one. They are keyset cursors made and read by `projection.Paginate` for every connection, so a client sees duplicates and gaps as it would on GitHub (`connection_test.go` pages while events are appended).
- **`pageInfo`** follows the observed rule (`hasPreviousPage` with `after`, `hasNextPage` with `before`), computed in `Paginate`.
- **Orders**: `CREATED_AT`, `UPDATED_AT`, `PUSHED_AT` and `NAME`, each ending in the ID tie-break in the same direction, so same-second repositories keep creation order (believed).
- **Errors in the response** are in document order (`compareErrors`), though gqlgen resolves fields concurrently ([graphql-codegen.md](graphql-codegen.md#running-one-field-at-a-time)).

`Repository.forks` lists the repository's own forks the viewer can see, oldest first, with the same filters and `orderBy`; `affiliations`, and `ownerAffiliations` other than the default `[OWNER, COLLABORATOR]`, are not implemented (unobserved on a fork list). `forkCount` counts every fork, as REST's `forks_count` (captured: `forks`).

`Organization.repositories` and `User.repositories` take `privacy` or `visibility` (not both: `ARGUMENT_ERROR`; `INTERNAL` matches nothing, there are no internal repositories), `isFork`, `isArchived`, `hasIssuesEnabled` and `orderBy`.

### A user's repositories

`User.repositories` (also `viewer.repositories` and `repositoryOwner(login:)` for a user) lists the repositories _related to the user_ that the viewer can see, not just the ones they own. Observed 2026-11-29, from about fifteen cases, so believed beyond them:

- `ownerAffiliations` (default `[OWNER, COLLABORATOR]`) is how the listed user relates to a repository: `OWNER` owns it, `COLLABORATOR` has a direct grant on one they don't own, `ORGANIZATION_MEMBER` is an active member of the owning organisation, where the viewer may see that membership. A member's base permission is no grant, so `private-collab` (base read only) is in none of a member's lists by default.
- `affiliations` is how the _viewer_ relates to it, and defaults to "public, or the viewer owns it or holds a direct grant". An organisation's owner, who has no grant on its private repositories, does not see them in a member's list by default, and does with `affiliations: [ORGANIZATION_MEMBER]`. Given explicitly, it also drops public repositories the viewer has no relation to.
- `Organization.repositories` ignores both.

## Mutations

`createRepository` (card 072) is the first, in [`mutation.go`](../internal/github/graphql/mutation.go). A mutation is a command handler as a REST write is ([REST organisation: writes](rest-organisation.md#writes), [event log: writes](event-log.md#writes)): the viewer, its permission against the projection, the input, one event through the one append function (`Resolver.command`, which maps the domain's refusals to GitHub's error types), and the payload read back from the projection. A refusal is an execution error at the mutation's path beside `"data": {"createRepository": null}`, and appends nothing. Scopes are checked before the operation runs, as for any field (`fieldScopes`: `repo` or `public_repo`). gqlgen runs a mutation's root fields in document order, so two writes in one operation append in order.

`createRepository` appends the same `RepoCreated` as REST's creates, refused by the same domain rule: in the viewer's account, or with `ownerId` an organisation's (a node ID that finds no user or organisation is `NOT_FOUND` "Could not resolve to a node with the global id of '…'."). `visibility` is `PUBLIC` or `PRIVATE` (`INTERNAL` is `NOT_IMPLEMENTED`, as are `teamId` and a name GitHub would rewrite; an empty name is `UNPROCESSABLE` "Name is too short (minimum is 1 character)", REST's rule, `orgdomain.CheckNewRepoName`, believed); `description`, `homepageUrl`, `hasIssuesEnabled`, `hasWikiEnabled` and `template` are recorded. The input has no `autoInit`, so the repository starts empty. gqlgen fills the schema's defaults (`hasIssuesEnabled: true`, `hasWikiEnabled: false`), so, as for REST, the event records what differs from REST's defaults, and a GraphQL create has no wiki unless asked. An App's bot is answered "not implemented" (card 081: who a repository made by an installation belongs to isn't modelled); a user the organisation's settings don't allow `FORBIDDEN` "`login` does not have the correct permissions to execute `CreateRepository`"; a name taken `UNPROCESSABLE` "Name already exists on this account". It needs `public_repo` or `repo`, and `repo` alone for a visibility other than `PUBLIC`, as REST's create (`argScopes`, believed), answered `INSUFFICIENT_SCOPES` naming `repo`. A member who isn't an owner is the new repository's admin, through a direct grant (as REST's).

Captured: nothing yet (the scenarios created through REST). Every answer but the payload's shape is believed until [`org-writes.sh`](../scripts/capture/org-writes.sh)'s GraphQL block runs against the test org. `TestRepoWritesReadBackAcrossAPIs` (agreement) checks that a repository made through either API reads back the same through the other.

The settings mutations (card 073), in [`mutation_settings.go`](../internal/github/graphql/mutation_settings.go), append the events REST's PATCH writes do: `updateRepository` (`description`, `homepageUrl`, `hasIssuesEnabled`, `hasWikiEnabled`, `hasProjectsEnabled`, `hasDiscussionsEnabled`, `hasPullRequestsEnabled`, `template`, `pullRequestCreationPolicy`; a rename, `hasSponsorshipsEnabled` and `issueCreationPolicy` are `NOT_IMPLEMENTED`) and `updateRepositoryWebCommitSignoffSetting` a `RepoSettingsChanged`, `archiveRepository` and `unarchiveRepository` `RepoArchived` and `RepoUnarchived`, and `updateOrganizationWebCommitSignoffSetting` and `updateOrganizationAllowPrivateRepositoryForkingSetting` an `OrgSettingChanged`. Believed until `org-writes.sh`'s GraphQL block runs: a node ID that finds nothing the viewer can see is `NOT_FOUND` as `node(id:)` words it; a repository below admin, or an organisation the viewer doesn't own, `FORBIDDEN` "`login` does not have the correct permissions to execute `UpdateRepository`"; a change to an archived repository `FORBIDDEN` with REST's message; archiving an archived repository, unarchiving one that isn't, and an update that sets nothing append nothing and answer the repository as it is. The repository mutations need `repo` or `public_repo` and the organisation ones `admin:org` (`fieldScopes`, believed). As an App (card 081), the repository mutations need the installation's `administration` write and are allowed with it; the organisation ones are "not implemented" for a bot. The payloads' `message` isn't served. `TestRepoSettingsWritesReadBackAcrossAPIs` and `TestOrgSettingsWritesReadBackAcrossAPIs` (agreement) send every settings write and compares the repository and organisation entities after each.

### Topics

Card 074, in [`resolver_topics.go`](../internal/github/graphql/resolver_topics.go). `Repository.repositoryTopics` is the repository's topics in the order given, paged by position (believed: as a pull request's labels; the list is at most 20). A `RepositoryTopic` has an `id` (`RT_`, in the repository, like the pull request domain's nodes), `url` and `resourcePath` (`/topics/<name>`, believed) and its `topic`; a `Topic` has an `id` (`TO_`) and a `name`, and `relatedTopics`, `repositories` and `stargazers` aren't served. Both resolve through `node(id:)`, a `RepositoryTopic` only for a viewer who can see its repository. `Query.topic(name:)` is GitHub's topic by name, lowercased, to any viewer, or null for a name no repository was ever given (believed). The twin's topics are only its world's, so GitHub's `topic(name: "github")`, a topic of repositories outside the lab, is declared in the replay (`causeOutsideTopics`, nothing to fix). `viewerCanUpdateTopics` is maintain on a repository that isn't archived, for a viewer past the write gate.

`updateTopics` appends the same `RepoTopicsReplaced` as REST's PUT (the repository through `writableRepo`, the mutation-side lookup `adminRepo` uses, at maintain). Believed until `org-writes.sh`'s GraphQL block runs: names that aren't topics append nothing and come back in `invalidTopicNames`, with the repository as it is and no error; more than 20 is `UNPROCESSABLE` "A repository cannot have more than 20 topics."; below maintain `FORBIDDEN` "`login` does not have the correct permissions to execute `UpdateTopics`"; an archived repository `FORBIDDEN` with REST's message; a `repositoryId` the viewer can't see `NOT_FOUND`. It needs `repo` or `public_repo` (`fieldScopes`). `TestTopicsWritesReadBackAcrossAPIs` (agreement) sends both writes and compares the repository after each.

### Membership

`removeOutsideCollaborator` (card 076), in [`mutation_membership.go`](../internal/github/graphql/mutation_membership.go), appends the `OutsideCollaboratorRemoved` REST's `DELETE /orgs/{org}/outside_collaborators/{username}` does and answers `removedUser`. Believed until `org-writes.sh`'s GraphQL block runs: an organisation or user ID that finds nothing is `NOT_FOUND` as `node(id:)` words it; a viewer who isn't an owner `FORBIDDEN` "`login` does not have the correct permissions to execute `RemoveOutsideCollaborator`"; an active member `UNPROCESSABLE` with REST's message; a user with nothing to remove the payload with nothing appended. It needs `admin:org` or `write:org` (`fieldScopes`); an App's bot is "not implemented". GraphQL has no other membership mutation in the schema. `TestMembershipWritesReadBackAcrossAPIs` (agreement) sends it and REST's ten membership writes and compares the membership entities after each.

### Stars, watching and follows

Card 079, in [`mutation_social.go`](../internal/github/graphql/mutation_social.go): `addStar` and `removeStar` (`RepoStarred`, `RepoUnstarred`), `updateSubscription` (`RepoSubscriptionSet`: `SUBSCRIBED`, `IGNORED`, `UNSUBSCRIBED`), `followUser` and `unfollowUser`, `followOrganization` and `unfollowOrganization` (`UserFollowed`, `UserUnfollowed`, an organisation the target), each answering the repository, user or organisation read back. Believed until `org-writes.sh`'s "stars, subscription and follows" block runs: a write that changes nothing (a second star, an unstar of nothing, the state a subscription has, a follow twice, an unfollow of whom one doesn't follow or of oneself) is the payload with nothing appended, as REST's 204; a node ID the viewer can't see, or of the wrong kind, `NOT_FOUND` as `node(id:)` words it; a topic's star (`TO_`) and a pull request's, a commit's or a team's subscription `NOT_IMPLEMENTED` (the twin stars and subscribes to repositories only; a gist's ID is `NOT_FOUND`, gists being out); following oneself `UNPROCESSABLE` "You can't follow yourself."; a block's refusal `FORBIDDEN` "You can't perform that action at this time.". Scopes as REST's (`fieldScopes`): `repo` or `public_repo` for stars, `notifications` or `repo` for a subscription, `user:follow` (or `user`) for follows. An App's installation token is refused all seven (`mutationWrites`: a user's own).

### Status

`changeUserStatus` (card 080), in [`mutation_profile.go`](../internal/github/graphql/mutation_profile.go), appends a `UserStatusChanged` for the viewer and answers the status as the viewer now sees it (null once cleared). An input with no emoji, message or limited availability clears it, and its `organizationId` and `expiresAt` go with it. `expiresAt` that isn't RFC 3339 is `UNPROCESSABLE`; a message over 80 characters `UNPROCESSABLE` "Message is too long (maximum is 80 characters)."; an organisation the viewer isn't an active member of `UNPROCESSABLE` "You can only limit your status to an organization you belong to.". It needs `user`; an App's bot is refused. Reads ([`resolver_status.go`](../internal/github/graphql/resolver_status.go)): `User.status` is the status while the read clock hasn't passed `expiresAt`; one limited to an organisation is seen by the user and by those who see the organisation's concealed members. `Organization.memberStatuses` lists the statuses of the members the viewer sees (all to those who see concealed members, else the public ones), limited to none or to this organisation, by `updatedAt` (newest first unless `ASC`). `UserStatus` has a node ID (`US_`, believed), `createdAt`, `updatedAt`, `emoji`, `message`, `indicatesLimitedAvailability`, `expiresAt`, `organization` and `user`; `emojiHTML` isn't served (GitHub's rendering isn't known). All believed; REST has no status, so the agreement suite declares both reads GraphQL-only and `TestChangeUserStatus` (graphql) tests them.

## Not implemented

An argument value the twin can't honour is `NOT_IMPLEMENTED` naming it (`not implemented: Organization.repositories(isLocked)`), never ignored. A field outside `fields.txt` is the gate's error ([graphql-codegen.md](graphql-codegen.md)).

## What is observed, what is believed

Observed 2026-11-29 and not yet a recording: node ID formats and prefix behaviour; the pagination errors, `pageInfo` rule and cursor format; `NOT_FOUND`, `FORBIDDEN` and `EXCESSIVE_PAGINATION` texts; `membersWithRole` for an owner, a member and a non-member; `collaborators` and `viewerPermission` for an owner, a member with push, a member with base read and a non-member; the user-repository affiliations; `repositoryOwner` of an unknown login.

Believed (and labelled `believed:` in the code): the order of the argument checks, the position and cursor key of a never-pushed repository in the `PUSHED_AT` order (null sorts first, key empty), `NAME` order for non-ASCII names (SQLite folds ASCII only; GitHub names are ASCII), everything about an App's bot (its `viewer`, its `members` permission), `pendingMembers` for non-owners, public-only `membersWithRole` for a non-member when some memberships are public, the owner and base-permission rows of `collaborators` beyond the owner, the `ORGANIZATION_MEMBER` rule, every other connection's argument-error wording, and the order the argument checks run in.

Error columns: the twin reports a field's column on its own line. GitHub mostly does too (every one-line query, and `permissionSources` on line 3 of `org-reads` 052 to 054), but in `org-users` 1219, 1224 and their repeats it reported `pendingMembers` on line 5 at column 420 and `collaborators` on line 3 at 301 (296 when the repository's name is 5 characters shorter): the field's 1-based offset from the start of the query. The same response gives `requiresTwoFactorAuthentication` on line 2 its true column 3, so no rule found fits every capture, and those six steps are declared. The capture that would settle it: one query with a scope-gated field on each of lines 2 to 5, the same field twice on one line, and a `FORBIDDEN` field on line 3 with and without another error before it, each with two and with eight spaces of indent.

Deferred: legacy node IDs ([backlog](../tasks/backlog/graphql-legacy-node-ids.md)), token scopes beyond the persona tokens ([backlog](../tasks/backlog/token-scopes.md)).
