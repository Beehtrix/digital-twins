# 037: Pull requests from forks

Depends on: 029

Needs test org: no. The `forks` capture (2026-12-02).

## Goal

A fork, and a pull request whose head is in a fork, read in the twin as `forks` shows.

## Context

Backlog: [pull-request-forks](../backlog/pull-request-forks.md). admin forks sandbox-a into `ghtwin-admin/sandbox-a` (`default_branch_only`; 202, then polled until 200), pushes a branch there and opens PR #11 (`head: ghtwin-admin:branch`, `maintainer_can_modify`). Reads as admin, alpha and anonymously: the fork (`fork`, `parent`, `source`, `forks_count`, `created_at`, `pushed_at`, its branches and commits), the source's `forks`, `/users/ghtwin-admin/repos`, GraphQL `isFork`, `parent`, `forkCount`, `forks`; the PR's `head.repo`, `head.label`, `isCrossRepository`, `headRepository`, `headRepositoryOwner`, `maintainerCanModify`, files and commits, and `?head=owner:branch`. A second push to the fork's branch, probed. After closing and **deleting the fork**: what the PR's head fields read.

## In scope

`repo_forked` (or the existing fork event, if there is one: check), a fork's branches and pushes, `pr_opened` with a head repository and the permission rule for it, both APIs' fork and head fields, and the deleted-fork case. Commits compared across repositories may use the existing git model (the fork shares objects with its source).

## Done when

- [ ] `forks` steps match or are declared.
- [ ] docs/domain-pull-requests.md and docs/domain.md describe forks as captured.
