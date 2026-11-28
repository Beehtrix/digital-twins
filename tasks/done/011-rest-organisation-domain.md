# 011: REST organisation domain

Depends on: 008, 009

## Goal

Serve the same organisation domain over REST from the same projection, with GitHub's pagination, representations and viewer-dependent answers.

## Context

See [domain.md](../../docs/domain.md) for the REST side of each entity, how it differs from GraphQL, and the visibility matrix. Consumers may move between GraphQL and REST, so this is as important as card 010.

## In scope

- The REST endpoints for the entities in domain.md, such as:
  - `GET /user`, `/users/{user}`, `/orgs/{org}`
  - `/orgs/{org}/repos`, `/users/{user}/repos`, `/repos/{owner}/{repo}`
  - `/orgs/{org}/members`, `/orgs/{org}/public_members`, `/orgs/{org}/memberships/{user}`, `/user/memberships/orgs/{org}`
  - `/repos/{owner}/{repo}/collaborators` and `.../collaborators/{user}/permission`
  - `/installation/repositories`
- Viewer-dependent responses: the `permissions` object, private repos and memberships hidden from those who can't see them, and 404 rather than 403 where GitHub does that.
- `per_page` (max 100) and `page`, `Link` headers, and `sort`/`direction`/`type` where GitHub supports them.
- Database IDs, node IDs and URLs consistent with GraphQL.
- Tests against the base world from several viewers.

## Out of scope

- Rate limit headers (backlog), conditional requests and ETags unless trivial.
- The pull request domain (card 019).

## Done when

- [ ] Every REST endpoint listed in domain.md responds, or the Outcome lists what's deferred.
- [ ] Each row of the visibility matrix that REST covers has a test.
- [ ] `mise run check` passes.

## Outcome

Built, all described in [docs/rest-organisation.md](../../docs/rest-organisation.md) (linked from AGENTS.md and the README):

- **All 20 operations in `operations.txt` respond**: `GET /user`, `/users/{user}`, `/orgs/{org}`, `/orgs/{org}/repos`, `/users/{user}/repos`, `/user/repos`, `/repos/{owner}/{repo}`, `/orgs/{org}/members` and `public_members` (and the two checks), `/orgs/{org}/memberships/{user}`, `/user/orgs`, `/user/memberships/orgs[/{org}]`, `/orgs/{org}/invitations`, `/orgs/{org}/outside_collaborators`, the collaborators list and the permission level, and `/installation/repositories`. Nothing in domain.md's REST list is deferred, though some parameters answer 501 (below).
- **Reader additions** for card 012 to share (`orgproj/read_rest.go`): `Membership`, `OwnMembership`, `UserMemberships`, `CheckMember`, `IsPublicMember`, `PublicMembers`, `MembersWithRole`, `Invitations`, `OutsideCollaborators`, `CollaboratorPermission`, `ViewerRepos`, `InstallationRepos`, `VisibleRepos`, `ViewerKind`, `PublicRepoCount`, `ForkCount`; `Org.Member` (plan, private counts, `members_can_*`), `RepoFilter.Related` and `Installed`, `CollaboratorQuery.MinPermission`; the memberships table keeps an invitation's ID, time and inviter. Visibility is decided there; REST only turns it into statuses.
- **Representations without filler.** `fields.txt` lists, per schema, the fields served. The generator cuts each schema to them (and `required`, `default` and `format: uri` with them), so an unmodelled field is not in the generated type. A body is built as an ordered object and decoded into the generated type, and encoding it back must give the same JSON, so a dropped field, an ogen default or a re-escaped URL is a loud 500. Each served field is modelled, derived from identity, or a documented constant in one place (`constants.go`) with `TestConstantsNameTheirLimit`. Not served: the merge options, `size`, `license`, the organisation's other settings and more (list in the doc and in a new backlog card).
- **2026-03-10**: the generator makes fields a later version removes optional; `has_downloads` is sent for 2022-11-28 only; `TestFieldsFollowTheVersion` checks every served field against both pinned schemas. Both versions otherwise render the same projection.
- **Errors**: one path (`exchange.fail`, sentinel `ErrProblem`) gives GitHub's status, message and per-operation `documentation_url`, because GitHub's statuses aren't all in the description. A parameter the twin can't honour is 501 naming it (`filter=2fa_disabled` for an owner, `type=member` for a user, `permission=moderate`, `since`, `before`).
- **Tests**: every REST row of the visibility matrix as owner, member, member with base read, pending invitee, outside collaborator, non-member, anonymous and the App's bot (`org_matrix_test.go`); the list parameters (`list_test.go`); `Link` and pagination, each case from an observation (`page_test.go`); each representation's keys per viewer, the versions, the constants and the URLs (`shape_test.go`); the new Reader reads (`read_rest_test.go`).

Observed on real GitHub on 2026-11-29 (persona accounts and anonymous, read-only, recorded in docs/domain.md as "observed, not yet a recording"), and what changed because of it:

- **`GET /orgs/{org}` has three tiers**: a plain member gets the plan, the private counts and the `members_can_*` flags (domain.md said owner only), with `default_repository_permission` and `two_factor_requirement_enabled` null; a non-member and an anonymous caller get 29 profile keys. An organisation with no name has no `name` key.
- **`permissions`** is cumulative (`write` is `push`, `triage` and `pull`), and an anonymous caller gets no `permissions` key at all (the cell said "?").
- **`Link`**: rels in the order prev, next, last, first, and only those that apply; a page beyond the end has `prev` at the last page; the URL names the organisation, repository or user by ID (`/organizations/{id}/...`, `/repositories/{id}/...`, `/user/{id}/repos`); the query keeps its order. `per_page` falls back to 30 for anything but a whole number from 1, `page` to 1, and a page over 64 bits is a 422.
- **Order**: no `sort` on an organisation's repositories is ID ascending (and `direction` works), any `sort` is descending except `full_name`; `/user/repos` and `/users/{user}/repos` default to `full_name`.
- **Collaborators** need push: a 403 on a public repository, **a 404 on a private one for a member with base read** (the matrix guessed 403); the permission endpoint answers for any account that exists (`none` with an empty `role_name`, and an organisation's login is always none).
- **`members/{user}`**: a non-member, a pending invitee and an anonymous caller get a 302 (the matrix had 404 as a possibility), with two different 404 messages for an existing and a missing user; `memberships/{user}` is a 403 for a non-member, `invitations` and `outside_collaborators` a 403 for members too.
- **`/user/repos`** has its own `affiliation`, `visibility` and `type` rules, including a 422 when `type` is mixed with the others, `type=member` meaning direct grants, and case-sensitive values.
- **404s carry the operation's `documentation_url`**, except `GET /users/{user}`; hidden and missing repositories have byte-identical bodies. A pending invitee's `/user/memberships/orgs` entry is `pending` while `/user/orgs` is empty.
- An invitation's node ID is `OI_` plus base64 of `[0, orgID, invitationID]` (added to `internal/ids`), and its `created_at` has milliseconds and an offset, which the twin doesn't reproduce.

Decisions (docs/rest-organisation.md):

- **API URLs are rooted at the origin the request reached**, not `api.github.com`: octokit follows `rel="next"` verbatim, so a Link to GitHub would leave the twin. Web, avatar and git URLs stay GitHub's, as GraphQL's are.
- Bodies are ordered objects decoded into generated types, not hand-filled structs; errors bypass ogen's typed error responses.
- The repository `*_url` templates are served (derived and observed); domain.md said not implemented, and is corrected.
- The `permissions`, `Related` and installation rules are the effective-permission rule over `repo_permissions`; because a public repository gives every user a row there, "related" and "installed" are separate filters, not "has a row" (a bug caught by a test, noted in projection.md).

Believed, not observed (labelled in the code and the doc): the App's bot on every route, the `/installation/repositories` body, a read-only member's 404 below push on a private repository (public 403 and private 404 are each one data point), `type=member` for a user, `source` of a fork, `total_private_repos` counting unreadable repositories, and ordering with more than one row.

Deferred, in `tasks/backlog/` (`rest-organisation-extras`, `record-rest-organisation`): the organisation and repository fields above, bot users, `type=member` for users, `since` and `before`, 2FA filters, invitation timestamp format, an `-api-url` flag, and recording what was observed. Rate-limit headers, ETags and conditional requests stay out, as the card says; no `X-RateLimit-*`, `X-OAuth-Scopes` or `ETag` header is sent.

For later cards:

- **012 (agreement)**: REST and GraphQL read the same Reader. Known legitimate differences: REST's `collaborators` is a 404 below push on a private repository where GraphQL is `FORBIDDEN`; REST shows `membersCanFork...` to members where GraphQL refuses; `User.email` is `""` over GraphQL and null over REST; REST `GET /user/repos` affiliations differ from GraphQL's `ownerAffiliations`. `fixture_test.go` is the pattern for asking as a viewer.
- **019 (REST PRs)**: add the operations and the schemas they return to `operations.txt` and `fields.txt`, build bodies with `obj`, fail with `exchange.fail`. The repository constants (`open_issues`, counts) must start counting: `TestConstantsNameTheirLimit` will fail when the pull request domain's event types are added to `domains.All`, which is its job. A malformed integer path parameter (card 004's note) still needs mapping.
- No card needs correcting.
