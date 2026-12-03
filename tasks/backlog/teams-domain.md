# Teams domain

The twin has no teams: a team can't be a requested reviewer, so `PullRequest.reviewRequests` and REST's `requested_reviewers` lack the `Team` entries GitHub returns, and gh's `reviewRequests` shape (`...on Team{name slug organization{login}}`) can't be answered from a model. Card 043's `graphql-shape` capture has a team requested next to a user (declared as `causeTeams`). Teams also matter for repository permissions through a team, and for `CODEOWNERS`-style review requests later.
