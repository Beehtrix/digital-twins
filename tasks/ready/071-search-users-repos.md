# 071: Search users and repositories

Depends on: 068, 069

## Goal

`GET /search/users` and `GET /search/repositories` answer milestone 1's queries from the projection, with GitHub's qualifiers, sorts, caps and `incomplete_results`. GraphQL's `Query.search` isn't in milestone 1's list.

## Context

- Recorded in `org-users`, both versions: `search/users` and `search/repos` as each persona, with the queries in `scripts/capture/org-users.sh`.
- [Milestone scopes](../../docs/milestones-scope.md#milestone-1-organisations-and-users): the search service lags writes, and that lag is a declared nothing-to-fix cause. The twin is consistent by default; lag is a toggle ([consistency](../../docs/consistency.md)).
- [Rate limits](../../docs/rate-limits.md): search has its own budget.
- Search caps (1,000 results) and qualifier syntax are from GitHub's docs: believed until recorded.

## In scope

- A query parser for the qualifiers the recordings and the docs' common cases use: `user:`, `org:`, `repo:`, `in:name,description,login,email`, `is:public|private`, `fork:true|only`, `archived:`, `stars:`, `followers:`, `repos:`, `type:user|org`, `created:`, `pushed:`, `language:` (with the repository's language as the twin has it), ranges and dates. An unknown or unsupported qualifier is a "not implemented" error in GitHub's 422 shape, never silently ignored.
- Visibility: private repositories only to viewers who can read them; sorts (`best match` as a believed rule, `stars`, `forks`, `updated`, `followers`, `repositories`, `joined`) with ID as the tie-break; `total_count`, `incomplete_results`, the 1,000-result cap, `per_page` cap, `Link` headers; `text-match` media type as not implemented unless recorded.
- A search-lag toggle in `/_twin/consistency`, and its declared cause, if the recordings show lag.

## Out of scope

- Code, topic, issue and commit search (other milestones, or out). GraphQL's `search` (not in milestone 1's scope list).

## Done when

- [ ] Both operations are implemented in both versions and match `org-users`, with best-match ordering declared where it can't be matched.
- [ ] This card's share of milestone 1's divergences is fixed or declared, no new unexplained divergence appears, and `mise run verify` passes.
