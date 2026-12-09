# 099: Issue events and the timeline over REST

Depends on: 090, 092, 094, 095, 096, 097

Needs test org: for the events other actors cause, which card 050's part 1 didn't ask for: a rename, a cross-reference from another issue, a mention, a subscription, `since` on the events lists, and the events of an App's actions (`performed_via_github_app`).

Shared files: a new `internal/projection/prproj/schema_issue_events.go`, `apply_issue_events.go` and `read_issue_events.go`, a new `internal/github/rest/service_issue_events.go` and `rep_issue_event.go`, `operations.txt`, `accepted_scopes.txt`, `accepted_permissions.txt`, a new `declarations_099_events.go`, `internal/fidelity/declarations_dec02.go` (`new-repos`' last `causeNoIssues` steps). Card 101 runs beside this one and touches the remaining GraphQL fields.

## Goal

Every cause the earlier cards model leaves the event GitHub lists for it, and `issues/list-events`, `issues/get-event`, `issues/list-events-for-repo` and `issues/list-events-for-timeline` serve them for plain issues and pull requests as recorded, so card 100 serves the same events as GraphQL timeline items.

## Context

- Recorded: `issues-rest`'s "events and the timeline" (repository, issue, one event, the timeline; 23,996 values diverged, the largest section of milestone 2), `merge-ok`'s `issues/list-events` on pull requests, and `new-repos`' events and timeline of issue #1 (steps 73 to 75, declared `causeNoIssues`).
- Events record causes; an issue event is derived from them, never stored as its own cause ([AGENTS.md](../../AGENTS.md#architecture-rules)). The projection writes an event row when it applies each cause, with its own ID (GitHub's event IDs are their own sequence: decode from the recording), actor and time.
- The kinds a REST event can be ([GitHub's docs](https://docs.github.com/en/rest/using-the-rest-api/issue-event-types)): `closed`, `reopened`, `labeled`, `unlabeled`, `milestoned`, `demilestoned`, `assigned`, `unassigned`, `locked`, `unlocked`, `renamed`, `pinned`, `unpinned`, `transferred`, `marked_as_duplicate`, `unmarked_as_duplicate`, `sub_issue_added`, `sub_issue_removed`, `parent_issue_added`, `parent_issue_removed`, `blocked_by_added`, `blocked_by_removed`, `blocking_added`, `blocking_removed`, `issue_type_added`, `issue_type_changed`, `issue_type_removed`, `comment_deleted`, `issue_comment_pinned`, `issue_comment_unpinned`, `mentioned`, `subscribed`, `unsubscribed`, `referenced`, `cross-referenced`, `connected`, `disconnected`, `user_blocked`, and on pull requests `merged`, `head_ref_deleted`, `head_ref_force_pushed`, `review_requested`, `review_request_removed`, `ready_for_review`, `convert_to_draft`. The timeline adds `commented`, `committed`, `reviewed` and `cross-referenced` items, without `id` for some.

## In scope

- An issue events table filled as each cause applies, for every kind whose cause the twin has: the lifecycle, labels, milestones, assignees, lock, rename (an `issue_edited` that changes the title), types, transfer, duplicate, sub-issues and parents, dependencies, pins, comment deletion and pins, and the pull request kinds `prdomain` already causes. `mentioned` and `subscribed` from bodies and participation as the recording shows (believed where it doesn't); `cross-referenced` from a `#N` or URL in another issue's or pull request's body or comment (believed); `referenced` and `connected` need causes the twin doesn't have yet (a commit message, a linked pull request): not implemented for now, saying which milestone brings them. A label or milestone deleted later keeps its name in the event (believed).
- REST, both versions: `issues/list-events` (the issue's events, oldest first), `issues/get-event`, `issues/list-events-for-repo` (newest first, with the `issue` object), `issues/list-events-for-timeline` (events, comments and the pull request kinds merged in order), each with `Link` paging and `per_page`, as recorded.
- The event bodies: `id`, `node_id` (decode the prefix per kind), `url`, `actor`, `event`, `commit_id`, `commit_url`, `created_at`, `performed_via_github_app`, and each kind's own object (`label`, `milestone`, `assignee` and `assigner`, `rename`, `lock_reason`, `dismissed_review`, `requested_reviewer`, `sub_issue`, and the rest as recorded).
- `new-repos`' last `causeNoIssues` steps match or are declared under their own cause, and `causeNoIssues` is gone.
- Docs: the event table and each kind's cause in `docs/domain-issues.md`.

## Out of scope

- GraphQL timeline items (card 100). The PR-only timeline items GraphQL lists in `PullRequest.timelineItems` (milestone 4). The events feed (`activity/events`, later).

## Done when

- [x] The four REST operations are implemented in both versions; their recorded steps in `issues-rest`, `merge-ok` and `new-repos` replay and match, or each remaining divergence is declared with its cause.
- [x] Each event kind is listed in `docs/domain-issues.md` with its cause, or as not implemented with the milestone that brings it.
- [x] No new unexplained divergence, and `mise run verify` passes.

## Outcome

Done 2026-12-10, offline from the recordings and specs. Needs test org (left): a rename, cross-reference, mention and subscription by other actors, `since` on the lists, an App's actions (`performed_via_github_app`), an anonymous caller's lists of events (only a single event's 404 and the timeline were captured), the shape of `transferred`, `marked_as_duplicate`, `pinned`, `unpinned`, `issue_type_changed`, and the pull request kinds (`review_requested`, `ready_for_review`, `head_ref_deleted`, `review_dismissed`: believed from the description), what GitHub does with a deleted issue type, a deleted milestone's issues and an author deleting their own comment (the twin writes no event: believed from the one capture each way), how a mention in an edited body behaves, and the reason of admin's `unsubscribed` on issue #1 and #7.

- **Model.** An `issue_events` table the projection writes as it applies each cause (`apply_issue_events.go`; what the cause is about to change is read before, the rows written after), with IDs from `ids.EventID` (above `ids.EventBase`, so they never equal another kind's ID: the replay's bijection is across kinds) and node IDs `[0, repo, issue, event]` per kind (`ids_issue_event.go`). Card 100 reads the same rows. Kinds, causes and evidence: [domain-issues](../../docs/domain-issues.md#events-and-the-timeline). Captured quirks kept: an assignment's `actor` is the assignee in an events list and the assigner in the timeline, which leaves out `assigner`; a close as completed has `state_reason` null; a reason change is another `closed`; a create's labels are applied in the order the labels were made; a deleted label unlabels each issue by the deleter's name.
- **REST.** The four operations in both versions (`service_issue_events.go`, `rep_issue_event.go`), bodies written past the encoder because the description's anyOf of thirty shapes can't be generated: `gen` cuts their body to any JSON (`anyResponses`, `docs/rest-codegen.md`). An anonymous single event is 404 (captured), the lists of an anonymous caller, the timeline of a pull request, a transferred event and an event naming an unreadable issue are not implemented. Scopes and permissions lines added (`accepted_scopes.txt`, `accepted_permissions.txt`); the four operations are `restUnmatched` in the agreement suite until card 100 adds the entity.
- **Fidelity.** `go run ./cmd/fidelity report`, milestone 2, before and after: REST operations 61 to 65 of 65 implemented; GraphQL unchanged (328 of 563 fields, 38 of 38 mutations); values 55,277 of 86,297 to 72,392 of 86,206 matched, 0 unexplained (`causeNoIssues` is gone: new-repos 74 and 75 match but for the declared stamping). New causes in `declarations_099_events.go`: `causeEventsOff` (lists with events GitHub lacks or has extra: bravo's refused writes, admin's unexplained `unsubscribed`, and mention placement, declared whole for the 10 steps, since one extra event shifts every position after it), `causeEventsHidden` (admin's events left out of charlie's and the anonymous reader's lists), `causeEventStamp` (GitHub writes some events seconds after the write; an assignment's, a create's labels, mentions and subscriptions, a deleted label's); the comment counts reuse `causeHiddenAccounts`.
- **Agreement and mutants.** No entity was added and nothing the suite selects or samples changed (four `restUnmatched` lines), so `mise run mutants` was not run.
- **For later cards.** Card 100 serves `issue_events` rows (and `issue_comments` by sequence) as timeline items; `marked_as_duplicate`, `referenced`, `connected` and `cross-referenced` need causes or detection the twin lacks. No later card is made wrong.
