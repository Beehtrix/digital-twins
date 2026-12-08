# 093: Issue lists, in a repository and across repositories

Depends on: 091, 092

Needs test org: for the lists as the read-only member, the outside collaborator and an App's installation (what a narrowed token lists across repositories). The rest is recorded in both versions.

Shared files: `internal/github/rest/service_issue.go` (the list), a new `service_issue_lists.go`, `internal/projection/prproj` (a new `read_issue_lists.go`), a new `graphql/resolver_issue_lists.go`, `operations.txt`, `graphql/fields.txt`, `accepted_scopes.txt`, `accepted_permissions.txt`, `typePermissions`, a new `declarations_093_lists.go`, the agreement suite's coverage lists. Card 094 runs beside this one and touches comments, not lists.

## Goal

Every issue list GitHub offers for milestone 2 answers as recorded: a repository's issues (plain and pull requests together, over REST) with every filter, sort and page, the viewer's and an organisation's issues across repositories, and GraphQL's `Repository.issues`, `User.issues`, `Label.issues`, `Milestone.issues` and `IssueType.issues`.

## Context

- Recorded: `issues-rest`'s "list: states, sorts, filters", "list: paging with the Link header" (all five rels), "list: across repositories" (`GET /issues`, `/user/issues`, `/orgs/{org}/issues`, each `filter`), and `issues-graphql`'s "Repository.issues and what hangs off it, as each viewer" (`states`, `orderBy`, `filterBy`, `labels`, `first` 100 and 101, `last`, `after`, a bad cursor, `viewer.issues`). Also the milestone 0 `issues` scenario (step 027's `mentioned` is not implemented), and `new-repos`' and `graphql-shape`'s `Repository.issues`.
- What the list does now: [REST pull requests: issues](../../docs/rest-pull-requests.md#issues) (parameters, the cursor `Link`, `sort=comments`). Folded in here from the backlog (card 088 deleted it): `issue-sort-comments`, card 035's finding that the issue list's `sort=comments` orders pull requests by `totalCommentsCount` while pulls `sort=popularity` and GraphQL `orderBy: COMMENTS` count issue comments only (`pr-orders`). Whether `sort=comments` counts issue comments only or `totalCommentsCount`: settle it from `issues-rest`, which sorts plain issues and pull requests together. And the "REST issues include pull requests" item of [more-consistency-toggles](../backlog/more-consistency-toggles.md) (card 088 pointed it here): AGENTS.md lists it among the consistency toggles, and every recording shows GitHub including them. Decide what the toggle's two settings are (the twin includes them today), document it in [consistency](../../docs/consistency.md), and remove the item.
- Ties in `sort=comments` follow no rule on GitHub (declared, nothing to fix, in `issues`).

## In scope

- `issues/list-for-repo` with plain issues: `mentioned` (a login in the body or a comment, believed; check the recording), `type` (card 090's types by name, `none`, `*`), `milestone`, `labels`, `creator`, `assignee`, `state`, `sort`, `direction`, `since`, `per_page`, the cursor `Link` and `page`.
- `issues/list` (`GET /issues`), `issues/list-for-authenticated-user` (`GET /user/issues`), `issues/list-for-org`: `filter` (`assigned` default, `created`, `mentioned`, `subscribed`, `repos`, `all`), the other parameters, the repository object each item carries, `pulls`, which repositories each viewer's token reaches (`orgproj.AccessKey`), and their `Link` headers.
- GraphQL: `Repository.issues`, `User.issues`, `Label.issues`, `Milestone.issues`, `IssueType.issues`, with `IssueConnection` and `IssueEdge`, `states`, `labels`, `orderBy` (`CREATED_AT`, `UPDATED_AT`, `COMMENTS`), `filterBy` (`assignee`, `createdBy`, `labels`, `mentioned`, `milestone`, `milestoneNumber`, `since`, `states`, `type`, `viewerSubscribed`), keyset cursors as the recordings show, and `EXCESSIVE_PAGINATION` at 101.
- Agreement: a repository's issues listed by both APIs in each order, plain issues and pull requests (REST) against issues only (GraphQL), as a declared difference in [API agreement](../../docs/api-agreement.md).

## Out of scope

- Search (card 098). Subscriptions as a cause: `filter=subscribed` and `viewerSubscribed` answer from what card 101 models (authors, commenters and assignees are subscribed, believed); until then, say what they use.

## Done when

- [ ] The four REST lists and the five GraphQL connections are implemented; their recorded steps replay and match, or each remaining divergence is declared with its cause.
- [ ] `sort=comments`' count is settled and documented, and the two backlog items are folded in.
- [ ] No new unexplained divergence, and `mise run verify` passes.
