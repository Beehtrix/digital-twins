# 014: Review decision rules

Depends on: 010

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

- [ ] Tests cover approve, request changes, comment-only, dismissal, re-review, and stale approvals.
- [ ] `devbox run check` passes.
