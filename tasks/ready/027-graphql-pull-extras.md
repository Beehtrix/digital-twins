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

- [ ] Each listed declaration is gone from the replay, or narrowed to a recorded root cause.
- [ ] Fields are listed in `fields.txt` and covered by tests and the agreement tests where REST has the same data.
