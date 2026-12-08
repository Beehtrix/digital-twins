# 101: The remaining Issue fields: what the viewer can do, subscriptions, participants

Depends on: 093, 094, 095, 096, 097

Needs test org: for a field-by-field read of `Issue` as each viewer (card 050's queries read the core fields only), and the subscription fields after a viewer subscribes and unsubscribes.

Shared files: a new `graphql/resolver_issue_viewer.go`, `internal/eventlog/prdomain` (an issue subscription cause, in a file of its own; the repository's, `RepoSubscriptionSet`, is in `orgdomain/events_star.go`), `graphql/mutation_social.go` (`updateSubscription` on an issue), `graphql/fields.txt`, a new `declarations_101_fields.go`. Card 099 runs beside this one and touches REST and the projection's events.

## Goal

Every `Issue` field left in milestone 2's list resolves, so no milestone 2 type has a field that answers "not implemented".

## Context

- What is left after cards 092 to 097 (check against `docs/scope/graphql.txt` and `fields.txt` when starting): `bodyHTML`, `bodyText`, `participants`, `isReadByViewer`, `relatesTo`, `trackedIssues`, `trackedInIssues`, `trackedIssuesCount`, `viewerCanAssign`, `viewerCanClose`, `viewerCanDelete`, `viewerCanLabel`, `viewerCanReact`, `viewerCanReopen`, `viewerCanSetFields`, `viewerCanSetMilestone`, `viewerCanSetStatus`, `viewerCanSubscribe`, `viewerCanType`, `viewerCanUpdate`, `viewerCanUpdateMetadata`, `viewerCannotUpdateReasons`, `viewerSubscription`, `viewerThreadSubscriptionFormAction`, `viewerThreadSubscriptionStatus`.
- Card 082 did the same for `Repository` (`viewerCanCreateIssues` among them; [GraphQL organisation](../../docs/graphql-organisation.md#the-remaining-repository-fields)): each field derived from the projection or a documented constant, labelled `believed:` where no capture shows it.
- Card 079 implemented `updateSubscription` for repositories; an issue is `Subscribable` too.

## In scope

- `viewerCan*` and `viewerCannotUpdateReasons` from the same permission rules the write handlers use (cards 091 to 097), never a second copy: `viewerCanType` from card 090's types, `viewerCanSetFields` and `viewerCanSetStatus` false with the reason (issue fields and statuses are later).
- Subscriptions: an issue's subscribers (its author, commenters, assignees and mentioned users, believed from GitHub's docs, plus explicit subscribe and unsubscribe through `updateSubscription` on an issue), `viewerSubscription`, `viewerCanSubscribe`, `viewerThreadSubscriptionStatus` and `FormAction`; the `subscribed` and `unsubscribed` events card 099 lists, if this card adds the cause (coordinate in the Outcome); card 093's `filter=subscribed` and `viewerSubscribed`.
- `participants` (author, commenters, assignees, believed), `bodyHTML` and `bodyText` (card 094's rule), `isReadByViewer` (null or false: the twin has no notifications; a documented constant), `relatesTo` (empty with the reason: relates-to is a preview the REST side lists as later), `trackedIssues`, `trackedInIssues`, `trackedIssuesCount` (task lists, which GitHub retired; empty and 0, with the reason).

## Out of scope

- Fields milestone 2 lists as later or out.

## Done when

- [ ] No `Issue` field in milestone 2's list is missing from `fields.txt`, and no milestone 2 GraphQL field is left unimplemented but card 100's timeline items (with 100 in, `mise run fidelity`'s milestone 2 block says 563 of 563 fields and 38 of 38 mutations).
- [ ] This card's share of milestone 2's divergences is fixed or declared, no new unexplained divergence appears, and `mise run verify` passes.
