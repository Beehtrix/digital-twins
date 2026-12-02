# 035: Pull request orders and the deep-page cap

Depends on: 029

Needs test org: no. The `pr-orders` capture (2026-12-02).

## Goal

The pull request orders the twin answers "not implemented" for today, and the REST deep-page cap, behave as GitHub's.

## Context

Backlog: [rest-pull-request-extras](../backlog/rest-pull-request-extras.md), [graphql-pull-request-extras](../backlog/graphql-pull-request-extras.md). Read-only, as alpha:

- REST `GET /pulls?state=all` with `sort=popularity` and `sort=long-running`, each direction, `per_page=3`, on sandbox-a and sandbox-b, and page 2. Work out the order rule from the data (popularity: comments and reactions? long-running: open time?); if it can't be determined, keep 501 and say why.
- GraphQL `pullRequests(orderBy: COMMENTS | CREATED_AT | UPDATED_AT)` each direction, two pages each: the cursors (`cursor:v2:` with `[count, id]` for COMMENTS was seen before) and how ties order.
- GraphQL `PullRequest.comments(orderBy: {field: UPDATED_AT})` on #6 (101 comments), two pages each direction.
- **The deep-page cap** on `cli/cli`'s issue comments: `per_page=1` pages 300 to 30000 are 200 (with `Link`); page 30001 and 100000, and `per_page=100&page=301`, are 422 "In order to keep the API fast for everyone, pagination is limited for this resource." Check the `last` link on page 1. `pulls?per_page=100&page=1000` is 200 with a `prev` link and no rows: a different rule for pulls.

## In scope

The orders and the cap as captured, on both APIs, with tests at the boundary (the cap needs a story with enough rows, or a unit test of the rule). The cli/cli steps can't replay against the lab: test the rule directly and keep them skipped or declared.

## Done when

- [ ] `pr-orders` sandbox steps match or are declared.
- [ ] docs/rest-pull-requests.md and docs/graphql-pull-requests.md say what is captured.

## Outcome

The REST sorts, the GraphQL orders and the deep-page cap are served as `pr-orders` shows them. `pr-orders` went from 45.9% to 95.6% (0 unexplained) and the total from 87.8% to 91.8%; every sandbox step matches or is declared under an earlier cause.

- **REST `sort=popularity`** is by `comments`, the issue comment count, and **`sort=long-running`** by `created_at`, each then by ID in the same direction, both ascending by default (page 2 without a `direction` continued ascending). The data settles popularity: `sandbox-a` #2 has 8 in `totalCommentsCount` (review comments and reviews) and 0 issue comments, and sorts with the 0s, and the ties at 0 and 1 break by ID. No pull request had a reaction, so whether reactions count is unseen (believed not, as the docs say "comments"). Long-running gave `created`'s order exactly and listed every pull request. **A call:** GitHub's docs say it keeps only those open more than a month with recent activity, and the capture had none open, so the twin keeps every pull request; that is believed, and in the backlog. Nothing is left 501. `prproj.SortIssueComments` is the new order. The issue list's `sort=comments` keeps its `totalCommentsCount` order (card 026): the two counts differ.
- **GraphQL `pullRequests(orderBy: COMMENTS)`** orders by `comments.totalCount`, ties by ID. Its cursors are `[null, id]`, and GitHub's page after one is empty (no edges, `hasNextPage` and `hasPreviousPage` false, null cursors, `totalCount` kept) in all four captured cases. `countless.go` copies that over the keyset listing. Believed: `before` such a cursor is empty too, and a cursor of another order is `INVALID_CURSOR_ARGUMENTS`. **`PullRequest.comments(orderBy: UPDATED_AT)`** is a keyset `[updatedAt, id]` (`PullIssueComments` with `CommentsByUpdated`). Same-second ties break by ID in the direction. `CREATED_AT` and `UPDATED_AT` already matched.
- **The deep-page cap** (`deepPage` in `service_pr.go`) is on `issues/comments`: a page that starts at or past row 30000 is GitHub's 422 ("In order to keep the API fast for everyone, pagination is limited for this resource.", `https://docs.github.com/v3/#pagination`). Otherwise the `Link` counts at most 30000 rows, so page 1's `last` is 30000 at `per_page=1` and 300 at `per_page=100`, and the cap's page has no `next`. The `cli/cli` steps stay skipped. `TestDeepPageCap` (through the handler) and `TestDeepPageWindow` (the window and `Link` with a 33544-row total) test the rule. Believed: the rule for a `per_page` that doesn't divide 30000, that a short list 422s past the cap too, and that the other comment lists have no cap. `pulls?per_page=100&page=1000` was already right (200, `prev` and `last` at the last page).
- **Tests:** `internal/github/rest/orders_test.go`, `internal/github/graphql/orders_test.go` (on the base world) and `internal/world/orders_test.go`, which covers ties on `sync-window`: one comment on each of seven pull requests and five same-second comments on #6, through both APIs.
- **Declarations:** `declarations_035_orders.go` is deleted, with its line in `Declarations()`. Serving the sorts moved where three earlier causes first show in `pr-orders`, so I changed their steps: card 033's "deleting a branch moves GitHub's `pushed_at`" is now steps 8, 19 and 21 (it also covers `sandbox-b`, whose `pushed_at` merge-ok's last branch deletion moved), card 031's frozen `base.sha` added 19 and 23, and the weak ETag (`declarations_dec02.go`) added the newly replayed steps. When 033 models `pushed_at`, or 031 the frozen base, those `pr-orders` entries go with theirs.
- **Docs:** [REST pull requests](../../docs/rest-pull-requests.md#sorts-and-the-deep-page-cap), [GraphQL pull requests](../../docs/graphql-pull-requests.md#orders-captured), [the domain](../../docs/domain-pull-requests.md) and the [fidelity](../../docs/fidelity.md) table. In the backlog, [rest-pull-request-extras](../backlog/rest-pull-request-extras.md) and [graphql-pull-request-extras](../backlog/graphql-pull-request-extras.md) lose the items done here. Two items need a recording first: long-running with open pull requests, and the cap on the other lists.
