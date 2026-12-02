# 031: Merges, the review gate and mergeability

Depends on: 029

Needs test org: no. The `merge-gate` and `merge-ok` captures (2026-12-02).

## Goal

Merging a pull request through the twin behaves as GitHub does under a review rule, and `mergeable`, `mergeable_state`, `mergeStateStatus` and the test merge commit follow the base and head as the captures show.

## Context

Backlog: [merge-review-gate](../backlog/merge-review-gate.md), [more-consistency-toggles](../backlog/more-consistency-toggles.md) (P8), [test-merge-commits](../backlog/test-merge-commits.md), [merge-conflict-detection](../backlog/merge-conflict-detection.md), [rest-pull-request-extras](../backlog/rest-pull-request-extras.md). What the captures show:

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

- [ ] The `merge-gate` and `merge-ok` steps match or are declared, with declarations removed for what this models.
- [ ] docs/domain-pull-requests.md's mergeability section says what is captured.
