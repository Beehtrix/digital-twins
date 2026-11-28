# 013: updatedAt bump rules

Depends on: 010, 011

## Goal

Implement GitHub's rules for when a pull request's (and its children's) `updatedAt` changes, as a projection system.

## Context

Incremental syncs window on the PR's `updatedAt`, so these rules matter most. What's believed (see domain.md): every change to a PR or its children bumps the PR's `updatedAt`, except reactions on comments. These are beliefs until recorded against real GitHub.

## In scope

- A bump-rules system in the tick, driven by a table of event type → what it bumps, so each rule is visible in one place.
- Each rule marked known or believed, with its source, matching domain.md.
- Tests for each rule, observed through both APIs.

## Out of scope

- Recording the rules against real GitHub (backlog: fidelity).

## Done when

- [ ] Every event type has an explicit bump rule.
- [ ] `devbox run check` passes.
