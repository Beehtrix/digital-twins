# 100: The issue timeline over GraphQL

Depends on: 099

Needs test org: for a field-by-field read of each timeline item type (card 050's queries read the core fields only), and the item types other actors cause (as card 099).

Shared files: a new `graphql/resolver_issue_timeline.go`, `convert.go` (the item union), `graphql/fields.txt`, `typePermissions`, a new `declarations_100_timeline.go`, the agreement suite's coverage lists. Card 102 runs beside this one and touches capture scripts, not the twin.

## Goal

`Issue.timelineItems` resolves every item type in milestone 2's list from card 099's events and the issue's comments, with `itemTypes`, `since`, `skip` and both directions, and agrees with REST's timeline.

## Context

- Recorded: `issues-graphql`'s `timelineItems` reads (with `itemTypes`) in "Repository.issues and what hangs off it"; `addComment`'s `timelineEdge` (card 094 left it not implemented).
- Milestone 2 lists 38 item types and their fields (`docs/scope/graphql.txt`): `AssignedEvent`, `UnassignedEvent`, `ClosedEvent`, `ReopenedEvent`, `LabeledEvent`, `UnlabeledEvent`, `MilestonedEvent`, `DemilestonedEvent`, `LockedEvent`, `UnlockedEvent`, `RenamedTitleEvent`, `PinnedEvent`, `UnpinnedEvent`, `TransferredEvent`, `MarkedAsDuplicateEvent`, `UnmarkedAsDuplicateEvent`, `SubIssueAddedEvent`, `SubIssueRemovedEvent`, `ParentIssueAddedEvent`, `ParentIssueRemovedEvent`, `BlockedByAddedEvent`, `BlockedByRemovedEvent`, `BlockingAddedEvent`, `BlockingRemovedEvent`, `IssueTypeAddedEvent`, `IssueTypeChangedEvent`, `IssueTypeRemovedEvent`, `CommentDeletedEvent`, `IssueCommentPinnedEvent`, `IssueCommentUnpinnedEvent`, `MentionedEvent`, `SubscribedEvent`, `UnsubscribedEvent`, `ReferencedEvent`, `CrossReferencedEvent`, `ConnectedEvent`, `DisconnectedEvent`, `UserBlockedEvent`. The `intent` fields are later.
- The keyed and positional cursors and `PageInfo` rules: [projection](../../docs/projection.md) and [GraphQL pull requests](../../docs/graphql-pull-requests.md).

## In scope

- `Issue.timelineItems` (`IssueTimelineItemsConnection`: `edges`, `nodes`, `pageInfo`, `totalCount`, `filteredCount`, `pageCount`, `updatedAt`; `IssueTimelineItemsEdge`), with `itemTypes`, `since`, `skip`, `first`/`last`, and the item union resolved to each type with all its listed fields (`actor`, `createdAt`, `id` per type's node prefix, and each type's own: `label`, `milestoneTitle`, `currentTitle` and `previousTitle`, `stateReason`, `closer`, `duplicate` and `canonical`, `lockReason`, `subIssue`, `parent`, `blockingIssue`, `blockedIssue`, `issueType` and `prevIssueType`, `fromRepository`, `source` and `isCrossRepository`, `subject`, `deletedCommentAuthor`, `blockDuration`, and the rest as the schema lists).
- `IssueComment` as a timeline item, and `addComment`'s `timelineEdge`. `IssueTimelineItemEdge` (the deprecated `timeline` connection's edge type is listed in; serve it only if a listed field reaches it).
- An item type whose cause the twin doesn't have (card 099's list: `ReferencedEvent`, `ConnectedEvent`, `DisconnectedEvent`) resolves its fields from the event when one exists; none exists yet, so every field is implemented and the type simply never appears. Say so in the doc.
- Agreement: the timeline compared between `issues/list-events-for-timeline` and `timelineItems`, with the differences declared (REST's kinds against GraphQL's type names, REST-only fields).

## Out of scope

- `PullRequest.timelineItems` (milestone 4). The `intent` fields (later).

## Done when

- [ ] Every timeline item type and connection field in milestone 2's list is in `fields.txt` and resolves; the recorded reads replay and match, or each remaining divergence is declared with its cause.
- [ ] No new unexplained divergence, and `mise run verify` passes.
