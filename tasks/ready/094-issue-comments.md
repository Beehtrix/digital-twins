# 094: Issue comments: post, edit, delete, pin, minimize, and their history

Depends on: 091, 092

Needs test org: to record `minimizeComment` and `unminimizeComment`'s permitted case (card 050's part 1 used charlie's comment, which others can't see), a non-member's visible comment, and the writes as an App's installation.

Shared files: a new `internal/github/rest/service_issue_comment_write.go`, `rep_pr.go` (the comment body), `internal/eventlog/prdomain/events_comment.go`, `internal/projection/prproj/apply_comment.go` (and a new schema file for pins and edits), new `graphql/mutation_issue_comment.go` and `resolver_issue_comment.go`, `operations.txt`, `graphql/fields.txt`, `accepted_scopes.txt`, `accepted_permissions.txt`, `botWrites`, `mutationWrites`, `fieldScopes`, `WriteEffects`, a new `declarations_094_comments.go`. Card 093 runs beside this one and touches lists, not comments.

## Goal

Issue comments can be posted, edited, deleted, pinned, unpinned, minimized and unminimized on plain issues and pull requests over REST and GraphQL, with GitHub's lock rule, and every `IssueComment` field in milestone 2's list resolves, edit history included.

## Context

- Recorded: `issues-rest`'s "comments" (create, edit, delete, get, list with `since` and paging, the repository list with sorts, pin and unpin; on a locked issue as a collaborator and a non-collaborator), `issues-graphql`'s "comments: add, update, minimize, pin, delete". On pull requests: `issues/create-comment` in `ties`, `pr-bumps` and `edges` (5,661 values, the largest milestone 2 cause outside card 050's scenarios), `update-comment` and `delete-comment` in `pr-bumps` and `edges`, and `get-comment` with a media type in `media-types`.
- The comment causes exist (`issue_comment_posted`, `_edited`, `_deleted`; [issue comments](../../docs/domain-pull-requests.md#issue-comments)), as do the reads. A locked issue refuses a non-collaborator's comment with 403 "Unable to create comment because issue is locked." (captured).
- The write pattern: [event log](../../docs/event-log.md#the-pieces-every-write-uses).

## In scope

- REST: `issues/create-comment`, `issues/update-comment`, `issues/delete-comment`, `issues/pin-comment`, `issues/unpin-comment`, on plain issues and pull requests, in both versions; the bodies, 201 `Location`, 403 and 404 as recorded; `body_html` and `body_text` under their media types (`media-types`' `get-comment`), or not implemented with the reason.
- GraphQL: `addComment` (its payload's `commentEdge` and `timelineEdge`: the edge's node is the comment; `timelineEdge` resolves once card 100 is in, until then not implemented), `updateIssueComment`, `deleteIssueComment`, `minimizeComment` and `unminimizeComment` (`classifier`; for issue comments, and review comments where `prdomain` allows, else not implemented), `pinIssueComment`, `unpinIssueComment`.
- New causes: `issue_comment_pinned`, `issue_comment_unpinned`, `comment_minimized`, `comment_unminimized`; edits kept as history (each `issue_comment_edited` and `issue_edited` already in the log is an edit) for `userContentEdits`.
- `IssueComment`'s remaining fields: `bodyHTML`, `bodyText`, `createdViaEmail`, `editor`, `fullDatabaseId`, `isPinned`, `pinnedAt`, `pinnedBy`, `issue`, `repository`, `userContentEdits`, `viewerCanDelete`, `viewerCanMinimize`, `viewerCanPin`, `viewerCanReact`, `viewerCanUnminimize`, `viewerCanUnpin`, `viewerCanUpdate`, `viewerCannotUpdateReasons`. `UserContentEdit` and its connection and edge; `Issue.userContentEdits`, `Issue.comments`, `Issue.pinnedIssueComment`, `PinnedIssueComment`; `User.issueComments`. The REST issue's `pinned_comment`.
- `bodyHTML`: the twin doesn't render Markdown. Serve what GitHub's recordings show for plain-text bodies (escaped and wrapped in `<p>`, as `descriptionHTML` does: `plainDescription`), and not implemented for a body with Markdown syntax, saying so in the doc.
- `updated_at` bumps of the issue and the comment as recorded (a comment bumps its issue; a pin, believed not).
- `botWrites`, `mutationWrites`, scopes and `WriteEffects` lines; the lab drops the comment acts the replay now sends (in `ties`, `pr-bumps`, `edges` too).

## Out of scope

- Review comments (milestone 4). The timeline's comment events (`CommentDeletedEvent`, `IssueCommentPinnedEvent`, `IssueCommentUnpinnedEvent`: card 100). Reactions (card 096).

## Done when

- [ ] The five REST operations, the seven mutations and the fields above are implemented; their recorded steps in `issues-rest`, `issues-graphql`, `ties`, `pr-bumps`, `edges` and `media-types` replay and match, or each remaining divergence is declared with its cause.
- [ ] Agreement reads each write back through the other API (`writes_issue_comment_test.go`).
- [ ] No new unexplained divergence, and `mise run verify` passes.
