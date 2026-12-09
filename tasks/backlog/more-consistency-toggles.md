# More consistency toggles

Card 023 added the consistency settings (`/_twin/consistency`, [consistency](../../docs/consistency.md)): the delayed `updatedAt` bump and `mergeable` reading `null` after a change. Other inconsistencies of real GitHub that AGENTS.md lists as toggles (REST issues including pull requests is `issue_lists_exclude_pulls`, card 093), for the same mechanism (a setting in `consistdomain`, fixed in the tick, hidden at read time through `projection.ReadNow`):

- **Search lags writes**: once search is served, a write shows in search results some seconds after it shows in reads.
