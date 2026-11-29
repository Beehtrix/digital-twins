# 018: GraphQL pull requests

Depends on: 010, 017

## Goal

Serve the pull request domain over GraphQL from the projection: the core fields from domain.md and their connections, with GitHub's pagination, ordering and caps.

## Context

Builds on the organisation domain's GraphQL (010): the same cursors, caps and viewer rules, applied to PRs. See "API layer" in [AGENTS.md](../../AGENTS.md) and [domain.md](../../docs/domain.md). Fields outside the core stay "not implemented".

## In scope

- `repository.pullRequests` (with `orderBy`, `states` and so on), `repository.pullRequest`, and PRs through `node`/`nodes`.
- The PR's connections: labels, files, comments, reviews, review threads and their comments, reactions and reactors, commits.
- Visibility: PRs follow their repo's visibility for each viewer.
- Agreement: add PR entities to card 012's agreement tests.
- Tests against the base world, including paging through a nested connection while events are appended between pages.

## Out of scope

- Rate limit and query cost headers and fields (backlog), and the full bump rules (013).

## Done when

- [ ] Every core PR field and connection in domain.md resolves, or the Outcome lists what's deferred.
- [ ] A realistic incremental-sync query (PRs windowed on `updatedAt`, with nested reviews, comments, review threads and commits, as in the [initial brief](../../docs/initial-brief.md)) runs against the twin without errors.
- [ ] `mise run check` passes.

## Outcome

Built, described in [docs/graphql-pull-requests.md](../../docs/graphql-pull-requests.md) (linked from AGENTS.md):

- **`prproj.Reader`** (`internal/projection/prproj/read*.go`), the reads REST (019) will share: pull requests by number, ID and listing (states, labels, base, head, created and updated orders), and labels, files, commits, parents, issue comments, reviews (states, author), threads and their comments, a review's comments, reactions and reaction groups, assignees and review requests, each by ID too. Visibility is decided once, through `orgproj` (`ViewerJoin`, `RepoVisible`, `ViewerKey` are now exported); a hidden pull request and anything on it is `ErrNotFound`, as a missing one. `authorAssociation` and a review comment's current place in the diff are computed on read.
- **Pagination**: `projection.Paginate` takes a second sort key (`Spec.Key2`, for reviews' `[submittedAt, createdAt, id]`), and `projection.PaginatePositions` serves GitHub's positional cursors (files, commits, labels, assignees, parents), with its `before`/`after` window rule.
- **GraphQL**: `resolver_pr.go`, `convert_pr.go` and about 270 new lines in `fields.txt`: `Repository.pullRequest(s)`, `node`/`nodes` for pull requests, reviews, review comments, threads and issue comments, and every core field and connection in docs/domain-pull-requests.md. A generic `plainConn` builds the generated connection types. `ids.ParseCommitNode` and the review request kind were added.
- **Tests**: `prproj/read_test.go` (visibility by every route for every viewer, listings, counts against the connections, associations, comments in the diff, cursors) and `graphql/pr_test.go` (scalars, every connection, argument errors, lazy cursor errors, cursor shapes, positional and keyed paging while events are appended, a reply arriving between pages of a thread's comments, the card's incremental sync query run three times, visibility, nodes, not-implemented cases, constants).
- **Agreement**: the GraphQL half of ten PR entities (`pr_entities_test.go`); with no REST yet, `checkGraphQLAlone` checks each column resolves and visibility follows the repository. `PullRequest` is now in `gqlChecked`. docs/api-agreement.md has the TODO for 019.

**Observed on GitHub** (read-only, recorded in docs/domain-pull-requests.md): `labels` is a union (any label), `labels: []` keeps none and `states: []` keeps all; `messageHeadline` keeps a 70-character line whole. The previous run observed cursor kinds and shapes, lazy cursor errors, thread lines, reaction groups and headlines, already in the docs.

**Decisions**: `reviewDecision` is null without a review rule (observed) and `NOT_IMPLEMENTED` naming card 014 with one, rather than a guessed value; `mergeable` is `UNKNOWN` until seeded and for merged pull requests; constants true for every model state (`isCrossRepository`, `Label.isDefault`, `subjectType`) are named functions that `TestPullRequestConstants` guards; unsupported orderings and `skip` are `NOT_IMPLEMENTED`.

**Deferred** (backlog `graphql-pull-request-extras`): `latestReviews`, `latestOpinionatedReviews`, reactors and users beyond `totalCount`, `totalCommentsCount`, `mergeStateStatus`, `timelineItems`, `COMMENTS` and comment orderings, node IDs of labels, milestones, review requests, reactions and commits, and the cursor-error shape when `pageInfo` is selected.

**For later cards**: 014 replaces `prproj.Reader.ReviewDecision`'s interim and unblocks `reviewDecision` under a rule (the base world's `acme/api` has one, so the sync query leaves it out). 019 fills in `rest` for the PR entities and reuses the Reader. The agreement suite now takes about 55 s, up from about 20 s.
