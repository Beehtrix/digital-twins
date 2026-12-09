# GitHub issues domain

> How the twin models plain issues and pull requests as one model (card 089): the issue entity and its causes, what a pull request adds on top, the shared number counter, identifiers, visibility, `updatedAt` bumps, REST against GraphQL, the open questions, and the file layout milestone 2's later cards work in side by side.

The terms are [domain.md](domain.md#how-to-read-this)'s: **known**, **observed**, **captured** (in `captures/`, unnormalised) and **believed**. The captures this rests on are `issues-rest` and `issues-graphql` (2026-12-03), `issues` (2026-12-01, a repository whose issues were all pull requests) and `new-repos` (2026-12-02, one plain issue).

## Shape

```mermaid
erDiagram
    REPOSITORY ||--o{ ISSUE : "numbers (one counter)"
    ISSUE |o--o| PULL_REQUEST : "is the facet of"
    ISSUE }o--o{ LABEL : "issue_labels"
    ISSUE }o--o| MILESTONE : milestone
    ISSUE }o--o{ USER : "issue_assignees"
    ISSUE ||--o{ ISSUE_COMMENT : has
    ISSUE ||--o{ REACTION : "on it and its comments"
```

An **issue** is a number of a repository: a plain issue, or a pull request's issue facet. Both are one row of the projection's `issues` table and share every facet: labels, milestone, assignees, the lock, comments and reactions. A **pull request** is an issue with what only a pull request has (branches, commits, files, reviews, threads, review requests, draft, merge), in `pulls`, whose issue row points at it (`issues.pull_id`).

- **Domain.** Issues stay in `prdomain`, which owns the per-repository counter (`repoState.nextNumber`): one domain, so no cross-domain counter. `repoState.issues` holds every number (an `*issue`), and `repoState.prs` the pull requests, each a `*pull` that embeds its `*issue`.
- **Counter.** `issue_opened` and `pr_opened` both take the next number (captured: `issues-rest`'s issues and the pull request opened among them number on from each other). Nothing frees a number: a deleted or transferred issue's number stays used (card 092): the domain's counter only rises, and the projection's next number is the highest of `issues` and `gone_issues`.
- **Projection.** `issues` has the issue ID, repository, number, `pull_id` (null for a plain issue), author, title, body, state (`open`, `closed`, or `merged` for a pull request), `state_reason`, `duplicate_of`, the lock and its reason, milestone, `created_at`, `updated_at` (and the pending bump columns), `closed_at`, the closer, `last_edited_at` and the comment counts. `pulls` keeps the pull request's own columns and a copy of the repository and number. `issue_labels` and `issue_assignees` replace `pull_labels` and `pull_assignees`; `issue_comments.issue_id` and `reactions.issue_id` replace `pull_id`. The systems (bumps, counts, `total_comments`) work on the issue row, so the pull request rules keep their answers. A later card's new tables go in a schema file of their own (`schema_<thing>.go`, as `orgproj/schema_invitation.go`).
- **Reads.** `prproj.Reader.Issue(ctx, viewer, repo, number)`, `IssueByID` and `Issues(ctx, viewer, repo, PullQuery)` return a plain issue or a pull request's facet (`Issue.Pull` set, read whole through the pull request read). Labels, assignees, comments and reactions take an issue ID: a pull request's is `PullRef.IssueID()`.

## Causes

Events are in `internal/eventlog/prdomain/events_issue.go`; a later card adds its own in a file of its own (`events_issue_<thing>.go`).

| Event | Actor needs | Effect |
| --- | --- | --- |
| `issue_opened` (title, body; labels, assignees, milestone, type) | Read on the repository. Labels, assignees, a milestone and a type need triage (captured: GitHub drops them for anyone else, so a handler leaves them out of the event); each assignee must be assignable, and the type one of the owner's enabled types. Refused (`ErrInvalid` with `orgdomain.ErrBlocked`) if the repository's owner has blocked the actor (believed, GitHub's docs on blocking; the review fixes for 091: no other issue write is refused for a block, the docs naming none on the blocked user's own issue; REST and GraphQL answer it not implemented, GitHub's answer unrecorded) | A plain issue with the next number, `open`, created and updated at the event's time. The labels go on in the order given |
| `issue_edited` (title, body) | The author, or write (captured: charlie retitled its own and was refused another's, 403 "Must have admin rights to Repository."; write believed) | The fields set. A plain issue only: a pull request's is `pr_edited` |
| `issue_closed` (reason: `completed` by default, `not_planned`, `duplicate`; `duplicate_of`) | The author, or triage (captured for the author; triage believed) | `closed`, `state_reason`, `closed_at`, `closed_by`. A plain issue only: a pull request's is `pr_closed` |
| `issue_reopened` | The author, or triage | `open`, `state_reason` `reopened`, `closed_at` and `closed_by` cleared (captured) |
| `issue_reason_changed` (reason, `duplicate_of`; card 091) | As `issue_closed` | A closed plain issue's `state_reason` (and `duplicate_of`), closed again with another reason. `closed_at` and `closed_by` stay (captured: `issues-rest` 063) |
| `issue_type_changed` (type, `""` to clear; card 091) | Triage | A plain issue's type, by the name of one of the repository owner's enabled types (captured: `issues-rest` 259 and 263). Deleting the type clears it from its issues (`prproj`'s `issue_types_cleared` system); the domain reads a deleted type as none (`typeOf`), so clearing it again is refused |
| `issue_labeled`, `issue_unlabeled` (label) | Triage | The labels. On a plain issue or a pull request |
| `issue_milestoned`, `issue_demilestoned` (milestone) | Triage | The milestone, and the `updated_at` of the milestone it leaves and the one it enters (card 095) |
| `label_created`, `label_changed`, `label_deleted`, `milestone_created`, `milestone_changed`, `milestone_deleted` (card 095) | Triage | A repository's labels and milestones: [below](#labels-and-milestones) |
| `issue_assigned`, `issue_unassigned` (user) | Triage; the assignee must be assignable: a user who can read the repository and has triage on it or is an active member of its organisation (`checkAssignable`; captured: charlie, outside the organisation, refused on bravo's repository, and admin refused, `issues-rest` 015 and 040, the latter unexplained) | The assignees |
| `issue_locked`, `issue_unlocked` (reason) | Write | `locked`, `active_lock_reason`. A locked issue takes comments only from write (captured: charlie's comment refused, bravo's accepted) |
| `issue_deleted` (card 092) | Admin (believed, from GitHub's docs; captured: bravo, with write, and charlie got NOT_FOUND, `issues-graphql` 166 and 167) | The plain issue is gone, with its labels, assignees, comments and reactions; its number stays used (`gone_issues`) and its number and node ID are not found (captured, 168 to 170). A pull request can't be deleted |
| `issue_transferred` (to: a repository of the same owner, card 092) | Write on both (believed; captured: admin's `transferIssue`, 164) | The plain issue takes the target's next number (captured) and keeps its comments, reactions, assignees, lock, state and type; labels the target has by name and the milestone it has by title are kept, the rest dropped (believed, GitHub's docs). Its database ID stays, so its node ID, which holds the repository's, changes (believed). The old number stays used (`gone_issues`) and is not found (believed: GitHub redirects REST's old URL, not recorded). A private repository's issue can't go to a public one: GraphQL's handler answers that NOT_IMPLEMENTED |
| `issue_comment_pinned`, `issue_comment_unpinned` (card 094) | Write (captured: admin pinned and unpinned, charlie was refused; write believed) | One comment of an issue is pinned (REST's `pinned_comment` and GraphQL's `pinnedIssueComment` are single); pinning another while one is pinned is refused (`ErrInvalid`), and the APIs answer that not implemented. Nothing bumps an `updatedAt` (believed) |
| `comment_minimized` (classifier), `comment_unminimized` (card 094) | The comment's author or write (captured: the author's `viewerCanMinimize` is true on its own comment, charlie was refused bravo's; write believed) | The comment is hidden behind the classifier (`spam`, `abuse`, `off_topic`, `outdated`, `duplicate`, `resolved`, `low_quality`); its reason reads `off-topic` for `off_topic` (GraphQL's schema says so). Issue comments only |
| `issue_comment_*`, `reaction_*` (subject `issue`, `issue_comment`, or a pull request's review subjects) | As before ([pull request events](pull-request-events.md#event-types)) | On a plain issue or a pull request |

The facet events were `pr_labeled` and so on before card 089, and a reaction's subject `pull_request` is now `issue`. Events are fixtures, so the seeds were regenerated; payload decoding refuses unknown fields and event types, so a missed rename fails loudly.

**Not modelled yet.** The issue's events and timeline (cards 099 and 100), sub-issues, dependencies and issue fields. `has_issues` off doesn't refuse `issue_opened` yet (open question).

## Identifiers

|  | Plain issue | A pull request's issue |
| --- | --- | --- |
| Database ID (REST `id`) | `ids.Child(seq, 1)`, the opening event's sequence | `ids.Child(seq, 1)`, which isn't the pull request's `id` (observed) |
| Node ID | `I_` with the MessagePack `[0, repository ID, issue ID]` (captured: `new-repos`' `I_kwDOWDolhs8AAAABkYl7zQ` is repository 1480205702, issue 6736673741) | The pull request's `PR_` (observed) |
| Web URL | `/{owner}/{repo}/issues/{n}` | `/{owner}/{repo}/pull/{n}` |

Both IDs rise with the sequence, so REST's issue cursor ([key, issue ID]) and the ID tie-break order plain issues and pull requests together.

## Visibility

An issue is visible exactly when its repository is: every read joins `issues` to `repos` through `orgproj.ViewerJoin` bound to `orgproj.AccessKey(ctx, v)` (`issueFrom`), or starts from an issue `requireIssue` read that way. A plain issue in a private repository is a 404 to anyone who can't read the repository, as a pull request is, and the repository's lists leave it out. An App's installation token needs `issues=read` for `issues/get`, `issues/list-for-repo` and `reactions/list-for-issue` (accepted_permissions.txt); the comment reads accept `issues=read` or `pull_requests=read`, and with `pull_requests` alone a token reads a pull request's comments but a plain issue's are a 403, `issues/list-comments-for-repo` leaves them out, and GraphQL's `node(id:)` doesn't find one (believed: no capture has an installation token reading issues).

## updatedAt

| Cause | Bumps the issue's `updatedAt` | Status |
| --- | --- | --- |
| `issue_opened` | Sets it to `created_at`; labels given at creation don't move it. A milestone given at creation moves the milestone's own | **Captured** (`new-repos` 068; the milestone's, `issues-rest` 012) |
| `issue_edited` | Yes, at once | **Captured** (`issues-rest` 031 to 045) |
| `issue_closed` | Yes, at once | **Captured** (`issues-rest` 054) |
| `issue_reopened` | Yes, at once | **Captured** (`issues-rest` 065) |
| `issue_reason_changed` | Yes, at once; `closed_at` doesn't move | **Captured** (`issues-rest` 063) |
| `issue_type_changed` | Yes, at once, set or cleared | **Captured** (`issues-rest` 259, 263) |
| `issue_deleted` | Nothing left to bump | Believed |
| `issue_transferred` | The issue, at its new number in the target, at once | Believed |
| `milestone_deleted` | Every issue and pull request in it, as `issue_demilestoned` does | Believed (no capture read an issue after its milestone was deleted: GitHub's timeline shows a demilestoned event, which bumps) |
| The facet events, comments, reactions, a label renamed or deleted | As on a pull request ([updatedAt](domain-pull-requests.md#updatedat)) | Captured on pull requests, believed on plain issues |

## REST

The REST reads that served pull requests as issues serve plain issues too (card 089): `issues/get`, `issues/list-for-repo` (both kinds, with the filters it had), `issues/list-comments`, `issues/get-comment`, `issues/list-comments-for-repo`, `reactions/list-for-issue`, `reactions/list-for-issue-comment`, `issues/list-labels-for-repo` and `issues/get-label`. A plain issue's body is as `issues-rest` records it: no `pull_request` and no `draft`, and four fields a pull request's never has. Each is modelled or a constant in `internal/github/rest/constants.go`:

| Field | Plain issue | Source |
| --- | --- | --- |
| `id`, `node_id`, `html_url` | As in [identifiers](#identifiers) | Modelled |
| `state_reason` | null until first closed, then `completed`, `not_planned`, `duplicate`, or `reopened` (`stateReason`) | Modelled, captured. Null on a pull request (observed) |
| `closed_by` | Who closed it, null while open (cleared on reopen) | Modelled, captured |
| `sub_issues_summary` | `{total: 0, completed: 0, percent_completed: 0}` (`subIssuesSummary`) | Constant: no sub-issues |
| `issue_dependencies_summary` | All four counts 0 (`issueDependenciesSummary`) | Constant: no dependencies |
| `status` | The organisation's default planning status: closed follows the reason (Done 5, Not planned 6, Duplicate 7); open is Todo (3) with an assignee and Backlog (2) without (`issueStatus`) | Derived. Every capture fits it, but which change moves an open issue between Backlog and Todo is believed |
| `type` | The issue's type as `orgs/list-issue-types` serves it, null for none and on a pull request | Modelled (card 091) |
| `pinned_comment` | null, or the pinned comment as `issues/get-comment` gives it (card 094) | Modelled. Null is captured on every issue; the pinned body is believed from the description's `nullable-issue-comment` |
| `issue_field_values` | `[]` (`issueFieldValues`) | Constant: no issue fields |
| `performed_via_github_app` | null; an issue an App's bot opened is not implemented, as an App's comment is | Constant |

`open_issues` and `open_issues_count` count open plain issues and pull requests, and a milestone's `open_issues` and `closed_issues` count both kinds (`open_issues` observed to count pull requests on `cli/cli`; plain issues believed, from GitHub's docs).

### Writes (card 091)

`issues/create`, `issues/update`, `issues/lock` and `issues/unlock` are served in both versions (`service_issue_write.go`):

- **One PATCH, several events.** GitHub's one `PATCH /repos/{owner}/{repo}/issues/{n}` can edit, retype, milestone, label, assign and close at once. The twin keeps those as their own causes and appends them in one atomic batch (`twin.Writer.AppendAll`, `rest.commandAll`): all at the same second, refused as a whole, in the order edit, type, milestone, labels (off, made, on), assignees (off, on), state. A field at its current value causes nothing, so restating the issue appends nothing and bumps nothing (captured: `issues-rest` 036 and 049). Labels the body names that the repository lacks are created with it, grey (`ededed`) and without a description; a create's are kept when its assignees refuse it (captured: 015, its new label in the list at 162). A pull request's issue gets `pr_edited`, `pr_closed` and `pr_reopened`; giving one a type is not implemented.
- **Who.** Anyone who can read the repository opens an issue, its facets kept only for triage; the author or write edits; the author or triage closes and reopens; write locks. A viewer who can see the issue but may not change it gets 403 "Must have admin rights to Repository." (captured: charlie, 047 and 088); anonymous 401; one who can't see it 404.
- **Bodies.** GitHub answers some bodies before its schema does (`issueBodyRule`): a `state` that is neither `open` nor `closed` is ignored (049); a `state_reason` outside its enum is 422 "Please specify a valid state reason." (072); a `lock_reason` outside its enum, or a title neither a string nor a number, is GitHub's schema error (079, 026). `state_reason` without `state` changes nothing. A 422's `errors` keep GitHub's key order: a create's blank title `{message, value, resource, field, code}`, an update's empty title `missing_field`, a milestone the repository lacks `{value, resource, field, code}`, an unassignable assignee a create's message naming them and an update's first login as the value.
- **Locks.** Locking a locked issue answers 204 and keeps the first reason (captured: 080); unlocking an unlocked one 204 (084).
- **Not implemented** (501): `status`, `issue_field_values`, `parent_issue_id`, `duplicate_issue_id`, a suggested type, label or assignee, `title: null`, `assignee` in 2026-03-10 (it is gone from that version), and every write by an App's installation token (`botWrites`: prdomain has no bot actors, and an App's issue carries `performed_via_github_app`).
- **Believed.** `has_issues: false` answers a plain issue's write 410 "Issues are disabled for this repo" and an archived repository 403 (`issueWritable`); the X-Accepted-GitHub-Permissions lines.

## REST against GraphQL

GraphQL serves a plain issue's core fields (card 092): `Repository.issue(number:)`, `issueOrPullRequest(number:)` and `node(id:)` for an `I_` ID, with the issue mutations ([below](#graphql-mutations)). `pullRequest(number:)` of a plain issue's number is NOT_FOUND, `issue(number:)` of a pull request's too ("Could not resolve to an Issue with the number of N."), and an issue comment's `pullRequest` is null when it is on a plain issue. The agreement suite compares each plain issue (`cast.issues`, a transferred one at its new number) with REST's `issues/get`, and its labels (`issue_entities.go`). It compares REST's repository list of pull requests with GraphQL's `pullRequests` (dropping plain issues' rows from REST's, `plainIssuesRESTOnly`), and REST's list again, with the pull requests dropped (`pullRequestsRESTOnly`), against GraphQL's `Repository.issues` in each order and filter (the repository plain issues entity, card 093).

## Issue comments

Card 094: issue comments on plain issues and pull requests, one model, over both APIs.

- **REST** (`service_issue_comment_write.go`): `issues/create-comment` (201 with `Location`; a locked conversation takes comments from write only, 403 "Unable to create comment because issue is locked." with its own documentation URL; a blank body is 422 `{unprocessable, data, "Body cannot be blank"}`), `issues/update-comment` (the author or an admin, else 403 "Must have admin rights to Repository."; a blank body is 422 `{custom, body, "body cannot be blank"}`), `issues/delete-comment` (the author or write; 204, then 404), `issues/pin-comment` (write; 200 with the comment, a PUT's headers as a create's) and `issues/unpin-comment` (204). All captured in `issues-rest`; the comment's author or write for a delete and write for a pin are believed beyond the captured viewers. Pinning the pinned comment, and unpinning one that isn't, change nothing (believed). An App's installation writes none (`botWrites`).
- **`pin`** is sent always, `null` while unpinned. GitHub sent it on a create's answer from the first capture but on reads, edits and lists only from 2026-12-03 (the older captures' reads have none: declared, `causePinRollout`). `minimized` is `{reason}` while hidden (believed).
- **Body media types** (`media.go`): `raw`, `text`, `html` and `full` on the comment operations give `body`, `body_text`, `body_html` or all three (captured: media-types 54 and 55). The twin doesn't render Markdown (`internal/github/render`): a body that is one line of plain words renders as `<p dir="auto">…</p>`, and `bodyText` is the body; any other body (Markdown, a mention, a link, a quote, several lines) is not implemented rather than shown unrendered. The same rule serves GraphQL's `bodyHTML` and `bodyText`.
- **GraphQL** (`mutation_issue_comment.go`, `resolver_issue_comment.go`): `addComment` on an issue or a pull request (its `commentEdge` has the new comment and its cursor, its `subject` the issue or pull request; `timelineEdge` waits for card 100), `updateIssueComment`, `deleteIssueComment`, `minimizeComment` and `unminimizeComment` (issue comments; other minimizable things are not implemented), `pinIssueComment` and `unpinIssueComment`. Refusals are captured: a locked issue UNPROCESSABLE (no full stop), no permission FORBIDDEN, a missing or hidden comment NOT_FOUND. `IssueComment` gains `bodyHTML`, `bodyText`, `createdViaEmail` (false), `editor`, `fullDatabaseId`, `isPinned`, `pinnedAt`, `pinnedBy`, `issue` (not implemented for a pull request's comment, which has no `Issue` here), `repository`, `userContentEdits` and the `viewerCan*` fields (believed: update is the author or an admin, delete and minimize the author or write, pin and unpin write, react any signed-in viewer unless the conversation is locked without write; `viewerCannotUpdateReasons` is `LOGIN_REQUIRED`, `ARCHIVED` or `INSUFFICIENT_ACCESS`). Also `Issue.comments`, `Issue.userContentEdits`, `Issue.pinnedIssueComment` and `User.issueComments` (the comments a user wrote in the repositories the viewer can read).
- **Edit history.** Each `issue_comment_edited` and each `issue_edited` that sets a body is a row of `content_edits`; `userContentEdits` lists them newest first with `editor` and one time for `createdAt`, `editedAt` and `updatedAt`, and `deletedAt` and `deletedBy` null (nothing deletes an edit). `UserContentEdit.id` and `diff`, and `PinnedIssueComment.id`, `databaseId` and `fullDatabaseId`, are not implemented: no capture shows their formats. All of the history is believed (no capture read one).
- **`updatedAt`.** A pin, an unpin, a minimize: nothing bumps (believed; a pin left the comment's `updated_at` unmoved, issues-rest 125 and 126). A comment's create, edit and delete bump the issue as on a pull request, but on a plain issue GitHub's `updated_at` didn't move for bravo's edit and delete (declared, `causeCommentBump`; backlog: issue-write-unknowns).
- **What GitHub hid.** In `issues-rest` GitHub's comment lists and the issue's `comments` count left out the comments of charlie and of admin for every other viewer (declared, `causeHiddenAccounts`: both accounts look flagged); the twin shows every comment of a repository the viewer can read.

## Issue lists

Card 093: every list of issues the twin serves, over both APIs, from the one projection (`prproj.Reader.IssuesIn`, an `IssueScope` and a `PullQuery`).

| List | Where | What it holds |
| --- | --- | --- |
| `issues/list-for-repo` | REST | The repository's plain issues and pull requests (with `pull_request`), no `repository` on an item |
| `issues/list` (`GET /issues`) | REST | Issues and pull requests in the repositories the viewer owns, has a direct grant on or reaches as an organisation's member, each item with its `repository` |
| `issues/list-for-authenticated-user` (`GET /user/issues`) | REST | The same, for the repositories the viewer owns or has a direct grant on, not those they reach through an organisation (believed: captured as empty for admin and charlie, though admin was assigned an issue in the organisation's repository) |
| `issues/list-for-org` | REST | The organisation's repositories' issues the viewer can read, to its members; a non-member, a pending invitee included, gets 404 (captured: charlie, both versions) |
| `Repository.issues`, `User.issues`, `Label.issues`, `Milestone.issues`, `IssueType.issues(repositoryId:)` | GraphQL | Plain issues only; a user's are the ones they wrote (captured: `viewer.issues` listed admin's own and not the one assigned to admin) |

- **Visibility** is the repository's, bound once in the reader's join, so a list across repositories holds nothing the viewer couldn't read by number. An App's installation token gets not implemented from the three REST lists across repositories (GitHub's page gives `issues/list` and `/user/issues` to user-to-server tokens only; nothing was recorded for the organisation's): what a narrowed token lists is for the test org.
- **REST filters.** `filter` is `assigned` (the default: the viewer is an assignee), `created`, `mentioned`, `repos` or `all` (the last two are every issue the viewer can read); a bad one is 422 `{value, resource: "Issue", field: "filter", code: "invalid"}` with `https://docs.github.com/v3/issues/` (captured, `/issues`; believed for the other two and for a bad `state`). `subscribed` is not implemented: no card models subscriptions yet (card 101), and the one capture (`viewerSubscribed: true`, issues-graphql 134) lists none for admin, who wrote three of the issues, so the believed rule that an author is subscribed would contradict it. `state`, `labels`, `sort`, `direction`, `since`, `per_page` and `page` are the repository list's. `type` is `none`, `*` or a type's name (believed; on the repository's and the organisation's lists). `collab`, `orgs`, `owned` and `pulls` of `GET /issues` are not implemented (no capture sent one). Pages are numbered with a `Link` of `next`, `prev`, `first` and `last` like the other lists (captured: `/issues`'s links are `/issues?...&page=N`, the organisation's `/organizations/{id}/issues?...`, `/user/issues`'s believed), where the repository's list carries keyset cursors.
- **`mentioned`.** The projection records the users a body, a comment or a review's text names (`@login` of an existing user, not inside a word, an address or a code span; believed) in `issue_mentions`, when the text is written or edited, and an edit that takes the name away doesn't take the mention back (captured: issues-graphql 131 after two body edits, and its timeline kept the `MentionedEvent`, step 150). `filter=mentioned` and `filterBy: {mentioned:}` list by it. The repository's own `mentioned` parameter is not implemented: GitHub answered it with no issues for a user the first issue's body names (issues-rest 309 and 638, both versions), while `filter=mentioned` listed that issue (331, 657), and no rule fits both.
- **GraphQL arguments.** `states` (every state without it, or with `[]`), `orderBy` (`CREATED_AT`, `UPDATED_AT`, `COMMENTS`; oldest first without one), `labels` (any of the names, as `pullRequests(labels:)`: believed, as no capture sent it) and `filterBy`: `assignee` (a login or `*`), `createdBy`, `labels` (all of them, believed), `mentioned`, `milestone` (a database ID or `*`), `milestoneNumber`, `since`, `states` (replaces `states`), `type` (a name). `viewerSubscribed: true` (the default is `false`, which filters nothing) and `issueFieldValues` are not implemented. `first` above 100 is `EXCESSIVE_PAGINATION` and neither `first` nor `last` `MISSING_PAGINATION_BOUNDARIES` (both captured); a bad cursor fails the connection on `pageInfo`, at its own position, `INVALID_CURSOR_ARGUMENTS` (captured, issues-graphql 140).
- **Cursors.** GraphQL's are `[createdAt, id]` (a string time) for the default and the two time orders, and `[count, id]` (a number) for `COMMENTS`, which pages, unlike `pullRequests(orderBy: COMMENTS)` whose count cursors can't (captured: issues-graphql 122 and 127). REST's repository list keeps its keyset `Link`; the lists across repositories page by number.
- **`sort=comments` on REST** orders by `total_comment_count`: issue comments for a plain issue, and for a pull request also its reviews' and review comments' (card 035's finding, from the `issues` capture, whose ties follow no rule). GraphQL's `COMMENTS` counts issue comments only (`comment_count`), so the two agree on plain issues and differ on pull requests, which GraphQL's issue lists don't hold. `issues-rest`'s lists have one visible issue each (see below), so it can't tell a plain issue's count apart from `totalCommentsCount`; for a plain issue they are the same number.
- **What GitHub's lists left out.** In `issues-rest`, GitHub's repository list held only #1 (and #7 in the second version), bravo's issue opened with labels, an assignee and a milestone, for every viewer, though `GET /issues?filter=all` as admin listed admin's bare issues (3 to 6, 9 to 12) and `issues/get` read them; the repository's `open_issues` left them out; and bravo's lists across repositories omitted admin's issues. No capture says why (backlog: `issue-write-unknowns`), so the replay declares every item of those lists as `causeListHidden`, and what is compared is their status, headers, `Link` and the not-implemented answers. The rules above are tested on the base world (`issue_lists_test.go` in `rest` and `graphql`), and the agreement suite compares the repository's list across APIs.
- **The setting.** REST's lists include pull requests, as GitHub's do (every recording shows it); the [consistency setting](consistency.md#issues-lists-and-pull-requests) `issue_lists_exclude_pulls` leaves them out of all four.

## GraphQL mutations

Card 092, in `internal/github/graphql/mutation_issue.go`. Each is the domain event its input asks for, or several in order (`updateIssue`: edit, labels, assignees, milestone, state, type), and nothing for what is already so (believed). Refusals are GitHub's: no permission is FORBIDDEN "`<login>` does not have the correct permissions to execute `<Mutation>`", an ID the viewer can't see NOT_FOUND "Could not resolve to a node with the global id of '...'", a blank title UNPROCESSABLE beside the payload.

| Mutation | Events | Notes |
| --- | --- | --- |
| `createIssue` | `issue_opened` | Labels, assignees, milestone and type are dropped without triage (as REST's, captured there). Projects, templates, a parent, issue fields, a status and agent assignment are not implemented |
| `updateIssue` | `issue_edited`, `issue_labeled`/`issue_unlabeled`, `issue_assigned`/`issue_unassigned`, `issue_milestoned`/`issue_demilestoned`, `issue_closed`/`issue_reopened`, `issue_type_changed` | A list given replaces the issue's; `milestoneId: null` and `issueTypeId: null` clear |
| `closeIssue` | `issue_closed`, or `issue_reason_changed` on a closed issue (closedAt kept, captured 036) | `duplicateIssueId` in another repository and suggestions are not implemented |
| `reopenIssue` | `issue_reopened` |  |
| `unmarkIssueAsDuplicate` | `issue_reason_changed` (still a duplicate, of nothing) | Believed: no capture shows one that worked. Not marked as the canonical one's duplicate, or a pull request, is not implemented |
| `lockLockable`, `unlockLockable` | `issue_locked`, `issue_unlocked` | An issue's or a pull request's |
| `updateIssueIssueType` | `issue_type_changed` |  |
| `deleteIssue` | `issue_deleted` | Without admin, NOT_FOUND (captured 166, 167); the payload is the repository |
| `transferIssue` | `issue_transferred` | Private to public, and `createLabelsIfMissing` with a label the target lacks, are not implemented |

An App's installation writes none of them yet (`auth.BotUnmodelled`: it would need `issues=write`, or `pull_requests=write` for a pull request's lock, believed). The scopes are `repo` or `public_repo`, as REST's.

## Labels and milestones

Card 095: a repository's labels and milestones, and an issue's labels, over REST and GraphQL. A repository's labels are `label_created`, `label_changed` (a rename, a colour or a description) and `label_deleted`; its milestones `milestone_created`, `milestone_changed` (title, description, due date, state) and `milestone_deleted`; an issue's labels and milestone are the facet events above (`issue_labeled` and so on). All by triage (a reader who can see the repository is told 404 on a label or milestone write, captured, and 403 "Must have admin rights to Repository." on an issue's labels, captured).

| Operation | Events | Notes |
| --- | --- | --- |
| `issues/create-label`, `update-label`, `delete-label` | `label_created`, `label_changed`, `label_deleted` | 201 with `Location`; a name taken in any case is 422 `already_exists` on `name`, a colour that isn't six hex digits 422 `invalid` on `color` (captured). A create with no colour, `archived`, and a description past 100 characters are not implemented (no capture). Deleting takes the label off every issue and pull request, bumping them |
| `issues/add-labels`, `set-labels`, `remove-label`, `remove-all-labels` | `label_created` (a label the repository lacks, grey: as an issue's create does), `issue_labeled`, `issue_unlabeled` in one batch | The 200s answer the issue's labels (and carry an ETag and `Cache-Control`, as a create's 201); `{"labels": [...]}`, the list itself, and for set one name. `{"labels": "bug"}` is GitHub's schema 422 (captured). `remove-label` of a label the issue lacks is 404 "Label does not exist". Written by a reader who sees the issue: 403, anonymous 401 |
| `issues/list-labels-on-issue` |  | An anonymous caller gets GitHub's 422 "Could not resolve to a node with the global id of 'I_...'" (captured, both versions, a public repository too); `Last-Modified` is the issue's `updated_at` (believed) |
| `issues/create-milestone`, `update-milestone`, `delete-milestone` | `milestone_created` (and `milestone_changed` for a milestone made closed), `milestone_changed`, `milestone_deleted` | A title is unique in the repository (422 `already_exists`, captured); a `due_on` that isn't a date is 422 "Invalid request.\n\nbogus is not a valid date-time." (captured). **A create stores the day its `due_on` falls on in the creator's zone** (`2027-01-31T00:00:00Z` was stored as `2027-01-30T00:00:00Z` in both versions, an update's `2027-02-28T00:00:00Z` was kept): the twin takes it at UTC-8, which one datum can't tell from other zones (believed). The numbers are the repository's counter and only rise (captured: the second version's milestones were 3 and 4 after the first deleted 2) |
| `issues/list-milestones`, `get-milestone`, `list-labels-for-milestone` |  | The open ones by default, `state` `closed` or `all`, `sort` `due_on` (default) or `completeness`, `direction`: ascending puts a milestone with no due date first, ties break by number, and descending reverses the whole key (captured: 267 to 269). `get` sends `Last-Modified` the milestone's `updated_at` (captured), the lists none. A milestone's labels are those of the issues and pull requests in it, by name (believed: only an empty list was captured) |

- **Order.** REST's `GET /repos/{o}/{r}/labels` is by name, ignoring case (captured: GitHub's ten defaults and the repository's own interleave); GraphQL's `Repository.labels` is by creation unless `orderBy` says (and an issue's labels, in both, by creation: believed).
- **Counts and the milestone's `updated_at`.** `open_issues` and `closed_issues` count plain issues and pull requests by state. Putting an issue in a milestone, taking it out, or opening it in one moves the `updated_at` of the milestone it leaves and the one it enters (captured: issues-rest 012, 042 and 044; GitHub bumped the one an issue left a second after the issue's own bump in one capture, declared `causeMilestoneLeftLate`). Closing an issue or merging a pull request in a milestone moves nothing (no capture shows either).
- **Deleting.** `milestone_deleted` marks the row and the `deleted_milestones` system purges it in the same tick, taking the milestone off the issues in it (`ON DELETE SET NULL`), after the `updated_at` system has bumped them; the number stays in `gone_milestones`. `issues?milestone=N` of a deleted number is then GitHub's 422 (captured: `issues` 31).
- **GraphQL.** `createLabel` (a taken name is UNPROCESSABLE "Name has already been taken" beside a payload of nulls, captured), `updateLabel`, `deleteLabel` (a label that is gone is NOT_FOUND "Could not resolve to a node with the global id of 'LA_...'.", captured), `addLabelsToLabelable`, `removeLabelsFromLabelable` and `clearLabelsFromLabelable` (an issue's or a pull request's; the payload's `labelable` as it reads now; no triage is FORBIDDEN "<login> does not have the correct permissions to execute `<Mutation>`", captured, even when nothing would change). `labels` with rationales or suggestions is not implemented. `Repository.label(name:)` and `milestone(number:)` answer NOT_FOUND for what isn't there (believed, as `issue(number:)`'s captured), `Repository.milestones(states, orderBy)` by position (default: every state, by number; `query` is not implemented), and a milestone has `openIssueCount`, `closedIssueCount` (as REST's counts, believed), `progressPercentage` (100 x closed / all, `0.0` for none, captured; a whole number is written with a `.0`, as GitHub writes it, `scalar.Float`), `descriptionHTML` (null for none, a `div` for plain words, believed), `repository`, `viewerCanClose` and `viewerCanReopen` (triage, and open or closed: believed).
- **Not implemented.** An App's installation token writes none of them (`botWrites`), the label search (card 098), and the timeline's label and milestone events (cards 099, 100).

## Open questions

- Does `has_issues: false` refuse opening an issue, and hide the existing ones from REST's reads? Believed yes; not captured. REST's writes answer 410 (card 091); the domain doesn't refuse, so card 092's mutations need their own answer.
- Why did GitHub refuse bravo (write) closing admin's issues (`issues-rest` 062 and 402, 404) and assigning admin (040, 422)? Unexplained; the twin allows both (declarations_091_issues.go).
- Does closing an issue, or merging a pull request, in a milestone move the milestone's `updated_at`? Does deleting a milestone bump the issues in it (believed yes, as a demilestoning)? What does GitHub store for a milestone's `due_on` a create is given, and in whose zone? What does `POST /labels` without a colour make, and does a label of another repository on `addLabelsToLabelable` answer NOT_FOUND?
- What moves an open issue's `status` between Backlog and Todo: the first assignment, or any assignee at read time?
- Does a triager closing someone else's issue, or an App's token with `issues=write`, get the same answers as a writer?

## Parallel work

Milestone 2's cards run side by side on this shape. So that two cards in flight touch separate files and separate blocks:

- REST handlers in `internal/github/rest/service_issue_<thing>.go`.
- GraphQL mutations in `internal/github/graphql/mutation_issue_<thing>.go`, resolvers in `resolver_issue_<thing>.go`.
- Agreement tests in `internal/github/agreement/writes_issue_<thing>_test.go`.
- Replay declarations in `internal/fidelity/declarations_NNN_<thing>.go`, the function listed in `Declarations()` before `milestone2Declarations()`: the first match wins, and `causeM2` stays the blanket until card 103 removes it.
- Lines in the union-merged lists (`operations.txt`, both `fields.txt`, `accepted_scopes.txt`, `accepted_permissions.txt`) as a block of their own with a comment naming the card, and the same for the tables in code (`botWrites`, `mutationWrites`, `fieldScopes`, `fieldPermissions` and `typePermissions`, `gqlUnmatched` and `restUnmatched`, `WriteEffects`).
- Events in `prdomain/events_issue_<thing>.go`, tables in `prproj/schema_<thing>.go`, applies in `prproj/apply_issue_<thing>.go`.
- Every write follows [the pieces every write uses](event-log.md#the-pieces-every-write-uses), and every new read binds `orgproj.AccessKey`.
