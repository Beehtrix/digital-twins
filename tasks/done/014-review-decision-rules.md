# 014: Review decision rules

Depends on: 018

## Goal

Compute `reviewDecision` (and related derived review state) the way GitHub does.

## Context

`reviewDecision` depends on the latest substantive review per reviewer, dismissals, stale approvals after new commits (when the repo dismisses them), and whether reviews are required. See domain.md for what's known and believed.

## In scope

- A projection system computing `reviewDecision` per PR, and the per-review state it depends on.
- The repository settings it depends on, as events (e.g. required reviews, dismiss stale approvals).
- Tests through GraphQL, and REST where it's exposed.

## Out of scope

- Branch protection beyond what `reviewDecision` needs; mergeability (backlog).

## Done when

- [x] Tests cover approve, request changes, comment-only, dismissal, re-review, and stale approvals.
- [x] `mise run check` passes.

## Outcome

**Built**: a `reviews` system in `internal/projection/prproj/decision.go`, after `counts` and before `updated_at`, run for every event (a reviewer's permission, which the organisation domain changes, decides whether their review counts). On a push it dismisses the approvals made stale under a rule with `dismiss_stale_reviews` (state `DISMISSED`, `updated_at` the push's time, no message or actor); then it recomputes `pulls.review_decision` for every pull request from each writer's latest approval or change request, the base branch's required count and `repo_permissions`. `prdomain`'s `CommitsPushed.apply` marks the same approvals dismissed in its index, so dismissing a stale approval again is refused. GraphQL `PullRequest.reviewDecision` now serves the column; the interim `NOT_IMPLEMENTED` and `ErrReviewDecisionUnknown` are gone. The existing `review_rule_set` event already carried the settings it needs.

**Tests**: `decision_test.go` replays the `review-decision` capture step by step (comment-only, approve, request changes, comment after a change request, re-review, a push with and without stale dismissal, the rule raised to two and lowered, a manual dismissal, a close), the no-rule captures (null, then the verdict, a dismissal, a merge), a reader's approval counting only once given write, and a stale approval refused a second dismissal. `TestBaseWorldReviewDecisions` and the GraphQL tests check the base world (api#3 `REVIEW_REQUIRED`: bob's approval went stale and dana's doesn't count). The agreement bump test now expects the push to api#3's head to bump dana's stale approval.

**Decisions** (believed, listed in docs/domain-pull-requests.md "Review decision"): only reviewers with write count, by their permission now; a rule of 0 approvals is no rule for the decision; stale dismissal only on a push to an open pull request's head; closed and merged pull requests keep following their reviews and rule. Rule 4 as captured (an approval without a rule gives `APPROVED`) replaces 018's interim, which returned null.

**Deferred**: REST `mergeable_state` and GraphQL `mergeStateStatus` need mergeability modelled further (draft, behind), not only the decision, so they stay unserved (rest-pull-request-extras). `latestOpinionatedReviews` is not served (graphql-pull-request-extras). A merge under an unmet rule is still allowed: new backlog idea `merge-review-gate`.
