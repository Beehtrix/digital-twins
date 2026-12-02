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

- [ ] `new-repos` steps match or are declared, and the earlier `auto_init` and default-label declarations are removed where this fixes them.
- [ ] docs/domain.md open questions 38 and the empty repository rule are updated.
