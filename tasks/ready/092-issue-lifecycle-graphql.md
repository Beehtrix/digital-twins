# 092: The issue mutations and the Issue type's core fields

Depends on: 089, 090

Needs test org: to record the permitted cases card 050's part 1 couldn't: `closeIssue` as a duplicate, `unmarkIssueAsDuplicate` and `reopenIssue` of an issue whose author others can see (the script used charlie's, which is shadowed); and the mutations as an App's installation.

Shared files: new `internal/github/graphql/mutation_issue.go` and `resolver_issue.go`, a new `internal/eventlog/prdomain/events_issue_move.go` (delete and transfer), `graphql/fields.txt`, `mutationWrites`, `fieldScopes`, `fieldPermissions` and `typePermissions`, `WriteEffects`, a new `internal/fidelity/declarations_092_issues.go`, the agreement suite's `issue_entities.go`. Card 091 runs beside this one on REST; they share only the union-merged lists and `WriteEffects` (separate lines). gqlgen's generated code conflicts with any other GraphQL card: take either side and run `mise run -f gen`.

## Goal

Issues can be created, updated, closed (with a reason or as a duplicate), reopened, locked, unlocked, deleted, transferred and given a type through GraphQL, and `Repository.issue`, `issueOrPullRequest` and `node(id:)` resolve a plain issue with its core fields, so the agreement suite compares issues between the APIs.

## Context

- Recorded in `issues-graphql` (once: GraphQL has no API version): "createIssue: as each kind of author", "updateIssue and its bump", "closeIssue and reopenIssue", "lockLockable and unlockLockable", "issue types" (`updateIssueIssueType`), "transferIssue and deleteIssue" (transfer to a second throwaway repository), and the reads in "Repository.issues and what hangs off it". `transferIssue` has no REST operation.
- Card 089's events and reads, card 090's types; `docs/domain-issues.md`. Pull request mutations and fields are milestone 4's, but `lockLockable` and `unlockLockable` take any `Lockable` and should work on a pull request too (the same domain events).
- The write pattern: [event log](../../docs/event-log.md#the-pieces-every-write-uses) (`r.writeGate`, `Resolver.command`, `refusals`); GraphQL input defaults stay (the same section).

## In scope

- Mutations: `createIssue` (with `labelIds`, `assigneeIds`, `milestoneId`, `issueTypeId`; `projectIds` and `issueTemplate` not implemented unless recorded), `updateIssue`, `closeIssue` (`stateReason`, `duplicateIssueId`), `reopenIssue`, `lockLockable`, `unlockLockable`, `unmarkIssueAsDuplicate`, `updateIssueIssueType`, `deleteIssue` (admin, believed; the number is never reused), `transferIssue` (to a repository of the same owner the viewer can write to; the issue gets the next number there, keeps its comments, and drops labels and milestones the target lacks, believed; `createLabelsIfMissing`), with their payloads.
- New causes: `issue_deleted` and `issue_transferred` in `prdomain`, and their projection (a transferred issue's old number answers 301 on REST to the new one if the recording shows it; a deleted one 410 or 404 as GitHub does, believed). Document both in `docs/domain-issues.md`.
- `Issue` core fields: `id`, `databaseId`, `fullDatabaseId`, `number`, `title`, `titleHTML`, `body`, `url`, `resourcePath`, `bodyResourcePath`, `bodyUrl`, `state`, `stateReason`, `closed`, `closedAt`, `createdAt`, `updatedAt`, `publishedAt`, `lastEditedAt`, `includesCreatedEdit`, `author`, `authorAssociation`, `editor`, `locked`, `activeLockReason`, `repository`, `milestone`, `labels`, `issueType`, `duplicateOf`, `viewerDidAuthor`, `createdViaEmail` (false: the twin has no email). `Repository.issue`, `Repository.issueOrPullRequest`, and `node`/`nodes` for `I_` IDs.
- `mutationWrites` entries (an App with `issues: write`, believed), scopes in `fieldScopes` (`repo` or `public_repo`), `typePermissions` for `Issue` (`issues: read`).
- Agreement: register `Issue` as an entity (REST `issues/get` from card 089 against GraphQL `Repository.issue`), and `writes_issue_graphql_test.go` reading each mutation back through REST.

## Out of scope

- REST writes (card 091). Comments, labels, assignees, reactions, sub-issues as fields or mutations (cards 094 to 097). `Repository.issues` and other lists (093). `timelineItems` (100). `viewerCan*` and the subscription fields (101).

## Done when

- [ ] The ten mutations and the fields above are in `fields.txt` and resolve; `issues-graphql`'s recorded steps for them replay and match, or each remaining divergence is declared with its cause.
- [ ] The agreement suite compares plain issues between the APIs and reads each mutation back.
- [ ] No new unexplained divergence, and `mise run verify` passes.
