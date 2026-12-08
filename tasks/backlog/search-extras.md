# Search extras

What card 071 left of user and repository search (`internal/github/search`, `service_search.go`):

- **Search lag.** Card [098](../ready/098-issue-label-search.md) models it for issue search (`issues-rest` records the index lagging writes); what is left here is whether user and repository search lag too. AGENTS.md lists search lagging writes as a consistency toggle, and `docs/milestones-scope.md` a declared cause, but no recording shows it (`org-users` writes nothing). `scripts/capture/search.sh` stars a repository and searches `stars:>=1` at once, 5 s and 35 s later. If GitHub lags, add a `search_delay` to `/_twin/consistency` ([consistency](../../docs/consistency.md)): a search sees the projection as it was that many seconds ago, as `updated_at_delay` hides a bump.
- **Flagged accounts.** GitHub hides a flagged account (`ghtwin-charlie`) from user search and answers its own repository searches 422 "User flagged as spammy." (captured, declared `causeFlagged`). Modelling flagging (an event, and its other effects: a 404 profile, hidden stars) would remove that and the other `causeFlagged` declarations.
- **Language.** `language:` is 501 because the twin doesn't detect a repository's language (REST's `language` is null). Detecting it from the files' extensions, as GitHub's linguist does, would serve both.
- **Matching.** Whether a keyword matches a longer word by its prefix (`ghtwin-al`), how a full name `owner/name` keyword matches, and the README (`in:readme`). `search.sh` asks the first.
- **The rest of the syntax.** `AND`, `OR`, `NOT`, `license:`, `mirror:`, `template:`, `good-first-issues:`, `help-wanted-issues:` (and the sort), `is:sponsorable`, the `text-match` media type, and GraphQL's `Query.search` (a later milestone).
