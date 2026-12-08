# More consistency toggles

Card 023 added the consistency settings (`/_twin/consistency`, [consistency](../../docs/consistency.md)): the delayed `updatedAt` bump and `mergeable` reading `null` after a change. Other inconsistencies of real GitHub that AGENTS.md lists as toggles, for the same mechanism (a setting in `consistdomain`, fixed in the tick, hidden at read time through `projection.ReadNow`):

- **Search lags writes**: once search is served, a write shows in search results some seconds after it shows in reads.
- **REST issues include pull requests**: `GET /repos/{o}/{r}/issues` lists pull requests as issues (with `pull_request`), which a consumer has to filter. Card [093](../ready/093-issue-lists.md) decides it with the issue lists.
