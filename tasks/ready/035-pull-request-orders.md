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
