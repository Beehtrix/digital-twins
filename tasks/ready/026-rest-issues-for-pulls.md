# 026: REST issues for pull requests

Depends on: 019, 023

Needs test org: recording `issues/get` and the issue list for pull requests, if the captures don't cover enough of them.

## Goal

A pull request read through REST's issues endpoints is what GitHub returns: the issue `id`, the PR's `node_id`, the `pull_request` object, comment counts, labels and the reactions rollup. The repository issue list includes pull requests the way GitHub's does.

## Context

`not implemented: issues/get` is the largest single bucket in the [fidelity replay](../../docs/fidelity.md) (2613 divergences in `ties`, `pr-bumps` and `review-decision`). Consumers read pull requests through the issues API for labels, reactions and comment counts. Taken from the backlog card `rest-pull-request-extras`. The issue comment fields `performed_via_github_app` and `minimized` (554 divergences each) come with it. The "REST issues include pull requests" toggle is in `more-consistency-toggles`.

## In scope

- `GET /repos/{o}/{r}/issues/{n}` for a pull request, and `GET /repos/{o}/{r}/issues` listing pull requests with `pull_request`, with its filters, sorts and pagination as GitHub documents them, to the extent the domain models them.
- The issue's `reactions` rollup, so the agreement tests can compare it with GraphQL's `reactionGroups`.
- `performed_via_github_app` and `minimized` on issue comments, modelled or a documented constant.
- Issues that aren't pull requests stay out of scope: say how the list answers when only pull requests exist.

## Out of scope

The issues domain itself (plain issues, their events and timelines).

## Done when

- [ ] The `issues/get`, `performed_via_github_app` and `minimized` divergences are gone from the replay, or each is narrowed to a recorded root cause.
- [ ] Agreement tests compare REST issues with GraphQL pull requests.
