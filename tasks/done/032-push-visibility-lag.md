# 032: Push visibility lag

Depends on: 029

Needs test org: no. The `push-lag` capture (2026-12-02).

## Goal

A push reaches its pull request in the twin after the delay GitHub shows, on both APIs, as a consistency setting that tests can set to 0.

## Context

Backlog: [push-visibility-lag](../backlog/push-visibility-lag.md). `push-lag` pushes three times through the contents API to sandbox-a PR #9 and reads the PR (REST, GraphQL, `/commits`) back to back for 8 s after each push, about four reads a second. From it, settle per field: when `head.sha`/`headRefOid`, `commits`, `changed_files`/`additions`, `updated_at` and `mergeable` change relative to the push's commit time and the contents API's response, and whether REST and GraphQL agree at each read. Earlier evidence: `pr-bumps` 151, 167, 176 and `review-decision` (about 1 s).

## In scope

Analyse the capture (write the numbers into docs/consistency.md), then model the lag as a visibility rule (a `push_visibility_delay` in `/_twin/consistency`, fixed in the tick, hidden at read time), set in the lab from the capture.

## Done when

- [x] `push-lag` steps match or are declared.
- [x] docs/consistency.md has the rule and its evidence.

## Outcome

A push now reaches its pull requests `push_visibility_delay` after it, on both APIs, as a consistency setting (0 by default). `mise run fidelity`, on main after 033, 038 and 039: push-lag 91.2% to 96.6%, pr-bumps 97.7% to 98.0%, review-decision 97.8% to 98.1%, merge-gate 96.3% to 96.5%, merge-ok 77.3% to 77.4%, forks 76.8% to 77.0%, total 95.5% to 95.8% (9,853 to 9,298 divergences), nothing unexplained. Turning the lag off in the lab leaves 566 unexplained.

The numbers ([consistency](../../docs/consistency.md#the-push-lag-captured)), with P the push's moment (the repository's `pushed_at`):

- `head.sha`/`headRefOid`, `commits`, `/commits`, `additions` and `updated_at` all moved together: old at P+1 in every read (push-lag ×3, pr-bumps ×2, merge-gate), new from P+2. REST and GraphQL never disagreed except by when they were read. `changed_files` stayed 1 (the same file).
- `updatedAt` was P+1 for four pushes and P+2 for four, never readable before P+2. The twin stamps P+2.
- `mergeable`: the old value until P+2, then `null`/`UNKNOWN`, known at P+3 for most pushes (push-lag's first two, merge-gate's head and second base push). Some took longer: P+4 and P+3 (merge-gate's first base move, push-lag's third), and 4 to 8 s for pr-bumps' Git Data pushes, review-decision and forks.
- Relative to the contents API's answer: the commit is dated in the push's second, and `pushed_at` is the commit's second or the answer's, about evenly.

Built:

- **The setting.** `push_visibility_delay` in `consistdomain`, `consistproj` and `story.Delays`.
- **The rule** (`prproj/lag.go`). `pull_git` keeps what a read before the push saw: the pulls row's new `before_` columns (head, merge base, counts, `mergeable` and `merge_commit_sha` as read then) and `pull_commits_before`/`pull_files_before`, until `before_visible_at`. `pullColumns`, `Files` and `Commits` read them while it is ahead of the clock. A second push in the window keeps the first's before state.
- **The bump** waits in the pending slot until the push arrives, at that moment. An at-once bump no longer clears a pending one later than itself, so a comment in the window doesn't lose the push's bump.
- **mergeable.** `movedAt` adds the lag for a push, to head and base moves alike. Both now use `mergeable_push_delay`, counted from the arrival, and a known conflict is hidden too (merge-gate 124), so card 031's "a known conflict stays known" exception is gone. A clean base move's new `merge_commit_sha` shows before the arrival as well (049).
- **Stale approvals** are dismissed with the arrival as their `updatedAt` (review-decision: the review's `updatedAt` equals the PR's after the push).
- **Lab**: `push_visibility_delay` 2 s, `mergeable_push_delay` 7 to 1 s. Contents API pushes are told at the repository's `pushed_at` (the commit's second or the answer's), not the answer's `Date`: push-lag (two pushes), merge-gate's first base move, merge-ok #3 and forks' second push moved a second earlier.
- `TestPushLag` and `TestPushLagIsOffByDefault`; `TestMergeableFollowsTheTestMerge` updated for the uniform push window.

Declarations: all nine of `declarations_032_push_lag.go` (push lag ×7, `pushed_at` ×2) are gone, and so are the push lag ones in `pullDeclarations` and `lagDeclarations` (pr-bumps 151 to 184 and review-decision 57, 106: head SHA, statuses, commits, additions, mergeable, times). One stays: pr-bumps 176, where the force push's `pushed_at` hadn't moved a second later. 031's `causeMergeWindow` goes from 4 declarations to 1 (forks 38). Five new `causeMergeable` ("the window varies") declarations are in `declarations_032_push_lag.go`:

- pr-bumps 172, 181;
- review-decision 57, 106;
- push-lag 039, the third push a second slower;
- merge-gate 051, 081, reads inside the second it flipped;
- push-lag 009, `null` on the first read since the open (believed: GitHub works `mergeable` out when asked).

Decisions:

- **One moment for everything.** The captures show every field moving together, so one setting covers them. The stamp is the moment it shows, P+2, rather than P+1 (half the captures), so `updatedAt` is never ahead of what a read can see.
- **One `mergeable_push_delay` for head and base pushes.** 1 s fits the most reads. A separate base window (2 s would fit 051) wasn't worth a setting on two reads.
- **Merges aren't lagged**: no capture reads a PR whose branch a merge moved. A merge into a base now hides `mergeable` for `mergeable_push_delay`, not `mergeable_delay` (believed).
- **Not hidden in the window** (in the doc): a dismissal's state, threads' `isOutdated`, a new review's commit, `refs/pull/N/head`. A delayed bump in the window is dropped. A non-push git change in the window shows with the push.

For later cards: 037 (forks). The fork's second push now reaches #11 2 s after 04:13:04, and its `mergeable` read at 38 is the only `causeMergeWindow` left. A push to a fork must still reach the base repository's pull requests through `runPullGit`'s scope, where `holdBefore` keeps their before state.

New backlog ideas: [push-window-state](../backlog/push-window-state.md) (what is still at once in the window, and a queue), [lazy-mergeable](../backlog/lazy-mergeable.md). The backlog card `push-visibility-lag` is done and removed.
