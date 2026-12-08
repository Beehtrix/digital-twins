# 091: Issue create, update, close, reopen and lock over REST

Depends on: 089, 090

Needs test org: for every operation as the read-only member, the outside collaborator and an App's installation (card 046's personas and the writer App), and for a non-member's issue as others see it (charlie is flagged, so his issues are invisible to everyone else in the recordings). The happy paths are recorded in both versions.

Shared files: a new `internal/github/rest/service_issue_write.go`, `rep_pr.go` (the issue body), `operations.txt`, `accepted_scopes.txt`, `accepted_permissions.txt`, `botWrites`, `WriteEffects`, a new `internal/fidelity/declarations_091_issues.go`, the agreement suite's new `writes_issue_test.go`. Card 092 runs beside this one: it writes the GraphQL side on the same domain events and touches none of these except the union-merged lists and `WriteEffects` (separate lines).

## Goal

A plain issue can be opened, edited, closed with each reason, reopened, locked and unlocked over REST, in both API versions, as GitHub answers each viewer, and `issues/update`, `lock` and `unlock` work on a pull request's issue facet too.

## Context

- Recorded in `issues-rest` (once per version): "create: as each kind of author" and "create: refusals and validation", "edit: each field, and its bump" (each field, a no-change edit, then a read), "state: close with each reason, reopen", "lock and unlock" as each viewer, "get: as each viewer". The pull request side: `pr-bumps`' `issues/update`, `lock` and `unlock` steps, and `new-repos`' `issues/create` (steps 68 on).
- From card 050's notes ([raw captures](../../docs/raw-captures.md#card-050-progress)): charlie's issue is created (201) but admin and bravo get 404 for it, so his content is shadowed (`causeFlagged`, nothing to fix: the twin doesn't model the flag). A locked issue refuses a non-collaborator's comment with 403 (card 094 serves comments).
- Card 089's events (`issue_opened`, `issue_edited`, `issue_closed`, `issue_reopened`, `issue_locked`, `issue_unlocked`, the facet events) and reads (`prproj.Reader.Issue`), and `docs/domain-issues.md`. Card 090's issue types.
- The write pattern: [event log: the pieces every write uses](../../docs/event-log.md#the-pieces-every-write-uses). Copy `ReposDelete` and `createRepo`; a PATCH causes at most one event per cause, and request bodies carry no defaults (the same section).

## In scope

- `issues/create` (`title`, `body`, `labels` by name, `assignees` and the deprecated `assignee`, `milestone`, `type` by name): who may set which facet (triage for labels, milestone and assignees, believed from GitHub's docs; anyone who can read may open, unless issues are off), labels created on the fly where GitHub does it (check the recording), the 201 with `Location`, the refusals as recorded (422s, 401, 404), and `has_issues: false` answering 410 "Issues are disabled for this repo" (believed).
- `issues/update`: `title`, `body`, `state` with `state_reason` (and `duplicate_of`), `labels`, `assignees`, `milestone` (and `null`), `type`, each to the cause it is. Several causes in one PATCH: GitHub's one request is several events in the twin; decide whether the handler appends one batch or one event per cause (document it in `docs/domain-issues.md`; card 073 limited a PATCH to one event, which won't fit here). On a pull request, `state` closes or reopens it and the facets go to the same events.
- `issues/lock` (`lock_reason`), `issues/unlock`, for issues and pull requests, with the 403 and 404 as recorded.
- The REST issue body for every state: `state_reason`, `closed_by`, `closed_at`, `active_lock_reason`, `author_association`, `type` (card 090's object), `performed_via_github_app` for an App's issue (believed), the `reactions` and `comments` counts, and which fields are still card 094 to 097's constants.
- `updated_at` bumps for each cause, as the "edit: each field, and its bump" steps show (a no-change edit too), in the bump system on the issue row (card 089).
- `botWrites` lines (`issues=write`, believed) and `accepted_permissions.txt` lines; `WriteEffects` lines, so the replay sends the recorded writes and `new-repos`' and `pr-bumps`' issue acts leave the lab.
- Agreement: a write through REST read back through GraphQL once card 092's `Repository.issue` is in (if it isn't merged yet, read back through REST and add the GraphQL half when both are in; say which in the Outcome).

## Out of scope

- The mutations (card 092). Comments (094), the label, milestone and assignee operations (095, 096), lists (093), events (099).

## Done when

- [ ] `issues/create`, `issues/update`, `issues/lock`, `issues/unlock` are implemented in both versions; their recorded steps in `issues-rest`, `pr-bumps` and `new-repos` replay as writes and match, or each remaining divergence is declared in `declarations_091_issues.go` with its cause.
- [ ] `TestWriteEffects` and `TestEveryWritePassesTheWriteGate` cover the new writes.
- [ ] This card's share of milestone 2's divergences is out of `causeM2`, no new unexplained divergence appears, and `mise run verify` passes.
