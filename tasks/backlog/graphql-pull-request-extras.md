# GraphQL pull request extras

Needs test org: for the items marked "record first".

Left `NOT_IMPLEMENTED` by card 018 ([GraphQL pull requests](../../docs/graphql-pull-requests.md#not-implemented)), roughly by how often consumers ask:

- `latestReviews` and `latestOpinionatedReviews(writersOnly)`: card 014's `reviews` system computes the latest opinionated review per writer in `decision.go`; serving them means a read of it (and `latestReviews` is unsettled, see domain-pull-requests.md).
- `reactionGroups { reactors, users }` beyond `totalCount` (nodes, pages), and `viewerHasReacted`.
- `totalCommentsCount` (the off-by-one on PR 9595 needs a recording first), `mergeStateStatus`.
- `pullRequests(orderBy: COMMENTS)` and `comments(orderBy: UPDATED_AT)`: record their cursors under change first (`[null, id]` was seen for COMMENTS).
- `node(id:)` for labels, milestones, review requests, reactions, commits and PR commits.
- A cursor error when `pageInfo` is selected: GitHub nulls the connection and puts the error at `pageInfo`'s first field; the twin fails the connection (`connection.go`).
- `timelineItems`, once the timeline's events exist.
