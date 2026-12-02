# 033: Repository lifecycle, empty repositories and default labels

Depends on: 029

Needs test org: no. The `new-repos` capture (2026-12-02).

## Goal

A repository the twin creates looks as GitHub's does from its first read: empty or auto-initialised, with GitHub's default labels; labels can be deleted; repositories can be deleted.

## Context

Backlog: [empty-repository-reads](../backlog/empty-repository-reads.md), [auto-init-commit-time](../backlog/auto-init-commit-time.md), [label-deletion-and-defaults](../backlog/label-deletion-and-defaults.md). What `new-repos` shows (admin, `ghtwin-lab/cap-empty-…` public and empty, `cap-init-…` private with `auto_init`):

- **Empty.** `branches` `[]`; `commits` 409 "Git Repository is empty."; `contents/` 404 "This repository is empty." with a `docs.github.com/v3/...` documentation URL; `readme` 404 "Not Found". GraphQL `isEmpty`, `defaultBranchRef` and `pushedAt` as captured. Read again 5 s later, and after a first commit through the contents API.
- **auto_init.** The README commit, its time against `created_at`, `updated_at` and `pushed_at` (the auto-init-commit-time card).
- **Default labels** on both, with ids, colours, descriptions and `isDefault` (GraphQL): the set every new repository gets.
- **Labels.** A label created and put on an issue with `bug`, then deleted: the issue loses it, `GET /labels/{name}` is 404, and the issue's `events` and `timeline` show what GitHub records. Whether deleting a label bumps the issue's `updated_at`.
- **Deletion.** After `DELETE /repos/…`, REST 404 for admin and alpha, GraphQL `NOT_FOUND`, and the org's repository list without it.
- The org's repository list and `totalCount` while both exist.

## In scope

Events and projection: default labels as a repository-creation system, `label_deleted`, `repo_deleted`, and the empty repository's reads; fix `pushed_at` and the auto_init commit time if the capture settles them. The lab's `auto_init` declaration in earlier scenarios may then go away: check.

## Done when

- [x] `new-repos` steps match or are declared, and the earlier `auto_init` and default-label declarations are removed where this fixes them.
- [x] docs/domain.md open questions 38 and the empty repository rule are updated.

## Outcome

`new-repos` replays at 79.3% (57.1% before), nothing unexplained; the total is 95.5% (94.3% on main before this card, as its docs say), the earlier ten 97.6% (97.0%). Every 033 declaration is gone, and so are the earlier `auto_init` and label ones (in `repoDeclarations`, `pullDeclarations`, `lagDeclarations`, `scopesDeclarations`, and 036's in `declarations_036_org.go`). Two new ones are left in `declarations_033_repos.go`, both found by modelling label deletion in `pr-bumps`: GitHub's bump for the deleted label was readable a second later, where the lab's `updated_at_delay` waits 10 s (step 67), and milestoning a pull request moved the milestone's own `updated_at` (step 70; the old label declaration had been hiding it). What `new-repos` still diverges on is not this card's: issue #1 (issues-domain), the `commits`, `branches`, `readme` and `contents` reads (repository-contents-api), and fields not implemented.

Built:

- **Set-up time.** GitHub finishes creating a repository about 2 s after `created_at` (`orgdomain.SetupTime`, a constant, not a consistency setting: captured 1 to 3 s over six repositories). `pushed_at` and `updated_at` start at that moment, push or none, so an empty repository's `pushed_at` is never null (`GET /repos` on one was a 500). The `auto_init` commit is dated then. The org module's bumps now take `MAX(updated_at, ?)`, so a settings change inside the window (the lab's `has_wiki` on a private repository) doesn't move `updated_at` back.
- **Default labels**: `prdomain.DefaultLabels()`, GitHub's ten, made by a `default_labels` system on `repo_created` (not `repo_forked`), IDs `ids.Child(seq, 1..10)` in alphabetical order, created 1 s after set-up, five a second, `is_default` set. `label_created`'s ID is now `ids.Child(seq, 1)` too. `"bug"` is gone from the base world's and the lab's own labels (it's a default now).
- **`label_deleted`** (triage): the domain drops the label from the repository and its pull requests; the projection marks it deleted, the bump table bumps its pull requests on the delayed path (captured), and a `deleted_labels` system purges it.
- **`repo_deleted`** (repository admin): the domain forgets the repository (its name is free again, and installations forget it); the projection deletes the `repos` row and everything else goes by `ON DELETE CASCADE`, added to every foreign key on `repos`, pulls and labels (036's `repo_invitations` and 031's `test_merges` too) (milestone references are `SET NULL`). Deleting a repository that has forks is refused (`ErrInvalid`): what GitHub does to the forks isn't modelled.
- **Reads**: `GET /repos/{o}/{r}/labels` and `/labels/{name}` (REST), `Repository.labels(orderBy)` (GraphQL, `query:` not implemented), compared by two new agreement entities. `contents/` with an empty path now routes to `repos/get-content` (still not implemented). Label `default` is the label's own, no longer a constant.
- **`head_ref_deleted` moves `pushed_at`** (`orgproj.RecordBranchDeleted`), as captured.
- **Base world**: dropping its explicit `bug` label (a default now) shifts later event sequences by one, so IDs derived from them move; 039's `gh-queries.json` had acme/api #1's node ID as a variable (`PR_kwAXNA`), now `PR_kwAXMw`.
- **Harness fix**: the normaliser read a label's `color` (`a2eeef`) as holding an ID and placeholdered the `2`; `color` is now kept as is, and `RecordingVersion` is 3 (every recording re-recorded; only `new-repos`' values changed).

Decisions are recorded in docs/domain.md ("Repository": causes, derived state; questions 4 and 38 answered, 39 asks about a fork's labels), docs/domain-pull-requests.md ("Labels and milestones"), docs/projection.md ("Deleting a repository"), docs/pull-request-events.md (systems) and docs/event-log.md.

For the later cards:

- **037**: a fork gets no default labels (believed; question 39). A fork can be deleted, but a repository with forks can't: if 037 lets a PR's head be in a fork, deleting the fork has to deal with the PR (GitHub keeps the PR, its head repository null: believed), so the PR's head repository reference should be `ON DELETE SET NULL` and the domain should let it go. The forks chapter now deletes the fork (`dec2(4, 13, 17)`).
- **036 and others**: any new table that references `repos`, `pulls` or `labels` must say `ON DELETE CASCADE` (or `SET NULL`), or `repo_deleted` fails on the foreign key.
- **032**: `RecordBranchDeleted` sits beside `RecordPush`; if 032 changes what a push sets `pushed_at` to, a branch deletion may want the same.

Backlog: [milestone-deletion-bumps](../backlog/milestone-deletion-bumps.md) is new (milestone deletion, which shared label-deletion-and-defaults, and the milestoning bump). [repository-contents-api](../backlog/repository-contents-api.md) gains the empty repository's captured answers. empty-repository-reads, auto-init-commit-time and label-deletion-and-defaults are done and removed.
