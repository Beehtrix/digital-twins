# 031: Merges, the review gate and mergeability

Depends on: 029

Needs test org: no. The `merge-gate` and `merge-ok` captures (2026-12-02).

## Goal

Merging a pull request through the twin behaves as GitHub does under a review rule, and `mergeable`, `mergeable_state`, `mergeStateStatus` and the test merge commit follow the base and head as the captures show.

## Context

Backlog: merge-review-gate, [more-consistency-toggles](../backlog/more-consistency-toggles.md) (P8), test-merge-commits, merge-conflict-detection (the three removed by this card), [rest-pull-request-extras](../backlog/rest-pull-request-extras.md). What the captures show:

- **The gate.** With one approval required and none given, `PUT /pulls/{n}/merge` is 405 "At least 1 approving review is required by reviewers with write access." for bravo (write) and for alpha (the author). An admin squash-merged with no approval (`enforce_admins` false): 200. With an approval, bravo's merge and rebase succeed.
- **Other refusals.** A wrong `sha` is 409 "Head branch was modified. Review and try the merge again."; an unknown `merge_method` 422 "Invalid request.\n\nnope is not a member of [\"merge\", \"squash\", \"rebase\"]."; a conflict 405 "Pull Request has merge conflicts" for everyone, admin included, approved or not, and it is checked before the review gate.
- **Success.** `{"sha", "merged": true, "message": "Pull Request successfully merged"}`; merging an already merged PR answers the same 200 again. `GET /pulls/{n}/merge` is 204 merged, 404 not.
- **States.** Just opened: REST `mergeable` null and `mergeable_state` `unknown` in the create response, then `true`/`blocked` about a second later; GraphQL `MERGEABLE`/`BLOCKED`/`REVIEW_REQUIRED` with a `potentialMergeCommit`. REST `merge_commit_sha` is that test merge.
- **Base moves.** After a commit to main, both APIs went `UNKNOWN`/null for about a second, then back with a **new test merge commit**, while `baseRefOid` and REST `base.sha` **didn't change**. A conflicting commit on main: `CONFLICTING`/`DIRTY`, `mergeable` false, no test merge commit and `merge_commit_sha` null. A head push that doesn't resolve the conflict stays dirty. `updatedAt` didn't move on base moves.
- The merged PRs' reads after each method (merge commit, squash, rebase): commits on main, events, the head branch still there.

The twin has `pr_merged` and a seeded mergeability event. Merge refusals need the review decision available to the command side (see merge-review-gate's note). `mergeable_push_delay` and `mergeable_delay` in [consistency](../../docs/consistency.md) are the visibility mechanism; base moves need to be a cause.

## In scope

- Mergeability computed from git (clean, conflict) instead of seeded, with a test merge commit whose SHA matches GitHub's where the inputs allow (it is a real merge commit: check the captured SHAs against `gitmodel`), recomputed on head and base moves.
- `mergeable_state` and `mergeStateStatus` for the states captured (`unknown`, `blocked`, `dirty`, `clean` if derivable), with `reviewDecision` and branch protection as inputs. Branch protection as a cause (`branch_protection_set`, `…_removed`) if the lab needs it.
- The merge command's refusals and successes as captured, as a validation layer in the domain (writes stay out of scope for the HTTP API unless the card's author decides otherwise; the lab and stories can append `pr_merged`).

## Out of scope

Write endpoints for merging over HTTP, unless cheap: say in the Outcome either way.

## Done when

- [x] The `merge-gate` and `merge-ok` steps match or are declared, with declarations removed for what this models.
- [x] docs/domain-pull-requests.md's mergeability section says what is captured.

## Outcome

Mergeability is computed from git instead of seeded: `mergeability_calculated` is gone. The mergeable system makes GitHub's test merge again on every move, and the merge command refuses as GitHub does. `mise run fidelity`: merge-gate 94.6% to 95.7%, merge-ok 76.6% to 77.0%, total 94.1% to 94.3% (on main after 030, 034, 035 and 036), nothing unexplained. The backlog cards `merge-review-gate`, `test-merge-commits` and `merge-conflict-detection` are done and removed.

Built:

- **git's three-way merge** (`gitmodel/merge3.go`). `MergeTrees` applies the whole-file rules (one side unchanged, both alike, delete against modify, binary, add/add), then xdiff's line merge (`mergeText`). Changes that overlap or touch form one region, which conflicts unless both sides agree. A merge's diff has **no indent heuristic**, unlike `git diff`: the first oracle run failed on that. `TestLineMergeMatchesGit` checks 600 random cases against `git merge-file`. `Store.TestMerge` and `TestMergeCommit` merge the head into the base's tip against their merge base. `PlanMerge` now uses the same merge, so a conflicting merge is `ErrConflict`, and a rebase cherry-picks with it.
- **The test merge** (`prproj/mergeable.go`, `runMergeability`, replacing `runMergeableTiming`). An open, a reopen, a new base, a head move or a base move (a push, or a merge into the branch) makes the test merge again. The result is stored in `test_merges` and `pulls.test_merge_sha`, and the system then sets `conflicting` and `mergeable_hidden_until`. While the PR is hidden, REST's `merge_commit_sha` reads `shown_merge_sha`, as captured:
  - null after an open or a reopen (pr-bumps 376);
  - the old SHA after a head push (push-lag 039) or after a base move into a conflict (merge-gate 082);
  - the new SHA at once after a clean base move (049, 051).

  A head push that leaves a known conflict leaves it known (125 on). `base.sha`/`baseRefOid` is the base's tip at the open (captured); believed: it is taken again on a reopen or a new base.

- **Reads.** REST `mergeable_state` (`prproj.Pull.MergeState`, GraphQL's `mergeStateStatus` in lower case, with `DIRTY` before `BLOCKED`, captured). REST `merge_commit_sha` is the test merge's SHA for an unmerged PR. GraphQL `potentialMergeCommit`, with its parents, is served too, and so is `GET /pulls/{n}/merge` (204 or 404, captured).
- **The merge command** (`prdomain/merge.go`). `PRMerged` takes `sha`, `commit_title` and `commit_message`. Its checks run in GitHub's order: method, already merged, not open, draft, `sha`, conflicts (an admin too), then the review gate (an admin bypasses it, the author doesn't). The gate reads `reviewDecision` from the domain's own `decision()`, which mirrors the reviews system's rules. The oracle test checks after every event that the two agree, and that the domain's conflicts match the projection's `conflicting`. `MergeRefusal` maps each refusal to GitHub's status and message. `TestMergeRefusals` and `TestMergeGateAllows` cover the captured cases directly, since the replay skips writes. `PlanMerge` composes GitHub's messages:
  - merge commit: authored by the merger, committed by GitHub;
  - squash: authored by the PR's author, committed by GitHub, with `(#n)`;
  - rebase: committed by the merger.

  merge-ok #3 now merges with its captured commit title (`story.PR.MergeAs`).

- **Lab**: the seeded mergeability acts are gone, and `mergeable_delay` is now 3 s: GitHub read null at +2 s and was known by +3 s after `created_at` (pr-bumps 009, merge-gate 008 and 009, bump-timing 008).

Decisions:

- **No HTTP merge endpoint.** The twin has no write path yet, so it isn't cheap. `MergeRefusal` is ready for it: backlog [merge-endpoint](../backlog/merge-endpoint.md).
- **Test merge SHAs are the twin's own.** I brute-forced GitHub's `fbe3cc3` over unsigned candidates and found no match: tree, parents, alpha or GitHub as author and committer, time zones, ±60 s. It is believed signed. The replay binds SHAs one to one, so the twin's real merge commits of the same parents and tree match wherever GitHub's change when the twin's do. Recorded in [Mergeability](../../docs/domain-pull-requests.md#mergeability).
- `rebaseable` stays unserved: no rule shows in the captures. A rename in a merge isn't detected (believed rare): a renamed and changed file conflicts.

Declarations: the earlier `causeTestMerge` line, both `causeBaseFrozen` and `causeMergeableBase` are removed. Left in `declarations_031_merges.go`:

- `causeMergePush` (merge-ok 23: the merge reaches the base a second before `merged_at`);
- `causeMergeWindow`, 4 declarations. `mergeable_state` and `merge_commit_sha` diverge wherever `mergeable` already diverged for a push's timing (push-lag, pr-bumps 151/153/167/176, forks 38). The same goes for merge-gate 049 and 080 (REST still had the old `mergeable` in the second after main moved) and 124 (GraphQL `UNKNOWN` once after a head push that kept the conflict).

For the later cards:

- **032**: the time a move reaches a PR's test merge is `movedAt` in `prproj/mergeable.go`, the event's time today. A push lag shifts it there, for head and base moves alike, and should clear most of `causeMergeWindow`.
  - After a clean base move, the new SHA is shown at once. After a head move, the old SHA is shown until the delay ends.
  - push-lag knew `mergeable` 2 to 3 s after each push, where pr-bumps took up to 6 s. The lab's 7 s `mergeable_push_delay` is a compromise.
  - merge-gate 124 suggests a short `UNKNOWN` even for a known conflict once the push lands.
- **037**: `testMerge` takes the head through `PullRange` in the base repository. A fork's head needs the fork's store, or both histories in one store, for `TestMergeCommit` and for `prdomain`'s `conflicts`/`planMerge`.
- **Any card** still calling `story.PR.Mergeability` or appending `mergeability_calculated` must drop it: the event type no longer exists. Seeds were regenerated.

New backlog ideas: [test-merge-refs](../backlog/test-merge-refs.md) (`refs/pull/N/merge` in clones), [merge-endpoint](../backlog/merge-endpoint.md).
