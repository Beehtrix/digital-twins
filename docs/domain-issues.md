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
| `issue_milestoned`, `issue_demilestoned` (milestone) | Triage | The milestone |
| `issue_assigned`, `issue_unassigned` (user) | Triage; the assignee must be assignable: a user who can read the repository and has triage on it or is an active member of its organisation (`checkAssignable`; captured: charlie, outside the organisation, refused on bravo's repository, and admin refused, `issues-rest` 015 and 040, the latter unexplained) | The assignees |
| `issue_locked`, `issue_unlocked` (reason) | Write | `locked`, `active_lock_reason`. A locked issue takes comments only from write (captured: charlie's comment refused, bravo's accepted) |
| `issue_deleted` (card 092) | Admin (believed, from GitHub's docs; captured: bravo, with write, and charlie got NOT_FOUND, `issues-graphql` 166 and 167) | The plain issue is gone, with its labels, assignees, comments and reactions; its number stays used (`gone_issues`) and its number and node ID are not found (captured, 168 to 170). A pull request can't be deleted |
| `issue_transferred` (to: a repository of the same owner, card 092) | Write on both (believed; captured: admin's `transferIssue`, 164) | The plain issue takes the target's next number (captured) and keeps its comments, reactions, assignees, lock, state and type; labels the target has by name and the milestone it has by title are kept, the rest dropped (believed, GitHub's docs). Its database ID stays, so its node ID, which holds the repository's, changes (believed). The old number stays used (`gone_issues`) and is not found (believed: GitHub redirects REST's old URL, not recorded). A private repository's issue can't go to a public one: GraphQL's handler answers that NOT_IMPLEMENTED |
| `issue_comment_*`, `reaction_*` (subject `issue`, `issue_comment`, or a pull request's review subjects) | As before ([pull request events](pull-request-events.md#event-types)) | On a plain issue or a pull request |

The facet events were `pr_labeled` and so on before card 089, and a reaction's subject `pull_request` is now `issue`. Events are fixtures, so the seeds were regenerated; payload decoding refuses unknown fields and event types, so a missed rename fails loudly.

**Not modelled yet.** The issue's events and timeline (cards 099 and 100), sub-issues, dependencies, pinned comments and issue fields. `has_issues` off doesn't refuse `issue_opened` yet (open question).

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
| `issue_opened` | Sets it to `created_at`; labels given at creation don't move it | **Captured** (`new-repos` 068) |
| `issue_edited` | Yes, at once | **Captured** (`issues-rest` 031 to 045) |
| `issue_closed` | Yes, at once | **Captured** (`issues-rest` 054) |
| `issue_reopened` | Yes, at once | **Captured** (`issues-rest` 065) |
| `issue_reason_changed` | Yes, at once; `closed_at` doesn't move | **Captured** (`issues-rest` 063) |
| `issue_type_changed` | Yes, at once, set or cleared | **Captured** (`issues-rest` 259, 263) |
| `issue_deleted` | Nothing left to bump | Believed |
| `issue_transferred` | The issue, at its new number in the target, at once | Believed |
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
| `pinned_comment` | null (`pinnedComment`) | Constant: nothing pins a comment |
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

GraphQL serves a plain issue's core fields (card 092): `Repository.issue(number:)`, `issueOrPullRequest(number:)` and `node(id:)` for an `I_` ID, with the issue mutations ([below](#graphql-mutations)). `pullRequest(number:)` of a plain issue's number is NOT_FOUND, `issue(number:)` of a pull request's too ("Could not resolve to an Issue with the number of N."), and an issue comment's `pullRequest` is null when it is on a plain issue. The agreement suite compares each plain issue (`cast.issues`, a transferred one at its new number) with REST's `issues/get`, and its labels (`issue_entities.go`). It still compares REST's repository lists with GraphQL's `pullRequests`, so it drops plain issues' rows from REST's (`plainIssuesRESTOnly`) until card 093 compares them with GraphQL's `Repository.issues`.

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

## Open questions

- Does `has_issues: false` refuse opening an issue, and hide the existing ones from REST's reads? Believed yes; not captured. REST's writes answer 410 (card 091); the domain doesn't refuse, so card 092's mutations need their own answer.
- Why did GitHub refuse bravo (write) closing admin's issues (`issues-rest` 062 and 402, 404) and assigning admin (040, 422)? Unexplained; the twin allows both (declarations_091_issues.go).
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
