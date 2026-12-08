# 090: Issue types

Depends on: none

Needs test org: to record GraphQL `createIssueType`'s permitted case (admin's token lacked the scope in card 050's part 1; it needs `write:org`, or `admin:org` if that is what GitHub asks), and every operation as an App's installation.

Shared files: `internal/eventlog/orgdomain` (a new `events_issue_type.go`), `internal/projection/orgproj` (a new `schema_issue_type.go`), `operations.txt`, `graphql/fields.txt`, `accepted_scopes.txt`, `accepted_permissions.txt`, `botWrites`, `mutationWrites`, `fieldScopes`, `WriteEffects`. Card 089 runs beside this one and touches `prdomain` and `prproj`, not these.

## Goal

An organisation's issue types can be listed, created, updated and deleted over REST and GraphQL, and read from the repository and the viewer, so issues can be given a type once cards 091 and 092 are in.

## Context

- Issue types belong to the organisation, not to issues: on the Free plan an organisation has GitHub's defaults (`Task`, `Bug`, `Feature`) and its owners manage them. A user account has none: `GET /user/issue-types` answers 403 "Must have admin rights to Repository." (card 050, captured), which is why its create, update and delete are `out` ([milestone scopes](../../docs/milestones-scope.md#milestone-2-issues)).
- Recorded: `issues-rest`'s "issue types" section (create, update, assign to an issue, delete; both versions) and `issues-graphql`'s "issue types" (`createIssueType` refused for want of a scope, `updateIssueType`, `deleteIssueType`, `Organization.issueTypes`, `Repository.issueTypes`). The values are under `causeM2` in `declarations_050_milestone2.go`.
- The write pattern: [event log: the pieces every write uses](../../docs/event-log.md#the-pieces-every-write-uses), and [server: Apps](../../docs/server.md#apps) for `botWrites` and `mutationWrites`. An organisation-level write as an App is `organization_administration` or `issue_types` (believed from the description's permissions; check `x-github` in `specs/github`).

## In scope

- Events `issue_type_created`, `issue_type_updated`, `issue_type_deleted` (owner of the organisation; name unique per organisation, case-insensitive, believed), and the organisation's default types made by a system when it is created (as `prproj`'s `default_labels` makes a repository's labels; dates and IDs as the captures show).
- REST: `orgs/list-issue-types`, `orgs/create-issue-type`, `orgs/update-issue-type` (PUT, the whole type), `orgs/delete-issue-type`, `repos/list-issue-types` (the owner's types the viewer may see, enabled only, believed), `users/list-issue-types-for-authenticated-user` (the recorded 403). Bodies, 422s and 404s as recorded, in both versions.
- GraphQL: `IssueType` (`id`, `name`, `description`, `color`, `isEnabled`; `issues` is card 093's), `IssueTypeConnection` and `IssueTypeEdge`, `Organization.issueTypes`, `Repository.issueTypes`, `Repository.issueType`, `User.issueTypes` as GitHub answers it for a user, and the mutations `createIssueType`, `updateIssueType`, `deleteIssueType` with their payloads.
- Deleting a type in use clears it from its issues (believed): record the rule in the doc so card 091 implements the issue side.
- `WriteEffects` lines; the lab drops the acts the replay now sends. Agreement: `writes_issue_type_test.go`, and the type as an entity compared between REST and GraphQL.
- Docs: a section in `docs/domain-issues.md` (card 089 makes the file; if 089 isn't merged yet, add the section in [domain](../../docs/domain.md#organisation-domain) and move it after) and the REST and GraphQL organisation docs.

## Out of scope

- Giving an issue a type (cards 091 and 092: `type` on create and update, `updateIssueIssueType`) and the timeline's type events (card 100). Issue fields and `IssueType.pinnedFields` (later).

## Done when

- [ ] The six REST operations, the three mutations and the `IssueType` fields are implemented; their recorded steps replay and match, or each remaining divergence is declared with its cause.
- [ ] `TestWriteEffects` covers the new lines, and the agreement suite reads each write back through the other API.
- [ ] No new unexplained divergence, and `mise run verify` passes.
