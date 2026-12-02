# 034: Pending reviews, file comments and dismissals

Depends on: 029

Needs test org: no. The `review-extras` capture (2026-12-02).

## Goal

Pending reviews, file-level and multi-line review comments, deleting a pending review and dismissing a review behave in the twin as `review-extras` shows, on both APIs and for each viewer.

## Context

Backlog: [review-comment-extras](../backlog/review-comment-extras.md). sandbox-a PR #10 by alpha, probed (REST and GraphQL) as alpha and bravo after each step:

- bravo creates a review with no `event` and one line comment: `PENDING`, `submitted_at` null. bravo reads it; **alpha gets 404** for it. Its comments as bravo. What the PR's `reviews` lists, `reviewThreads`, `updatedAt` and `reviewDecision` show to each viewer.
- bravo submits it 5 s later as `COMMENT` with a new body: `submitted_at` set; `createdAt` against `submittedAt`, and the comment's times.
- admin's file-level comment (`subject_type: file`, `subjectType: FILE`, no line).
- admin's multi-line comment (`start_line` 3 to `line` 5).
- admin's pending review, then `DELETE`d (200 with the review): who saw it, and what remains.
- bravo's `REQUEST_CHANGES`, dismissed by admin with a message: `DISMISSED`, `reviewDecision` after, and the dismissal in the reads.

## In scope

Events (`review_started`/pending, `review_submitted` for a pending one, `review_deleted`, `review_dismissed` if not already there, file-level and multi-line comments), the projection and both APIs, including who may see a pending review. `updatedAt` bumps as captured.

## Done when

- [ ] `review-extras` steps match or are declared.
- [ ] docs/domain-pull-requests.md is updated with what is captured.
