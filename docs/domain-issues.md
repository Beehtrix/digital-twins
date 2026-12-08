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
- **Counter.** `issue_opened` and `pr_opened` both take the next number (captured: `issues-rest`'s issues and the pull request opened among them number on from each other). Nothing frees a number: a deleted issue (card 092) keeps its number used, so the projection's `MAX(number) + 1` must be revisited then.
- **Projection.** `issues` has the issue ID, repository, number, `pull_id` (null for a plain issue), author, title, body, state (`open`, `closed`, or `merged` for a pull request), `state_reason`, `duplicate_of`, the lock and its reason, milestone, `created_at`, `updated_at` (and the pending bump columns), `closed_at`, the closer, `last_edited_at` and the comment counts. `pulls` keeps the pull request's own columns and a copy of the repository and number. `issue_labels` and `issue_assignees` replace `pull_labels` and `pull_assignees`; `issue_comments.issue_id` and `reactions.issue_id` replace `pull_id`. The systems (bumps, counts, `total_comments`) work on the issue row, so the pull request rules keep their answers. A later card's new tables go in a schema file of their own (`schema_<thing>.go`, as `orgproj/schema_invitation.go`).
- **Reads.** `prproj.Reader.Issue(ctx, viewer, repo, number)`, `IssueByID` and `Issues(ctx, viewer, repo, PullQuery)` return a plain issue or a pull request's facet (`Issue.Pull` set, read whole through the pull request read). Labels, assignees, comments and reactions take an issue ID: a pull request's is `PullRef.IssueID()`.

## Causes

Events are in `internal/eventlog/prdomain/events_issue.go`; a later card adds its own in a file of its own (`events_issue_<thing>.go`).

| Event | Actor needs | Effect |
| --- | --- | --- |
| `issue_opened` (title, body; labels, assignees, milestone) | Read on the repository. Labels, assignees and a milestone need triage (captured: GitHub drops them for anyone else, so a handler leaves them out of the event) | A plain issue with the next number, `open`, created and updated at the event's time. The labels go on in the order given |
| `issue_edited` (title, body) | The author, or write (captured: charlie retitled its own and was refused another's, 403 "Must have admin rights to Repository."; write believed) | The fields set. A plain issue only: a pull request's is `pr_edited` |
| `issue_closed` (reason: `completed` by default, `not_planned`, `duplicate`; `duplicate_of`) | The author, or triage (captured for the author; triage believed) | `closed`, `state_reason`, `closed_at`, `closed_by`. A plain issue only: a pull request's is `pr_closed` |
| `issue_reopened` | The author, or triage | `open`, `state_reason` `reopened`, `closed_at` and `closed_by` cleared (captured) |
| `issue_labeled`, `issue_unlabeled` (label) | Triage | The labels. On a plain issue or a pull request |
| `issue_milestoned`, `issue_demilestoned` (milestone) | Triage | The milestone |
| `issue_assigned`, `issue_unassigned` (user) | Triage; the assignee must be assignable | The assignees |
| `issue_locked`, `issue_unlocked` (reason) | Write | `locked`, `active_lock_reason`. A locked issue takes comments only from write (captured: charlie's comment refused, bravo's accepted) |
| `issue_comment_*`, `reaction_*` (subject `issue`, `issue_comment`, or a pull request's review subjects) | As before ([pull request events](pull-request-events.md#event-types)) | On a plain issue or a pull request |

The facet events were `pr_labeled` and so on before card 089, and a reaction's subject `pull_request` is now `issue`. Events are fixtures, so the seeds were regenerated; payload decoding refuses unknown fields and event types, so a missed rename fails loudly.

**Not modelled yet.** Changing a closed issue's reason (captured: it bumps `updated_at` but not `closed_at`, `issues-rest` 063; card 091), issue types (cards 090 to 092), transfer and delete (card 092), the issue's events and timeline (cards 099 and 100), sub-issues, dependencies, pinned comments and issue fields. `has_issues` off doesn't refuse `issue_opened` yet (open question).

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
| `type` | null (`issueType`) | Constant until cards 091 and 092 give issues a type |
| `pinned_comment` | null (`pinnedComment`) | Constant: nothing pins a comment |
| `issue_field_values` | `[]` (`issueFieldValues`) | Constant: no issue fields |
| `performed_via_github_app` | null; an issue an App's bot opened is not implemented, as an App's comment is | Constant |

`open_issues` and `open_issues_count` count open plain issues and pull requests, and a milestone's `open_issues` and `closed_issues` count both kinds (`open_issues` observed to count pull requests on `cli/cli`; plain issues believed, from GitHub's docs).

## REST against GraphQL

GraphQL serves no plain issue yet (`Repository.issue`, `Issue` and its connections are card 093): `pullRequest(number:)` of a plain issue's number is NOT_FOUND, and an issue comment's `pullRequest` is null when it is on a plain issue. The agreement suite compares REST's repository lists with GraphQL's `pullRequests`, so it drops plain issues' rows from REST's (`plainIssuesRESTOnly`) until card 093 compares them with GraphQL's issues; its cast lists them (`cast.issues`).

## Open questions

- Does `has_issues: false` refuse opening an issue, and hide the existing ones from REST's reads? Believed yes; not captured.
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
