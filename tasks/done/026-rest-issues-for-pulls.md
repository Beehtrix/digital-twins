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

## Outcome

Done 2026-12-01. `issues/get` and `issues/list-for-repo` serve a pull request as GitHub's issues API does ([REST pull requests](../../docs/rest-pull-requests.md#issues)), from a new capture, `scripts/capture/issues.sh` (`captures/20261201T093815Z-issues`, replayed as the `issues` scenario at 98.2%).

- **The body**: the issue's own ID (the pull's first child), the pull request's node ID, `pull_request` with `merged_at`, the reactions rollup, and `closed_by`. The projection gained `closed_by_id` (set on close and merge, cleared on reopen) and `total_comment_count`. Constants: `state_reason`, `type`, `issue_field_values` and `performed_via_github_app`.
- **The list**: GitHub's filters (`state`, `creator`, `assignee`, `labels`, `milestone`, `since`) and its 422s; sorts by created, updated and comments; and the cursor pagination GitHub's `Link` uses (`after`/`before`, its own msgpack cursor, no `first`/`last`). `mentioned`, `type` and `issue_field_values` answer not implemented.
- **Issue comments** gained `performed_via_github_app` and `minimized` (null), as GitHub sends them. A bot's comment answers not implemented for the App. GitHub sends no `pin`, so the twin doesn't either.
- **Fidelity**: total 88.3% → 94.7%, with 0 unexplained. The `issues/get`, `performed_via_github_app` and `minimized` buckets are gone. New declared causes are `sort=comments` ties and a milestone the lab can't delete; weak ETags, auto_init and async lags were extended to the new steps.
- **Agreement**: "pull request as an issue" and "repository issues" compare REST issues with GraphQL pull requests, reactions rollup included, for every viewer.
- `gen`'s trim learned arrays whose items are a oneOf of strings plus one object (issue labels).

Left: `sandbox-b` #1's `totalCommentsCount` reads 3 against the rule's 4, which card 027 investigates. The "REST issues include pull requests" consistency toggle stays in `more-consistency-toggles`.
