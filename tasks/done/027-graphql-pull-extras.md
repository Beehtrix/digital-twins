# 027: GraphQL pull request extras

Depends on: 014, 018

Needs test org: recording `totalCommentsCount` and review body edits, if the captures don't settle them.

## Goal

The GraphQL pull request fields that review tools read most, which still answer `NOT_IMPLEMENTED`, resolve with GitHub's values, and review body edits are modelled.

## Context

The [fidelity replay](../../docs/fidelity.md) declares `latestReviews`, `latestOpinionatedReviews`, `lastEditedAt` (on pull requests, reviews, review comments and issue comments), `publishedAt` (review and issue comments), `totalCommentsCount`, `mergeStateStatus` and `Commit.pushedDate` as not implemented. It also declares "review body edits are not modelled". Taken from the backlog cards `graphql-pull-request-extras` and `review-body-edits`. Card 014's `reviews` system already computes the latest opinionated review per writer (`decision.go`).

## In scope

- `latestReviews` and `latestOpinionatedReviews(writersOnly)`, from the reviews system.
- `lastEditedAt` and `publishedAt` on each of those types, from the events that edit them.
- A `review_edited` event (author only, a submitted review) and its `updatedAt` effect as captured, through both APIs.
- `totalCommentsCount` (check the off-by-one on PR 9595 against a recording first) and `Commit.pushedDate` (deprecated on GitHub: record what it returns).
- `mergeStateStatus` from what the twin models (draft, `mergeable`, `reviewDecision` with branch rules), with the rest documented.

## Out of scope

The other extras left in the backlog card: reaction group nodes, `orderBy` variants, more `node(id:)` types, `timelineItems`.

## Done when

- [x] Each listed declaration is gone from the replay, or narrowed to a recorded root cause.
- [x] Fields are listed in `fields.txt` and covered by tests and the agreement tests where REST has the same data.

## Outcome

Done, from the existing captures (`pr-bumps`, `review-decision`); no new recording was needed.

- `latestReviews` and `latestOpinionatedReviews(writersOnly)`: `prproj.LatestReviews`, each reviewer's latest review (any state, the author left out) or latest standing approval or change request, newest first. `review-decision` 127 and 135 put an older review first in `latestReviews`; that is declared, as no rule fits it.
- `lastEditedAt` on pull requests (body edits only), reviews, review comments and issue comments; `publishedAt` is `createdAt`; `Commit.pushedDate` is null, as captured.
- A `review_edited` event (author only): it sets the body, `lastEditedAt` and the review's `updatedAt` at once, and bumps the pull request late, like a review. The lab replays bravo's 03:52:04 edit, and REST shows the new body.
- `totalCommentsCount`: a new `total_comments` system recounts only on the events that recount it on GitHub (an issue comment posted or deleted, a review with comments, a review comment deleted, a dismissal, a push). That explains both the PR 9595 off-by-one and `sandbox-b` #1.
- `mergeStateStatus`: `UNKNOWN`, `DIRTY`, `BLOCKED` or `CLEAN`, from `mergeable`, the base's rule and `reviewDecision`. `BEHIND`, `UNSTABLE` and `HAS_HOOKS` are not modelled.
- Fidelity rose from 94.7% to 95.6% (pr-bumps 94.9, review-decision 95.6, ties 95.3), with nothing unexplained.
