# 010: GraphQL organisation domain

Depends on: 008, 009

## Goal

Serve the organisation domain over GraphQL from the projection: the core fields from domain.md and their connections, with GitHub's pagination, ordering and caps, and answers that depend on the viewer.

## Context

See "API layer" in [AGENTS.md](../../AGENTS.md) and [domain.md](../../docs/domain.md), including its visibility matrix. Fields outside the core stay "not implemented".

## In scope

- `viewer`, `organization`, `user`, `repositoryOwner`, `repository`, and `node`/`nodes` by ID.
- Connections: an org's and a user's `repositories` (with `orderBy`, `privacy` and so on), `membersWithRole`, a repository's `collaborators` (with `affiliation`), and the viewer-dependent fields (`viewerPermission`, `viewerCanAdminister` and the like) that domain.md marks as core.
- Visibility: what each viewer can see, per domain.md, including GitHub's `NOT_FOUND` error for repos the viewer can't see.
- Keyset cursors (sort key + ID), `first`/`last`/`after`/`before`, `pageInfo`, `totalCount`, and the 100-node cap with GitHub's error when exceeded.
- Same-second ties ordered by ID.
- Tests against the base world from several viewers, including paging through a connection while events are appended between pages.

## Out of scope

- Rate limit and query cost headers and fields (backlog).
- The pull request domain (card 018).

## Done when

- [ ] Every core field and connection in domain.md resolves, or the Outcome lists what's deferred.
- [ ] Each row of the visibility matrix that GraphQL covers has a test.
- [ ] `mise run check` passes.

## Outcome

Built, all described in [docs/graphql-organisation.md](../../docs/graphql-organisation.md) (linked from AGENTS.md and the README):

- **The organisation domain over GraphQL**: `viewer`, `organization`, `user`, `repositoryOwner`, `repository`, `node` and `nodes`, with the core fields of `Organization`, `User`, `Bot` and `Repository` and the connections `Organization.repositories`, `membersWithRole`, `pendingMembers`, `User.repositories`, `User.organizations` and `Repository.collaborators` (`fields.txt` lists exactly those; everything else stays "not implemented", including arguments the twin can't honour, by name). Resolvers are in `internal/github/graphql/resolver.go` and decide nothing about visibility: they call `orgproj.Reader`, which REST (011) uses too. 17 fields are `resolver: true` in `gqlgen.yml`.
- **Reader additions** (`internal/projection/orgproj`): `RepoByID`, `OwnerRepos` (with `RepoFilter`: visibility, fork, archived, issues), `UserRepos` (affiliations), `User`, `Owner`, `AccountByID`, `Org`/`OrgByID` (viewer's membership, owner-only settings), `Members`, `PendingMembers`, `Collaborators`, `UserOrgs`, and `ErrForbidden`. Every listing returns `projection.Paged` with `Total`.
- **One pagination engine**, `projection.Paginate`, behind every listing, and cursors in GitHub's own format (`internal/msgpack`, shared with node IDs).
- **Tests**: each GraphQL row of the visibility matrix (`org_matrix_test.go`) as owner, members, outside collaborator, non-member, invitee, user-owner and App bot, including an App with a narrower installation; connection rules (`connection_test.go`); `node`/`nodes`; paging while events are appended between pages (a repository created, one updated before and after it was read, a member joining, a viewer losing access); Reader tests; an engine test; `-race` runs of the concurrent server test now with real resolvers.

Observed on real GitHub on 2026-11-29 (persona accounts, read-only, recorded in docs/domain.md as "observed, not yet a recording") and what changed because of it:

- **Cursors** are `cursor:v2:` plus MessagePack `[key, id]`, or `[id]` by default. The twin's were opaque `sort:id:key` strings bound to their sort (card 007); they are now GitHub's, and a cursor of the wrong shape is refused where one of another ordering is read as a position, as GitHub does.
- **`pageInfo`** is not "`hasNext` forward only": `hasPreviousPage` is true with `after` (and no `before`), `hasNextPage` with `before` (and no `after`). `Paginate` follows it.
- **Argument errors** have types and wording (`EXCESSIVE_PAGINATION`, `INVALID_PAGINATION`, `MISSING_PAGINATION_BOUNDARIES`, `INVALID_CURSOR_ARGUMENTS`, `ARGUMENT_ERROR`, `ARGUMENT_LIMIT` with no `data` key), some connections name themselves and some don't; first and last together has no `type`; `first: 0` is valid; `totalCount` alone needs no page size.
- **Visibility**: a member sees concealed members; `collaborators` is `null` + `FORBIDDEN` below write (even on a public repository); `membersCanForkPrivateRepositories` is `FORBIDDEN` for non-owners and nulls the organisation; `repositoryOwner` of an unknown login is `null` with no error; a hidden repository's `NOT_FOUND` has a missing one's text; `node` ID prefixes are hints (`U_` finds an organisation), with three different messages.
- **`User.repositories`** is the repositories _related_ to the user (owned or direct grants, across owners) filtered by two affiliations; `Organization.repositories` ignores affiliations. This was the least obvious find, and `UserRepoRelation` encodes the rule from about fifteen cases.
- **Token scopes** are enforced per field (`INSUFFICIENT_SCOPES`): not modelled (backlog).
- domain.md's matrix cells and open questions 5, 9, 11, 13, 14, 23, 24 and 35 are updated; the "outside collaborator sees public only" cell for `Organization.repositories` was wrong for one with a grant, and the twin follows the effective-permission rule.

Decisions (docs/projection.md, docs/graphql-codegen.md, docs/graphql-organisation.md):

- GitHub's cursor format replaces card 007's; the ordering is checked by shape, not named.
- gqlgen runs resolvers in goroutines, which the twin can't survive (every read runs `Log.Release`): the gate now holds a mutex per field and the response sorts its errors into document order.
- The three schema directives are no-ops (`@docsCategory` and friends made any query with an `orderBy` fail: **a latent bug in card 003's server**, found here).
- An App's bot gets `FORBIDDEN` from `viewer` and null `viewerPermission` (believed); `pendingMembers` is owners-only (believed).
- `Query.relay` is the one field gqlgen resolves without the gate; harmless (it returns the same `Query`, whose children are gated), and documented.

Believed, not observed: everything about an App's bot, `pendingMembers` for non-owners, the `ORGANIZATION_MEMBER` affiliation rule beyond the cases tried, public-only `membersWithRole` once some membership is public, and the wording of the argument errors on connections other than the five tried.

Deferred, each in the backlog: legacy node IDs and their deprecation warning (`graphql-legacy-node-ids`), token scopes (`token-scopes`), `permissionSources` (`graphql-permission-sources`). Also not done: `hasTwoFactorEnabled`, `Organization.repository(name:)`, `orderBy` on `organizations`, the `STARGAZERS` order, `isLocked`, rate-limit fields (out of scope, as the card says).

For later cards:

- **011 (REST)**: use `orgproj.Reader` as GraphQL does. REST's `page`/`per_page` and `Link` header need a mapping onto keyset cursors; `Paged.Total` gives the count, `PageArgs` the window. `Collaborators`, `Members` and `OwnerRepos` already take what REST's `affiliation`, `role` and `type` need except the REST-only filters.
- **012 (agreement)**: REST and GraphQL read the same Reader; the matrix tests in `org_matrix_test.go` are the expectations to mirror.
- **018 (GraphQL PRs)**: `fixture_test.go` (base world behind the real handler, asked as any viewer) is the pattern; the Resolver pattern is `resolver.go`.
- No card needs correcting. Card 007's Outcome rule on `HasNext`/`HasPrevious` and its cursor description are superseded, as docs/projection.md says.
