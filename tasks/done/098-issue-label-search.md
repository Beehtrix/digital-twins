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

## Outcome

Done 2026-12-10, offline from `captures/` and the specs. Needs test org (left): the issue search's lag (how many seconds a new issue takes to be found, and what an edit looks like in the meantime: the recordings show none), an anonymous caller's searches (`issues-rest`' anonymous steps were never recorded for either operation), a pull request, a closed or merged issue and a milestone or assignee among the results, the sorts but `comments`, `text-match`, what the 422 says for a `repo:` the viewer can't read and for an unreadable `repository_id` (the twin 404s: the description lists it), a label search's `sort` and its third and later results (page two was never read), `search_type` and `advanced_search` as parameters, GraphQL's search cursors (both recorded nodes were empty), `issueSearchType` and the counts of the other types, and an App's installation token.

- **Implemented.** Both REST operations in both versions (`service_search_issues.go`) and `Query.search(type: ISSUE)` (`resolver_search.go`) with `SearchResultItemConnection`'s `issueCount`, `issueSearchType`, `lexicalFallbackReason`, the five other counts (0, believed), `nodes`, `edges`, `pageInfo` and the edge's `cursor` and `node`. The syntax is in `internal/github/search/issues.go` and `labels.go`, beside card 071's and sharing its tokenizer, ranges and scopes; the qualifiers are the ones the lists' filters compute, and any other is the twin's 501 (REST) or `NOT_IMPLEMENTED` (GraphQL), naming it. [Issues: search](../../docs/domain-issues.md#search) has the table.
- **Read.** `prproj.Reader.SearchableIssues` (every visible issue and pull request, with label names, assignee and mention logins, comment texts and type name) and `SearchableLabels`; filtering is in Go, as for repository search. An installation token reads as itself, so it finds only what it reaches.
- **Shape.** An item is the issue as the repository's list gives it, **without `closed_by`**, with `score` `1.0`; the body ends with `search_type` `"lexical"`, which both versions' recordings have though only the 2026 description does (`fields.txt`: `issue-search-result-item`, with `body` made nullable, which the description says it is not). A label item is the label with `score`. Neither needed an overlay (the description's inline label has `archived_at`).
- **Decided from the recordings.**
  - **The card's belief about `is:issue` or `is:pr` being required is wrong**: issues-rest 341 and 667 search `is:open label:bug` with neither and get 200. Neither is required.
  - **The recordings show no lag.** Both passes find bravo's issues and none of admin's, six minutes apart, whatever was created in between: they are the issues GitHub also left out of the repository's lists (card 093's `causeListHidden`). The card's premise ("the capture shows it does") doesn't hold, so `search_delay` is off by default and its length is for the test org.
  - **Order.** Best match is newest first (666: #7, #1); an explicit sort puts equal values lowest ID first, in either direction (667: `sort=comments`, #1 then #7). Both are single data points and the code says so; labels' best match is the ID ascending, where GitHub's first page (343: cap-new-a, cap-a-a) fits no rule shown.
  - **GraphQL sorts by a `sort:` qualifier** in the query (the only way GraphQL has; REST accepts it too, the parameter winning). Cursors are base64 of `cursor:N` positions (believed).
  - A blank or malformed GraphQL query is `NOT_IMPLEMENTED`, not an empty result, since no capture shows what GitHub does.
- **Search delay.** `consistency_set`'s `search_delay` (`consistdomain`, `consistproj`, `story.Delays`, `/_twin/consistency`): `insertIssue` writes `issues.search_visible_at` (the opening plus the delay in force), and the read leaves out rows the clock hasn't reached, as the delayed `updatedAt` does. It is fixed in the tick (tested: setting it back to 0 doesn't un-hide an issue already opened) and covers issues and pull requests opened, not edits (no earlier version to show) or labels. [Consistency: search](../../docs/consistency.md#search); `TestSearchIssuesDelay` in REST and GraphQL.
- **Fidelity.** Milestone 2, before and after (`go run ./cmd/fidelity report`):

  ```text
  before  REST operations   65 in scope: 59 implemented
          GraphQL           563 fields in scope, 314 implemented; 38 mutations, 38 implemented
          values            86323 compared: 54849 matched, 139 not implemented, 30810 fixable, 525 nothing to fix, 0 unexplained
  after   REST operations   65 in scope: 61 implemented
          GraphQL           563 fields in scope, 328 implemented; 38 mutations, 38 implemented
          values            86297 compared: 55277 matched, 139 not implemented, 30331 fixable, 550 nothing to fix, 0 unexplained
  ```

  The steps (issues-rest 340 to 344 and 666 to 670, issues-graphql 155 and 156) left card 050's scenario-wide cause (`declarations_098_search.go`), and what is left is declared there:
  - `causeListHidden` (card 093's, reused) on the whole-repository searches (340, 666): GitHub found bravo's issue alone, where the twin finds every issue the viewer can read, so `total_count`, the items and the `Link` differ;
  - `causeBravoRefused` (card 091's) and `causeHiddenReactions` (card 096's) on the issue bravo opened, found by 341 and 667: the twin's assignee and the rocket GitHub hides;
  - `causeBestMatch` (card 071's) on the label searches' first page (343, 669): the same three labels match and the order among equal scores differs;
  - `causeFlagged` on GraphQL's `issueCount` (155: 6, as `Repository.issues`' `totalCount` at 122, against the twin's 7);
  - **new `causeSearchNodes`**: GitHub's GraphQL search counted six issues and listed none, with `hasNextPage` true and no `endCursor` (155; charlie's 156 found none either). No cause is shown; it fits the same hidden-issue behaviour as REST's. It is a real divergence, left as fixable.

- **Agreement.** No new entity: the two operations are in `restUnmatched` and `Query.search` and its connection's fields in `gqlUnmatched`, each with the tests that cover them (`TestSearchIssues*`, `TestSearchLabels` in `internal/github/rest`; `TestSearchIssues*` in `internal/github/graphql`; `internal/github/search/issues_test.go`). `consistdomain`'s settings gained a field, so `TestConsistency` and `docs/server.md` follow.
- **For later cards.** Card 099's and 100's events don't read the search columns. `search_visible_at` is on every issue row, so a card adding another insert of `issues` must go through `insertIssue`. The checks domain's `gh pr status` (`Query.search` with `viewerCreated` and `reviewRequested`) still isn't served: those are qualifiers (`involves:`, `review-requested:`) not implemented here. No later card is made wrong; the backlog's `search-extras` and `more-consistency-toggles` notes were updated.
- **Mutants.** Not run: the card adds no entity and changes nothing the agreement suite selects, samples or skips (the lists of unmatched operations and fields are its only touch), and the new read goes through the traced SQL path as every read does.
