# Checks domain

Commit statuses and check runs: `Commit.statusCheckRollup` and its `contexts` (`StatusContext`, `CheckRun` with its suite and workflow run), `Commit.status`, `checkSuites`, and REST's `commits/{ref}/status`, `statuses`, `check-runs` and `check-suites`. Card 041 left them "not implemented", and they are what keeps gh's default `gh pr view`, `gh pr view --comments`, `gh pr checks` and `gh pr status` from working against the twin (docs/server.md "Pointing gh at the twin"). A pipeline that gates on CI reads them too.

`gh pr status` also needs `Query.search` (`viewerCreated`, `reviewRequested`) and `PullRequest.baseRef { branchProtectionRule { requiresStrictStatusChecks } }`, so it waits for search as well.
