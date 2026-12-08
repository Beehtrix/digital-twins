# Teams as requested reviewers

Teams exist since card 070 (events, permissions, the reads), but a team can't be a requested reviewer yet: `PullRequest.reviewRequests` and REST's `requested_reviewers`/`requested_teams` lack the `Team` entries GitHub returns, and gh's `reviewRequests` shape (`...on Team{name slug organization{login}}`) can't be answered from the model. Card 043's `graphql-shape` capture has a team requested next to a user (declared as `causeTeams`). This is milestone 4's, with `CODEOWNERS`-style review requests later.
