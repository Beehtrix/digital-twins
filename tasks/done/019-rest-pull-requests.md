# 019: REST pull requests

Depends on: 011, 017

## Goal

Serve the same pull request domain over REST from the same projection, with GitHub's pagination and representations.

## Context

Builds on the organisation domain's REST (011). See [domain.md](../../docs/domain.md) for the REST side of each entity and how it differs from GraphQL. Consumers may move between GraphQL and REST, so this is as important as card 018.

## In scope

- The REST endpoints for the PR entities in domain.md: pulls (list and get), files, issue comments, reviews, review comments, reactions, commits.
- `sort`/`direction`/`since` where GitHub supports them, on top of 011's pagination.
- Database IDs, node IDs and URLs consistent with GraphQL.
- Agreement: add PR entities to card 012's agreement tests (with 018).
- Tests against the base world.

## Out of scope

- Rate limit headers (backlog), conditional requests and ETags unless trivial.

## Done when

- [ ] Every REST PR endpoint listed in domain.md responds, or the Outcome lists what's deferred.
- [ ] `mise run check` passes.

## Outcome

Built, described in [docs/rest-pull-requests.md](../../docs/rest-pull-requests.md) (linked from AGENTS.md):

- **17 REST operations** (`service_pr.go`, `rep_pr.go`): pulls list and get, files, commits, requested reviewers, reviews (list, by ID, a review's comments), review comments (per pull request, per repository, by ID), issue comments (per pull request, per repository, by ID) and reactions (on the pull request, an issue comment, a review comment). Every field is modelled, derived from identity or a documented constant in `constants.go`; `fields.txt` gained dotted paths for inline objects and a `?` nullable marker (docs/rest-codegen.md). `Link` headers use `/repositories/{id}/...`, which the alias routes serve; files and commits are capped at 3000 and 250.
- **`prproj.Reader`** gained the REST reads (`read_rest.go`: comment lists by created or updated, either direction, with `since`, per pull request and per repository) shared with the GraphQL connections, plus a commit's tree and parents, a file's blob SHA and a milestone's issue counts. `PaginatePositions` honours `Offset`.
- **A bot's simple-user** is `slug[bot]` with `github.com/apps/<slug>` and the App avatar `/in/<id>`, for every domain; GraphQL's `Bot.avatarUrl` now uses the same URL (both observed).
- **Tests**: `rest/pr_test.go` (shapes, versions, parameters and their quirks, `Link`, visibility, files, commits, comment orders and `since`, 404s for IDs under the wrong path, reactions and bots, caps) and `prproj/read_rest_test.go`.
- **Agreement**: every PR entity now has its REST read; `pr_rest_test.go` adds the by-ID and repository-wide entities, which ask for every ID a list names. Differences declared: `crossRepository`, `listWithoutCounts` (now with `merged_by`), `botLogin`, `botReactionUser`; `TestRESTVersionsAgree` knows 2026-03-10 removes `merge_commit_sha` (docs/api-agreement.md). After each change step the suite now reads each entity's first variant in pages of 100 (the base world covers the rest); even so it takes about 2.5 minutes, up from 55 s.

**Observed on GitHub** (read-only, 2026-11-29, recorded in docs/rest-pull-requests.md): direction and sort quirks of each list, `since` inclusive with a fraction rounding up and a date accepted, the 422 text, an unknown reaction `content` ignored, `Link` forms, `requested_reviewers` unpaginated, the 404s for IDs under another pull request or repository, branch repositories without `permissions`, file URLs escaping the path as one segment and a removed file naming the base, the bot's URLs, and the review-comment shapes.

**Decisions**: `mergeable_state` is not served until card 014 (it needs `reviewDecision`); `merge_commit_sha` is null for an unmerged pull request (GitHub sends its test merge: a known divergence); `popularity` and `long-running` sorts are 501.

**Deferred** (backlog `rest-pull-request-extras`): `GET /issues/{n}` and its reactions rollup (so `PullRequest.reactionGroups` stays unmatched), the test merge SHA, `mergeable_state`, `rebaseable`, `stack`, the two sorts, `performed_via_github_app` and `minimized`, label `archived_at`, the deep-page cap, renames.

**For later cards**: 014 should serve `mergeable_state` alongside `reviewDecision`.
