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

- [x] `issues/create`, `issues/update`, `issues/lock`, `issues/unlock` are implemented in both versions; their recorded steps in `issues-rest`, `pr-bumps` and `new-repos` replay as writes and match, or each remaining divergence is declared in `declarations_091_issues.go` with its cause.
- [x] `TestWriteEffects` and `TestEveryWritePassesTheWriteGate` cover the new writes.
- [x] This card's share of milestone 2's divergences is out of `causeM2`, no new unexplained divergence appears, and `mise run verify` passes.

## Outcome

Done 2026-12-09, offline from `captures/` (`issues-rest`, `pr-bumps`, `new-repos`) and the specs. `issues/create`, `issues/update`, `issues/lock` and `issues/unlock` are served in both versions (`internal/github/rest/service_issue_write.go`), and their recorded steps replay as writes: every divergence left in this card's `issues-rest` sections is declared in `declarations_091_issues.go`, and `pr-bumps`' and `new-repos`' issue writes match but for declared causes.

- **Model** (`prdomain/events_issue_lifecycle.go`, docs/domain-issues.md).
  - New events: `issue_reason_changed {repo, number, reason, duplicate_of}` (a closed plain issue closed again with another reason; author or triage; captured 063: bumps `updated_at`, not `closed_at`) and `issue_type_changed {repo, number, type}` (triage; a name of one of the owner's enabled types, `""` to clear; plain issues only, believed). `issue_opened` gains `type`.
  - Assignability is the domain's (`checkAssignable`, for `issue_opened` and `issue_assigned`): a user who can read the repository and has triage on it or is an active member of its organisation (captured: charlie refused, 015; the rest believed). REST mirrors it as a read (`prproj.Reader.Unassignable`) to answer GitHub's 422 before appending.
  - Projection: `issues.type_id` (`schema.go`), set by `issue_opened` and `issue_type_changed`, cleared by a new `prproj` _system_, `issue_types_cleared`, on `issue_type_deleted`. It clears `type_id = IssueTypeDeleted.ID` (the event carries the type's ID since the review fixes for 090). Bump rules for both new events (captured).
- **One PATCH, several events.** A PATCH's causes are appended as one atomic batch (`twin.Writer.AppendAll` over `Log.AppendBatch`; `rest.commandAll` with a `cause` per event): all at the same second, refused as a whole, in the order edit, type, milestone, labels (off, made, on), assignees (off, on), state. A field at its current value causes nothing (captured 036, 049). A create's new labels go in the same batch as the issue, and are kept alone when its assignees refuse it (captured 015). Documented in docs/domain-issues.md and docs/event-log.md.
- **REST.**
  - Body rules before the decoder (`issueBodyRule`, hooked in `rest.go`'s `serve`): a bogus `state` is ignored (049), a bogus `state_reason` is 422 "Please specify a valid state reason." (072), a bogus `lock_reason` (079) and a title neither string nor number (026) get GitHub's schema messages. The 422 `errors` keep GitHub's key order per case (a new `problem.entries`).
  - 403 "Must have admin rights to Repository." for an edit or lock the viewer may see but not make (047, 088); a lock of a locked issue answers 204 and keeps its first reason (080), an unlock of an unlocked one 204 (084).
  - The issue body's `type` is now modelled (`issueTypeObj` via `IssueTypeByID`); the `issueType` constant is gone.
  - Deprecation headers: `issues/create` and `issues/update` join `deprecatedOps` (captured); a 401 (an edge-marked answer) now sends no `Deprecation`, `Sunset` or versions `Link` (captured: no 401 has them; `server/headers.go`), and an anonymous PATCH's or PUT's 401 no `X-RateLimit-*` (captured 048, 089; `rest.go`'s `anonymousPatchOrPut401`). Both are general, not only issues.
  - Not implemented (501): `status`, `issue_field_values`, `parent_issue_id`, `duplicate_issue_id`, suggested types/labels/assignees, `title: null`, `assignee` in 2026-03-10, a type on a pull request, and every refusal GitHub's answer to wasn't recorded (`x.unrecorded`).
  - Believed: 410 "Issues are disabled for this repo" for a plain issue's write with `has_issues` off, and 403 for an archived repository (`issueWritable`). The domain doesn't refuse these, so card 092 needs its own answer.
- **Apps** (conservative). All four writes are `unmodelled` in `botWrites`, not `allowed` as the card suggested: prdomain has no bot actors, and an App's issue needs `performed_via_github_app`, which isn't served. `accepted_permissions.txt` (believed): `issues=write` for the create, `issues=write; pull_requests=write` for the other three. `accepted_scopes.txt` (captured): "" for create and update, `public_repo, repo` for the locks, `repo` on a 404.
- **New SQL reads and their scoping.**
  - `prproj.Reader.Unassignable(repoID, logins)`: keyed by the repository ID of the issue or repository the write first read through the viewer-scoped `s.issue` / `s.repo`; it reads only the named users' rows and binds no viewer.
  - The issue body's `IssueTypeByID(owner ID, type ID)` (card 090's read): keyed by the issue's repository's owner, from the viewer-scoped issue read.
  - The `issue_types_cleared` system is apply-side, not a viewer read.
  - A private repository's issues stay a 404 to anyone who can't read it: every write starts from `s.issue` or `s.repo`.
- **Fidelity.**
  - `mise run fidelity`: total 0 unexplained across all scenarios and milestones. Milestone 2:

    ```text
      2 Issues: not met
          REST operations   65 in scope: 19 implemented, recorded 65 in 2022-11-28, 64 in 2026-03-10
          GraphQL           563 fields in scope, 87 implemented; 38 mutations, 3 implemented
          values            86838 compared: 34549 matched, 0 not implemented, 52119 fixable, 170 nothing to fix, 0 unexplained
          of which writes   22954 compared: 14666 matched (63.9%)
    ```

  - `WriteEffects` (own block): `issues/create` claims `issue_opened`, `lock`/`unlock` `issue_locked`/`issue_unlocked`, and `issues/update` only `issue_edited`, `issue_closed`, `issue_reopened`, `issue_reason_changed`, `issue_type_changed`, `issue_milestoned`, `issue_demilestoned`. Claiming the labels, assignees or `pr_*` types would leave out acts that `issues/add-labels`, `issues/add-assignees` and `pulls/update` (unimplemented) make in `pr-bumps` and elsewhere. A pull request's edit, close and reopen through `issues/update` work, but `pr-bumps` sends those through `pulls/update`.
  - The lab's `issues-rest` chapter now tells each version's labels and milestones (007 to 010, 347 to 350), bravo's comment on the locked issue (078, 418), and the bare issues 1 to 7 those rest on (left out of the replay, which makes them). The first milestone's due date is the one GitHub stored, 2027-01-30, a day before the one sent.
  - `TestWriteMovesToReplay` and `TestImplementedWriteAnswering501` now use a stub for `pulls/request-reviewers` and `remove-requested-reviewers` (pr-bumps 101, 109) on top of `WriteEffects`. Told and sent, it's the lab's act a second later that's refused, so that case now expects the replay to fail naming `pr_review_requested`.
  - Card 050's `causeM2` for `issues-rest` leaves out `issueWriteSteps` (`NotSteps`): the create, edit, state and lock sections, the type's set and clear (259, 260, 263) and the 404 reads (324 to 326, 650 to 652). The viewers' reads that find the issue (320 to 323, 647 to 649) stay under `causeM2`, because later unimplemented sections had commented on it, labelled it and reacted to it.
  - Declared in `declarations_091_issues.go`:
    - `causeFlagged`: admin's 404 for charlie's issues (020, 070, 360, 410).
    - New `causeBravoRefused` (unexplained): GitHub 404'd bravo's close of admin's issues (062, 402) and 422'd bravo assigning admin (040, 380), and the reads after show the twin's assignment and bump.
    - New `causeCreateBump` (unexplained): the create read a second later than its `created_at` (019, 359).
    - New `causeOAuthScopes404`: charlie's 404 in a hidden repository sent "" (028, 368).
    - Card 095's `causeMilestoneBump` for the milestone's `updated_at`.
    - The unknowns are in the new backlog idea `issue-write-unknowns`.
  - Card 033's `pr-bumps` milestone-bump declaration moved from step 70 to 69, the replayed milestoning, which the reads after now repeat.
- **Agreement: selection, sampling and skips changed: no.** The new `TestIssueWritesReadBackAcrossAPIs` sends every new write. A pull request's issue PATCHes and locks are compared across both APIs ("pull request", "pull request as an issue", "repository issues"). A plain issue's create, update and lock read back through REST only, because GraphQL serves no plain issue until card 093 and card 092's mutations aren't merged. Add the GraphQL half when 092/093 land. The bump test gains five card 091 cases. No entity, sampler or skip changed. mutants: run by the orchestrator at the end.
- **For card 092.** Use the same events: `issue_reason_changed` for a closed issue's new reason, `issue_type_changed` for `updateIssueIssueType`, and `checkAssignable` is the domain's. The `has_issues` 410 is REST-only (believed). prdomain's issue state keeps a deleted type's ID (only the projection clears it), which is harmless because new types get new IDs, but `issue_type_changed` to clear an issue whose type was deleted is accepted by the domain.
