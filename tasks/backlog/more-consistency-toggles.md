# More consistency toggles

Card 023 added the consistency settings (`/_twin/consistency`, [consistency](../../docs/consistency.md)): the delayed `updatedAt` bump and `mergeable` reading `null` after a change. Other inconsistencies of real GitHub that AGENTS.md lists as toggles (REST issues including pull requests is `issue_lists_exclude_pulls`, card 093), for the same mechanism (a setting in `consistdomain`, fixed in the tick, hidden at read time through `projection.ReadNow`):

- **Search lags writes**: card 098's `search_delay` does it for a new issue or pull request (no capture shows the length of the lag, and an edit isn't delayed); an edit's lag (the index showing the old state) and the other kinds of search are what's left.
