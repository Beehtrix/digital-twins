# 098: Issue and label search, and GraphQL search

Depends on: 093, 095

Needs test org: no. Both operations are recorded in both versions; how long the index lags is measured once there, and more samples would firm up the delay.

Shared files: `internal/github/rest/service_search.go`, `internal/projection` search reads (card 071's), a new `graphql/resolver_search.go`, `internal/eventlog/consistdomain` and `consistproj` (a search delay), `operations.txt`, `graphql/fields.txt`, `accepted_scopes.txt`, `accepted_permissions.txt`, `typePermissions`, a new `declarations_098_search.go`. Card 097 runs beside this one and touches issue links.

## Goal

`GET /search/issues`, `GET /search/labels` and GraphQL `search(type: ISSUE)` answer as recorded, with the qualifiers consumers use, the result caps, and the index lagging writes as a consistency setting.

## Context

- Recorded: `issues-rest`'s "search (the index lags writes)" (both versions), `issues-graphql`'s `search(type: ISSUE)`.
- Card 071 built user and repository search (`service_search.go`, [REST organisation](../../docs/rest-organisation.md), `declarations_071_search.go`): the query parser, `total_count`, `incomplete_results`, the 1,000-result cap, the search rate-limit resource, and best-match order among equal scores declared as nothing to fix. Reuse it.
- [search-extras](../backlog/search-extras.md) asks whether search lags writes; the issue capture shows it does. Model it as a `/_twin/consistency` delay ([consistency](../../docs/consistency.md)), off by default (card 088 pointed the backlog card's search-lag item here).

## In scope

- `search/issues-and-pull-requests`: the qualifiers card 093's filters already compute (`repo:`, `org:`, `user:`, `is:issue`/`is:pr`, `is:open`/`is:closed`, `state:`, `author:`, `assignee:`, `mentions:`, `label:`, `milestone:`, `no:`, `type:`, `in:title,body,comments`, `created:`, `updated:`, `closed:`, `comments:`, `reason:`), `sort` and `order`, free text against title and body (believed tokenising: words, case-insensitive), the `pull_request` object on pull requests, `score`, and not implemented for any qualifier the twin doesn't model (named in the error). The 422 for a query GitHub refuses, as recorded (`is:issue` or `is:pr` required since 2025, believed: check the recording).
- `search/labels` (`repository_id`, `q`, `sort`, `order`): name and description matches, `score`.
- GraphQL `Query.search` with `type: ISSUE` (and `ISSUE_ADVANCED` if the recording sends it), `SearchResultItemConnection` (`issueCount`, the other counts as GitHub gives them for an issue search, `issueSearchType`, `lexicalFallbackReason`, `nodes`, `edges`, `pageInfo`) and `SearchResultItemEdge`. Other `type`s stay not implemented.
- A search delay in `/_twin/consistency`: a write becomes searchable N seconds after its tick (0 by default), set by the lab to what the recording shows.

## Out of scope

- Commit and code search (milestone 3 and later). `textMatches` (later).

## Done when

- [ ] Both REST operations and `Query.search` for issues are implemented; their recorded steps replay and match, or each remaining divergence is declared with its cause.
- [ ] The search delay is documented and tested.
- [ ] No new unexplained divergence, and `mise run verify` passes.
