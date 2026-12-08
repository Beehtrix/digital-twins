# 096: Assignees and reactions

Depends on: 091, 092

Needs test org: for the writes as an App's installation (a bot as an assignee and as a reactor). The rest is recorded in both versions.

Shared files: new `internal/github/rest/service_assignee.go` and `service_reaction_write.go`, `internal/eventlog/prdomain` (the reaction and assignee checks), new `graphql/mutation_reaction.go`, `mutation_assignee.go` and `resolver_reaction.go`, `operations.txt`, `graphql/fields.txt`, `accepted_scopes.txt`, `accepted_permissions.txt`, `botWrites`, `mutationWrites`, `fieldScopes`, `WriteEffects`, a new `declarations_096_people.go`. Card 095 runs beside this one and touches labels and milestones.

## Goal

Issues and pull requests can be assigned and unassigned, who can be assigned can be checked, and reactions can be added and removed on issues and issue comments over REST and on any reactable through GraphQL, with the reaction reads GraphQL lists.

## Context

- Recorded: `issues-rest`'s "assignees" (add, remove, the assignable checks) and "reactions" (create, duplicate, invalid, delete, list, on issues and comments); `issues-graphql`'s "assignees" and "reactions"; on pull requests, `pr-bumps`' `add-assignees`, `remove-assignees`, `reactions/create-for-issue`, `create-for-issue-comment`, `delete-for-issue`, `delete-for-issue-comment` and `addReaction`.
- The causes exist: `issue_assigned`, `issue_unassigned` (card 089), `reaction_added`, `reaction_removed` ([reactions](../../docs/domain-pull-requests.md#reactions): one per actor, subject and content; 200 for an existing one, 201 for a new one, believed until the recording says).
- Card 082 served `Repository.assignableUsers` and `suggestedActors` (users with write, and the organisation's members who can read; [GraphQL organisation](../../docs/graphql-organisation.md#the-remaining-repository-fields)); it notes `prdomain`'s `checkPerson` lets anyone who can read be assigned, which is looser. Settle it from the recorded checks and use one rule for both.

## In scope

- REST, both versions: `issues/list-assignees`, `issues/check-user-can-be-assigned`, `issues/check-user-can-be-assigned-to-issue`, `issues/add-assignees`, `issues/remove-assignees` (at most 10 assignees, believed from the docs), `reactions/create-for-issue`, `reactions/create-for-issue-comment`, `reactions/delete-for-issue`, `reactions/delete-for-issue-comment`.
- GraphQL: `addAssigneesToAssignable`, `removeAssigneesFromAssignable`, `replaceActorsForAssignable`, `addReaction`, `removeReaction` (on issues, issue comments, pull requests and the review side where `prdomain` already has the reaction, so `pr-bumps`' `addReaction` replays), with their payloads; `Issue.assignees`, `Issue.assignedActors`, `Issue.suggestedActors`, `AssigneeConnection`, `AssigneeEdge`; `Issue.reactions`, `Issue.reactionGroups`, `Reaction.reactable`, `ReactionConnection.viewerHasReacted`, `ReactionGroup.subject`, `ReactionGroup.viewerHasReacted`, `ReactorConnection` and `ReactorEdge` beyond `totalCount` (the `reactionGroups` item of [graphql-pull-request-extras](../backlog/graphql-pull-request-extras.md), which card 088 pointed here).
- A reaction bumps nothing (captured); an assignment bumps the issue as recorded.
- `botWrites`, `mutationWrites`, scopes and `WriteEffects` lines; the lab drops the acts the replay now sends.
- Agreement: `writes_people_test.go`, reading each write back through the other API.

## Out of scope

- `reactions/delete-for-pull-request-comment` and review comment reactions over REST (milestone 4). The timeline's assignment events (cards 099, 100).

## Done when

- [ ] The nine REST operations, the five mutations and the fields above are implemented; their recorded steps in `issues-rest`, `issues-graphql` and `pr-bumps` replay and match, or each remaining divergence is declared with its cause.
- [ ] One assignable rule serves the checks, the writes and `assignableUsers`.
- [ ] No new unexplained divergence, and `mise run verify` passes.
