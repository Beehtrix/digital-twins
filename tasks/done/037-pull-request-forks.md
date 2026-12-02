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

- [x] `forks` steps match or are declared.
- [x] docs/domain-pull-requests.md and docs/domain.md describe forks as captured.

## Outcome

`forks` went from 77.0% to 92.4% (total 95.8% to 96.1%, on main after card 032), with nothing unexplained. The two causes in `declarations_037_forks.go` (a PR whose head is in a fork, and a fork's own fields) are modelled, and their declarations are gone. The lab's stand-in head is gone too: `lab/forks.go` opens #11 from the fork itself (`PR.HeadIn`, `PR.MaintainerCanModify`). What the file still declares:

- the nested fields of a fork's `parent` and `source` that `fields.txt` cuts (`size`, `license`, `allow_forking`, `web_commit_signoff_required`, `pull_request_creation_policy`), under `causeNested`;
- the weak ETag on the pull request list at step 33.

What was built:

- **Organisation domain**: `repo_forked` takes `default_branch_only`. `Domain.OnForked` lets the pull request domain copy branches. `Network` walks up to a network's root. `RepoInfo` has `FullName` and `OwnerIsOrg`.
- **Pull request domain**:
  - `pr_opened` takes `head_repo` and `maintainer_can_modify`. A cross-repository head needs read on the base and read on the fork. The fork must be in the base's network and must have the branch. `maintainer_can_modify` is refused on a same-repository head and on an organisation's fork.
  - The head's commits are fetched into the base (`gitmodel.Store.Fetch`, GitHub's `refs/pull/N/head`) on open, on reopen and on each push to the fork's branch. Commits, files, the merge base, the test merge and the merge therefore all work in the base.
  - A push to the fork's branch moves the PR. Someone with write on the base may push there when the PR allows maintainers to modify it.
  - `head_ref_deleted` is refused for a fork's head.
  - A PR whose fork is deleted keeps its head and can't be reopened.
  - The duplicate-PR check compares head repositories, so `dave/api:feature` and `acme/api:feature` can both be open.
- **Projection**:
  - `pulls.head_repo_id` references `repos` `ON DELETE SET NULL`.
  - `pulls.head_owner_id` keeps the owner after the fork is deleted, and `pulls.maintainer_can_modify` holds the flag. The `pulls_by_head` index is new.
  - A fork copies its source's branches and their commits.
  - Head-branch scopes (pushes, stale approvals, bumps, test merges, comment totals) match on `head_repo_id`.
  - A fork has `has_issues` false (captured).
  - `Reader.Forks` is new.
  - `prproj.Pull` gains `HeadRepository` (nil once the fork is deleted or if it is hidden), `HeadOwner`, `IsCrossRepository` and `MaintainerCanModify`. `PullQuery.HeadOwner` is new.
- **REST**:
  - `GET /repos/{o}/{r}/forks` (`sort` `newest`/`oldest`; `stargazers` and `watchers` answer 501).
  - `head.repo` can be null (gen now makes a `?` on a `$ref` property an `allOf` of the component with `nullable`). `head.label` and `head.user` are the fork owner's.
  - `maintainer_can_modify` is the PR's flag; the constant is gone.
  - `?head=owner:branch` filters on the head repository's owner.
  - A fork's `parent` and `source` carry no `permissions` (captured).
- **GraphQL**: `Repository.forkCount`, `Repository.forks`, `PullRequest.headRepositoryOwner` and `PullRequest.maintainerCanModify`. `isCrossRepository` and `headRepository` now read the projection; their constants are gone from `convert_pr.go`.
- **Tests**:
  - `prdomain/fork_test.go`: the fork's PR, pushes by the author, a maintainer and a reader, the deleted fork, fork branches, and the rejections.
  - Agreement: the `repository forks` entity; `forks_count`/`forkCount`, `head_owner` and `maintainer_can_modify` columns; and a change step that opens a PR from the fork.
- **Docs**:
  - domain-pull-requests.md has a new section, "Pull requests from forks".
  - domain.md: the fork row, the fields, and question 39 answered except labels.
  - Also updated: rest-pull-requests.md, graphql-pull-requests.md, rest-organisation.md, graphql-organisation.md, pull-request-events.md, event-log.md, projection.md, rest-codegen.md, api-agreement.md and fidelity.md.
  - Backlog: `pull-request-forks` is done and deleted. [fork-lifecycle-extras](../backlog/fork-lifecycle-extras.md) holds what is left.

Decisions (believed, labelled in the code):

- **Read on the base is enough to open a PR from a fork**, and **a maintainer with write on the base may push** when `maintainer_can_modify` is set. Both come from GitHub's docs; the capture's author was an admin and no maintainer pushed.
- **Refusals:**
  - `maintainer_can_modify` on an organisation-owned fork or on a same-repository head is refused (from GitHub's docs).
  - A fork outside the base's network is refused.
  - Reopening after the fork is deleted is refused.
- **A fork has no labels.** The capture didn't read them.
- **`Repository.forks`:** `affiliations`, and `ownerAffiliations` other than the default, are "not implemented". It defaults to oldest first.
- **After the fork is deleted:**
  - `maintainer_can_modify` reads false on REST (captured).
  - GraphQL's `maintainerCanModify` also reads false (believed: the capture didn't ask).
  - `isCrossRepository` stays true and `headRepositoryOwner` keeps the owner (captured).

For card 041:

- `PullRequest.headRepositoryOwner` is served on GraphQL, and REST has the same owner as `head.user` and `head.label`. Both come from `prproj.Pull.HeadOwner` (an `orgproj.Actor`), which outlives the fork.
- `maintainerCanModify` (GraphQL) and `maintainer_can_modify` (REST) are both served.
- `Pull.HeadRepository` is nil when the fork is gone, and `Pull.IsCrossRepository` is `head_repo_id IS NOT repo_id`.

Rebased onto main after card 032. A head move now goes through `Domain.moveHead`, which replaces 032's `repoState.dismissStale`; it re-fetches a fork's head and dismisses stale approvals. In the projection, the push-lag bumps and stale dismissals match `head_repo_id`. A merge into a fork's branch moves the pull requests from it too (believed; not captured): their heads are fetched again (`fetchForkHeads`) and their scope recomputed. The lab's second fork push is at 04:13:04, following 032's rule that a contents push lands at `pushed_at`.
